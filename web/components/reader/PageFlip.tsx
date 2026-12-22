"use client";

import type { ReactNode } from "react";

import styles from "./reader.module.css";

export default function PageFlip({
  children,
  motion,
  direction,
  token,
}: {
  children: ReactNode;
  motion: "3d" | "reduced";
  direction: "next" | "prev" | null;
  token: number;
}) {
  const flipClass =
    motion === "3d" && direction ? (direction === "next" ? styles.flipNext : styles.flipPrev) : "";
  return (
    <div key={token} className={`${styles.leafInner} ${flipClass}`.trim()}>
      {children}
    </div>
  );
}
