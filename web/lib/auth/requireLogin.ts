export type PendingActionType =
  | "favorite"
  | "tukinh"
  | "schedule"
  | "highlight"
  | "note"
  | "progress";

export interface PendingAction {
  type: PendingActionType;
  label?: string;
  returnTo: string;
  payload?: Record<string, unknown>;
  createdAt: number;
}

export interface GuardResult {
  allowed: boolean;
  pending?: PendingAction;
}

export interface PendingStorageLike {
  getItem(key: string): string | null;
  setItem(key: string, value: string): void;
  removeItem(key: string): void;
}

export const PENDING_ACTION_STORAGE_KEY = "sutraapp-pending-action";

const ALLOWED_TYPES: ReadonlySet<string> = new Set([
  "favorite",
  "tukinh",
  "schedule",
  "highlight",
  "note",
  "progress",
]);

const MAX_SERIALIZED_LENGTH = 8192;
const CONTROL_CHARS = /[\u0000-\u001f\u007f]/;

/**
 * Chỉ chấp nhận đường dẫn nội bộ tương đối bắt đầu bằng "/" (không "//", "\", scheme,
 * ký tự điều khiển) để tránh open redirect sau đăng nhập / trong cookie OAuth.
 */
export function safeReturnUrl(raw: unknown): string {
  if (typeof raw !== "string") return "/";
  const value = raw.trim();
  if (!value || !value.startsWith("/") || value.startsWith("//") || value.includes("\\") || CONTROL_CHARS.test(value)) {
    return "/";
  }
  try {
    const parsed = new URL(value, "https://sutraapp.local");
    if (parsed.origin !== "https://sutraapp.local") return "/";
    const result = `${parsed.pathname}${parsed.search}${parsed.hash}`;
    if (!result.startsWith("/") || result.startsWith("//")) return "/";
    return result;
  } catch {
    return "/";
  }
}

export function isPlainRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null && !Array.isArray(value);
}

function sanitizePayload(value: unknown): Record<string, unknown> | undefined {
  if (!isPlainRecord(value)) return undefined;
  try {
    const cloned = JSON.parse(JSON.stringify(value)) as unknown;
    return isPlainRecord(cloned) ? cloned : undefined;
  } catch {
    return undefined;
  }
}

function sanitizeLabel(value: unknown): string | undefined {
  if (typeof value !== "string") return undefined;
  const trimmed = value.trim();
  if (!trimmed) return undefined;
  return trimmed.slice(0, 120);
}

export function normalizePendingAction(action: PendingAction): PendingAction {
  const type = ALLOWED_TYPES.has(action.type) ? action.type : "favorite";
  const normalized: PendingAction = {
    type,
    returnTo: safeReturnUrl(action.returnTo),
    createdAt: Number.isFinite(action.createdAt) ? action.createdAt : Date.now(),
  };
  const label = sanitizeLabel(action.label);
  if (label) normalized.label = label;
  const payload = sanitizePayload(action.payload);
  if (payload) normalized.payload = payload;
  return normalized;
}

export function anonymousGuardResult(
  user: { id?: string } | null | undefined,
  action: PendingAction
): GuardResult {
  if (user && typeof user.id === "string" && user.id.length > 0) {
    return { allowed: true };
  }
  return { allowed: false, pending: normalizePendingAction(action) };
}

export function serializePendingAction(action: PendingAction): string {
  return JSON.stringify(normalizePendingAction(action));
}

export function parsePendingAction(raw: string | null | undefined): PendingAction | null {
  if (typeof raw !== "string" || raw.length === 0 || raw.length > MAX_SERIALIZED_LENGTH) return null;
  let parsed: unknown;
  try {
    parsed = JSON.parse(raw);
  } catch {
    return null;
  }
  if (!isPlainRecord(parsed)) return null;
  if (typeof parsed.type !== "string" || !ALLOWED_TYPES.has(parsed.type)) return null;
  if (typeof parsed.returnTo !== "string") return null;
  if (typeof parsed.createdAt !== "number" || !Number.isFinite(parsed.createdAt)) return null;
  if (parsed.label !== undefined && (typeof parsed.label !== "string" || parsed.label.trim().length > 120)) {
    return null;
  }
  if (parsed.payload !== undefined && !isPlainRecord(parsed.payload)) return null;
  const normalized: PendingAction = {
    type: parsed.type as PendingActionType,
    returnTo: safeReturnUrl(parsed.returnTo),
    createdAt: parsed.createdAt,
  };
  const label = sanitizeLabel(parsed.label);
  if (label) normalized.label = label;
  const payload = sanitizePayload(parsed.payload);
  if (payload) normalized.payload = payload;
  return normalized;
}

export function createPendingActionStore(storage?: PendingStorageLike | null) {
  const store = storage ?? null;
  return {
    save(action: PendingAction): string {
      const serialized = serializePendingAction(action);
      store?.setItem(PENDING_ACTION_STORAGE_KEY, serialized);
      return serialized;
    },
    read(): PendingAction | null {
      return parsePendingAction(store?.getItem(PENDING_ACTION_STORAGE_KEY) ?? null);
    },
    clear(): void {
      store?.removeItem(PENDING_ACTION_STORAGE_KEY);
    },
  };
}
