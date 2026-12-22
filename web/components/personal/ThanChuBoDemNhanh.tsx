"use client";

import { useState } from "react";

import Button from "@/components/ui/Button";

import styles from "./ThanChuBoDemNhanh.module.css";

export default function ThanChuBoDemNhanh() {
  const [count, setCount] = useState(0);
  return (
    <section className={styles.counter} aria-labelledby="thanchu-counter-title">
      <h2 id="thanchu-counter-title" className={styles.title}>
        Bộ đếm nhanh
      </h2>
      <div className={styles.row}>
        <output className={styles.value} data-testid="thanchu-counter" aria-live="polite">
          {count}
        </output>
        <div className={styles.actions}>
          <Button variant="primary" onClick={() => setCount((value) => value + 1)}>
            +1
          </Button>
          <Button variant="ghost" onClick={() => setCount(0)} disabled={count === 0}>
            Đặt lại
          </Button>
        </div>
      </div>
      <p className={styles.helper}>
        Bộ đếm nhanh không được lưu; tải lại trang sẽ đặt về 0.
      </p>
    </section>
  );
}
