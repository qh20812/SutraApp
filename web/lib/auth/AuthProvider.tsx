"use client";

import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useState,
  type ReactNode,
} from "react";

import LoginPrompt from "@/components/auth/LoginPrompt";
import { ApiError, apiFetch } from "@/lib/api/client";

import { clearRefreshCache, refreshSession } from "./refresh";
import {
  createPendingActionStore,
  normalizePendingAction,
  type PendingAction,
} from "./requireLogin";
import type { AuthUser, LoginInput, RegisterInput } from "./types";

interface AuthContextValue {
  user: AuthUser | null;
  loading: boolean;
  login: (input: LoginInput) => Promise<AuthUser>;
  register: (input: RegisterInput) => Promise<AuthUser>;
  logout: () => Promise<void>;
  setUser: (user: AuthUser) => void;
  requireLogin: (action?: PendingAction) => boolean;
  pendingAction: PendingAction | null;
}

const AuthContext = createContext<AuthContextValue | null>(null);

function browserPendingStore() {
  return createPendingActionStore(typeof window !== "undefined" ? window.sessionStorage : null);
}

export function AuthProvider({ children }: { children: ReactNode }) {
  const [user, setUserState] = useState<AuthUser | null>(null);
  const [loading, setLoading] = useState(true);
  const [promptOpen, setPromptOpen] = useState(false);
  const [pendingAction, setPendingAction] = useState<PendingAction | null>(null);

  useEffect(() => {
    let active = true;
    const run = async () => {
      let current: AuthUser | null = null;
      try {
        try {
          current = await apiFetch<AuthUser>("/auth/me");
        } catch (err) {
          if (err instanceof ApiError && (err.status === 401 || err.status === 403)) {
            if (err.status === 401) {
              current = await refreshSession();
            }
          } else if (!(err instanceof ApiError && err.status === 404)) {
            current = null;
          }
        }
      } catch {
        current = null;
      } finally {
        if (active) {
          setUserState(current);
          setLoading(false);
        }
      }
    };
    void run();
    return () => {
      active = false;
    };
  }, []);

  const login = useCallback(async (input: LoginInput) => {
    const res = await apiFetch<{ user: AuthUser }>("/auth/login", {
      method: "POST",
      body: { email: input.email, password: input.password },
    });
    clearRefreshCache();
    setUserState(res.user);
    return res.user;
  }, []);

  const register = useCallback(async (input: RegisterInput) => {
    const res = await apiFetch<{ user: AuthUser }>("/auth/register", {
      method: "POST",
      body: {
        email: input.email,
        password: input.password,
        tenHienThi: input.tenHienThi ?? "",
      },
    });
    clearRefreshCache();
    setUserState(res.user);
    return res.user;
  }, []);

  const logout = useCallback(async () => {
    try {
      await apiFetch<{ status: string }>("/auth/logout", { method: "POST", body: {} });
    } catch (err) {
      if (!(err instanceof ApiError && err.status === 401)) {
        throw err;
      }
    } finally {
      clearRefreshCache();
      browserPendingStore().clear();
      setPendingAction(null);
      setPromptOpen(false);
      setUserState(null);
    }
  }, []);

  const setUser = useCallback((next: AuthUser) => {
    clearRefreshCache();
    setUserState(next);
  }, []);

  const requireLogin = useCallback(
    (action?: PendingAction) => {
      if (user) return true;
      if (action) {
        const normalized = normalizePendingAction(action);
        browserPendingStore().save(normalized);
        setPendingAction(normalized);
      }
      setPromptOpen(true);
      return false;
    },
    [user]
  );

  const value = useMemo<AuthContextValue>(
    () => ({ user, loading, login, register, logout, setUser, requireLogin, pendingAction }),
    [user, loading, login, register, logout, setUser, requireLogin, pendingAction]
  );

  return (
    <AuthContext.Provider value={value}>
      {children}
      <LoginPrompt open={promptOpen} onClose={() => setPromptOpen(false)} action={pendingAction} />
    </AuthContext.Provider>
  );
}

export function useAuth(): AuthContextValue {
  const ctx = useContext(AuthContext);
  if (!ctx) throw new Error("useAuth phải được dùng bên trong AuthProvider");
  return ctx;
}
