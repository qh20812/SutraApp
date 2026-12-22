"use client";

import Link from "next/link";

import Button from "@/components/ui/Button";
import Modal from "@/components/ui/Modal";
import { safeReturnUrl, type PendingAction } from "@/lib/auth/requireLogin";
import { apiButton } from "@/lib/ui";

import styles from "./auth.module.css";

export default function LoginPrompt({
  open,
  onClose,
  action,
}: {
  open: boolean;
  onClose: () => void;
  action: PendingAction | null;
}) {
  const returnTo = safeReturnUrl(action?.returnTo ?? "/");
  const query = `returnTo=${encodeURIComponent(returnTo)}`;
  return (
    <Modal
      open={open}
      title="Đăng nhập để tiếp tục"
      onClose={onClose}
      footer={
        <>
          <Button variant="ghost" onClick={onClose}>
            Để sau
          </Button>
          <Link href={`/dang-ky?${query}`} className={apiButton("secondary")} onClick={onClose}>
            Tạo tài khoản
          </Link>
          <Link href={`/dang-nhap?${query}`} className={apiButton("primary")} onClick={onClose}>
            Đăng nhập
          </Link>
        </>
      }
    >
      <p className={styles.subtitle}>
        Bạn cần đăng nhập để sử dụng tính năng cá nhân này. Sau khi đăng nhập, bạn sẽ quay lại trang hiện tại.
      </p>
      {action?.label ? (
        <p className={styles.pendingNote}>
          Thao tác đang chờ: <strong>{action.label}</strong>
        </p>
      ) : null}
    </Modal>
  );
}
