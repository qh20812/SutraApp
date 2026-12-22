"use client";

import styles from "./reader.module.css";

export interface DoanBubbleProps {
  doanId: string;
  onClose: () => void;
  onToggleHighlight?: (doanId: string) => void;
  onEditNote?: (doanId: string) => void;
  onCopy?: (doanId: string) => void;
}

export default function DoanBubble({
  doanId,
  onClose,
  onToggleHighlight,
  onEditNote,
  onCopy,
}: DoanBubbleProps) {
  const copy = async () => {
    if (onCopy) {
      onCopy(doanId);
      return;
    }
    const el = document.querySelector<HTMLElement>(`[data-doan-id="${doanId}"]`);
    const text = el?.textContent?.trim() ?? "";
    try {
      await navigator.clipboard?.writeText(text);
    } catch {
      // Clipboard bị chặn: giữ bong bóng mở để người dùng chọn thủ công.
    }
  };

  return (
    <div
      className={styles.bubble}
      role="dialog"
      aria-label="Thao tác Đoạn"
      data-testid="doan-bubble"
      onClick={(event) => event.stopPropagation()}
    >
      <span className={styles.bubbleDoan}>Đoạn</span>
      <button
        type="button"
        className={styles.bubbleButton}
        onClick={() => onToggleHighlight?.(doanId)}
      >
        Highlight
      </button>
      <button type="button" className={styles.bubbleButton} onClick={() => onEditNote?.(doanId)}>
        Ghi chú
      </button>
      <button type="button" className={styles.bubbleButton} onClick={() => void copy()}>
        Sao chép
      </button>
      <button type="button" className={styles.bubbleButton} onClick={onClose} aria-label="Đóng bong bóng">
        ×
      </button>
    </div>
  );
}
