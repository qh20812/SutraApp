"use client";

import { useEffect } from "react";

import { scrollToDoan } from "@/lib/reader/anchors";
import { renderMarkdownLight } from "@/lib/reader/markdown";
import type { KinhReaderData, ReaderVariant, TruyenMeta } from "@/lib/reader/types";

import ReaderEndBlock from "./ReaderEndBlock";
import ReaderHeaderBlock from "./ReaderHeaderBlock";
import styles from "./reader.module.css";

export default function ScrollView({
  data,
  hashDoanId,
  selectedDoanId,
  onSelectDoan,
  variant = "kinh",
  truyenMeta,
}: {
  data: KinhReaderData;
  hashDoanId: string | null;
  selectedDoanId: string | null;
  onSelectDoan: (id: string) => void;
  variant?: ReaderVariant;
  truyenMeta?: TruyenMeta;
}) {
  const { mucConHienTai } = data;
  const mucId = mucConHienTai.mucCon.id;

  useEffect(() => {
    if (!hashDoanId) return;
    if (!mucConHienTai.doan.some((d) => d.id === hashDoanId)) return;
    const raf = window.requestAnimationFrame(() => {
      scrollToDoan(hashDoanId);
    });
    return () => window.cancelAnimationFrame(raf);
  }, [hashDoanId, mucId, mucConHienTai.doan]);

  return (
    <article
      className={styles.scrollPaper}
      aria-label={`Nội dung ${mucConHienTai.mucCon.ten}`}
    >
      <div className={styles.scrollInner}>
        <ReaderHeaderBlock data={data} variant={variant} truyenMeta={truyenMeta} />
        {mucConHienTai.doan.map((d) => (
          <div
            key={d.id}
            id={`doan-${d.id}`}
            data-doan-id={d.id}
            className={`${styles.doan} ${styles.scrollDoan} ${
              selectedDoanId === d.id ? styles.doanSelected : ""
            }`}
            onClick={() => onSelectDoan(d.id)}
            dangerouslySetInnerHTML={{ __html: renderMarkdownLight(d.noiDung) }}
          />
        ))}
        <ReaderEndBlock data={data} variant={variant} />
      </div>
    </article>
  );
}
