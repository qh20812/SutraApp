"use client";

import { useId, useState, type ChangeEvent } from "react";

import Button from "@/components/ui/Button";
import uiStyles from "@/components/ui/ui.module.css";
import { ApiError, apiFetch } from "@/lib/api/client";

import styles from "./admin.module.css";

export default function CoverUpload({
  label = "Ảnh bìa",
  value,
  onChange,
}: {
  label?: string;
  value?: string;
  onChange: (url: string) => void;
}) {
  const inputId = useId();
  const [uploading, setUploading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const handleFile = async (event: ChangeEvent<HTMLInputElement>) => {
    const file = event.target.files?.[0];
    if (!file) return;
    setError(null);
    if (file.size > 5 * 1024 * 1024) {
      setError("Ảnh vượt quá dung lượng cho phép (tối đa 5 MB).");
      event.target.value = "";
      return;
    }
    setUploading(true);
    try {
      const formData = new FormData();
      formData.append("file", file);
      const res = await apiFetch<{ url: string; width: number; height: number }>(
        "/admin/uploads/anh-bia",
        { method: "POST", body: formData }
      );
      onChange(res.url);
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "Không thể tải ảnh bìa.");
    } finally {
      setUploading(false);
      event.target.value = "";
    }
  };

  return (
    <div className={styles.uploadBlock}>
      <label htmlFor={inputId} className={uiStyles.label}>
        {label}
      </label>
      <p className={styles.helperLine}>
        JPEG, PNG hoặc WebP, tối đa 5 MB; ảnh được chuẩn hoá tỉ lệ 16:9.
      </p>
      <div className={styles.uploadActions}>
        <input
          id={inputId}
          type="file"
          accept="image/jpeg,image/png,image/webp"
          className={styles.fileInput}
          disabled={uploading}
          onChange={(event) => void handleFile(event)}
        />
        {value ? (
          <Button variant="ghost" size="small" onClick={() => onChange("")} disabled={uploading}>
            Xoá ảnh bìa
          </Button>
        ) : null}
        {uploading ? <span className={styles.helperLine}>Đang tải ảnh…</span> : null}
      </div>
      {error ? (
        <p className={styles.fieldError} role="alert">
          {error}
        </p>
      ) : null}
      {value ? (
        // eslint-disable-next-line @next/next/no-img-element
        <img src={value} alt="Ảnh bìa đã tải" className={styles.coverPreview} width={320} height={180} />
      ) : null}
    </div>
  );
}
