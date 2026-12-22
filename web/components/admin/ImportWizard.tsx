"use client";

import Link from "next/link";
import { useState, type ChangeEvent, type DragEvent } from "react";

import adminStyles from "@/components/admin/admin.module.css";
import Button from "@/components/ui/Button";
import Input from "@/components/ui/Input";
import Select from "@/components/ui/Select";
import { ApiError, apiFetch } from "@/lib/api/client";
import { apiButton } from "@/lib/ui";

import styles from "./ImportWizard.module.css";

interface ImportParseError {
  thuTu?: number;
  line?: number;
  duongDan?: string;
  ma: string;
  thongDiep: string;
}

interface ImportPreviewItem {
  thuTu: number;
  id?: string;
  khoa: string;
  hanhDong: string;
  phienBan: number | null;
  xungDotSlug?: boolean;
  slugHienCo?: string;
}

interface ImportXungDot {
  thuTu: number;
  slug: string;
  loaiNoiDung: string;
  idHienCo?: string;
  luaChon: string[];
}

interface ImportPreview {
  dinhDang: string;
  loaiNoiDung: string;
  tongBanGhi: number;
  seTaoMoi: number;
  seCapNhat: number;
  seBoQua: number;
  items: ImportPreviewItem[];
  loi: ImportParseError[];
  xungDot: ImportXungDot[];
  coTheGhi: boolean;
}

interface ImportCommitItem {
  id: string;
  slug: string;
  hanhDong: string;
  trangThai: string;
  phienBan: number;
}

interface ImportCommitResult {
  created: number;
  updated: number;
  skipped: number;
  items: ImportCommitItem[];
}

interface PartialDaGhi {
  id?: string;
  slug: string;
  phienBan: number;
}

interface PartialChuaGhi {
  thuTu?: number;
  khoa: string;
  hanhDong?: string;
  lyDo: string;
}

interface PartialFailureDetail {
  daGhi?: PartialDaGhi[];
  chuaGhi?: PartialChuaGhi[];
}

interface CommitErrorState {
  code: string;
  message: string;
  details?: unknown;
}

type Step = "choose" | "preview" | "done";

interface ConflictChoice {
  hanhDong: string;
  slugMoi: string;
}

const MAX_IMPORT_BYTES = 5 * 1024 * 1024;
const ALLOWED_FILE_PATTERN = /\.(json|md|markdown)$/i;
const SLUG_PATTERN = /^[a-z0-9]+(?:-[a-z0-9]+)*$/;

const STEPS: Array<{ id: Step; label: string }> = [
  { id: "choose", label: "Chọn tệp" },
  { id: "preview", label: "Xem trước" },
  { id: "done", label: "Hoàn tất" },
];

const HANH_DONG_LABEL: Record<string, string> = {
  tao_moi: "Tạo mới",
  cap_nhat: "Cập nhật",
  bo_qua: "Bỏ qua",
};

const LOAI_NOI_DUNG_LABEL: Record<string, string> = {
  kinh: "Kinh",
  truyen: "Truyện",
  than_chu: "Thần chú",
};

function validateSelectedFile(file: File): string | null {
  if (!ALLOWED_FILE_PATTERN.test(file.name)) {
    return "Chỉ nhận tệp JSON (.json) hoặc Markdown (.md, .markdown).";
  }
  if (file.size > MAX_IMPORT_BYTES) {
    return "Tệp vượt quá 5 MB. Vui lòng chọn tệp nhỏ hơn.";
  }
  if (file.size === 0) {
    return "Tệp rỗng. Vui lòng chọn tệp khác.";
  }
  return null;
}

function isValidSlug(value: string): boolean {
  return value.length > 0 && value.length <= 100 && SLUG_PATTERN.test(value);
}

function asParseErrors(details: unknown): ImportParseError[] {
  if (!Array.isArray(details)) return [];
  const out: ImportParseError[] = [];
  for (const item of details) {
    if (!item || typeof item !== "object") continue;
    const raw = item as Record<string, unknown>;
    if (typeof raw.ma !== "string" || typeof raw.thongDiep !== "string") continue;
    out.push({
      thuTu: typeof raw.thuTu === "number" ? raw.thuTu : undefined,
      line: typeof raw.line === "number" ? raw.line : undefined,
      duongDan: typeof raw.duongDan === "string" ? raw.duongDan : undefined,
      ma: raw.ma,
      thongDiep: raw.thongDiep,
    });
  }
  return out;
}

function asPartialFailure(details: unknown): PartialFailureDetail | null {
  if (!Array.isArray(details) || details.length === 0) return null;
  const first = details[0];
  if (!first || typeof first !== "object") return null;
  const raw = first as Record<string, unknown>;
  const daGhi = Array.isArray(raw.daGhi)
    ? raw.daGhi
        .filter((x): x is Record<string, unknown> => !!x && typeof x === "object")
        .map((x) => ({
          id: typeof x.id === "string" ? x.id : undefined,
          slug: typeof x.slug === "string" ? x.slug : "",
          phienBan: typeof x.phienBan === "number" ? x.phienBan : 0,
        }))
    : [];
  const chuaGhi = Array.isArray(raw.chuaGhi)
    ? raw.chuaGhi
        .filter((x): x is Record<string, unknown> => !!x && typeof x === "object")
        .map((x) => ({
          thuTu: typeof x.thuTu === "number" ? x.thuTu : undefined,
          khoa: typeof x.khoa === "string" ? x.khoa : "",
          hanhDong: typeof x.hanhDong === "string" ? x.hanhDong : undefined,
          lyDo: typeof x.lyDo === "string" ? x.lyDo : "",
        }))
    : [];
  return { daGhi, chuaGhi };
}

function asStaleDetails(details: unknown): Array<{ slug: string; lyDo: string }> {
  if (!Array.isArray(details)) return [];
  const out: Array<{ slug: string; lyDo: string }> = [];
  for (const item of details) {
    if (!item || typeof item !== "object") continue;
    const raw = item as Record<string, unknown>;
    out.push({
      slug: typeof raw.slug === "string" ? raw.slug : typeof raw.khoa === "string" ? raw.khoa : "",
      lyDo: typeof raw.lyDo === "string" ? raw.lyDo : "",
    });
  }
  return out;
}

function listLinkFor(loaiNoiDung: string): { href: string; label: string } {
  switch (loaiNoiDung) {
    case "kinh":
      return { href: "/admin/kinh", label: "Xem danh sách Kinh" };
    case "truyen":
      return { href: "/admin/truyen", label: "Xem danh sách Truyện" };
    case "than_chu":
      return { href: "/admin/than-chu", label: "Xem danh sách Thần chú" };
    default:
      return { href: "/admin", label: "Về trang quản trị" };
  }
}

function errorLocation(err: ImportParseError): string {
  if (typeof err.line === "number" && err.line > 0) return `Dòng ${err.line}`;
  return `Bản ghi ${(err.thuTu ?? 0) + 1}`;
}

export default function ImportWizard() {
  const [step, setStep] = useState<Step>("choose");
  const [file, setFile] = useState<File | null>(null);
  const [fileInputKey, setFileInputKey] = useState(0);
  const [loaiNoiDung, setLoaiNoiDung] = useState("");
  const [busy, setBusy] = useState(false);
  const [dragging, setDragging] = useState(false);
  const [fileError, setFileError] = useState<string | null>(null);
  const [previewError, setPreviewError] = useState<string | null>(null);
  const [preview, setPreview] = useState<ImportPreview | null>(null);
  const [choices, setChoices] = useState<Record<string, ConflictChoice>>({});
  const [commitError, setCommitError] = useState<CommitErrorState | null>(null);
  const [result, setResult] = useState<ImportCommitResult | null>(null);

  const applySelectedFile = (selected: File | null) => {
    setFile(selected);
    setFileError(selected ? validateSelectedFile(selected) : null);
    setPreviewError(null);
    setCommitError(null);
    if (step !== "choose") {
      setStep("choose");
      setPreview(null);
      setResult(null);
      setChoices({});
    }
  };

  const onFileChange = (event: ChangeEvent<HTMLInputElement>) => {
    applySelectedFile(event.target.files?.[0] ?? null);
  };

  const onDrop = (event: DragEvent<HTMLDivElement>) => {
    event.preventDefault();
    setDragging(false);
    const dropped = event.dataTransfer.files?.[0] ?? null;
    if (dropped) applySelectedFile(dropped);
  };

  const runPreview = async () => {
    if (busy) return;
    if (!file) {
      setFileError("Vui lòng chọn tệp import.");
      return;
    }
    const localError = validateSelectedFile(file);
    if (localError) {
      setFileError(localError);
      return;
    }
    setFileError(null);
    setPreviewError(null);
    setCommitError(null);
    setBusy(true);
    try {
      const form = new FormData();
      form.append("file", file);
      if (loaiNoiDung) form.append("loaiNoiDung", loaiNoiDung);
      const res = await apiFetch<{ preview: ImportPreview }>("/admin/import/preview", {
        method: "POST",
        body: form,
      });
      const nextPreview = res.preview;
      setPreview(nextPreview);
      const nextChoices: Record<string, ConflictChoice> = {};
      for (const conflict of nextPreview.xungDot ?? []) {
        nextChoices[conflict.slug] = { hanhDong: "", slugMoi: "" };
      }
      setChoices(nextChoices);
      setResult(null);
      setStep("preview");
    } catch (err) {
      setPreviewError(
        err instanceof ApiError ? err.message : "Không thể xem trước tệp import. Vui lòng thử lại."
      );
    } finally {
      setBusy(false);
    }
  };

  const updateChoice = (slug: string, patch: Partial<ConflictChoice>) => {
    setChoices((prev) => ({
      ...prev,
      [slug]: {
        hanhDong: prev[slug]?.hanhDong ?? "",
        slugMoi: prev[slug]?.slugMoi ?? "",
        ...patch,
      },
    }));
  };

  const computeBlockedReason = (): string => {
    if (!preview) return "Hãy xem trước tệp trước khi ghi.";
    if (commitError?.code === "IMPORT_STALE_PREVIEW" || commitError?.code === "IMPORT_PARTIAL_FAILURE") {
      return "Vui lòng xem trước lại trước khi ghi tiếp.";
    }
    if ((preview.loi?.length ?? 0) > 0) {
      return "Còn lỗi chặn trong tệp. Hãy sửa tệp rồi xem trước lại.";
    }
    for (const conflict of preview.xungDot ?? []) {
      const choice = choices[conflict.slug];
      if (!choice || !choice.hanhDong) {
        return "Còn xung đột slug chưa được xử lý.";
      }
      if (choice.hanhDong === "tao_moi" && !isValidSlug(choice.slugMoi.trim())) {
        return `Slug mới cho xung đột ${conflict.slug} chưa hợp lệ.`;
      }
    }
    if (
      !preview.coTheGhi &&
      (preview.loi?.length ?? 0) === 0 &&
      (preview.xungDot?.length ?? 0) === 0
    ) {
      return "Tệp chưa sẵn sàng để ghi. Vui lòng xem trước lại.";
    }
    return "";
  };

  const blockedReason = step === "preview" ? computeBlockedReason() : "";

  const runCommit = async () => {
    if (busy || !file || !preview || blockedReason) return;
    setBusy(true);
    setCommitError(null);
    try {
      const resolutions = (preview.xungDot ?? []).map((conflict) => {
        const choice = choices[conflict.slug];
        const entry: { slug: string; hanhDong: string; slugMoi?: string } = {
          slug: conflict.slug,
          hanhDong: choice?.hanhDong ?? "",
        };
        if (choice?.hanhDong === "tao_moi") {
          entry.slugMoi = choice.slugMoi.trim();
        }
        return entry;
      });
      const expectedVersions = (preview.items ?? []).map((item) => ({
        ...(item.id ? { id: item.id } : {}),
        slug: item.khoa,
        phienBan: item.phienBan,
      }));
      const form = new FormData();
      form.append("file", file);
      if (loaiNoiDung) form.append("loaiNoiDung", loaiNoiDung);
      form.append("resolutions", JSON.stringify(resolutions));
      form.append("expectedVersions", JSON.stringify(expectedVersions));
      const res = await apiFetch<ImportCommitResult>("/admin/import/commit", {
        method: "POST",
        body: form,
      });
      setResult(res);
      setStep("done");
    } catch (err) {
      if (err instanceof ApiError) {
        setCommitError({ code: err.code, message: err.message, details: err.details });
      } else {
        setCommitError({
          code: "UNKNOWN_ERROR",
          message: "Không thể ghi dữ liệu import. Vui lòng thử lại.",
        });
      }
    } finally {
      setBusy(false);
    }
  };

  const resetWizard = () => {
    setStep("choose");
    setFile(null);
    setFileInputKey((k) => k + 1);
    setLoaiNoiDung("");
    setFileError(null);
    setPreviewError(null);
    setPreview(null);
    setChoices({});
    setCommitError(null);
    setResult(null);
    setBusy(false);
    setDragging(false);
  };

  const currentStepIndex = STEPS.findIndex((s) => s.id === step);
  const listLink = listLinkFor(preview?.loaiNoiDung ?? "");
  const partialFailure =
    commitError?.code === "IMPORT_PARTIAL_FAILURE" ? asPartialFailure(commitError.details) : null;
  const staleDetails =
    commitError?.code === "IMPORT_STALE_PREVIEW" ? asStaleDetails(commitError.details) : [];
  const commitValidationErrors =
    commitError && commitError.code !== "IMPORT_STALE_PREVIEW" && commitError.code !== "IMPORT_PARTIAL_FAILURE"
      ? asParseErrors(commitError.details)
      : [];

  return (
    <div>
      <div className={adminStyles.pageHeader}>
        <div>
          <h1 className={adminStyles.pageTitle}>Import</h1>
          <p className={adminStyles.pageSubtitle}>
            Nhập Kinh, Truyện hoặc Thần chú từ tệp JSON/Markdown. Hệ thống luôn xem trước đầy đủ lỗi và xung
            đột slug trước khi ghi.
          </p>
        </div>
      </div>

      <ol className={styles.stepper} aria-label="Các bước import">
        {STEPS.map((item, idx) => {
          const active = item.id === step;
          const finished = idx < currentStepIndex;
          return (
            <li
              key={item.id}
              className={`${styles.stepItem} ${active ? styles.stepActive : ""} ${
                finished ? styles.stepDone : ""
              }`}
              aria-current={active ? "step" : undefined}
            >
              <span className={styles.stepIndex} aria-hidden="true">
                {idx + 1}
              </span>
              <span>{item.label}</span>
            </li>
          );
        })}
      </ol>

      {step === "choose" ? (
        <section className={styles.panel} aria-labelledby="import-choose-title">
          <h2 id="import-choose-title" className={styles.panelTitle}>
            Chọn tệp
          </h2>
          <p className={styles.panelLead}>
            Tệp JSON tối đa 1.000 bản ghi; tệp Markdown là một bản ghi. Dung lượng tối đa 5 MB. Không chấp
            nhận HTML tự do trong nội dung.
          </p>

          <div
            className={`${styles.dropzone} ${dragging ? styles.dropzoneActive : ""} ${
              fileError ? styles.dropzoneError : ""
            }`}
            onDragOver={(event) => {
              event.preventDefault();
              setDragging(true);
            }}
            onDragLeave={() => setDragging(false)}
            onDrop={onDrop}
          >
            <label htmlFor="import-file" className={styles.dropzoneLabel}>
              Tệp import
            </label>
            <p className={styles.dropzoneHint}>
              Kéo thả tệp JSON (.json) hoặc Markdown (.md, .markdown) vào đây, hoặc bấm để chọn tệp.
            </p>
            <input
              key={fileInputKey}
              id="import-file"
              type="file"
              accept=".json,.md,.markdown,application/json,text/markdown"
              aria-label="Tệp import"
              className={styles.fileInput}
              onChange={onFileChange}
              disabled={busy}
            />
            {file ? <p className={styles.selectedFile}>Đã chọn: {file.name}</p> : null}
          </div>
          {fileError ? (
            <p className={styles.fileError} role="alert" data-testid="import-file-error">
              {fileError}
            </p>
          ) : null}

          <div className={styles.chooseControls}>
            <Select
              label="Loại nội dung"
              value={loaiNoiDung}
              onChange={(event) => setLoaiNoiDung(event.target.value)}
              helper="Để trống để hệ thống tự nhận từ tệp. Một tệp chỉ chứa một loại nội dung."
              disabled={busy}
            >
              <option value="">Tự nhận từ tệp</option>
              <option value="kinh">Kinh</option>
              <option value="truyen">Truyện</option>
              <option value="than_chu">Thần chú</option>
            </Select>
          </div>

          {previewError ? (
            <div className={`${adminStyles.banner} ${adminStyles.conflictBanner}`} role="alert">
              {previewError}
            </div>
          ) : null}

          {busy ? (
            <div className={styles.progress} role="status" aria-live="polite">
              <div className={styles.progressTrack}>
                <span className={styles.progressBar} />
              </div>
              <p>Đang phân tích tệp...</p>
            </div>
          ) : null}

          <div className={styles.actionButtonsEnd}>
            <Button variant="primary" onClick={() => void runPreview()} disabled={busy}>
              Xem trước
            </Button>
          </div>
        </section>
      ) : null}

      {step === "preview" && preview ? (
        <section className={styles.panel} aria-labelledby="import-preview-title">
          <div className={styles.panelHeader}>
            <div>
              <h2 id="import-preview-title" className={styles.panelTitle}>
                Xem trước
              </h2>
              <p className={styles.panelLead}>
                Kiểm tra danh sách sẽ tạo/cập nhật, sửa mọi lỗi và chọn cách xử lý xung đột slug trước khi
                ghi vào hệ thống.
              </p>
            </div>
            <div className={styles.actionButtons}>
              <Button variant="secondary" onClick={() => void runPreview()} disabled={busy}>
                Xem trước lại
              </Button>
            </div>
          </div>

          {busy ? (
            <div className={styles.progress} role="status" aria-live="polite">
              <div className={styles.progressTrack}>
                <span className={styles.progressBar} />
              </div>
              <p>Đang xử lý tệp...</p>
            </div>
          ) : null}

          {previewError ? (
            <div className={`${adminStyles.banner} ${adminStyles.conflictBanner}`} role="alert">
              {previewError}
            </div>
          ) : null}

          {commitError?.code === "IMPORT_STALE_PREVIEW" ? (
            <div
              className={`${adminStyles.banner} ${adminStyles.conflictBanner}`}
              role="alert"
              data-testid="import-stale"
            >
              <div>
                <strong>Bản xem trước đã cũ. Vui lòng xem trước lại.</strong>
                {staleDetails.length > 0 ? (
                  <ul className={styles.detailList}>
                    {staleDetails.map((detail, idx) => (
                      <li key={`${detail.slug}-${idx}`}>
                        {detail.slug}
                        {detail.lyDo ? `: ${detail.lyDo}` : ""}
                      </li>
                    ))}
                  </ul>
                ) : null}
              </div>
            </div>
          ) : null}

          {commitError?.code === "IMPORT_PARTIAL_FAILURE" && partialFailure ? (
            <div className={adminStyles.banner} role="alert" data-testid="import-partial">
              <div className={styles.partialBlock}>
                <h3 className={styles.partialTitle}>Ghi dữ liệu thất bại giữa chừng</h3>
                <p>
                  Đã ghi {(partialFailure.daGhi ?? []).length} bản ghi, còn{" "}
                  {(partialFailure.chuaGhi ?? []).length} bản ghi chưa ghi.
                </p>
                <div className={styles.partialColumns}>
                  <div>
                    <h4>Đã ghi</h4>
                    {(partialFailure.daGhi ?? []).length > 0 ? (
                      <ul className={styles.detailList}>
                        {(partialFailure.daGhi ?? []).map((item, idx) => (
                          <li key={`${item.slug}-${idx}`}>
                            {item.slug} (phiên bản {item.phienBan})
                          </li>
                        ))}
                      </ul>
                    ) : (
                      <p>Chưa có bản ghi nào được ghi.</p>
                    )}
                  </div>
                  <div>
                    <h4>Chưa ghi</h4>
                    {(partialFailure.chuaGhi ?? []).length > 0 ? (
                      <ul className={styles.detailList}>
                        {(partialFailure.chuaGhi ?? []).map((item, idx) => (
                          <li key={`${item.khoa}-${idx}`}>
                            {item.khoa}
                            {typeof item.thuTu === "number" ? ` (bản ghi ${item.thuTu + 1})` : ""}:{" "}
                            {item.lyDo}
                          </li>
                        ))}
                      </ul>
                    ) : (
                      <p>Không còn bản ghi nào chờ ghi.</p>
                    )}
                  </div>
                </div>
                <p>
                  Các bản ghi đã ghi vẫn được giữ nguyên. Vui lòng xem trước lại tệp rồi ghi tiếp phần còn lại.
                </p>
              </div>
            </div>
          ) : null}

          {commitError &&
          commitError.code !== "IMPORT_STALE_PREVIEW" &&
          commitError.code !== "IMPORT_PARTIAL_FAILURE" ? (
            <div
              className={`${adminStyles.banner} ${adminStyles.conflictBanner}`}
              role="alert"
              data-testid="import-commit-error"
            >
              <div>
                <p>
                  {commitError.code === "IMPORT_VALIDATION_FAILED"
                    ? "Tệp import còn lỗi chặn."
                    : commitError.message}
                </p>
                {commitValidationErrors.length > 0 ? (
                  <ul className={styles.detailList}>
                    {commitValidationErrors.map((err, idx) => (
                      <li key={`${err.duongDan ?? "file"}-${idx}`}>
                        {errorLocation(err)}
                        {err.duongDan ? ` • ${err.duongDan}` : ""}: {err.thongDiep} ({err.ma})
                      </li>
                    ))}
                  </ul>
                ) : null}
              </div>
            </div>
          ) : null}

          <div className={styles.summaryRow} aria-label="Tóm tắt xem trước">
            <span className={styles.summaryItem}>
              Định dạng: {preview.dinhDang === "json" ? "JSON" : "Markdown"}
            </span>
            <span className={styles.summaryItem}>Tổng: {preview.tongBanGhi} bản ghi</span>
            <span className={styles.summaryItem}>Tạo mới: {preview.seTaoMoi}</span>
            <span className={styles.summaryItem}>Cập nhật: {preview.seCapNhat}</span>
            <span className={styles.summaryItem}>Bỏ qua: {preview.seBoQua}</span>
          </div>

          {preview.loi.length > 0 ? (
            <section className={styles.section} aria-labelledby="import-errors-title">
              <h3 id="import-errors-title" className={styles.sectionTitle}>
                Lỗi ({preview.loi.length})
              </h3>
              <ul className={styles.errorList}>
                {preview.loi.map((err, idx) => (
                  <li
                    key={`${err.duongDan ?? "file"}-${idx}`}
                    className={styles.errorItem}
                    data-testid="import-error"
                  >
                    <span className={styles.errorLocation}>{errorLocation(err)}</span>
                    {err.duongDan ? <code className={styles.code}>{err.duongDan}</code> : null}
                    <span>{err.thongDiep}</span>
                    <span className={styles.errorCode}>{err.ma}</span>
                  </li>
                ))}
              </ul>
            </section>
          ) : null}

          {preview.xungDot.length > 0 ? (
            <section className={styles.section} aria-labelledby="import-conflicts-title">
              <h3 id="import-conflicts-title" className={styles.sectionTitle}>
                Xung đột slug ({preview.xungDot.length})
              </h3>
              <div className={styles.conflictList}>
                {preview.xungDot.map((conflict) => {
                  const choice = choices[conflict.slug] ?? { hanhDong: "", slugMoi: "" };
                  const slugMoiTrimmed = choice.slugMoi.trim();
                  const slugInvalid =
                    choice.hanhDong === "tao_moi" && slugMoiTrimmed !== "" && !isValidSlug(slugMoiTrimmed);
                  return (
                    <fieldset key={conflict.slug} className={styles.conflictCard}>
                      <legend className={styles.conflictLegend}>
                        Xử lý xung đột cho {conflict.slug}
                      </legend>
                      <p className={styles.conflictMeta}>
                        Slug đã tồn tại trong nội dung loại{" "}
                        {LOAI_NOI_DUNG_LABEL[conflict.loaiNoiDung] ?? conflict.loaiNoiDung}.
                      </p>
                      <div className={styles.radioList}>
                        <label className={styles.radioOption}>
                          <input
                            type="radio"
                            name={`conflict-${conflict.slug}`}
                            value="cap_nhat"
                            checked={choice.hanhDong === "cap_nhat"}
                            onChange={() => updateChoice(conflict.slug, { hanhDong: "cap_nhat" })}
                            disabled={busy}
                          />
                          <span>Cập nhật bản cũ</span>
                        </label>
                        <label className={styles.radioOption}>
                          <input
                            type="radio"
                            name={`conflict-${conflict.slug}`}
                            value="bo_qua"
                            checked={choice.hanhDong === "bo_qua"}
                            onChange={() => updateChoice(conflict.slug, { hanhDong: "bo_qua" })}
                            disabled={busy}
                          />
                          <span>Bỏ qua</span>
                        </label>
                        <label className={styles.radioOption}>
                          <input
                            type="radio"
                            name={`conflict-${conflict.slug}`}
                            value="tao_moi"
                            checked={choice.hanhDong === "tao_moi"}
                            onChange={() => updateChoice(conflict.slug, { hanhDong: "tao_moi" })}
                            disabled={busy}
                          />
                          <span>Tạo mới với slug khác</span>
                        </label>
                      </div>
                      {choice.hanhDong === "tao_moi" ? (
                        <div className={styles.slugMoiField}>
                          <Input
                            label={`Slug mới cho ${conflict.slug}`}
                            value={choice.slugMoi}
                            onChange={(event) =>
                              updateChoice(conflict.slug, { slugMoi: event.target.value })
                            }
                            error={
                              slugInvalid
                                ? "Slug chỉ gồm chữ thường không dấu, số và dấu gạch ngang."
                                : undefined
                            }
                            helper="Chỉ gồm chữ thường không dấu, số và dấu gạch ngang, tối đa 100 ký tự."
                            disabled={busy}
                          />
                        </div>
                      ) : null}
                    </fieldset>
                  );
                })}
              </div>
            </section>
          ) : null}

          <section className={styles.section} aria-labelledby="import-items-title">
            <h3 id="import-items-title" className={styles.sectionTitle}>
              Bản ghi sẽ xử lý
            </h3>
            <div className={adminStyles.tableWrap}>
              <table className={adminStyles.table}>
                <caption className={adminStyles.tableCaption}>
                  Danh sách bản ghi theo thứ tự trong tệp
                </caption>
                <thead>
                  <tr>
                    <th scope="col">Thứ tự</th>
                    <th scope="col">Khóa</th>
                    <th scope="col">Hành động</th>
                    <th scope="col">Phiên bản</th>
                  </tr>
                </thead>
                <tbody>
                  {preview.items.map((item) => (
                    <tr key={item.thuTu}>
                      <td>{item.thuTu + 1}</td>
                      <td>
                        <span className={styles.slugCell}>{item.khoa}</span>
                        {item.xungDotSlug ? (
                          <span className={styles.dotNote}>Có xung đột slug</span>
                        ) : null}
                      </td>
                      <td>{HANH_DONG_LABEL[item.hanhDong] ?? item.hanhDong}</td>
                      <td>{item.phienBan !== null ? item.phienBan : "Mới"}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </section>

          <div className={styles.commitBar}>
            {blockedReason ? (
              <p className={styles.blockedReason} data-testid="commit-blocked-reason">
                {blockedReason}
              </p>
            ) : (
              <p className={styles.readyNote}>Tệp sẵn sàng để ghi vào hệ thống.</p>
            )}
            <div className={styles.actionButtons}>
              <Button variant="secondary" onClick={resetWizard} disabled={busy}>
                Chọn tệp khác
              </Button>
              <Button
                variant="primary"
                onClick={() => void runCommit()}
                disabled={busy || Boolean(blockedReason)}
              >
                Ghi vào hệ thống
              </Button>
            </div>
          </div>
        </section>
      ) : null}

      {step === "done" && result ? (
        <section className={styles.panel} aria-labelledby="import-done-title">
          <h2 id="import-done-title" className={styles.panelTitle}>
            Hoàn tất
          </h2>
          <p className={styles.doneLead}>
            Đã tạo {result.created} bản ghi, cập nhật {result.updated}, bỏ qua {result.skipped}.
          </p>
          {result.items.length > 0 ? (
            <div className={adminStyles.tableWrap}>
              <table className={adminStyles.table}>
                <caption className={adminStyles.tableCaption}>Kết quả ghi dữ liệu import</caption>
                <thead>
                  <tr>
                    <th scope="col">Khóa</th>
                    <th scope="col">Hành động</th>
                    <th scope="col">Trạng thái</th>
                    <th scope="col">Phiên bản</th>
                  </tr>
                </thead>
                <tbody>
                  {result.items.map((item, idx) => (
                    <tr key={`${item.slug}-${idx}`}>
                      <td>{item.slug}</td>
                      <td>{HANH_DONG_LABEL[item.hanhDong] ?? item.hanhDong}</td>
                      <td>{item.trangThai === "Nhap" ? "Nháp" : item.trangThai}</td>
                      <td>{item.phienBan}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          ) : null}
          <div className={styles.actionButtonsEnd}>
            <Button variant="secondary" onClick={resetWizard}>
              Import tệp khác
            </Button>
            <Link href={listLink.href} className={apiButton("primary")}>
              {listLink.label}
            </Link>
          </div>
        </section>
      ) : null}
    </div>
  );
}
