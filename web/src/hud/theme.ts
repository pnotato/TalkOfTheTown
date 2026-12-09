// Dark mode. The choice is a per-viewer convenience: it lives in this browser only, and the page
// starts light without it.

const STORAGE_KEY = "tot-dark";

/** Whether the page is dark. */
export function isDark(): boolean {
  return document.documentElement.dataset.theme === "dark";
}

/** Turns the page dark or light, and keeps the choice for next time if storage allows. */
export function setDark(dark: boolean) {
  document.documentElement.dataset.theme = dark ? "dark" : "light";
  try {
    localStorage.setItem(STORAGE_KEY, String(dark));
  } catch {
    // Storage is blocked (a private window, say): the choice lasts until the page closes.
  }
}

/** Puts on the saved theme. Called once, before the first render, so nothing flashes. */
export function applySavedTheme() {
  try {
    if (localStorage.getItem(STORAGE_KEY) === "true") {
      document.documentElement.dataset.theme = "dark";
    }
  } catch {
    // As above: no saved choice to read.
  }
}
