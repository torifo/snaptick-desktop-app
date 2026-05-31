package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"
)

type TimerStatus string

const (
	statusIdle     TimerStatus = "idle"
	statusRunning  TimerStatus = "running"
	statusPaused   TimerStatus = "paused"
	statusFinished TimerStatus = "finished"
)

type TimerState struct {
	Status       TimerStatus `json:"status"`
	DurationSec  int         `json:"durationSec"`
	RemainingSec int         `json:"remainingSec"`
	StartedAt    *int64      `json:"startedAt"`
}

type AppSettings struct {
	Presets  []int  `json:"presets"`
	Shortcut string `json:"shortcut"`
	Theme    string `json:"theme"`
}

type App struct {
	mu          sync.Mutex
	app         *application.App
	notifier    *notifications.NotificationService
	trayLabel   func(string)
	shortcut    func(oldShortcut, newShortcut string)
	settings    AppSettings
	state       TimerState
	endsAt      time.Time
	cancelTimer chan struct{}
	generation  uint64
}

func NewApp(notifier *notifications.NotificationService) *App {
	settings := defaultSettings()
	if loaded, err := loadSettings(); err == nil {
		settings = loaded
	} else {
		log.Printf("settings load failed, using defaults: %v", err)
	}
	return &App{
		notifier: notifier,
		settings: settings,
		state: TimerState{
			Status: statusIdle,
		},
	}
}

func (a *App) setApplication(app *application.App) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.app = app
}

func (a *App) setTrayLabel(update func(string)) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.trayLabel = update
}

func (a *App) setShortcutRegistrar(register func(oldShortcut, newShortcut string)) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.shortcut = register
}

// primeNotifications requests notification authorization once at startup so the
// first timer completion can deliver its notification without racing a
// permission prompt. May block on the OS dialog, so call it from a goroutine.
func (a *App) primeNotifications() {
	a.mu.Lock()
	notifier := a.notifier
	a.mu.Unlock()
	if notifier == nil {
		return
	}
	ok, err := notifier.CheckNotificationAuthorization()
	if err != nil {
		log.Printf("notification authorization check failed: %v", err)
		return
	}
	if ok {
		return
	}
	if _, err := notifier.RequestNotificationAuthorization(); err != nil {
		log.Printf("notification authorization request failed: %v", err)
	}
}

func (a *App) StartTimer(minutes int) error {
	if !a.isAllowedPreset(minutes) {
		err := fmt.Errorf("unsupported timer preset: %d minutes", minutes)
		log.Println(err)
		return err
	}

	duration := minutes * 60
	startedAt := time.Now().UnixMilli()

	a.mu.Lock()
	a.stopLocked()
	a.generation++
	generation := a.generation
	cancel := make(chan struct{})
	a.cancelTimer = cancel
	a.endsAt = time.Now().Add(time.Duration(duration) * time.Second)
	a.state = TimerState{
		Status:       statusRunning,
		DurationSec:  duration,
		RemainingSec: duration,
		StartedAt:    &startedAt,
	}
	app := a.app
	a.mu.Unlock()

	a.emitTick(duration)
	a.updateTrayLabel(formatMMSS(duration))
	if app != nil {
		app.Event.Emit("timer:started", a.GetState())
	}

	go a.runTimer(generation, cancel)
	return nil
}

func (a *App) PauseTimer() error {
	a.mu.Lock()
	if a.state.Status != statusRunning {
		a.mu.Unlock()
		return nil
	}
	a.state.RemainingSec = secondsUntil(a.endsAt)
	a.state.Status = statusPaused
	state := a.state
	app := a.app
	a.updateTrayLabelLocked(formatMMSS(a.state.RemainingSec))
	a.mu.Unlock()

	if app != nil {
		app.Event.Emit("timer:paused", state)
	}
	return nil
}

func (a *App) ResumeTimer() error {
	a.mu.Lock()
	if a.state.Status != statusPaused {
		a.mu.Unlock()
		return nil
	}
	a.endsAt = time.Now().Add(time.Duration(a.state.RemainingSec) * time.Second)
	a.state.Status = statusRunning
	state := a.state
	app := a.app
	a.updateTrayLabelLocked(formatMMSS(a.state.RemainingSec))
	a.mu.Unlock()

	if app != nil {
		app.Event.Emit("timer:resumed", state)
	}
	return nil
}

func (a *App) CancelTimer() error {
	a.mu.Lock()
	a.stopLocked()
	a.state = TimerState{Status: statusIdle}
	app := a.app
	a.updateTrayLabelLocked("")
	a.mu.Unlock()

	if app != nil {
		app.Event.Emit("timer:stopped", map[string]any{})
	}
	return nil
}

func (a *App) StopTimer() error {
	return a.CancelTimer()
}

func (a *App) GetState() TimerState {
	a.mu.Lock()
	defer a.mu.Unlock()
	state := a.state
	if state.Status == statusRunning {
		state.RemainingSec = secondsUntil(a.endsAt)
	}
	return state
}

func (a *App) GetSettings() AppSettings {
	a.mu.Lock()
	defer a.mu.Unlock()
	return cloneSettings(a.settings)
}

func (a *App) SaveSettings(next AppSettings) (AppSettings, error) {
	next, err := sanitizeSettings(next)
	if err != nil {
		return AppSettings{}, err
	}
	if err := saveSettings(next); err != nil {
		return AppSettings{}, err
	}

	a.mu.Lock()
	old := a.settings.Shortcut
	a.settings = next
	register := a.shortcut
	app := a.app
	a.mu.Unlock()

	if register != nil && old != next.Shortcut {
		register(old, next.Shortcut)
	}
	if app != nil {
		app.Event.Emit("settings:changed", next)
	}
	return cloneSettings(next), nil
}

func (a *App) HideWindow() error {
	a.mu.Lock()
	app := a.app
	a.mu.Unlock()
	if app == nil {
		return errors.New("application is not ready")
	}
	window, ok := app.Window.GetByName("main")
	if !ok {
		return errors.New("main window is not available")
	}
	window.Hide()
	return nil
}

func (a *App) runTimer(generation uint64, cancel <-chan struct{}) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-cancel:
			return
		case <-ticker.C:
			remaining, finished := a.tick(generation)
			if finished {
				a.finishTimer(generation)
				return
			}
			if remaining >= 0 {
				a.emitTick(remaining)
				a.updateTrayLabel(formatMMSS(remaining))
			}
		}
	}
}

func (a *App) tick(generation uint64) (int, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if generation != a.generation || a.state.Status == statusIdle {
		return -1, false
	}
	if a.state.Status == statusPaused {
		return -1, false
	}
	remaining := secondsUntil(a.endsAt)
	a.state.RemainingSec = remaining
	return remaining, remaining <= 0
}

func (a *App) finishTimer(generation uint64) {
	a.mu.Lock()
	if generation != a.generation {
		a.mu.Unlock()
		return
	}
	duration := a.state.DurationSec
	a.stopLocked()
	a.state = TimerState{
		Status:       statusFinished,
		DurationSec:  duration,
		RemainingSec: 0,
	}
	app := a.app
	notifier := a.notifier
	a.updateTrayLabelLocked("")
	a.mu.Unlock()

	a.emitTick(0)
	if app != nil {
		app.Event.Emit("timer:finished", map[string]int{"durationSec": duration})
	}
	if notifier != nil {
		if err := notifier.SendNotification(notifications.NotificationOptions{
			ID:       fmt.Sprintf("snaptick-%d", time.Now().UnixNano()),
			Title:    "SnapTick",
			Subtitle: "Timer complete",
			Body:     "Time is up.",
		}); err != nil {
			log.Printf("notification failed: %v", err)
		}
	}
}

func (a *App) stopLocked() {
	if a.cancelTimer != nil {
		close(a.cancelTimer)
		a.cancelTimer = nil
	}
	a.generation++
}

func (a *App) emitTick(remaining int) {
	a.mu.Lock()
	app := a.app
	a.mu.Unlock()
	if app != nil {
		app.Event.Emit("timer:tick", map[string]int{
			"remainingSec": remaining,
		})
	}
}

func (a *App) updateTrayLabel(label string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.updateTrayLabelLocked(label)
}

func (a *App) updateTrayLabelLocked(label string) {
	if a.trayLabel != nil {
		a.trayLabel(label)
	}
}

func (a *App) isAllowedPreset(minutes int) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	for _, preset := range a.settings.Presets {
		if minutes == preset {
			return true
		}
	}
	return false
}

func secondsUntil(deadline time.Time) int {
	remaining := int(math.Ceil(time.Until(deadline).Seconds()))
	if remaining < 0 {
		return 0
	}
	return remaining
}

func formatMMSS(total int) string {
	if total < 0 {
		total = 0
	}
	return fmt.Sprintf("%02d:%02d", total/60, total%60)
}

func defaultSettings() AppSettings {
	shortcut := "Ctrl+Shift+T"
	if runtime.GOOS == "darwin" {
		shortcut = "Cmd+Shift+T"
	}
	return AppSettings{
		Presets:  []int{5, 10, 15, 20},
		Shortcut: shortcut,
		Theme:    "light",
	}
}

func loadSettings() (AppSettings, error) {
	path, err := settingsPath()
	if err != nil {
		return AppSettings{}, err
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return defaultSettings(), nil
	}
	if err != nil {
		return AppSettings{}, err
	}
	var settings AppSettings
	if err := json.Unmarshal(data, &settings); err != nil {
		return AppSettings{}, err
	}
	return sanitizeSettings(settings)
}

func saveSettings(settings AppSettings) error {
	path, err := settingsPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o644)
}

func settingsPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "SnapTick", "settings.json"), nil
}

func sanitizeSettings(settings AppSettings) (AppSettings, error) {
	defaults := defaultSettings()
	if len(settings.Presets) == 0 {
		settings.Presets = defaults.Presets
	}
	if len(settings.Presets) != 4 {
		return AppSettings{}, errors.New("exactly four presets are required")
	}
	seen := make(map[int]bool, len(settings.Presets))
	for _, minutes := range settings.Presets {
		if minutes < 1 || minutes > 240 {
			return AppSettings{}, fmt.Errorf("preset minutes must be between 1 and 240: %d", minutes)
		}
		if seen[minutes] {
			return AppSettings{}, fmt.Errorf("preset minutes must be unique: %d", minutes)
		}
		seen[minutes] = true
	}
	if strings.TrimSpace(settings.Shortcut) == "" {
		settings.Shortcut = defaults.Shortcut
	}
	settings.Shortcut = normalizeShortcut(settings.Shortcut)
	if !isValidShortcut(settings.Shortcut) {
		return AppSettings{}, fmt.Errorf("invalid shortcut: %s", settings.Shortcut)
	}
	settings.Theme = strings.ToLower(strings.TrimSpace(settings.Theme))
	if settings.Theme == "" {
		settings.Theme = defaults.Theme
	}
	if settings.Theme != "light" && settings.Theme != "dark" {
		return AppSettings{}, fmt.Errorf("invalid theme: %s", settings.Theme)
	}
	return settings, nil
}

func normalizeShortcut(shortcut string) string {
	parts := strings.Split(shortcut, "+")
	normalized := make([]string, 0, len(parts))
	for _, part := range parts {
		token := strings.TrimSpace(part)
		if token == "" {
			continue
		}
		switch strings.ToLower(token) {
		case "cmd", "command", "meta":
			token = "Cmd"
		case "ctrl", "control":
			token = "Ctrl"
		case "shift":
			token = "Shift"
		case "alt", "option":
			token = "Alt"
		default:
			if len(token) == 1 {
				token = strings.ToUpper(token)
			}
		}
		normalized = append(normalized, token)
	}
	return strings.Join(normalized, "+")
}

func isValidShortcut(shortcut string) bool {
	parts := strings.Split(shortcut, "+")
	if len(parts) < 2 {
		return false
	}
	modifiers := 0
	key := ""
	for _, part := range parts {
		switch part {
		case "Cmd", "Ctrl", "Shift", "Alt":
			modifiers++
		default:
			key = part
		}
	}
	if modifiers == 0 || key == "" {
		return false
	}
	if len(key) == 1 {
		return key[0] >= 'A' && key[0] <= 'Z' || key[0] >= '0' && key[0] <= '9'
	}
	switch strings.ToLower(key) {
	case "space", "escape", "tab", "enter":
		return true
	default:
		return strings.HasPrefix(strings.ToUpper(key), "F")
	}
}

func cloneSettings(settings AppSettings) AppSettings {
	presets := append([]int(nil), settings.Presets...)
	settings.Presets = presets
	return settings
}
