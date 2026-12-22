export type ReaderMode = "cuon" | "sach";
export type ReaderTypeface = "serif" | "sans";

export const READER_FONT_SIZES = [16, 18, 20, 22, 26, 30] as const;
export type ReaderFontSize = (typeof READER_FONT_SIZES)[number];

export const READER_MODE_KEY = "sutraapp-reader-mode";
export const READER_FONT_SIZE_KEY = "sutraapp-reader-font-size";
export const READER_TYPEFACE_KEY = "sutraapp-reader-typeface";

export const DEFAULT_READER_FONT_SIZE: ReaderFontSize = 18;
export const DEFAULT_READER_TYPEFACE: ReaderTypeface = "serif";

function storageGet(key: string): string | null {
  if (typeof window === "undefined") return null;
  try {
    return window.localStorage.getItem(key);
  } catch {
    return null;
  }
}

function storageSet(key: string, value: string) {
  if (typeof window === "undefined") return;
  try {
    window.localStorage.setItem(key, value);
  } catch {
    // localStorage bị chặn: chỉ giữ trạng thái trong bộ nhớ phiên.
  }
}

const prefListeners = new Set<() => void>();

function emitPrefs() {
  for (const listener of prefListeners) listener();
}

export function subscribeReaderPrefs(listener: () => void): () => void {
  if (typeof window === "undefined") return () => undefined;
  prefListeners.add(listener);
  const onStorage = (event: StorageEvent) => {
    if (
      event.key === null ||
      event.key === READER_MODE_KEY ||
      event.key === READER_FONT_SIZE_KEY ||
      event.key === READER_TYPEFACE_KEY
    ) {
      listener();
    }
  };
  window.addEventListener("storage", onStorage);
  return () => {
    prefListeners.delete(listener);
    window.removeEventListener("storage", onStorage);
  };
}

export function getServerReaderMode(): ReaderMode {
  return "cuon";
}

export function getServerReaderFontSize(): ReaderFontSize {
  return DEFAULT_READER_FONT_SIZE;
}

export function getServerReaderTypeface(): ReaderTypeface {
  return DEFAULT_READER_TYPEFACE;
}

export function readReaderMode(): ReaderMode {
  return storageGet(READER_MODE_KEY) === "sach" ? "sach" : "cuon";
}

export function writeReaderMode(mode: ReaderMode) {
  storageSet(READER_MODE_KEY, mode === "sach" ? "sach" : "cuon");
  emitPrefs();
}

export function normalizeReaderFontSize(raw: string | null): ReaderFontSize {
  const n = Number(raw);
  if ((READER_FONT_SIZES as readonly number[]).includes(n)) {
    return n as ReaderFontSize;
  }
  return DEFAULT_READER_FONT_SIZE;
}

export function readReaderFontSize(): ReaderFontSize {
  return normalizeReaderFontSize(storageGet(READER_FONT_SIZE_KEY));
}

export function writeReaderFontSize(size: ReaderFontSize) {
  storageSet(READER_FONT_SIZE_KEY, String(size));
  emitPrefs();
}

export function nextReaderFontSize(current: ReaderFontSize, direction: "up" | "down"): ReaderFontSize {
  const idx = READER_FONT_SIZES.indexOf(current);
  const nextIdx = Math.max(0, Math.min(READER_FONT_SIZES.length - 1, idx + (direction === "up" ? 1 : -1)));
  return READER_FONT_SIZES[nextIdx];
}

export function readReaderTypeface(): ReaderTypeface {
  return storageGet(READER_TYPEFACE_KEY) === "sans" ? "sans" : DEFAULT_READER_TYPEFACE;
}

export function writeReaderTypeface(typeface: ReaderTypeface) {
  storageSet(READER_TYPEFACE_KEY, typeface === "sans" ? "sans" : "serif");
  emitPrefs();
}

export function subscribeReaderHash(listener: () => void): () => void {
  if (typeof window === "undefined") return () => undefined;
  window.addEventListener("hashchange", listener);
  window.addEventListener("popstate", listener);
  return () => {
    window.removeEventListener("hashchange", listener);
    window.removeEventListener("popstate", listener);
  };
}

export function readReaderHash(): string | null {
  if (typeof window === "undefined") return null;
  const raw = window.location.hash || "";
  if (!raw.startsWith("#doan-")) return null;
  const id = raw.slice("#doan-".length).trim();
  return id.length > 0 ? id : null;
}

export function getServerReaderHash(): string | null {
  return null;
}
