"use client";

import { useCallback, useEffect, useState, type FormEvent } from "react";

import DataTable, { type DataColumn } from "@/components/admin/DataTable";
import type { BoItem } from "@/components/admin/types";
import adminStyles from "@/components/admin/admin.module.css";
import Button from "@/components/ui/Button";
import ConfirmDialog from "@/components/ui/ConfirmDialog";
import Input from "@/components/ui/Input";
import Modal from "@/components/ui/Modal";
import Select from "@/components/ui/Select";
import { EmptyState, ErrorState, Skeleton } from "@/components/ui/States";
import { useToast } from "@/components/ui/Toast";
import { ApiError, apiFetch } from "@/lib/api/client";

const HE_PHAI_LABEL: Record<string, string> = {
  DaiThua: "Đại thừa",
  NamTong: "Nam tông",
};

const MAU_LABEL: Record<string, string> = {
  DaiThua: "Đại thừa",
  NamTongKinhRoi: "Nam tông — Kinh rời",
  NamTongTieuBo: "Nam tông — Tiểu Bộ",
};

interface BoForm {
  ten: string;
  slug: string;
  hePhai: string;
  mauTrinhBay: string;
  thuTu: string;
}

function isTieuBo(ten: string, slug: string): boolean {
  if (ten.trim().toLocaleLowerCase("vi") === "tiểu bộ kinh") return true;
  return slug.trim().toLowerCase() === "tieu-bo-kinh";
}

export default function AdminBoPage() {
  const toast = useToast();
  const [items, setItems] = useState<BoItem[]>([]);
  const [loading, setLoading] = useState(true);
  const [loadError, setLoadError] = useState<string | null>(null);
  const [modalOpen, setModalOpen] = useState(false);
  const [editing, setEditing] = useState<BoItem | null>(null);
  const [form, setForm] = useState<BoForm>({
    ten: "",
    slug: "",
    hePhai: "DaiThua",
    mauTrinhBay: "DaiThua",
    thuTu: "0",
  });
  const [formError, setFormError] = useState<string | null>(null);
  const [fieldErrors, setFieldErrors] = useState<Record<string, string>>({});
  const [saving, setSaving] = useState(false);
  const [deleteTarget, setDeleteTarget] = useState<BoItem | null>(null);
  const [deleting, setDeleting] = useState(false);

  const load = useCallback(async () => {
    try {
      const res = await apiFetch<{ items: BoItem[] }>("/admin/bo");
      setItems(res.items ?? []);
      setLoadError(null);
    } catch (err) {
      setLoadError(err instanceof ApiError ? err.message : "Không tải được danh sách Bộ.");
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    let active = true;
    const run = async () => {
      try {
        const res = await apiFetch<{ items: BoItem[] }>("/admin/bo");
        if (!active) return;
        setItems(res.items ?? []);
        setLoadError(null);
      } catch (err) {
        if (!active) return;
        setLoadError(err instanceof ApiError ? err.message : "Không tải được danh sách Bộ.");
      } finally {
        if (active) setLoading(false);
      }
    };
    void run();
    return () => {
      active = false;
    };
  }, []);

  const openCreate = () => {
    setEditing(null);
    setForm({ ten: "", slug: "", hePhai: "DaiThua", mauTrinhBay: "DaiThua", thuTu: "0" });
    setFormError(null);
    setFieldErrors({});
    setModalOpen(true);
  };

  const openEdit = (bo: BoItem) => {
    setEditing(bo);
    setForm({
      ten: bo.ten,
      slug: bo.slug,
      hePhai: bo.hePhai,
      mauTrinhBay: bo.mauTrinhBay,
      thuTu: String(bo.thuTu ?? 0),
    });
    setFormError(null);
    setFieldErrors({});
    setModalOpen(true);
  };

  const submit = async (event: FormEvent) => {
    event.preventDefault();
    const errors: Record<string, string> = {};
    if (!form.ten.trim()) errors.ten = "Tên Bộ không được để trống.";
    setFieldErrors(errors);
    if (Object.keys(errors).length > 0) return;
    setSaving(true);
    setFormError(null);
    const body = {
      ten: form.ten.trim(),
      slug: form.slug.trim(),
      hePhai: form.hePhai,
      mauTrinhBay: form.mauTrinhBay,
      thuTu: Number(form.thuTu) || 0,
    };
    try {
      if (editing) {
        await apiFetch<BoItem>(`/admin/bo/${editing.id}`, { method: "PUT", body });
      } else {
        await apiFetch<BoItem>("/admin/bo", { method: "POST", body });
      }
      setModalOpen(false);
      toast.showToast("Đã lưu Bộ.");
      await load();
    } catch (err) {
      setFormError(err instanceof ApiError ? err.message : "Không thể lưu Bộ.");
    } finally {
      setSaving(false);
    }
  };

  const confirmDelete = async () => {
    if (!deleteTarget) return;
    setDeleting(true);
    try {
      await apiFetch<{ status: string }>(`/admin/bo/${deleteTarget.id}`, { method: "DELETE" });
      setDeleteTarget(null);
      toast.showToast("Đã xoá mềm Bộ.");
      await load();
    } catch (err) {
      toast.showToast(err instanceof ApiError ? err.message : "Không thể xoá Bộ.", "error");
    } finally {
      setDeleting(false);
    }
  };

  const columns: Array<DataColumn<BoItem>> = [
    { key: "ten", label: "Tên Bộ", render: (row) => row.ten },
    { key: "hePhai", label: "Hệ phái", render: (row) => HE_PHAI_LABEL[row.hePhai] ?? row.hePhai },
    { key: "mau", label: "Mẫu trình bày", render: (row) => MAU_LABEL[row.mauTrinhBay] ?? row.mauTrinhBay },
    { key: "thuTu", label: "Thứ tự", render: (row) => row.thuTu },
    {
      key: "actions",
      label: "Hành động",
      render: (row) => (
        <div className={adminStyles.cellActions}>
          <Button variant="ghost" size="small" onClick={() => openEdit(row)}>
            Sửa
          </Button>
          <Button variant="ghost" size="small" onClick={() => setDeleteTarget(row)}>
            Xoá
          </Button>
        </div>
      ),
    },
  ];

  return (
    <div>
      <div className={adminStyles.pageHeader}>
        <div>
          <h1 className={adminStyles.pageTitle}>Bộ</h1>
          <p className={adminStyles.pageSubtitle}>
            Quản lý Bộ Kinh, Hệ phái và mẫu trình bày đầu đề.
          </p>
        </div>
        <div className={adminStyles.actions}>
          <Button onClick={openCreate}>Thêm Bộ</Button>
        </div>
      </div>

      {loading ? (
        <div style={{ display: "grid", gap: "var(--space-2)" }}>
          <Skeleton height={48} />
          <Skeleton height={48} />
          <Skeleton height={48} />
        </div>
      ) : loadError ? (
        <ErrorState description={loadError} onRetry={() => void load()} />
      ) : items.length === 0 ? (
        <EmptyState
          title="Chưa có Bộ nào"
          description="Tạo Bộ đầu tiên để bắt đầu quản trị Kinh."
          action={<Button onClick={openCreate}>Thêm Bộ</Button>}
        />
      ) : (
        <DataTable columns={columns} rows={items} getRowKey={(row) => row.id} caption="Danh sách Bộ" />
      )}

      <Modal open={modalOpen} title={editing ? "Sửa Bộ" : "Thêm Bộ"} onClose={() => setModalOpen(false)}>
        {formError ? (
          <div className={`${adminStyles.banner} ${adminStyles.conflictBanner}`} role="alert">
            {formError}
          </div>
        ) : null}
        <form onSubmit={submit} noValidate>
          <Input
            label="Tên Bộ"
            value={form.ten}
            error={fieldErrors.ten}
            onChange={(event) => {
              const ten = event.target.value;
              setForm((prev) => {
                const next = { ...prev, ten };
                if (prev.hePhai === "NamTong" && isTieuBo(ten, prev.slug)) {
                  next.mauTrinhBay = "NamTongTieuBo";
                }
                return next;
              });
              setFieldErrors((prev) => {
                const next = { ...prev };
                delete next.ten;
                return next;
              });
            }}
          />
          <Input
            label="Slug"
            value={form.slug}
            helper="Để trống để tự sinh từ tên Bộ."
            onChange={(event) => setForm((prev) => ({ ...prev, slug: event.target.value }))}
          />
          <Select
            label="Hệ phái"
            value={form.hePhai}
            onChange={(event) => {
              const hePhai = event.target.value;
              setForm((prev) => ({
                ...prev,
                hePhai,
                mauTrinhBay:
                  hePhai === "DaiThua"
                    ? "DaiThua"
                    : isTieuBo(prev.ten, prev.slug)
                      ? "NamTongTieuBo"
                      : "NamTongKinhRoi",
              }));
            }}
          >
            <option value="DaiThua">Đại thừa</option>
            <option value="NamTong">Nam tông</option>
          </Select>
          <Select
            label="Mẫu trình bày"
            value={form.mauTrinhBay}
            onChange={(event) => setForm((prev) => ({ ...prev, mauTrinhBay: event.target.value }))}
          >
            <option value="DaiThua">Đại thừa</option>
            <option value="NamTongKinhRoi">Nam tông — Kinh rời</option>
            <option value="NamTongTieuBo">Nam tông — Tiểu Bộ</option>
          </Select>
          <Input
            label="Thứ tự"
            type="number"
            value={form.thuTu}
            onChange={(event) => setForm((prev) => ({ ...prev, thuTu: event.target.value }))}
          />
          <div className={adminStyles.formActions}>
            <Button variant="secondary" onClick={() => setModalOpen(false)} disabled={saving}>
              Huỷ
            </Button>
            <Button type="submit" disabled={saving}>
              {saving ? "Đang lưu…" : "Lưu"}
            </Button>
          </div>
        </form>
      </Modal>

      <ConfirmDialog
        open={deleteTarget !== null}
        title="Xoá Bộ"
        message="Bộ sẽ bị xoá mềm nếu không còn Kinh hoặc Nhóm kinh tham chiếu."
        confirmLabel="Xoá Bộ"
        busy={deleting}
        onConfirm={() => void confirmDelete()}
        onClose={() => setDeleteTarget(null)}
      />
    </div>
  );
}
