"use client";

import Link from "next/link";

import {
  nextReaderFontSize,
  type ReaderFontSize,
  type ReaderMode,
  type ReaderTypeface,
} from "@/lib/reader/prefs";
import type { KinhReaderData, ReaderVariant } from "@/lib/reader/types";

import styles from "./reader.module.css";

export interface ReaderToolbarProps {
  data: KinhReaderData;
  mode: ReaderMode;
  onModeChange: (mode: ReaderMode) => void;
  fontSize: ReaderFontSize;
  onFontSizeChange: (size: ReaderFontSize) => void;
  typeface: ReaderTypeface;
  onTypefaceToggle: () => void;
  tocOpen: boolean;
  onToggleToc: () => void;
  variant?: ReaderVariant;
}

export default function ReaderToolbar({
  data,
  mode,
  onModeChange,
  fontSize,
  onFontSizeChange,
  typeface,
  onTypefaceToggle,
  tocOpen,
  onToggleToc,
  variant = "kinh",
}: ReaderToolbarProps) {
  const isTruyen = variant === "truyen";
  return (
    <div className={styles.toolbarWrap}>
      <div className={`glass ${styles.toolbar}`} role="toolbar" aria-label="Thanh công cụ đọc">
        <div className={styles.toolbarGroup}>
          <Link
            href={isTruyen ? "/truyen" : "/kinh"}
            className={styles.toolbarButton}
            aria-label={`Quay lại Thư viện ${isTruyen ? "Truyện" : "Kinh"}`}
          >
            Quay lại
          </Link>
          <span className={styles.toolbarTitle}>{data.kinh.ten}</span>
        </div>

        {!isTruyen ? (
          <div className={styles.toolbarGroup}>
            <button
              type="button"
              className={styles.toolbarButton}
              onClick={onToggleToc}
              aria-expanded={tocOpen}
            >
              Mục con
            </button>
          </div>
        ) : null}

        <div className={`${styles.segmented} ${styles.toolbarGroup}`} role="group" aria-label="Chế độ đọc">
          <button
            type="button"
            className={styles.toolbarButton}
            aria-pressed={mode === "cuon"}
            onClick={() => onModeChange("cuon")}
          >
            Cuộn
          </button>
          <button
            type="button"
            className={styles.toolbarButton}
            aria-pressed={mode === "sach"}
            onClick={() => onModeChange("sach")}
          >
            Sách
          </button>
        </div>

        <div className={styles.toolbarGroup}>
          <button
            type="button"
            className={styles.toolbarButton}
            disabled={fontSize === 16}
            onClick={() => onFontSizeChange(nextReaderFontSize(fontSize, "down"))}
          >
            A-
          </button>
          <button
            type="button"
            className={styles.toolbarButton}
            disabled={fontSize === 30}
            onClick={() => onFontSizeChange(nextReaderFontSize(fontSize, "up"))}
          >
            A+
          </button>
          <button
            type="button"
            className={styles.toolbarButton}
            aria-label="Đổi kiểu chữ"
            onClick={onTypefaceToggle}
          >
            {typeface === "sans" ? "Không chân" : "Có chân"}
          </button>
        </div>
      </div>
    </div>
  );
}
