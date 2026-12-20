import { useId, type ReactNode, type SelectHTMLAttributes } from "react";

import styles from "./ui.module.css";

export interface SelectProps extends Omit<SelectHTMLAttributes<HTMLSelectElement>, "id"> {
  label: string;
  id?: string;
  error?: string;
  helper?: string;
  children: ReactNode;
}

export default function Select({ label, id, error, helper, children, ...props }: SelectProps) {
  const autoId = useId();
  const fieldId = id ?? autoId;
  const describedBy = error ? `${fieldId}-error` : helper ? `${fieldId}-helper` : undefined;
  return (
    <div className={styles.field}>
      <label className={styles.label} htmlFor={fieldId}>
        {label}
      </label>
      {helper ? (
        <p id={`${fieldId}-helper`} className={styles.helper}>
          {helper}
        </p>
      ) : null}
      <select
        id={fieldId}
        className={styles.select}
        aria-invalid={error ? true : undefined}
        aria-describedby={describedBy}
        {...props}
      >
        {children}
      </select>
      {error ? (
        <p id={`${fieldId}-error`} className={styles.errorText} role="alert">
          {error}
        </p>
      ) : null}
    </div>
  );
}
