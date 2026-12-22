"use client";

import Link from "next/link";
import { useEffect, useRef, useState } from "react";

import { useAuth } from "@/lib/auth/AuthProvider";
import { apiButton } from "@/lib/ui";

import styles from "./UserMenu.module.css";

export default function UserMenu() {
  const { user, loading, logout } = useAuth();
  const [open, setOpen] = useState(false);
  const [busy, setBusy] = useState(false);
  const wrapperRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    if (!open) return;
    const onPointer = (event: MouseEvent) => {
      if (wrapperRef.current && !wrapperRef.current.contains(event.target as Node)) {
        setOpen(false);
      }
    };
    const onKey = (event: KeyboardEvent) => {
      if (event.key === "Escape") setOpen(false);
    };
    document.addEventListener("mousedown", onPointer);
    document.addEventListener("keydown", onKey);
    return () => {
      document.removeEventListener("mousedown", onPointer);
      document.removeEventListener("keydown", onKey);
    };
  }, [open]);

  if (loading) {
    return <span className={styles.loading} aria-hidden="true" />;
  }

  if (!user) {
    return (
      <div className={styles.guest}>
        <Link href="/dang-nhap" className={apiButton("ghost")}>
          Đăng nhập
        </Link>
        <Link href="/dang-ky" className={apiButton("primary")}>
          Tạo tài khoản
        </Link>
      </div>
    );
  }

  const displayName = user.tenHienThi?.trim() || user.email;
  const initial = displayName.charAt(0).toUpperCase();

  const handleLogout = async () => {
    setBusy(true);
    try {
      await logout();
      setOpen(false);
      // eslint-disable-next-line @next/next/no-location-assign-relative-destination -- đăng xuất cần tải lại sạch để xoá mọi trạng thái client
      window.location.href = "/";
    } catch {
      setBusy(false);
    }
  };

  return (
    <div ref={wrapperRef} className={styles.wrapper}>
      <button
        type="button"
        className={styles.trigger}
        aria-haspopup="menu"
        aria-expanded={open}
        onClick={() => setOpen((value) => !value)}
      >
        <span className={styles.avatar} aria-hidden="true">
          {initial}
        </span>
        <span className={styles.name}>{displayName}</span>
      </button>
      {open ? (
        <div className={styles.menu} role="menu" aria-label="Tài khoản">
          <p className={styles.email}>{user.email}</p>
          <Link role="menuitem" href="/ho-so" className={styles.item} onClick={() => setOpen(false)}>
            Hồ sơ
          </Link>
          {user.vaiTro === "admin" ? (
            <Link role="menuitem" href="/admin/bo" className={styles.item} onClick={() => setOpen(false)}>
              Quản trị
            </Link>
          ) : null}
          <button
            role="menuitem"
            type="button"
            className={styles.item}
            disabled={busy}
            onClick={() => void handleLogout()}
          >
            {busy ? "Đang đăng xuất…" : "Đăng xuất"}
          </button>
        </div>
      ) : null}
    </div>
  );
}
