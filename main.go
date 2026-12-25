package main

import (
	"bytes"
	"embed"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"log"
	"sync/atomic"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"
)

//go:embed all:frontend/dist
var assets embed.FS

const trayCloseGrace = 300 * time.Millisecond

func main() {
	notifier := notifications.New()
	appService := NewApp(notifier)

	app := application.New(application.Options{
		Name:        "SnapTick",
		Description: "A lightweight menu bar timer for focused work.",
		Services: []application.Service{
			application.NewService(appService),
			application.NewService(notifier),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ActivationPolicy: application.ActivationPolicyAccessory,
			ApplicationShouldTerminateAfterLastWindowClosed: false,
		},
	})
	appService.setApplication(app)

	trayIcon := makeTrayIcon()
	tray := app.SystemTray.New()
	tray.SetIcon(trayIcon)
	tray.SetTooltip("SnapTick")
	tray.SetLabel("")

	menu := app.NewMenu()
	menu.Add("SnapTick").SetEnabled(false)
	menu.AddSeparator()
	menu.Add("Show Timer").OnClick(func(ctx *application.Context) {
		toggleWindow(app.Window.GetByName("main"))
	})
	menu.Add("Settings").OnClick(func(ctx *application.Context) {
		showWindow(app.Window.GetByName("main"))
		if window, ok := app.Window.GetByName("main"); ok {
			window.EmitEvent("settings:open", nil)
		}
	})
	menu.AddSeparator()
	menu.Add("Quit").OnClick(func(ctx *application.Context) {
		app.Quit()
	})
	tray.SetMenu(menu)
	tray.OnRightClick(func() {
		tray.OpenMenu()
	})

	appService.setTrayLabel(func(label string) {
		tray.SetLabel(label)
		if label == "" {
			tray.SetTooltip("SnapTick")
			return
		}
		tray.SetTooltip("SnapTick " + label)
	})

	window := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:             "main",
		Title:            "SnapTick",
		Width:            250,
		Height:           300,
		MinWidth:         250,
		MinHeight:        300,
		MaxWidth:         250,
		MaxHeight:        300,
		Hidden:           true,
		Frameless:        true,
		DisableResize:    true,
		AlwaysOnTop:      true,
		HideOnFocusLost:  true,
		BackgroundColour: application.NewRGB(20, 22, 24),
		BackgroundType:   application.BackgroundTypeTranslucent,
		Mac: application.MacWindow{
			TitleBar:                application.MacTitleBarHidden,
			Backdrop:                application.MacBackdropTranslucent,
			WindowLevel:             application.MacWindowLevelFloating,
			CollectionBehavior:      application.MacWindowCollectionBehaviorCanJoinAllSpaces | application.MacWindowCollectionBehaviorFullScreenAuxiliary,
			InvisibleTitleBarHeight: 24,
		},
		Windows: application.WindowsWindow{
			BackdropType: application.Mica,
			DisableIcon:  true,
		},
	})
	tray.AttachWindow(window)
	tray.WindowOffset(8)
	// On macOS 27 pressing the tray icon steals focus (hiding the window) before the click arrives; don't reopen it.
	var lastFocusLoss atomic.Int64
	window.RegisterHook(events.Common.WindowLostFocus, func(*application.WindowEvent) {
		lastFocusLoss.Store(time.Now().UnixNano())
	})
	tray.OnClick(func() {
		if time.Since(time.Unix(0, lastFocusLoss.Load())) < trayCloseGrace {
			return
		}
		tray.ToggleWindow()
	})

	window.OnWindowEvent(events.Common.WindowFocus, func(e *application.WindowEvent) {
		window.EmitEvent("window:shown", nil)
	})
	window.OnWindowEvent(events.Common.WindowLostFocus, func(e *application.WindowEvent) {
		window.Hide()
	})

	registerShortcut := func(oldShortcut, newShortcut string) {
		if oldShortcut != "" {
			app.KeyBinding.Remove(oldShortcut)
		}
		app.KeyBinding.Add(newShortcut, func(activeWindow application.Window) {
			toggleWindow(window, true)
		})
		app.Logger.Info("registered global shortcut", "accelerator", newShortcut)
	}
	appService.setShortcutRegistrar(registerShortcut)
	registerShortcut("", appService.GetSettings().Shortcut)

	app.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(*application.ApplicationEvent) {
		go appService.primeNotifications()
	})

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}

func toggleWindow(window application.Window, ok bool) {
	if !ok || window == nil {
		return
	}
	if window.IsVisible() {
		window.Hide()
		return
	}
	showWindow(window, true)
}

func showWindow(window application.Window, ok bool) {
	if !ok || window == nil {
		return
	}
	window.Show()
	window.Focus()
	window.EmitEvent("window:shown", nil)
}

func makeTrayIcon() []byte {
	const size = 32
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	draw.Draw(img, img.Bounds(), &image.Uniform{C: color.RGBA{0, 0, 0, 0}}, image.Point{}, draw.Src)

	ring := color.RGBA{R: 245, G: 247, B: 250, A: 255}
	accent := color.RGBA{R: 90, G: 200, B: 250, A: 255}
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			dx := float64(x) - 15.5
			dy := float64(y) - 15.5
			dist2 := dx*dx + dy*dy
			if dist2 >= 88 && dist2 <= 118 {
				img.SetRGBA(x, y, ring)
			}
			if x >= 15 && x <= 17 && y >= 7 && y <= 16 {
				img.SetRGBA(x, y, accent)
			}
			if y >= 15 && y <= 17 && x >= 15 && x <= 23 {
				img.SetRGBA(x, y, accent)
			}
		}
	}

	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		log.Fatal(err)
	}
	return buf.Bytes()
}
