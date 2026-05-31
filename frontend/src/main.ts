import "@wailsio/runtime";
import { Events } from "@wailsio/runtime";
import { App } from "../bindings/snaptick";

type TimerStatus = "idle" | "running" | "paused" | "finished";

interface TimerState {
  status: TimerStatus;
  durationSec: number;
  remainingSec: number;
  startedAt: number | null;
}

interface AppSettings {
  presets: number[];
  shortcut: string;
  theme: "light" | "dark";
}

let settings: AppSettings = {
  presets: [5, 10, 15, 20],
  shortcut: "Cmd+Shift+T",
  theme: "light",
};

let presetByKey: Record<string, number> = {
  "1": 5,
  "2": 10,
  "3": 15,
  "4": 20,
};

let currentStatus: TimerStatus = "idle";
let remainingSec = 0;

const selectionView = requireElement<HTMLElement>("selection-view");
const countdownView = requireElement<HTMLElement>("countdown-view");
const settingsView = requireElement<HTMLElement>("settings-view");
const clock = requireElement<HTMLElement>("clock");
const status = requireElement<HTMLElement>("status");
const settingsToggleButton = requireElement<HTMLButtonElement>("settings-toggle");
const pauseResumeButton = requireElement<HTMLButtonElement>("pause-resume");
const cancelButton = requireElement<HTMLButtonElement>("cancel");
const settingsForm = requireElement<HTMLFormElement>("settings-form");
const settingsCancelButton = requireElement<HTMLButtonElement>("settings-cancel");
const shortcutInput = requireElement<HTMLInputElement>("shortcut-input");
const settingsMessage = requireElement<HTMLElement>("settings-message");
const themeLightButton = requireElement<HTMLButtonElement>("theme-light");
const themeDarkButton = requireElement<HTMLButtonElement>("theme-dark");
const presetInputs = [1, 2, 3, 4].map((index) =>
  requireElement<HTMLInputElement>(`preset-${index}`),
);

let selectedTheme: AppSettings["theme"] = settings.theme;

document.querySelectorAll<HTMLButtonElement>("[data-minutes]").forEach((button) => {
  button.addEventListener("click", () => {
    const minutes = Number(button.dataset.minutes);
    void startTimer(minutes);
  });
});

pauseResumeButton.addEventListener("click", () => {
  void togglePause();
});

cancelButton.addEventListener("click", () => {
  void cancelTimer();
});

settingsToggleButton.addEventListener("click", () => {
  openSettings();
});

settingsCancelButton.addEventListener("click", () => {
  closeSettings();
});

settingsForm.addEventListener("submit", (event) => {
  event.preventDefault();
  void saveSettings();
});

shortcutInput.addEventListener("keydown", (event) => {
  event.preventDefault();
  const shortcut = shortcutFromKeyboardEvent(event);
  if (shortcut) {
    shortcutInput.value = shortcut;
    settingsMessage.textContent = "";
  }
});

themeLightButton.addEventListener("click", () => {
  selectedTheme = "light";
  renderThemeChoice();
  applyTheme(selectedTheme);
});

themeDarkButton.addEventListener("click", () => {
  selectedTheme = "dark";
  renderThemeChoice();
  applyTheme(selectedTheme);
});

document.addEventListener("keydown", (event) => {
  const target = event.target as HTMLElement | null;
  if (target?.tagName === "INPUT" || target?.tagName === "TEXTAREA") {
    return;
  }

  if (!settingsView.classList.contains("hidden")) {
    if (event.key === "Escape") {
      event.preventDefault();
      closeSettings();
    }
    return;
  }

  if (currentStatus === "idle" || currentStatus === "finished") {
    const minutes = presetByKey[event.key];
    if (minutes) {
      event.preventDefault();
      void startTimer(minutes);
      return;
    }
    if (event.key === "Escape") {
      event.preventDefault();
      void App.HideWindow();
    }
    return;
  }

  if (presetByKey[event.key]) {
    event.preventDefault();
    void startTimer(presetByKey[event.key]);
    return;
  }

  if (event.code === "Space") {
    event.preventDefault();
    void togglePause();
    return;
  }

  if (event.key === "Escape") {
    event.preventDefault();
    void cancelTimer();
  }
});

Events.On("timer:started", (event) => {
  applyState(event.data as TimerState);
});

Events.On("timer:tick", (event) => {
  const payload = event.data as { remainingSec: number };
  remainingSec = payload.remainingSec;
  clock.textContent = formatMMSS(remainingSec);
});

Events.On("timer:paused", (event) => {
  applyState(event.data as TimerState);
});

Events.On("timer:resumed", (event) => {
  applyState(event.data as TimerState);
});

Events.On("timer:stopped", () => {
  renderIdle();
});

Events.On("timer:finished", () => {
  renderFinished();
});

Events.On("settings:changed", (event) => {
  applySettings(event.data as AppSettings);
});

Events.On("settings:open", () => {
  openSettings();
});

Events.On("window:shown", () => {
  void syncState();
  window.focus();
});

window.addEventListener("DOMContentLoaded", () => {
  void initialize();
});

async function initialize(): Promise<void> {
  await syncSettings();
  await syncState();
}

async function startTimer(minutes: number): Promise<void> {
  if (!settings.presets.includes(minutes)) {
    return;
  }
  await App.StartTimer(minutes);
}

async function togglePause(): Promise<void> {
  if (currentStatus === "running") {
    await App.PauseTimer();
    return;
  }
  if (currentStatus === "paused") {
    await App.ResumeTimer();
  }
}

async function cancelTimer(): Promise<void> {
  await App.CancelTimer();
}

async function syncState(): Promise<void> {
  const state = (await App.GetState()) as TimerState;
  applyState(state);
}

async function syncSettings(): Promise<void> {
  const next = (await App.GetSettings()) as AppSettings;
  applySettings(next);
}

async function saveSettings(): Promise<void> {
  const presets = presetInputs.map((input) => Number(input.value));
  const shortcut = shortcutInput.value.trim();
  const validation = validateSettings({ presets, shortcut, theme: selectedTheme });
  if (validation) {
    settingsMessage.textContent = validation;
    return;
  }

  try {
    const saved = (await App.SaveSettings({ presets, shortcut, theme: selectedTheme })) as AppSettings;
    applySettings(saved);
    settingsMessage.textContent = "Saved";
    closeSettings();
  } catch (error) {
    settingsMessage.textContent = error instanceof Error ? error.message : "Could not save settings";
  }
}

function applyState(state: TimerState): void {
  currentStatus = state.status;
  remainingSec = state.remainingSec;
  clock.textContent = formatMMSS(remainingSec);

  if (currentStatus === "running" || currentStatus === "paused") {
    settingsView.classList.add("hidden");
    selectionView.classList.add("hidden");
    countdownView.classList.remove("hidden");
    pauseResumeButton.textContent = currentStatus === "running" ? "Pause" : "Resume";
    status.textContent = currentStatus === "running" ? "Running" : "Paused";
    return;
  }

  if (currentStatus === "finished") {
    renderFinished();
    return;
  }

  renderIdle();
}

function renderIdle(): void {
  currentStatus = "idle";
  remainingSec = 0;
  clock.textContent = "00:00";
  status.textContent = "Ready";
  settingsView.classList.add("hidden");
  selectionView.classList.remove("hidden");
  countdownView.classList.add("hidden");
  pauseResumeButton.textContent = "Pause";
}

function renderFinished(): void {
  currentStatus = "finished";
  remainingSec = 0;
  clock.textContent = "00:00";
  status.textContent = "Done";
  settingsView.classList.add("hidden");
  selectionView.classList.remove("hidden");
  countdownView.classList.add("hidden");
  pauseResumeButton.textContent = "Pause";
}

function applySettings(next: AppSettings): void {
  settings = {
    presets: next.presets.slice(0, 4),
    shortcut: next.shortcut,
    theme: next.theme === "dark" ? "dark" : "light",
  };
  selectedTheme = settings.theme;
  presetByKey = Object.fromEntries(settings.presets.map((minutes, index) => [String(index + 1), minutes]));
  document.querySelectorAll<HTMLButtonElement>("[data-minutes]").forEach((button, index) => {
    const minutes = settings.presets[index];
    button.dataset.minutes = String(minutes);
    const value = button.querySelector("strong");
    const hint = button.querySelector("span");
    if (value) {
      value.textContent = String(minutes);
    }
    if (hint) {
      hint.textContent = `min - ${String.fromCharCode(65 + index)}`;
    }
  });
  presetInputs.forEach((input, index) => {
    input.value = String(settings.presets[index]);
  });
  shortcutInput.value = settings.shortcut;
  applyTheme(settings.theme);
  renderThemeChoice();
}

function openSettings(): void {
  presetInputs.forEach((input, index) => {
    input.value = String(settings.presets[index]);
  });
  shortcutInput.value = settings.shortcut;
  selectedTheme = settings.theme;
  renderThemeChoice();
  settingsMessage.textContent = "";
  selectionView.classList.add("hidden");
  countdownView.classList.add("hidden");
  settingsView.classList.remove("hidden");
  status.textContent = "Settings";
}

function applyTheme(theme: AppSettings["theme"]): void {
  document.documentElement.dataset.theme = theme;
}

function renderThemeChoice(): void {
  themeLightButton.setAttribute("aria-pressed", String(selectedTheme === "light"));
  themeDarkButton.setAttribute("aria-pressed", String(selectedTheme === "dark"));
}

function closeSettings(): void {
  settingsView.classList.add("hidden");
  applyState({ status: currentStatus, durationSec: 0, remainingSec, startedAt: null });
}

function formatMMSS(totalSeconds: number): string {
  const safeTotal = Math.max(0, Math.floor(totalSeconds));
  const minutes = Math.floor(safeTotal / 60);
  const seconds = safeTotal % 60;
  return `${String(minutes).padStart(2, "0")}:${String(seconds).padStart(2, "0")}`;
}

function shortcutFromKeyboardEvent(event: KeyboardEvent): string {
  const key = normalizeShortcutKey(event.key);
  if (!key) {
    return "";
  }
  const modifiers: string[] = [];
  if (event.metaKey) {
    modifiers.push("Cmd");
  }
  if (event.ctrlKey) {
    modifiers.push("Ctrl");
  }
  if (event.altKey) {
    modifiers.push("Alt");
  }
  if (event.shiftKey) {
    modifiers.push("Shift");
  }
  if (modifiers.length === 0) {
    settingsMessage.textContent = "Use at least one modifier";
    return "";
  }
  return [...modifiers, key].join("+");
}

function normalizeShortcutKey(key: string): string {
  if (["Meta", "Control", "Alt", "Shift"].includes(key)) {
    return "";
  }
  if (key.length === 1) {
    return key.toUpperCase();
  }
  if (key === " ") {
    return "Space";
  }
  if (key === "Escape") {
    return "Escape";
  }
  if (key === "Enter") {
    return "Enter";
  }
  if (key === "Tab") {
    return "Tab";
  }
  if (/^F\d{1,2}$/.test(key)) {
    return key;
  }
  return "";
}

function validateSettings(next: AppSettings): string {
  if (next.presets.length !== 4 || next.presets.some((minutes) => !Number.isInteger(minutes))) {
    return "Enter four whole-minute presets";
  }
  if (next.presets.some((minutes) => minutes < 1 || minutes > 240)) {
    return "Preset minutes must be 1-240";
  }
  if (new Set(next.presets).size !== next.presets.length) {
    return "Preset minutes must be unique";
  }
  if (!next.shortcut.includes("+")) {
    return "Capture a shortcut with a modifier";
  }
  if (next.theme !== "light" && next.theme !== "dark") {
    return "Choose Light or Dark";
  }
  return "";
}

function requireElement<T extends HTMLElement>(id: string): T {
  const element = document.getElementById(id);
  if (!element) {
    throw new Error(`Missing element: #${id}`);
  }
  return element as T;
}
