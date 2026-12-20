"use client";

import Link from "next/link";
import { useId, useRef, useState, type FormEvent } from "react";

import Badge from "@/components/ui/Badge";
import Button from "@/components/ui/Button";
import Input from "@/components/ui/Input";
import Select from "@/components/ui/Select";
import { useToast } from "@/components/ui/Toast";
import uiStyles from "@/components/ui/ui.module.css";
import MarkdownContent from "@/components/reader/MarkdownContent";
import { ApiError, apiFetch } from "@/lib/api/client";
import { apiButton } from "@/lib/ui";

import CoverUpload from "./CoverUpload";
import type { ChuDeItem, TruyenDetailData } from "./types";
import styles from "./admin.module.css";

const TRANG_THAI_LABEL: Record<string, string> = {
  Nhap: "Nháp",
  XuatBan: "Xuất bản",
  LuuTru: "Lưu trữ",
};

function splitContent(text: string): string[] {
  return text
    .replace(/\r\n/g, "\n")
    .replace(/\r/g, "\n")
    .split(/\n(?:[ \t]*\n)+/)
    .map((part) => part.trim())
    .filter(Boolean);
}

function buildDoanPayload(
  content: string,
  originals: Array<{ id?: string; noiDung: string }>
): Array<{ id?: string; noiDung: string }> {
  const paras = splitContent(content);
  const used = new Set<number>();
  return paras.map((noiDung, index) => {
    let originalIndex = originals.findIndex((item, idx) => !used.has(idx) && item.noiDung === noiDung);
    if (originalIndex < 0 && index < originals.length && !used.has(index)) originalIndex = index;
    if (originalIndex >= 0) {
      used.add(originalIndex);
      const id = originals[originalIndex].id;
      return id ? { id, noiDung } : { noiDung };
    }
    return { noiDung };
  });
}

export default function TruyenEditorForm({
  initial,
  chuDes,
}: {
  initial: TruyenDetailData | null;
  chuDes: ChuDeItem[];
}) {
  const toast = useToast();
  const noiDungId = useId();
  const textareaRef = useRef<HTMLTextAreaElement>(null);

  const [recordId, setRecordId] = useState(initial?.id ?? "");
  const [ten, setTen] = useState(initial?.ten ?? "");
  const [slug, setSlug] = useState(initial?.slug ?? "");
  const [nguonTrichDan, setNguonTrichDan] = useState(initial?.nguonTrichDan ?? "");
  const [chuDe, setChuDe] = useState<string[]>(initial?.chuDe ?? []);
  const [anhBia, setAnhBia] = useState(initial?.anhBia ?? "");
  const [trangThai, setTrangThai] = useState(initial?.trangThai ?? "Nhap");
  const [thuTu, setThuTu] = useState(String(initial?.thuTu ?? 0));
  const [phienBan, setPhienBan] = useState(initial?.phienBan ?? 0);
  const [noiDung, setNoiDung] = useState(
    (initial?.doan ?? []).map((d) => d.noiDung).join("\n\n")
  );
  const [originalDoans, setOriginalDoans] = useState<Array<{ id?: string; noiDung: string }>>(
    () => (initial?.doan ?? []).map((d) => ({ id: d.id, noiDung: d.noiDung }))
  );
  const [fieldErrors, setFieldErrors] = useState<Record<string, string>>({});
  const [conflict, setConflict] = useState<string | null>(null);
  const [apiError, setApiError] = useState<string | null>(null);
  const [savedMessage, setSavedMessage] = useState<string | null>(null);
  const [saving, setSaving] = useState(false);

  const wrapSelection = (before: string, after: string, placeholder: string) => {
    const el = textareaRef.current;
    if (!el) {
      setNoiDung((prev) => `${prev}${before}${placeholder}${after}`);
      return;
    }
    const start = el.selectionStart ?? noiDung.length;
    const end = el.selectionEnd ?? start;
    const selected = noiDung.slice(start, end) || placeholder;
    const next = `${noiDung.slice(0, start)}${before}${selected}${after}${noiDung.slice(end)}`;
    setNoiDung(next);
    window.requestAnimationFrame(() => {
      el.focus();
      el.setSelectionRange(start + before.length, start + before.length + selected.length);
    });
  };

  const prefixLine = () => {
    const el = textareaRef.current;
    const start = el?.selectionStart ?? noiDung.length;
    const before = noiDung.slice(0, start);
    const lineStart = before.lastIndexOf("\n") + 1;
    const next = `${noiDung.slice(0, lineStart)}> ${noiDung.slice(lineStart)}`;
    setNoiDung(next);
    window.requestAnimationFrame(() => {
      el?.focus();
      el?.setSelectionRange(start + 2, start + 2);
    });
  };

  const previewChuDe = chuDes.filter((item) => chuDe.includes(item.slug));

  const save = async (targetStatus?: string) => {
    const errors: Record<string, string> = {};
    if (!ten.trim()) errors.ten = "Tên Truyện không được để trống.";
    const paras = splitContent(noiDung);
    if (paras.length === 0) {
      errors.noiDung = "Truyện cần ít nhất một Đoạn.";
    } else if (paras.length > 500) {
      errors.noiDung = "Truyện tối đa 500 Đoạn.";
    } else {
      const tooLong = paras.find((p) => [...p].length > 20000);
      const total = paras.reduce((sum, p) => sum + [...p].length, 0);
      if (tooLong) errors.noiDung = "Mỗi Đoạn tối đa 20.000 ký tự.";
      else if (total > 200000) errors.noiDung = "Tổng nội dung Truyện tối đa 200.000 ký tự.";
    }
    setFieldErrors(errors);
    setConflict(null);
    setApiError(null);
    setSavedMessage(null);
    if (Object.keys(errors).length > 0) return;

    const doan = buildDoanPayload(noiDung, originalDoans);
    const body = {
      ten: ten.trim(),
      slug: slug.trim(),
      nguonTrichDan: nguonTrichDan.trim(),
      chuDe,
      anhBia,
      trangThai: targetStatus ?? trangThai,
      thuTu: Number(thuTu) || 0,
      phienBan,
      doan,
    };
    setSaving(true);
    try {
      const res = recordId
        ? await apiFetch<TruyenDetailData>(`/admin/truyen/${recordId}`, { method: "PUT", body })
        : await apiFetch<TruyenDetailData>("/admin/truyen", { method: "POST", body });
      if (res.id) setRecordId(res.id);
      setPhienBan(res.phienBan ?? phienBan + 1);
      setTrangThai(res.trangThai ?? body.trangThai);
      if (res.doan?.length) setOriginalDoans(res.doan.map((d) => ({ id: d.id, noiDung: d.noiDung })));
      setSavedMessage("Đã lưu Truyện.");
      toast.showToast("Đã lưu Truyện.");
    } catch (err) {
      if (err instanceof ApiError) {
        if (err.code === "CONFLICT") {
          setConflict("Dữ liệu đã bị thay đổi đồng thời. Vui lòng tải lại.");
        } else if (err.code === "VALIDATION_ERROR" && Array.isArray(err.details)) {
          const next: Record<string, string> = {};
          for (const item of err.details as Array<{ field?: string; message?: string }>) {
            if (item.field && item.message) next[item.field] = item.message;
          }
          setFieldErrors(next);
          setApiError(err.message);
        } else {
          setApiError(err.message);
        }
      } else {
        setApiError("Không thể lưu Truyện.");
      }
    } finally {
      setSaving(false);
    }
  };

  const onSubmit = (event: FormEvent) => {
    event.preventDefault();
    void save();
  };

  return (
    <div className={styles.editorGrid}>
      <form className={styles.formPane} onSubmit={onSubmit} noValidate>
        {conflict ? (
          <div className={`${styles.banner} ${styles.conflictBanner}`} role="alert">
            <span>{conflict}</span>
            <Button variant="secondary" size="small" onClick={() => window.location.reload()}>
              Tải lại
            </Button>
          </div>
        ) : null}
        {apiError ? (
          <div className={`${styles.banner} ${styles.conflictBanner}`} role="alert">
            {apiError}
          </div>
        ) : null}
        {savedMessage ? (
          <div className={`${styles.banner} ${styles.successBanner}`} role="status">
            {savedMessage}
          </div>
        ) : null}

        <Input
          label="Tên Truyện"
          value={ten}
          error={fieldErrors.ten}
          onChange={(event) => setTen(event.target.value)}
        />
        <Input
          label="Slug"
          value={slug}
          helper="Để trống để tự sinh từ tên; chỉ đổi khi Admin chủ động."
          onChange={(event) => setSlug(event.target.value)}
        />
        <Input
          label="Nguồn/trích dẫn"
          value={nguonTrichDan}
          onChange={(event) => setNguonTrichDan(event.target.value)}
        />
        <fieldset className={styles.tagFieldset}>
          <legend className={styles.tagLegend}>Chủ đề</legend>
          {chuDes.length === 0 ? (
            <p className={styles.helperLine}>Chưa có Chủ đề nào.</p>
          ) : (
            <div className={styles.chipRow}>
              {chuDes.map((item) => (
                <button
                  key={item.slug}
                  type="button"
                  className={styles.chip}
                  aria-pressed={chuDe.includes(item.slug)}
                  onClick={() =>
                    setChuDe((prev) =>
                      prev.includes(item.slug)
                        ? prev.filter((x) => x !== item.slug)
                        : [...prev, item.slug]
                    )
                  }
                >
                  {item.ten}
                </button>
              ))}
            </div>
          )}
        </fieldset>
        <CoverUpload value={anhBia} onChange={setAnhBia} />
        <div className={styles.formGrid}>
          <Select
            label="Trạng thái"
            value={trangThai}
            onChange={(event) => setTrangThai(event.target.value)}
          >
            <option value="Nhap">Nháp</option>
            <option value="XuatBan">Xuất bản</option>
            <option value="LuuTru">Lưu trữ</option>
          </Select>
          <Input
            label="Thứ tự"
            type="number"
            value={thuTu}
            onChange={(event) => setThuTu(event.target.value)}
          />
        </div>

        <div className={styles.fieldBlock}>
          <div className={styles.toolbarRow}>
            <Button variant="secondary" size="small" onClick={() => wrapSelection("**", "**", "đậm")}>
              Đậm
            </Button>
            <Button variant="secondary" size="small" onClick={() => wrapSelection("*", "*", "nghiêng")}>
              Nghiêng
            </Button>
            <Button variant="secondary" size="small" onClick={prefixLine}>
              Trích dẫn
            </Button>
          </div>
          <label htmlFor={noiDungId} className={uiStyles.label}>
            Nội dung
          </label>
          <textarea
            id={noiDungId}
            ref={textareaRef}
            className={`${uiStyles.textarea} ${styles.textarea}`}
            value={noiDung}
            aria-invalid={fieldErrors.noiDung ? true : undefined}
            onChange={(event) => setNoiDung(event.target.value)}
            placeholder="Mỗi Đoạn cách nhau bằng một dòng trống. Hỗ trợ **đậm**, *nghiêng*, > trích dẫn."
          />
          <span className={styles.helperLine}>
            {splitContent(noiDung).length} Đoạn · {[...noiDung].length} ký tự (tối đa 500 Đoạn, 200.000 ký tự)
          </span>
          {fieldErrors.noiDung ? (
            <p className={styles.fieldError} role="alert">
              {fieldErrors.noiDung}
            </p>
          ) : null}
        </div>

        <div className={styles.formActions}>
          <Link href="/admin/truyen" className={apiButton("secondary")}>
            Huỷ
          </Link>
          <Button variant="secondary" onClick={() => void save("XuatBan")} disabled={saving}>
            Lưu và Xuất bản
          </Button>
          <Button type="submit" disabled={saving}>
            {saving ? "Đang lưu…" : "Lưu"}
          </Button>
        </div>
      </form>

      <aside className={styles.previewPane}>
        <p className={styles.previewTitle}>Xem trước trang Truyện</p>
        <article className={styles.previewPaper} data-testid="truyen-preview">
          <h2 className={styles.previewHeading}>{ten.trim() || "Tên Truyện"}</h2>
          <div className={styles.previewBadges}>
            {previewChuDe.length > 0 ? (
              previewChuDe.map((item) => <Badge key={item.slug}>{item.ten}</Badge>)
            ) : (
              <span className={styles.helperLine}>Chưa chọn Chủ đề</span>
            )}
          </div>
          {nguonTrichDan.trim() ? (
            <p className={styles.previewMeta}>Nguồn: {nguonTrichDan.trim()}</p>
          ) : null}
          <MarkdownContent text={noiDung} />
        </article>
        <p className={styles.helperLine} style={{ marginTop: "var(--space-3)" }}>
          Trạng thái xem trước: {TRANG_THAI_LABEL[trangThai] ?? trangThai}
        </p>
      </aside>
    </div>
  );
}
