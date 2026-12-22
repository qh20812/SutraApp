"use client";

import { useState } from "react";

import type { ReaderMucCon } from "@/lib/reader/types";

import styles from "./reader.module.css";

export default function FinishButton({ muc, label }: { muc: ReaderMucCon; label?: string }) {
  const [done, setDone] = useState(false);
  const defaultLabel =
    muc.loai === "ToanVan"
      ? "Đã đọc xong Kinh"
      : muc.loai === "TungPham"
        ? "Đã đọc xong Tụng phẩm"
        : "Đã đọc xong Phẩm";
  const finalLabel = label ?? defaultLabel;
  return (
    <button
      type="button"
      className={styles.finishButton}
      aria-label={finalLabel}
      aria-pressed={done}
      onClick={(event) => {
        event.stopPropagation();
        setDone((prev) => !prev);
      }}
    >
      {done ? "✓ Đã đọc xong" : finalLabel}
    </button>
  );
}
