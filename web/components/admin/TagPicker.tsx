"use client";

import type { TagItem } from "./types";
import styles from "./admin.module.css";

export default function TagPicker({
  label = "Tag",
  tags,
  selected,
  onChange,
  emptyText = "Chưa có Tag nào.",
}: {
  label?: string;
  tags: TagItem[];
  selected: string[];
  onChange: (ids: string[]) => void;
  emptyText?: string;
}) {
  const toggle = (id: string) => {
    onChange(selected.includes(id) ? selected.filter((x) => x !== id) : [...selected, id]);
  };
  return (
    <fieldset className={styles.tagFieldset}>
      <legend className={styles.tagLegend}>{label}</legend>
      {tags.length === 0 ? (
        <p className={styles.helperLine}>{emptyText}</p>
      ) : (
        <div className={styles.chipRow}>
          {tags.map((tag) => (
            <button
              key={tag.id}
              type="button"
              className={styles.chip}
              aria-pressed={selected.includes(tag.id)}
              onClick={() => toggle(tag.id)}
            >
              {tag.ten}
            </button>
          ))}
        </div>
      )}
    </fieldset>
  );
}
