"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useEffect, type ReactNode } from "react";

import { useAuth } from "@/lib/auth/AuthProvider";
import { safeReturnUrl } from "@/lib/auth/requireLogin";
import { apiButton } from "@/lib/ui";

import styles from "./auth.module.css";

export default function AuthGate({
  mode = "auth",
  children,
}: {
  mode?: "auth" | "admin";
  children: ReactNode;
}) {
  const { user, loading } = useAuth();
  const router = useRouter();

  useEffect(() => {
    if (loading) return;
    if (!user) {
      const returnTo = encodeURIComponent(safeReturnUrl("/"));
      const currentPath = typeof window !== "undefined" ? safeReturnUrl(window.location.pathname) : "/";
      router.replace(`/dang-nhap?returnTo=${encodeURIComponent(currentPath || returnTo)}`);
    }
  }, [loading, user, router]);

  if (loading) {
    return (
      <main id="main" className={styles.gate}>
        <div className={styles.card} role="status">
          <p className={styles.subtitle}>Đang kiểm tra phiên đăng nhập…</p>
        </div>
      </main>
    );
  }

  if (!user) {
    return (
      <main id="main" className={styles.gate}>
        <section className={styles.card} aria-labelledby="gate-title">
          <h1 id="gate-title" className={styles.title}>
            Đăng nhập để tiếp tục
          </h1>
          <p className={styles.subtitle}>Bạn cần đăng nhập để truy cập trang này.</p>
          <div className={styles.actions}>
            <a href="/dang-nhap?returnTo=%2F" className={apiButton("primary")}>
              Đăng nhập
            </a>
          </div>
        </section>
      </main>
    );
  }

  if (mode === "admin" && user.vaiTro !== "admin") {
    return (
      <main id="main" className={styles.gate}>
        <section className={styles.card} aria-labelledby="gate-title">
          <h1 id="gate-title" className={styles.title}>
            Không có quyền truy cập
          </h1>
          <p className={styles.subtitle}>Bạn không có quyền truy cập chức năng này.</p>
          <div className={styles.actions}>
            <Link href="/" className={apiButton("secondary")}>
              Về trang chủ
            </Link>
          </div>
        </section>
      </main>
    );
  }

  return <>{children}</>;
}
