"use client";

import { useSyncExternalStore } from "react";

import styles from "./controls.module.css";
import {
  getTransparencyServerSnapshot,
  getTransparencySnapshot,
  setReducedTransparency,
  subscribeTransparency,
} from "./transparencyStore";

export default function ReducedTransparencyToggle() {
  const enabled = useSyncExternalStore(
    subscribeTransparency,
    getTransparencySnapshot,
    getTransparencyServerSnapshot
  );

  return (
    <button
      type="button"
      role="switch"
      aria-checked={enabled}
      className={styles.switch}
      onClick={() => setReducedTransparency(!enabled)}
    >
      Giảm trong suốt
    </button>
  );
}
