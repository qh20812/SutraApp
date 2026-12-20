const TRANSPARENCY_KEY = "sutraapp-reduced-transparency";
const query = "(prefers-reduced-transparency: reduce)";
const listeners = new Set<() => void>();

function emit() {
  for (const listener of listeners) listener();
}

export function subscribeTransparency(listener: () => void): () => void {
  listeners.add(listener);
  const onStorage = (event: StorageEvent) => {
    if (event.key === TRANSPARENCY_KEY || event.key === null) listener();
  };
  window.addEventListener("storage", onStorage);
  const media = typeof window.matchMedia === "function" ? window.matchMedia(query) : null;
  media?.addEventListener("change", listener);
  return () => {
    listeners.delete(listener);
    window.removeEventListener("storage", onStorage);
    media?.removeEventListener("change", listener);
  };
}

export function getTransparencySnapshot(): boolean {
  try {
    const saved = window.localStorage.getItem(TRANSPARENCY_KEY);
    if (saved === "true") return true;
    if (saved === "false") return false;
  } catch {
    // bỏ qua, dùng media query
  }
  return typeof window.matchMedia === "function" && window.matchMedia(query).matches;
}

export function getTransparencyServerSnapshot(): boolean {
  return false;
}

export function setReducedTransparency(enabled: boolean) {
  try {
    window.localStorage.setItem(TRANSPARENCY_KEY, String(enabled));
  } catch {
    // vẫn áp dụng DOM cho phiên hiện tại
  }
  if (enabled) {
    document.documentElement.setAttribute("data-reduced-transparency", "true");
  } else {
    document.documentElement.removeAttribute("data-reduced-transparency");
  }
  emit();
}
