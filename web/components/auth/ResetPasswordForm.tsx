"use client";

import Link from "next/link";
import { useSearchParams } from "next/navigation";
import { useState, type FormEvent } from "react";

import AuthShell from "@/components/auth/AuthShell";
import Button from "@/components/ui/Button";
import Input from "@/components/ui/Input";
import { ApiError, apiFetch } from "@/lib/api/client";
import { apiButton } from "@/lib/ui";

import styles from "./auth.module.css";

const INVALID_TOKEN_MESSAGE = "Liên kết không hợp lệ hoặc đã hết hạn.";

function policyError(password: string): string | null {
  if (!password) return "Mật khẩu không được để trống.";
  const length = [...password].length;
  if (length < 8 || length > 128) return "Mật khẩu phải từ 8 đến 128 ký tự.";
  if (!/[a-zA-ZÀ-ỹ]/.test(password) || !/[0-9]/.test(password)) {
    return "Mật khẩu phải gồm ít nhất một chữ cái và một chữ số.";
  }
  return null;
}

export default function ResetPasswordForm() {
  const searchParams = useSearchParams();
  const token = searchParams.get("token") ?? "";
  const [newPassword, setNewPassword] = useState("");
  const [confirmPassword, setConfirmPassword] = useState("");
  const [fieldErrors, setFieldErrors] = useState<Record<string, string>>({});
  const [formError, setFormError] = useState<string | null>(null);
  const [tokenInvalid, setTokenInvalid] = useState(false);
  const [done, setDone] = useState(false);
  const [submitting, setSubmitting] = useState(false);

  const submit = async (event: FormEvent) => {
    event.preventDefault();
    const errors: Record<string, string> = {};
    const policy = policyError(newPassword);
    if (policy) errors.newPassword = policy;
    if (newPassword !== confirmPassword) errors.confirmPassword = "Mật khẩu nhập lại không khớp.";
    setFieldErrors(errors);
    setFormError(null);
    if (Object.keys(errors).length > 0) return;
    if (!token) {
      setTokenInvalid(true);
      setFormError(INVALID_TOKEN_MESSAGE);
      return;
    }
    setSubmitting(true);
    try {
      await apiFetch<{ status: string }>("/auth/reset-password", {
        method: "POST",
        body: { token, newPassword },
      });
      setDone(true);
    } catch (err) {
      if (err instanceof ApiError && err.code === "INVALID_TOKEN") {
        setTokenInvalid(true);
        setFormError(INVALID_TOKEN_MESSAGE);
      } else if (err instanceof ApiError && err.code === "VALIDATION_ERROR" && Array.isArray(err.details)) {
        const next: Record<string, string> = {};
        for (const item of err.details as Array<{ field?: string; message?: string }>) {
          if (item.field && item.message) next[item.field] = item.message;
        }
        setFieldErrors(next);
        setFormError(err.message);
      } else {
        setFormError(err instanceof ApiError ? err.message : "Không thể đặt lại mật khẩu. Vui lòng thử lại.");
      }
    } finally {
      setSubmitting(false);
    }
  };

  if (done) {
    return (
      <AuthShell title="Đặt lại mật khẩu">
        <div className={`${styles.banner} ${styles.successBanner}`} role="status">
          Đã đặt lại mật khẩu. Vui lòng đăng nhập.
        </div>
        <div className={styles.actions}>
          <Link href="/dang-nhap" className={apiButton("primary")}>
            Đăng nhập
          </Link>
        </div>
      </AuthShell>
    );
  }

  return (
    <AuthShell title="Đặt lại mật khẩu" subtitle="Nhập mật khẩu mới cho tài khoản của bạn.">
      {formError ? (
        <div className={`${styles.banner} ${styles.errorBanner}`} role="alert">
          {formError}
        </div>
      ) : null}
      {tokenInvalid ? (
        <>
          <div className={styles.actions}>
            <Link href="/quen-mat-khau" className={apiButton("primary")}>
              Yêu cầu liên kết mới
            </Link>
          </div>
          <p className={styles.footNote}>
            <Link href="/dang-nhap">Quay lại đăng nhập</Link>
          </p>
        </>
      ) : (
        <form className={styles.form} onSubmit={(event) => void submit(event)} noValidate>
          <Input
            label="Mật khẩu mới"
            type="password"
            autoComplete="new-password"
            value={newPassword}
            error={fieldErrors.newPassword}
            helper="Tối thiểu 8 ký tự, gồm ít nhất một chữ cái và một chữ số."
            onChange={(event) => setNewPassword(event.target.value)}
          />
          <Input
            label="Nhập lại mật khẩu"
            type="password"
            autoComplete="new-password"
            value={confirmPassword}
            error={fieldErrors.confirmPassword}
            onChange={(event) => setConfirmPassword(event.target.value)}
          />
          <div className={styles.actions}>
            <Button type="submit" disabled={submitting}>
              {submitting ? "Đang đặt lại…" : "Đặt lại mật khẩu"}
            </Button>
          </div>
          <p className={styles.footNote}>
            <Link href="/dang-nhap">Quay lại đăng nhập</Link>
          </p>
        </form>
      )}
    </AuthShell>
  );
}
