import Link from "next/link";
import type { ReactNode } from "react";

import styles from "./auth.module.css";

export default function AuthShell({
  title,
  subtitle,
  children,
}: {
  title: string;
  subtitle?: string;
  children: ReactNode;
}) {
  return (
    <main id="main" className={styles.page}>
      <section className={styles.card} aria-labelledby="auth-title">
        <Link href="/" className={styles.brand}>
          SutraApp
        </Link>
        <h1 id="auth-title" className={styles.title}>
          {title}
        </h1>
        {subtitle ? <p className={styles.subtitle}>{subtitle}</p> : null}
        {children}
      </section>
    </main>
  );
}
