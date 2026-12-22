"use client";

import { useEffect, useState, useSyncExternalStore, type CSSProperties } from "react";

import {
  getServerReaderFontSize,
  getServerReaderHash,
  getServerReaderMode,
  getServerReaderTypeface,
  readReaderFontSize,
  readReaderHash,
  readReaderMode,
  readReaderTypeface,
  subscribeReaderHash,
  subscribeReaderPrefs,
  writeReaderFontSize,
  writeReaderMode,
  writeReaderTypeface,
  type ReaderFontSize,
  type ReaderMode,
  type ReaderTypeface,
} from "@/lib/reader/prefs";
import type { KinhReaderData, ReaderVariant, TruyenMeta } from "@/lib/reader/types";

import BookView from "./BookView";
import DoanBubble from "./DoanBubble";
import ReaderToolbar from "./ReaderToolbar";
import ScrollView from "./ScrollView";
import TocPopover from "./TocPopover";
import styles from "./reader.module.css";

export default function ReaderShell({
  data,
  variant = "kinh",
  truyenMeta,
}: {
  data: KinhReaderData;
  variant?: ReaderVariant;
  truyenMeta?: TruyenMeta;
}) {
  const mode = useSyncExternalStore<ReaderMode>(
    subscribeReaderPrefs,
    readReaderMode,
    getServerReaderMode
  );
  const fontSize = useSyncExternalStore<ReaderFontSize>(
    subscribeReaderPrefs,
    readReaderFontSize,
    getServerReaderFontSize
  );
  const typeface = useSyncExternalStore<ReaderTypeface>(
    subscribeReaderPrefs,
    readReaderTypeface,
    getServerReaderTypeface
  );
  const hashDoanId = useSyncExternalStore<string | null>(
    subscribeReaderHash,
    readReaderHash,
    getServerReaderHash
  );

  const [tocOpen, setTocOpen] = useState(false);
  const [selectedDoan, setSelectedDoan] = useState<string | null>(null);

  const mucId = data.mucConHienTai.mucCon.id;
  const kinhSlug = data.kinh.slug;

  useEffect(() => {
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key !== "Escape") return;
      if (selectedDoan) {
        event.preventDefault();
        setSelectedDoan(null);
      } else if (tocOpen) {
        event.preventDefault();
        setTocOpen(false);
      }
    };
    window.addEventListener("keydown", onKeyDown);
    return () => window.removeEventListener("keydown", onKeyDown);
  }, [selectedDoan, tocOpen]);

  const setMode = (next: ReaderMode) => {
    writeReaderMode(next);
    setSelectedDoan(null);
  };

  const setFontSize = (next: ReaderFontSize) => {
    writeReaderFontSize(next);
  };

  const toggleTypeface = () => {
    writeReaderTypeface(typeface === "serif" ? "sans" : "serif");
  };

  const toggleDoan = (id: string) => {
    setSelectedDoan((prev) => (prev === id ? null : id));
  };

  const readerStyle = {
    "--reader-size": `${fontSize / 16}rem`,
    "--reader-font": typeface === "sans" ? "var(--font-ui)" : "var(--font-reading)",
  } as CSSProperties;

  const hashWarning =
    hashDoanId !== null && !data.mucConHienTai.doan.some((d) => d.id === hashDoanId);

  return (
    <div
      className={styles.readerRoot}
      data-testid="reader-root"
      data-font-size={String(fontSize)}
      data-typeface={typeface}
      style={readerStyle}
    >
      <ReaderToolbar
        data={data}
        mode={mode}
        onModeChange={setMode}
        fontSize={fontSize}
        onFontSizeChange={setFontSize}
        typeface={typeface}
        onTypefaceToggle={toggleTypeface}
        tocOpen={tocOpen}
        onToggleToc={() => setTocOpen((prev) => !prev)}
        variant={variant}
      />

      {variant === "kinh" && tocOpen ? (
        <TocPopover
          kinhSlug={kinhSlug}
          items={data.mucCons}
          currentId={mucId}
          onClose={() => setTocOpen(false)}
        />
      ) : null}

      {hashWarning ? (
        <p className={styles.anchorWarning} role="status" data-testid="anchor-warning">
          Không tìm thấy Đoạn được liên kết trong mục con này. Đang hiển thị nội dung hiện tại.
        </p>
      ) : null}

      <main id="main" className={styles.readerContent}>
        {mode === "cuon" ? (
          <ScrollView
            data={data}
            hashDoanId={hashDoanId}
            selectedDoanId={selectedDoan}
            onSelectDoan={toggleDoan}
            variant={variant}
            truyenMeta={truyenMeta}
          />
        ) : (
          <BookView
            data={data}
            fontSize={fontSize}
            typeface={typeface}
            hashDoanId={hashDoanId}
            selectedDoanId={selectedDoan}
            onSelectDoan={toggleDoan}
            variant={variant}
            truyenMeta={truyenMeta}
          />
        )}
      </main>

      {selectedDoan ? <DoanBubble doanId={selectedDoan} onClose={() => setSelectedDoan(null)} /> : null}
    </div>
  );
}
