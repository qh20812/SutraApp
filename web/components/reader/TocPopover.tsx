"use client";

import Link from "next/link";

import { mucHref } from "@/lib/reader/links";
import type { ReaderMucCon } from "@/lib/reader/types";

import styles from "./reader.module.css";

export default function TocPopover({
  kinhSlug,
  items,
  currentId,
  onClose,
}: {
  kinhSlug: string;
  items: ReaderMucCon[];
  currentId: string;
  onClose: () => void;
}) {
  return (
    <div
      className={styles.tocOverlay}
      onMouseDown={(event) => {
        if (event.target === event.currentTarget) onClose();
      }}
    >
      <div
        className={styles.tocPanel}
        role="dialog"
        aria-modal="true"
        aria-label="Mục lục mục con"
        onMouseDown={(event) => event.stopPropagation()}
      >
        <div className={styles.tocHeader}>
          <h2>Mục lục mục con</h2>
          <button type="button" className={styles.toolbarButton} onClick={onClose}>
            Đóng
          </button>
        </div>
        <nav aria-label="Danh sách mục con">
          <ul className={styles.tocList}>
            {items.map((muc) => {
              const href = mucHref(kinhSlug, muc, items);
              const active = muc.id === currentId;
              return (
                <li key={muc.id}>
                  <Link
                    href={href}
                    className={`${styles.tocLink} ${active ? styles.tocLinkActive : ""}`}
                    aria-current={active ? "page" : undefined}
                    onClick={onClose}
                  >
                    {muc.ten}
                  </Link>
                </li>
              );
            })}
          </ul>
        </nav>
      </div>
    </div>
  );
}
