"use client";

import Link from "next/link";
import { useEffect, useMemo, useRef, useState, type FormEvent } from "react";
import { AlertTriangle } from "lucide-react";

import Button from "@/components/ui/Button";
import Input from "@/components/ui/Input";
import Select from "@/components/ui/Select";
import { ApiError, apiFetch } from "@/lib/api/client";
import {
  MAU_DAI_THUA,
  MAU_NAM_TONG_KINH_ROI,
  nhanMucConMacDinh,
} from "@/lib/labels";

import KinhPreview from "./KinhPreview";
import type { BoItem, KinhDetailData, NhomKinhItem } from "./types";
import adminStyles from "./admin.module.css";
import uiStyles from "@/components/ui/ui.module.css";

type MucLoai = "Pham" | "TungPham" | "ToanVan";

interface EditorialMuc {
  key: string;
  id?: string;
  loai: MucLoai;
  ten: string;
  nhanGhiDe: string;
  slug: string;
  content: string;
  originalDoans: Array<{ id?: string; noiDung: string }>;
}

function flattenNhom(nodes: NhomKinhItem[], depth = 0): Array<{ id: string; label: string }> {
  const out: Array<{ id: string; label: string }> = [];
  for (const node of nodes) {
    out.push({ id: node.id, label: `${"– ".repeat(depth)}${node.ten}` });
    if (node.children?.length) out.push(...flattenNhom(node.children, depth + 1));
  }
  return out;
}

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

function initialMucs(detail: KinhDetailData | null): EditorialMuc[] {
  if (!detail) return [];
  return (detail.mucCons ?? []).map((mc, index) => ({
    key: mc.id ?? `muc-initial-${index}`,
    id: mc.id,
    loai: (mc.loai as MucLoai) ?? "Pham",
    ten: mc.ten ?? "",
    nhanGhiDe: mc.nhanGhiDe ?? "",
    slug: mc.slug ?? "",
    content: (mc.doan ?? []).map((d) => d.noiDung).join("\n\n"),
    originalDoans: (mc.doan ?? []).map((d) => ({ id: d.id, noiDung: d.noiDung })),
  }));
}

export default function KinhEditorForm({
  initial,
  bos,
}: {
  initial: KinhDetailData | null;
  bos: BoItem[];
}) {
  const [ten, setTen] = useState(initial?.ten ?? "");
  const [slug, setSlug] = useState(initial?.slug ?? "");
  const [boId, setBoId] = useState(initial?.boId ?? "");
  const [nhomKinhId, setNhomKinhId] = useState(initial?.nhomKinhId ?? "");
  const [nhanSoKinh, setNhanSoKinh] = useState(initial?.nhanSoKinh ?? "");
  const [trangThai, setTrangThai] = useState(initial?.trangThai ?? "Nhap");
  const [thuTu, setThuTu] = useState(String(initial?.thuTu ?? 0));
  const [phienBan] = useState(initial?.phienBan ?? 0);
  const [mucCons, setMucCons] = useState<EditorialMuc[]>(() => initialMucs(initial));
  const [chiaTungPham, setChiaTungPham] = useState(() => {
    if (!initial) return true;
    const mucs = initial.mucCons ?? [];
    return !(mucs.length === 1 && mucs[0].loai === "ToanVan");
  });
  const [nhomOptions, setNhomOptions] = useState<Array<{ id: string; label: string }>>([]);
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [conflict, setConflict] = useState<string | null>(null);
  const [apiError, setApiError] = useState<string | null>(null);
  const [savedMessage, setSavedMessage] = useState<string | null>(null);
  const [saving, setSaving] = useState(false);
  const keyCounter = useRef(0);

  const selectedBo = useMemo(() => bos.find((b) => b.id === boId), [bos, boId]);
  const mau = selectedBo?.mauTrinhBay ?? MAU_DAI_THUA;
  const isKinhRoi = mau === MAU_NAM_TONG_KINH_ROI;

  useEffect(() => {
    if (!boId || mau !== MAU_NAM_TONG_KINH_ROI) return;
    let active = true;
    void apiFetch<{ items: NhomKinhItem[] }>(`/admin/nhom-kinh?boId=${boId}`)
      .then((res) => {
        if (active) setNhomOptions(flattenNhom(res.items ?? []));
      })
      .catch(() => {
        if (active) setNhomOptions([]);
      });
    return () => {
      active = false;
    };
  }, [boId, mau]);

  const nextKey = () => {
    keyCounter.current += 1;
    return `muc-${Date.now()}-${keyCounter.current}`;
  };

  const handleBoChange = (nextBoId: string) => {
    setBoId(nextBoId);
    setNhomKinhId("");
    setMucCons([]);
    setChiaTungPham(true);
    setErrors({});
    setConflict(null);
    setApiError(null);
  };

  const handleChiaTungPham = (checked: boolean) => {
    setChiaTungPham(checked);
    setErrors({});
    if (!checked) {
      setMucCons([
        {
          key: nextKey(),
          loai: "ToanVan",
          ten: "Toàn văn",
          nhanGhiDe: "",
          slug: "",
          content: "",
          originalDoans: [],
        },
      ]);
    } else {
      setMucCons([]);
    }
  };

  const addMuc = () => {
    const loai: MucLoai = isKinhRoi ? "TungPham" : "Pham";
    setMucCons((prev) => [
      ...prev,
      {
        key: nextKey(),
        loai,
        ten: "",
        nhanGhiDe: "",
        slug: "",
        content: "",
        originalDoans: [],
      },
    ]);
  };

  const updateMuc = (index: number, patch: Partial<EditorialMuc>) => {
    setMucCons((prev) => prev.map((item, i) => (i === index ? { ...item, ...patch } : item)));
  };

  const moveMuc = (index: number, direction: -1 | 1) => {
    setMucCons((prev) => {
      const target = index + direction;
      if (target < 0 || target >= prev.length) return prev;
      const next = [...prev];
      const [item] = next.splice(index, 1);
      next.splice(target, 0, item);
      return next;
    });
  };

  const removeMuc = (index: number) => {
    setMucCons((prev) => prev.filter((_, i) => i !== index));
  };

  const validate = (): boolean => {
    const next: Record<string, string> = {};
    if (!ten.trim()) next.ten = "Tên Kinh không được để trống.";
    if (!boId) next.boId = "Bạn cần chọn Bộ.";
    if (mucCons.length === 0) next.mucCons = "Cần ít nhất một mục con.";
    mucCons.forEach((muc) => {
      if (muc.loai !== "ToanVan" && !muc.ten.trim()) {
        const nhan = muc.loai === "TungPham" ? "Tên Tụng phẩm" : "Tên Phẩm";
        next[`ten-${muc.key}`] = `${nhan} không được để trống.`;
      }
    });
    setErrors(next);
    return Object.keys(next).length === 0;
  };

  const save = async (forceStatus?: "XuatBan") => {
    setConflict(null);
    setApiError(null);
    setSavedMessage(null);
    if (!validate()) return;
    setSaving(true);
    const status = forceStatus ?? trangThai;
    const payload = {
      ten: ten.trim(),
      slug: slug.trim(),
      boId,
      nhomKinhId: isKinhRoi && nhomKinhId ? nhomKinhId : null,
      nhanSoKinh: nhanSoKinh.trim(),
      tagIds: [],
      anhBia: "",
      trangThai: status,
      thuTu: Number(thuTu) || 0,
      phienBan,
      mucCons: mucCons.map((muc, index) => ({
        ...(muc.id ? { id: muc.id } : {}),
        loai: muc.loai,
        ten: muc.loai === "ToanVan" ? "Toàn văn" : muc.ten.trim(),
        nhanGhiDe: muc.loai === "ToanVan" ? "" : muc.nhanGhiDe.trim(),
        slug: muc.loai === "ToanVan" ? "" : muc.slug.trim(),
        thuTu: index + 1,
        doan: buildDoanPayload(muc.content, muc.originalDoans),
      })),
    };
    try {
      if (initial?.id) {
        await apiFetch<KinhDetailData>(`/admin/kinh/${initial.id}`, { method: "PUT", body: payload });
      } else {
        await apiFetch<KinhDetailData>("/admin/kinh", { method: "POST", body: payload });
      }
      setSavedMessage("Đã lưu Kinh.");
    } catch (err) {
      if (err instanceof ApiError) {
        if (err.status === 409 && err.code === "CONFLICT") {
          setConflict(err.message);
        } else {
          setApiError(err.message);
        }
      } else {
        setApiError("Không thể lưu Kinh. Vui lòng thử lại.");
      }
    } finally {
      setSaving(false);
    }
  };

  const onSubmit = (event: FormEvent) => {
    event.preventDefault();
    void save();
  };

  const previewMucs = mucCons.map((muc) => ({
    loai: muc.loai,
    ten: muc.ten,
    nhanGhiDe: muc.nhanGhiDe,
    noiDung: muc.content,
  }));

  const addLabel = isKinhRoi ? "Thêm Tụng phẩm" : "Thêm Phẩm";

  return (
    <div className={adminStyles.editorGrid}>
      <div className={adminStyles.formPane}>
        {conflict ? (
          <div className={`${adminStyles.banner} ${adminStyles.conflictBanner}`} role="alert">
            <AlertTriangle size={20} strokeWidth={1.75} aria-hidden="true" />
            <span>{conflict}</span>
            <Button variant="secondary" size="small" onClick={() => window.location.reload()}>
              Tải lại
            </Button>
          </div>
        ) : null}
        {apiError ? (
          <div className={`${adminStyles.banner} ${adminStyles.conflictBanner}`} role="alert">
            <AlertTriangle size={20} strokeWidth={1.75} aria-hidden="true" />
            <span>{apiError}</span>
          </div>
        ) : null}
        {savedMessage ? (
          <div className={`${adminStyles.banner} ${adminStyles.successBanner}`} role="status">
            {savedMessage}
          </div>
        ) : null}

        <form onSubmit={onSubmit} noValidate>
          <div className={adminStyles.formGrid}>
            <div className={adminStyles.fullWidth}>
              <Input
                label="Tên Kinh"
                value={ten}
                onChange={(event) => {
                  setTen(event.target.value);
                  setErrors((prev) => {
                    const next = { ...prev };
                    delete next.ten;
                    return next;
                  });
                }}
                error={errors.ten}
              />
            </div>
            <Input label="Slug" value={slug} onChange={(event) => setSlug(event.target.value)} helper="Để trống để tự sinh từ tên Kinh." />
            <Select
              label="Bộ"
              value={boId}
              onChange={(event) => handleBoChange(event.target.value)}
              error={errors.boId}
            >
              <option value="">Chọn Bộ</option>
              {bos.map((bo) => (
                <option key={bo.id} value={bo.id}>
                  {bo.ten}
                </option>
              ))}
            </Select>
            {isKinhRoi ? (
              <Select
                label="Nhóm kinh"
                value={nhomKinhId}
                onChange={(event) => setNhomKinhId(event.target.value)}
              >
                <option value="">Trực tiếp dưới Bộ</option>
                {nhomOptions.map((option) => (
                  <option key={option.id} value={option.id}>
                    {option.label}
                  </option>
                ))}
              </Select>
            ) : null}
            {isKinhRoi ? (
              <Input
                label="Nhãn số kinh ghi đè"
                value={nhanSoKinh}
                placeholder="Tự động: Kinh số N"
                onChange={(event) => setNhanSoKinh(event.target.value)}
              />
            ) : null}
            <Select label="Trạng thái" value={trangThai} onChange={(event) => setTrangThai(event.target.value)}>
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

          <h2 className={adminStyles.sectionTitle}>Nội dung</h2>

          {isKinhRoi ? (
            <label className={adminStyles.inlineCheck}>
              <input
                type="checkbox"
                checked={chiaTungPham}
                onChange={(event) => handleChiaTungPham(event.target.checked)}
              />
              Chia Tụng phẩm
            </label>
          ) : null}

          {isKinhRoi && !chiaTungPham ? (
            <>
              {mucCons.map((muc, index) => (
                <div key={muc.key} className={adminStyles.itemCard}>
                  <div className={adminStyles.fieldBlock}>
                    <label className={adminStyles.fieldLabel} htmlFor={`muc-${muc.key}-noidung`}>
                      Nội dung Toàn văn
                    </label>
                    <textarea
                      id={`muc-${muc.key}-noidung`}
                      className={adminStyles.textarea}
                      value={muc.content}
                      onChange={(event) => updateMuc(index, { content: event.target.value })}
                    />
                  </div>
                </div>
              ))}
            </>
          ) : (
            <>
              <div className={adminStyles.itemActions} style={{ marginBottom: "var(--space-4)" }}>
                <Button variant="secondary" onClick={addMuc}>
                  {addLabel}
                </Button>
              </div>
              {errors.mucCons ? (
                <p className={uiStyles.errorText} role="alert">
                  {errors.mucCons}
                </p>
              ) : null}
              {mucCons.map((muc, index) => {
                const isTung = muc.loai === "TungPham";
                const tenLabel = isTung ? "Tên Tụng phẩm" : "Tên Phẩm";
                const nhanLabel = isTung ? "Nhãn Tụng phẩm ghi đè" : "Nhãn số phẩm ghi đè";
                const autoLabel = nhanMucConMacDinh(muc.loai, index + 1);
                const fieldId = `muc-${muc.key}-noidung`;
                return (
                  <div key={muc.key} className={adminStyles.itemCard}>
                    <div className={adminStyles.itemHeader}>
                      <h3 className={adminStyles.itemTitle}>
                        {isTung ? `Tụng phẩm ${index + 1}` : `Phẩm ${index + 1}`}
                      </h3>
                      <div className={adminStyles.itemActions}>
                        <Button
                          variant="ghost"
                          size="small"
                          aria-label={`Đưa mục ${index + 1} lên`}
                          disabled={index === 0}
                          onClick={() => moveMuc(index, -1)}
                        >
                          Lên
                        </Button>
                        <Button
                          variant="ghost"
                          size="small"
                          aria-label={`Đưa mục ${index + 1} xuống`}
                          disabled={index === mucCons.length - 1}
                          onClick={() => moveMuc(index, 1)}
                        >
                          Xuống
                        </Button>
                        <Button
                          variant="ghost"
                          size="small"
                          aria-label={`Xoá mục ${index + 1}`}
                          onClick={() => removeMuc(index)}
                        >
                          Xoá
                        </Button>
                      </div>
                    </div>
                    <div className={adminStyles.formGrid}>
                      <Input
                        label={tenLabel}
                        value={muc.ten}
                        error={errors[`ten-${muc.key}`]}
                        onChange={(event) => {
                          updateMuc(index, { ten: event.target.value });
                          setErrors((prev) => {
                            const next = { ...prev };
                            delete next[`ten-${muc.key}`];
                            return next;
                          });
                        }}
                      />
                      <Input
                        label={nhanLabel}
                        value={muc.nhanGhiDe}
                        placeholder={`Tự động: ${autoLabel}`}
                        onChange={(event) => updateMuc(index, { nhanGhiDe: event.target.value })}
                      />
                      <div className={adminStyles.fullWidth}>
                        <div className={adminStyles.fieldBlock}>
                          <label className={adminStyles.fieldLabel} htmlFor={fieldId}>
                            Nội dung
                          </label>
                          <textarea
                            id={fieldId}
                            className={adminStyles.textarea}
                            value={muc.content}
                            onChange={(event) => updateMuc(index, { content: event.target.value })}
                          />
                        </div>
                      </div>
                    </div>
                  </div>
                );
              })}
            </>
          )}

          <div className={adminStyles.formActions}>
            <Link href="/admin/kinh" className={`${uiStyles.button} ${uiStyles.secondary}`}>
              Huỷ
            </Link>
            <Button variant="secondary" type="button" disabled={saving} onClick={() => void save("XuatBan")}>
              Lưu và Xuất bản
            </Button>
            <Button variant="primary" type="submit" disabled={saving}>
              Lưu
            </Button>
          </div>
        </form>
      </div>

      <aside className={adminStyles.previewPane} aria-label="Xem trước">
        <h2 className={adminStyles.previewTitle}>Xem trước trang đọc</h2>
        <KinhPreview
          mauTrinhBay={mau}
          tenKinh={ten}
          boTen={selectedBo?.ten}
          soThuTuKinh={Number(thuTu) || 1}
          nhanSoKinhGhiDe={nhanSoKinh}
          mucCons={previewMucs}
        />
      </aside>
    </div>
  );
}
