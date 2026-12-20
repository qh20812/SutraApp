import type { ReactNode } from "react";

import styles from "./ui.module.css";

export default function Badge({
  children,
  tone = "default",
}: {
  children: ReactNode;
  tone?: "default" | "success" | "danger";
}) {
  const classes = [
    styles.badge,
    tone === "success" ? styles.badgeSuccess : "",
    tone === "danger" ? styles.badgeDanger : "",
  ]
    .filter(Boolean)
    .join(" ");
  return <span className={classes}>{children}</span>;
}
