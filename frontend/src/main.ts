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

const presetByKey: Record<string, number> = {
  "1": 5,
  "2": 15,
  "3": 30,
  "4": 60,
};

let currentStatus: TimerStatus = "idle";
let remainingSec = 0;

const selectionView = requireElement<HTMLElement>("selection-view");
const countdownView = requireElement<HTMLElement>("countdown-view");
const clock = requireElement<HTMLElement>("clock");
const status = requireElement<HTMLElement>("status");
const pauseResumeButton = requireElement<HTMLButtonElement>("pause-resume");
const cancelButton = requireElement<HTMLButtonElement>("cancel");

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

document.addEventListener("keydown", (event) => {
  const target = event.target as HTMLElement | null;
  if (target?.tagName === "INPUT" || target?.tagName === "TEXTAREA") {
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

Events.On("window:shown", () => {
  void syncState();
  window.focus();
});

window.addEventListener("DOMContentLoaded", () => {
  void syncState();
});

async function startTimer(minutes: number): Promise<void> {
  if (![5, 15, 30, 60].includes(minutes)) {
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

function applyState(state: TimerState): void {
  currentStatus = state.status;
  remainingSec = state.remainingSec;
  clock.textContent = formatMMSS(remainingSec);

  if (currentStatus === "running" || currentStatus === "paused") {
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
  selectionView.classList.remove("hidden");
  countdownView.classList.add("hidden");
  pauseResumeButton.textContent = "Pause";
}

function renderFinished(): void {
  currentStatus = "finished";
  remainingSec = 0;
  clock.textContent = "00:00";
  status.textContent = "Done";
  selectionView.classList.remove("hidden");
  countdownView.classList.add("hidden");
  pauseResumeButton.textContent = "Pause";
}

function formatMMSS(totalSeconds: number): string {
  const safeTotal = Math.max(0, Math.floor(totalSeconds));
  const minutes = Math.floor(safeTotal / 60);
  const seconds = safeTotal % 60;
  return `${String(minutes).padStart(2, "0")}:${String(seconds).padStart(2, "0")}`;
}

function requireElement<T extends HTMLElement>(id: string): T {
  const element = document.getElementById(id);
  if (!element) {
    throw new Error(`Missing element: #${id}`);
  }
  return element as T;
}
