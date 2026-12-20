import type { Metadata } from "next";

import styles from "./page.module.css";

export const metadata: Metadata = {
  title: "Hỏi SutraApp",
  description: "Hỏi SutraApp sẽ có ở giai đoạn 2.",
  robots: {
    index: false,
    follow: false,
  },
};

export default function HoiDapPage() {
  return (
    <main id="main" className={styles.page}>
      <h1 className={styles.title}>Hỏi SutraApp</h1>
      <p className={styles.note}>Hỏi SutraApp sẽ có ở giai đoạn 2</p>
    </main>
  );
}
