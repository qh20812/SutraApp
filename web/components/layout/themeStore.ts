export type ThemeMode = "light" | "dark" | "system";

const THEME_KEY = "sutraapp-theme";
const listeners = new Set<() => void>();

function emit() {
  for (const listener of listeners) listener();
}

export function subscribeTheme(listener: () => void): () => void {
  listeners.add(listener);
  const onStorage = (event: StorageEvent) => {
    if (event.key === THEME_KEY || event.key === null) listener();
  };
  window.addEventListener("storage", onStorage);
  return () => {
    listeners.delete(listener);
    window.removeEventListener("storage", onStorage);
  };
}

export function getThemeSnapshot(): ThemeMode {
  try {
    const saved = window.localStorage.getItem(THEME_KEY);
    if (saved === "light" || saved === "dark") return saved;
  } catch {
    // localStorage bị chặn → theo hệ thống.
  }
  return "system";
}

export function getThemeServerSnapshot(): ThemeMode {
  return "system";
}

export function setThemeMode(mode: ThemeMode) {
  if (mode === "system") {
    try {
      window.localStorage.removeItem(THEME_KEY);
    } catch {
      // vẫn áp dụng DOM bên dưới
    }
    document.documentElement.removeAttribute("data-theme");
  } else {
    try {
      window.localStorage.setItem(THEME_KEY, mode);
    } catch {
      // vẫn áp dụng DOM bên dưới
    }
    document.documentElement.setAttribute("data-theme", mode);
  }
  emit();
}
