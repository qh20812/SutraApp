"use client";

import Link from "next/link";
import { useState, type FormEvent } from "react";

import AuthShell from "@/components/auth/AuthShell";
import Button from "@/components/ui/Button";
import Input from "@/components/ui/Input";
import { ApiError, apiFetch } from "@/lib/api/client";

import styles from "./auth.module.css";

const UNIFORM_MESSAGE = "Nếu email này có tài khoản, chúng tôi đã gửi liên kết đặt lại mật khẩu.";

export default function ForgotPasswordForm() {
  const [email, setEmail] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [submitting, setSubmitting] = useState(false);
  const [sent, setSent] = useState(false);

  const submit = async (event: FormEvent) => {
    event.preventDefault();
    setError(null);
    if (!email.trim()) {
      setError("Email không được để trống.");
      return;
    }
    setSubmitting(true);
    try {
      await apiFetch<{ message: string }>("/auth/forgot-password", {
        method: "POST",
        body: { email: email.trim() },
      });
      setSent(true);
    } catch (err) {
      if (err instanceof ApiError && err.code === "RATE_LIMITED") {
        setError("Bạn thao tác quá nhanh. Vui lòng thử lại sau ít phút.");
      } else if (err instanceof ApiError && err.code === "VALIDATION_ERROR") {
        setError(err.message);
      } else if (err instanceof ApiError && err.status === 202) {
        setSent(true);
      } else {
        setError(err instanceof ApiError ? err.message : "Không thể gửi yêu cầu. Vui lòng thử lại.");
      }
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <AuthShell title="Quên mật khẩu" subtitle="Nhập email của bạn để nhận liên kết đặt lại mật khẩu.">
      {sent ? (
        <div className={`${styles.banner} ${styles.successBanner}`} role="status">
          {UNIFORM_MESSAGE}
        </div>
      ) : null}
      {error ? (
        <div className={`${styles.banner} ${styles.errorBanner}`} role="alert">
          {error}
        </div>
      ) : null}
      <form className={styles.form} onSubmit={(event) => void submit(event)} noValidate>
        <Input
          label="Email"
          type="email"
          autoComplete="email"
          value={email}
          onChange={(event) => setEmail(event.target.value)}
        />
        <div className={styles.actions}>
          <Button type="submit" disabled={submitting}>
            {submitting ? "Đang gửi…" : "Gửi liên kết đặt lại"}
          </Button>
        </div>
      </form>
      <p className={styles.footNote}>
        <Link href="/dang-nhap">Quay lại đăng nhập</Link>
      </p>
    </AuthShell>
  );
}
