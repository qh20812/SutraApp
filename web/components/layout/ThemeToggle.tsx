"use client";

import { useSyncExternalStore } from "react";

import styles from "./controls.module.css";
import {
  getThemeServerSnapshot,
  getThemeSnapshot,
  setThemeMode,
  subscribeTheme,
  type ThemeMode,
} from "./themeStore";

const OPTIONS: Array<{ value: ThemeMode; label: string }> = [
  { value: "light", label: "Sáng" },
  { value: "dark", label: "Tối" },
  { value: "system", label: "Hệ thống" },
];

export default function ThemeToggle() {
  const mode = useSyncExternalStore(subscribeTheme, getThemeSnapshot, getThemeServerSnapshot);

  return (
    <div className={styles.group} role="group" aria-label="Chế độ sáng tối">
      {OPTIONS.map((option) => (
        <button
          key={option.value}
          type="button"
          className={styles.option}
          aria-pressed={mode === option.value}
          onClick={() => setThemeMode(option.value)}
        >
          {option.label}
        </button>
      ))}
    </div>
  );
}
