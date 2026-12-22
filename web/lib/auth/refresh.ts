import { ApiError, apiFetch } from "@/lib/api/client";

import type { AuthUser } from "./types";

interface RefreshOutcome {
  user: AuthUser | null;
  at: number;
}

const LOCK_NAME = "sutraapp-auth-refresh";
const CHANNEL_NAME = "sutraapp-auth-refresh-result";
const RECENT_WINDOW_MS = 2000;

let inflight: Promise<AuthUser | null> | null = null;
let recent: RefreshOutcome | null = null;
let channel: BroadcastChannel | null = null;

function ensureChannel(): BroadcastChannel | null {
  if (typeof window === "undefined" || typeof BroadcastChannel === "undefined") return null;
  if (channel) return channel;
  channel = new BroadcastChannel(CHANNEL_NAME);
  channel.onmessage = (event: MessageEvent) => {
    const data = event.data as RefreshOutcome | undefined;
    if (!data || typeof data.at !== "number") return;
    if (data.user !== null && (typeof data.user !== "object" || typeof data.user.id !== "string")) return;
    if (!recent || data.at >= recent.at) {
      recent = { user: data.user, at: data.at };
    }
  };
  return channel;
}

function freshRecent(): RefreshOutcome | null {
  if (!recent) return null;
  if (Date.now() - recent.at > RECENT_WINDOW_MS) return null;
  return recent;
}

function publish(user: AuthUser | null): AuthUser | null {
  recent = { user, at: Date.now() };
  ensureChannel()?.postMessage(recent);
  return user;
}

async function callRefresh(): Promise<AuthUser | null> {
  try {
    const res = await apiFetch<{ user: AuthUser }>("/auth/refresh", {
      method: "POST",
      body: {},
    });
    return res.user;
  } catch (err) {
    if (err instanceof ApiError && (err.status === 401 || err.status === 403)) {
      return null;
    }
    throw err;
  }
}

/**
 * Làm mới phiên qua POST /auth/refresh với single-flight:
 * - trong cùng tab: gộp mọi lời gọi vào một promise;
 * - giữa các tab: Web Locks tuần tự hoá + BroadcastChannel chia sẻ kết quả vừa làm mới.
 */
export async function refreshSession(): Promise<AuthUser | null> {
  if (typeof window === "undefined") return null;
  if (inflight) return inflight;

  const run = (async (): Promise<AuthUser | null> => {
    ensureChannel();
    const existing = freshRecent();
    if (existing) return existing.user;

    type LockManagerLike = {
      request: <T>(name: string, callback: () => Promise<T>) => Promise<T>;
    };
    const locks = (navigator as Navigator & { locks?: LockManagerLike }).locks;
    if (locks?.request) {
      return locks.request(LOCK_NAME, async () => {
        await new Promise((resolve) => window.setTimeout(resolve, 25));
        const shared = freshRecent();
        if (shared) return shared.user;
        const user = await callRefresh();
        return publish(user);
      });
    }
    const user = await callRefresh();
    return publish(user);
  })();

  inflight = run;
  try {
    return await run;
  } finally {
    if (inflight === run) inflight = null;
  }
}

/** Xoá kết quả refresh gần nhất sau khi login/register/logout để không dùng trạng thái cũ. */
export function clearRefreshCache(): void {
  recent = null;
}
