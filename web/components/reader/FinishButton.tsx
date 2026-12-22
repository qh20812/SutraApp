"use client";

import { useState } from "react";

import type { ReaderMucCon } from "@/lib/reader/types";

import styles from "./reader.module.css";

export default function FinishButton({ muc }: { muc: ReaderMucCon }) {
  const [done, setDone] = useState(false);
  const label =
    muc.loai === "ToanVan"
      ? "Đã đọc xong Kinh"
      : muc.loai === "TungPham"
        ? "Đã đọc xong Tụng phẩm"
        : "Đã đọc xong Phẩm";
  return (
    <button
      type="button"
      className={styles.finishButton}
      aria-label={label}
      aria-pressed={done}
      onClick={(event) => {
        event.stopPropagation();
        setDone((prev) => !prev);
      }}
    >
      {done ? "✓ Đã đọc xong" : label}
    </button>
  );
}
