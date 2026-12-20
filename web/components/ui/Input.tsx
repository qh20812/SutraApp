import { useId, type InputHTMLAttributes } from "react";

import styles from "./ui.module.css";

export interface InputProps extends Omit<InputHTMLAttributes<HTMLInputElement>, "id"> {
  label: string;
  id?: string;
  error?: string;
  helper?: string;
  counter?: string;
}

export default function Input({ label, id, error, helper, counter, ...props }: InputProps) {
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
      <input
        id={fieldId}
        className={styles.input}
        aria-invalid={error ? true : undefined}
        aria-describedby={describedBy}
        {...props}
      />
      {counter ? <p className={styles.counter}>{counter}</p> : null}
      {error ? (
        <p id={`${fieldId}-error`} className={styles.errorText} role="alert">
          {error}
        </p>
      ) : null}
    </div>
  );
}
