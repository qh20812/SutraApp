"use client";

import Link from "next/link";
import { useRouter, useSearchParams } from "next/navigation";
import { useState, type FormEvent } from "react";

import AuthShell from "@/components/auth/AuthShell";
import Button from "@/components/ui/Button";
import Input from "@/components/ui/Input";
import { useAuth } from "@/lib/auth/AuthProvider";
import { createPendingActionStore, safeReturnUrl } from "@/lib/auth/requireLogin";
import { ApiError } from "@/lib/api/client";
import { apiButton } from "@/lib/ui";

import styles from "./auth.module.css";

const GOOGLE_ERRORS: Record<string, string> = {
  google_state: "Phiên đăng nhập đã hết hạn, vui lòng thử lại.",
  google_cancelled: "Bạn đã huỷ đăng nhập bằng Google.",
  google_unverified: "Email Google của bạn chưa được xác minh. Vui lòng xác minh email hoặc đăng ký bằng email và mật khẩu.",
  google_conflict: "Email này đã được liên kết với một tài khoản Google khác.",
  account_locked: "Tài khoản của bạn đã bị tạm khoá. Vui lòng liên hệ Admin.",
  google_unavailable: "Không thể đăng nhập bằng Google lúc này, vui lòng thử lại hoặc dùng email và mật khẩu.",
  google_failed: "Không thể đăng nhập bằng Google lúc này, vui lòng thử lại hoặc dùng email và mật khẩu.",
};

function pendingStore() {
  return createPendingActionStore(typeof window !== "undefined" ? window.sessionStorage : null);
}

function fieldErrorsFrom(err: ApiError): Record<string, string> {
  const out: Record<string, string> = {};
  if (Array.isArray(err.details)) {
    for (const item of err.details as Array<{ field?: string; message?: string }>) {
      if (item.field && item.message) out[item.field] = item.message;
    }
  }
  return out;
}

export default function LoginForm() {
  const router = useRouter();
  const searchParams = useSearchParams();
  const { login } = useAuth();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [showPassword, setShowPassword] = useState(false);
  const [fieldErrors, setFieldErrors] = useState<Record<string, string>>({});
  const [formError, setFormError] = useState<string | null>(null);
  const [submitting, setSubmitting] = useState(false);

  const returnToParam = searchParams.get("returnTo");
  const safeReturnTo = safeReturnUrl(returnToParam);
  const googleError = searchParams.get("error");
  const banner = formError ?? (googleError ? GOOGLE_ERRORS[googleError] ?? GOOGLE_ERRORS.google_failed : null);
  const googleHref = `/api/v1/auth/google?returnTo=${encodeURIComponent(safeReturnTo)}`;

  const submit = async (event: FormEvent) => {
    event.preventDefault();
    const errors: Record<string, string> = {};
    if (!email.trim()) errors.email = "Email không được để trống.";
    if (!password) errors.password = "Mật khẩu không được để trống.";
    setFieldErrors(errors);
    setFormError(null);
    if (Object.keys(errors).length > 0) return;
    setSubmitting(true);
    try {
      await login({ email: email.trim(), password });
      const store = pendingStore();
      const pending = store.read();
      store.clear();
      const target = returnToParam
        ? safeReturnUrl(returnToParam)
        : pending?.returnTo
          ? safeReturnUrl(pending.returnTo)
          : "/";
      router.push(target);
    } catch (err) {
      if (err instanceof ApiError) {
        if (err.code === "INVALID_CREDENTIALS") {
          setFormError("Email hoặc mật khẩu không đúng.");
        } else if (err.code === "ACCOUNT_LOCKED") {
          setFormError("Tài khoản của bạn đã bị tạm khoá. Vui lòng liên hệ Admin.");
        } else if (err.code === "RATE_LIMITED") {
          setFormError("Bạn thao tác quá nhanh. Vui lòng thử lại sau ít phút.");
        } else if (err.code === "VALIDATION_ERROR" && err.details) {
          setFieldErrors(fieldErrorsFrom(err));
          setFormError(err.message);
        } else {
          setFormError(err.message);
        }
      } else {
        setFormError("Không thể đăng nhập. Vui lòng thử lại.");
      }
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <AuthShell title="Đăng nhập" subtitle="Chào mừng bạn trở lại SutraApp.">
      {banner ? (
        <div className={`${styles.banner} ${styles.errorBanner}`} role="alert">
          {banner}
        </div>
      ) : null}
      <form className={styles.form} onSubmit={(event) => void submit(event)} noValidate>
        <Input
          label="Email"
          type="email"
          autoComplete="email"
          value={email}
          error={fieldErrors.email}
          onChange={(event) => setEmail(event.target.value)}
        />
        <div className={styles.passwordRow}>
          <Input
            label="Mật khẩu"
            type={showPassword ? "text" : "password"}
            autoComplete="current-password"
            value={password}
            error={fieldErrors.password}
            onChange={(event) => setPassword(event.target.value)}
          />
          <button
            type="button"
            className={styles.passwordToggle}
            aria-pressed={showPassword}
            onClick={() => setShowPassword((value) => !value)}
          >
            {showPassword ? "Ẩn mật khẩu" : "Hiện mật khẩu"}
          </button>
        </div>
        <div className={styles.actions}>
          <Button type="submit" disabled={submitting}>
            {submitting ? "Đang đăng nhập…" : "Đăng nhập"}
          </Button>
        </div>
      </form>
      <div style={{ textAlign: "center", marginTop: "var(--space-3)" }}>
        <Link href="/quen-mat-khau" className={styles.link}>
          Quên mật khẩu?
        </Link>
      </div>
      <p className={styles.divider}>hoặc</p>
      <div className={styles.actions}>
        <a href={googleHref} className={apiButton("secondary")}>
          Tiếp tục với Google
        </a>
      </div>
      <p className={styles.footNote}>
        Chưa có tài khoản?{" "}
        <Link href={`/dang-ky?returnTo=${encodeURIComponent(safeReturnTo)}`}>Tạo tài khoản</Link>
      </p>
    </AuthShell>
  );
}
