"use client";

import Link from "next/link";
import { useId, useState, type FormEvent } from "react";

import Badge from "@/components/ui/Badge";
import Button from "@/components/ui/Button";
import Input from "@/components/ui/Input";
import Select from "@/components/ui/Select";
import { useToast } from "@/components/ui/Toast";
import uiStyles from "@/components/ui/ui.module.css";
import { ApiError, apiFetch } from "@/lib/api/client";
import { apiButton } from "@/lib/ui";

import CoverUpload from "./CoverUpload";
import TagPicker from "./TagPicker";
import type { KinhOptionItem, TagItem, ThanChuDetailData } from "./types";
import styles from "./admin.module.css";

const LOAI_CHU_LABEL: Record<string, string> = {
  ThanChu: "Thần chú",
  DaLaNi: "Đà-la-ni",
  ChanNgon: "Chân ngôn",
};

const QUICK_SO_LAN = [3, 7, 21, 108];

export default function ThanChuEditorForm({
  initial,
  tags,
  kinhOptions,
}: {
  initial: ThanChuDetailData | null;
  tags: TagItem[];
  kinhOptions: KinhOptionItem[];
}) {
  const toast = useToast();
  const loiChuId = useId();
  const yNghiaId = useId();
  const cachTungId = useId();

  const [recordId, setRecordId] = useState(initial?.id ?? "");
  const [ten, setTen] = useState(initial?.ten ?? "");
  const [slug, setSlug] = useState(initial?.slug ?? "");
  const [loaiChu, setLoaiChu] = useState(initial?.loaiChu ?? "ThanChu");
  const [loiChu, setLoiChu] = useState(initial?.loiChu ?? "");
  const [yNghiaCongDung, setYNghiaCongDung] = useState(initial?.yNghiaCongDung ?? "");
  const [cachTung, setCachTung] = useState(initial?.cachTung ?? "");
  const [soLanGoiY, setSoLanGoiY] = useState(initial ? String(initial.soLanGoiY) : "");
  const [nguon, setNguon] = useState(initial?.nguon ?? "");
  const [kinhLienQuanId, setKinhLienQuanId] = useState(initial?.kinhLienQuanId ?? "");
  const [tagIds, setTagIds] = useState<string[]>(initial?.tagIds ?? []);
  const [anhBia, setAnhBia] = useState(initial?.anhBia ?? "");
  const [trangThai, setTrangThai] = useState(initial?.trangThai ?? "Nhap");
  const [thuTu, setThuTu] = useState(String(initial?.thuTu ?? 0));
  const [phienBan, setPhienBan] = useState(initial?.phienBan ?? 0);
  const [fieldErrors, setFieldErrors] = useState<Record<string, string>>({});
  const [conflict, setConflict] = useState<string | null>(null);
  const [apiError, setApiError] = useState<string | null>(null);
  const [savedMessage, setSavedMessage] = useState<string | null>(null);
  const [saving, setSaving] = useState(false);

  const save = async (targetStatus?: string) => {
    const errors: Record<string, string> = {};
    if (!ten.trim()) errors.ten = "Tên Thần chú không được để trống.";
    if (!loiChu.trim()) errors.loiChu = "Lời chú không được để trống.";
    const so = Number(soLanGoiY);
    if (!Number.isInteger(so) || so < 1 || so > 100000) {
      errors.soLanGoiY = "Số lần gợi ý phải từ 1 đến 100000.";
    }
    for (const [key, value, label] of [
      ["loiChu", loiChu, "Lời chú"],
      ["yNghiaCongDung", yNghiaCongDung, "Ý nghĩa/công dụng"],
      ["cachTung", cachTung, "Cách tụng"],
      ["nguon", nguon, "Nguồn"],
    ] as Array<[string, string, string]>) {
      if ([...value].length > 20000) errors[key] = `${label} tối đa 20.000 ký tự.`;
    }
    setFieldErrors(errors);
    setConflict(null);
    setApiError(null);
    setSavedMessage(null);
    if (Object.keys(errors).length > 0) return;

    const body = {
      ten: ten.trim(),
      slug: slug.trim(),
      loaiChu,
      loiChu,
      yNghiaCongDung,
      cachTung,
      soLanGoiY: so,
      nguon: nguon.trim(),
      kinhLienQuanId: kinhLienQuanId || null,
      tagIds,
      anhBia,
      trangThai: targetStatus ?? trangThai,
      thuTu: Number(thuTu) || 0,
      phienBan,
    };
    setSaving(true);
    try {
      const res = recordId
        ? await apiFetch<ThanChuDetailData>(`/admin/than-chu/${recordId}`, { method: "PUT", body })
        : await apiFetch<ThanChuDetailData>("/admin/than-chu", { method: "POST", body });
      if (res.id) setRecordId(res.id);
      setPhienBan(res.phienBan ?? phienBan + 1);
      setTrangThai(res.trangThai ?? body.trangThai);
      setSavedMessage("Đã lưu Thần chú.");
      toast.showToast("Đã lưu Thần chú.");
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
        setApiError("Không thể lưu Thần chú.");
      }
    } finally {
      setSaving(false);
    }
  };

  const onSubmit = (event: FormEvent) => {
    event.preventDefault();
    void save();
  };

  const selectedTags = tags.filter((tag) => tagIds.includes(tag.id));
  const selectedKinh = kinhOptions.find((item) => item.id === kinhLienQuanId);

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
          label="Tên Thần chú"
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
        <div className={styles.formGrid}>
          <Select
            label="Loại chú"
            value={loaiChu}
            onChange={(event) => setLoaiChu(event.target.value)}
          >
            <option value="ThanChu">Thần chú</option>
            <option value="DaLaNi">Đà-la-ni</option>
            <option value="ChanNgon">Chân ngôn</option>
          </Select>
          <Input
            label="Thứ tự"
            type="number"
            value={thuTu}
            onChange={(event) => setThuTu(event.target.value)}
          />
        </div>

        <div className={styles.fieldBlock}>
          <label htmlFor={loiChuId} className={uiStyles.label}>
            Lời chú
          </label>
          <textarea
            id={loiChuId}
            className={`${uiStyles.textarea} ${styles.textarea}`}
            value={loiChu}
            aria-invalid={fieldErrors.loiChu ? true : undefined}
            onChange={(event) => setLoiChu(event.target.value)}
            placeholder="Nhập Lời chú; giữ nguyên cách xuống dòng."
          />
          <span className={styles.helperLine}>
            {[...loiChu].length}/20.000 ký tự · giữ nguyên xuống dòng
          </span>
          {fieldErrors.loiChu ? (
            <p className={styles.fieldError} role="alert">
              {fieldErrors.loiChu}
            </p>
          ) : null}
        </div>

        <div className={styles.fieldBlock}>
          <label htmlFor={yNghiaId} className={uiStyles.label}>
            Ý nghĩa/công dụng
          </label>
          <textarea
            id={yNghiaId}
            className={`${uiStyles.textarea} ${styles.textarea}`}
            value={yNghiaCongDung}
            onChange={(event) => setYNghiaCongDung(event.target.value)}
          />
          {fieldErrors.yNghiaCongDung ? (
            <p className={styles.fieldError} role="alert">
              {fieldErrors.yNghiaCongDung}
            </p>
          ) : null}
        </div>

        <div className={styles.fieldBlock}>
          <label htmlFor={cachTungId} className={uiStyles.label}>
            Cách tụng
          </label>
          <textarea
            id={cachTungId}
            className={`${uiStyles.textarea} ${styles.textarea}`}
            value={cachTung}
            onChange={(event) => setCachTung(event.target.value)}
          />
          {fieldErrors.cachTung ? (
            <p className={styles.fieldError} role="alert">
              {fieldErrors.cachTung}
            </p>
          ) : null}
        </div>

        <Input
          label="Số lần gợi ý"
          type="number"
          min={1}
          max={100000}
          value={soLanGoiY}
          error={fieldErrors.soLanGoiY}
          onChange={(event) => setSoLanGoiY(event.target.value)}
        />
        <div className={styles.quickRow}>
          {QUICK_SO_LAN.map((n) => (
            <Button key={n} variant="secondary" size="small" onClick={() => setSoLanGoiY(String(n))}>
              {n}
            </Button>
          ))}
        </div>
        <p className={styles.helperLine} style={{ marginBottom: "var(--space-4)" }}>
          Số lần gợi ý mặc định khi tạo Lịch tụng mới; không tự đổi Mục tiêu của Lịch tụng đã tạo.
        </p>

        <Input
          label="Nguồn"
          value={nguon}
          error={fieldErrors.nguon}
          onChange={(event) => setNguon(event.target.value)}
        />
        <Select
          label="Kinh liên quan"
          value={kinhLienQuanId}
          helper="Tùy chọn, tối đa một Kinh; liên kết chỉ hiển thị công khai khi Kinh đang Xuất bản."
          onChange={(event) => setKinhLienQuanId(event.target.value)}
        >
          <option value="">Không liên kết</option>
          {kinhOptions.map((item) => (
            <option key={item.id} value={item.id}>
              {item.ten}
            </option>
          ))}
        </Select>
        <TagPicker tags={tags} selected={tagIds} onChange={setTagIds} />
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
        </div>

        <div className={styles.formActions}>
          <Link href="/admin/than-chu" className={apiButton("secondary")}>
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
        <p className={styles.previewTitle}>Xem trước trang Thần chú</p>
        <article className={styles.previewPaper} data-testid="thanchu-preview">
          <h2 className={styles.previewHeading} style={{ textAlign: "center" }}>
            {ten.trim() || "Tên Thần chú"}
          </h2>
          <div className={styles.previewBadges} style={{ justifyContent: "center" }}>
            <Badge>{LOAI_CHU_LABEL[loaiChu] ?? loaiChu}</Badge>
            {selectedTags.map((tag) => (
              <Badge key={tag.id}>{tag.ten}</Badge>
            ))}
          </div>
          <p className={styles.loiChuPreview} data-testid="loi-chu-preview">
            {loiChu.trim() ? loiChu : "Lời chú"}
          </p>
          <div className={styles.previewSection}>
            <h4>Ý nghĩa/công dụng</h4>
            <p>{yNghiaCongDung.trim() || "Chưa có nội dung."}</p>
          </div>
          <div className={styles.previewSection}>
            <h4>Cách tụng</h4>
            <p>{cachTung.trim() || "Chưa có nội dung."}</p>
            <p>
              <strong>Số lần gợi ý: {soLanGoiY || "0"}</strong>
            </p>
          </div>
          {nguon.trim() ? (
            <div className={styles.previewSection}>
              <h4>Nguồn</h4>
              <p>{nguon.trim()}</p>
            </div>
          ) : null}
          {selectedKinh ? (
            <div className={styles.previewSection}>
              <h4>Kinh liên quan</h4>
              <p>{selectedKinh.ten}</p>
            </div>
          ) : null}
        </article>
      </aside>
    </div>
  );
}
