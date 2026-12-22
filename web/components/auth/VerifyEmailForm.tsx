"use client";

import Link from "next/link";
import { useSearchParams } from "next/navigation";
import { useState } from "react";

import AuthShell from "@/components/auth/AuthShell";
import Button from "@/components/ui/Button";
import { ApiError, apiFetch } from "@/lib/api/client";
import { useAuth } from "@/lib/auth/AuthProvider";
import { apiButton } from "@/lib/ui";

import styles from "./auth.module.css";

const INVALID_TOKEN_MESSAGE = "Liên kết không hợp lệ hoặc đã hết hạn.";

export default function VerifyEmailForm() {
  const searchParams = useSearchParams();
  const token = searchParams.get("token") ?? "";
  const { user } = useAuth();
  const [status, setStatus] = useState<"idle" | "success" | "error">("idle");
  const [message, setMessage] = useState<string | null>(null);
  const [resendMessage, setResendMessage] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  const verify = async () => {
    setBusy(true);
    setMessage(null);
    try {
      await apiFetch<{ status: string }>("/auth/verify-email", {
        method: "POST",
        body: { token },
      });
      setStatus("success");
    } catch (err) {
      setStatus("error");
      if (err instanceof ApiError && err.code === "INVALID_TOKEN") {
        setMessage(INVALID_TOKEN_MESSAGE);
      } else {
        setMessage(err instanceof ApiError ? err.message : "Không thể xác minh email. Vui lòng thử lại.");
      }
    } finally {
      setBusy(false);
    }
  };

  const resend = async () => {
    setBusy(true);
    setResendMessage(null);
    try {
      await apiFetch<{ status: string }>("/auth/verify-email/resend", {
        method: "POST",
        body: {},
      });
      setResendMessage("Đã gửi lại email xác minh.");
    } catch (err) {
      setResendMessage(err instanceof ApiError ? err.message : "Không thể gửi lại email xác minh.");
    } finally {
      setBusy(false);
    }
  };

  return (
    <AuthShell title="Xác minh email" subtitle="Nhấn nút bên dưới để xác minh địa chỉ email của bạn.">
      {status === "success" ? (
        <>
          <div className={`${styles.banner} ${styles.successBanner}`} role="status">
            Email đã được xác minh.
          </div>
          <div className={styles.actions}>
            <Link href="/" className={apiButton("primary")}>
              Tiếp tục
            </Link>
          </div>
        </>
      ) : (
        <>
          {status === "error" && message ? (
            <div className={`${styles.banner} ${styles.errorBanner}`} role="alert">
              {message}
            </div>
          ) : null}
          <div className={styles.actions}>
            <Button onClick={() => void verify()} disabled={busy}>
              {busy ? "Đang xác minh…" : "Xác minh email"}
            </Button>
          </div>
          {status === "error" ? (
            <div style={{ marginTop: "var(--space-4)", textAlign: "center" }}>
              {user ? (
                <Button variant="secondary" onClick={() => void resend()} disabled={busy}>
                  Gửi lại email xác minh
                </Button>
              ) : (
                <Link href="/dang-nhap?returnTo=%2F" className={apiButton("secondary")}>
                  Đăng nhập để gửi lại email xác minh
                </Link>
              )}
              {resendMessage ? (
                <p className={styles.footNote} role="status">
                  {resendMessage}
                </p>
              ) : null}
            </div>
          ) : null}
          <p className={styles.footNote}>
            <Link href="/dang-nhap">Quay lại đăng nhập</Link>
          </p>
        </>
      )}
    </AuthShell>
  );
}
