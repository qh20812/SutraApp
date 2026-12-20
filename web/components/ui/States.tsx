import type { ReactNode } from "react";

import styles from "./ui.module.css";

export function Skeleton({ width = "100%", height = 16 }: { width?: string; height?: number }) {
  return <span className={styles.skeleton} style={{ width, height }} aria-hidden="true" />;
}

export function EmptyState({
  title,
  description,
  action,
}: {
  title: string;
  description?: string;
  action?: ReactNode;
}) {
  return (
    <div className={styles.state}>
      <h2>{title}</h2>
      {description ? <p>{description}</p> : null}
      {action}
    </div>
  );
}

export function ErrorState({
  title = "Không tải được dữ liệu",
  description,
  onRetry,
}: {
  title?: string;
  description?: string;
  onRetry?: () => void;
}) {
  return (
    <div className={`${styles.state} ${styles.errorState}`} role="alert">
      <h2>{title}</h2>
      {description ? <p>{description}</p> : <p>Vui lòng thử lại.</p>}
      {onRetry ? (
        <button type="button" className={`${styles.button} ${styles.secondary}`} onClick={onRetry}>
          Thử lại
        </button>
      ) : null}
    </div>
  );
}
