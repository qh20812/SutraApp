"use client";

import { useCallback, useEffect, useState, type FormEvent } from "react";

import DataTable, { type DataColumn } from "@/components/admin/DataTable";
import type { ChuDeItem } from "@/components/admin/types";
import adminStyles from "@/components/admin/admin.module.css";
import Button from "@/components/ui/Button";
import ConfirmDialog from "@/components/ui/ConfirmDialog";
import Input from "@/components/ui/Input";
import Modal from "@/components/ui/Modal";
import { EmptyState, ErrorState, Skeleton } from "@/components/ui/States";
import { useToast } from "@/components/ui/Toast";
import { ApiError, apiFetch } from "@/lib/api/client";

interface ChuDeForm {
  ten: string;
  slug: string;
  thuTu: string;
}

export default function ChuDeList() {
  const toast = useToast();
  const [items, setItems] = useState<ChuDeItem[]>([]);
  const [loading, setLoading] = useState(true);
  const [loadError, setLoadError] = useState<string | null>(null);
  const [modalOpen, setModalOpen] = useState(false);
  const [editing, setEditing] = useState<ChuDeItem | null>(null);
  const [form, setForm] = useState<ChuDeForm>({ ten: "", slug: "", thuTu: "0" });
  const [fieldErrors, setFieldErrors] = useState<Record<string, string>>({});
  const [formError, setFormError] = useState<string | null>(null);
  const [saving, setSaving] = useState(false);
  const [deleteTarget, setDeleteTarget] = useState<ChuDeItem | null>(null);
  const [deleting, setDeleting] = useState(false);

  const load = useCallback(async () => {
    try {
      const res = await apiFetch<{ items: ChuDeItem[] }>("/admin/chu-de");
      setItems(res.items ?? []);
      setLoadError(null);
    } catch (err) {
      setLoadError(err instanceof ApiError ? err.message : "Không tải được danh sách Chủ đề.");
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    let active = true;
    const run = async () => {
      try {
        const res = await apiFetch<{ items: ChuDeItem[] }>("/admin/chu-de");
        if (!active) return;
        setItems(res.items ?? []);
        setLoadError(null);
      } catch (err) {
        if (!active) return;
        setLoadError(err instanceof ApiError ? err.message : "Không tải được danh sách Chủ đề.");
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
    setForm({ ten: "", slug: "", thuTu: "0" });
    setFieldErrors({});
    setFormError(null);
    setModalOpen(true);
  };

  const openEdit = (item: ChuDeItem) => {
    setEditing(item);
    setForm({ ten: item.ten, slug: item.slug, thuTu: String(item.thuTu ?? 0) });
    setFieldErrors({});
    setFormError(null);
    setModalOpen(true);
  };

  const submit = async (event: FormEvent) => {
    event.preventDefault();
    const errors: Record<string, string> = {};
    if (!form.ten.trim()) errors.ten = "Tên Chủ đề không được để trống.";
    setFieldErrors(errors);
    if (Object.keys(errors).length > 0) return;
    setSaving(true);
    setFormError(null);
    const body = { ten: form.ten.trim(), slug: form.slug.trim(), thuTu: Number(form.thuTu) || 0 };
    try {
      if (editing) {
        await apiFetch<ChuDeItem>(`/admin/chu-de/${editing.id}`, { method: "PUT", body });
      } else {
        await apiFetch<ChuDeItem>("/admin/chu-de", { method: "POST", body });
      }
      setModalOpen(false);
      toast.showToast("Đã lưu Chủ đề.");
      await load();
    } catch (err) {
      setFormError(err instanceof ApiError ? err.message : "Không thể lưu Chủ đề.");
    } finally {
      setSaving(false);
    }
  };

  const confirmDelete = async () => {
    if (!deleteTarget) return;
    setDeleting(true);
    try {
      await apiFetch<{ status: string }>(`/admin/chu-de/${deleteTarget.id}`, { method: "DELETE" });
      setDeleteTarget(null);
      toast.showToast("Đã xoá mềm Chủ đề.");
      await load();
    } catch (err) {
      toast.showToast(err instanceof ApiError ? err.message : "Không thể xoá Chủ đề.", "error");
    } finally {
      setDeleting(false);
    }
  };

  const columns: Array<DataColumn<ChuDeItem>> = [
    { key: "ten", label: "Tên", render: (row) => row.ten },
    { key: "slug", label: "Slug", render: (row) => row.slug },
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
          <h1 className={adminStyles.pageTitle}>Chủ đề</h1>
          <p className={adminStyles.pageSubtitle}>
            Quản lý Chủ đề dùng để phân loại Truyện; xoá bị chặn khi còn Truyện tham chiếu.
          </p>
        </div>
        <div className={adminStyles.actions}>
          <Button onClick={openCreate}>Thêm Chủ đề</Button>
        </div>
      </div>

      {loading ? (
        <div style={{ display: "grid", gap: "var(--space-2)" }}>
          <Skeleton height={48} />
          <Skeleton height={48} />
        </div>
      ) : loadError ? (
        <ErrorState description={loadError} onRetry={() => void load()} />
      ) : items.length === 0 ? (
        <EmptyState
          title="Chưa có Chủ đề nào"
          description="Tạo Chủ đề đầu tiên để phân loại Truyện."
          action={<Button onClick={openCreate}>Thêm Chủ đề</Button>}
        />
      ) : (
        <DataTable columns={columns} rows={items} getRowKey={(row) => row.id} caption="Danh sách Chủ đề" />
      )}

      <Modal open={modalOpen} title={editing ? "Sửa Chủ đề" : "Thêm Chủ đề"} onClose={() => setModalOpen(false)}>
        {formError ? (
          <div className={`${adminStyles.banner} ${adminStyles.conflictBanner}`} role="alert">
            {formError}
          </div>
        ) : null}
        <form onSubmit={submit} noValidate>
          <Input
            label="Tên Chủ đề"
            value={form.ten}
            error={fieldErrors.ten}
            onChange={(event) => {
              setForm((prev) => ({ ...prev, ten: event.target.value }));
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
            helper="Để trống để tự sinh từ tên Chủ đề."
            onChange={(event) => setForm((prev) => ({ ...prev, slug: event.target.value }))}
          />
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
        title="Xoá Chủ đề"
        message="Chủ đề sẽ bị xoá mềm nếu không còn Truyện tham chiếu."
        confirmLabel="Xoá Chủ đề"
        busy={deleting}
        onConfirm={() => void confirmDelete()}
        onClose={() => setDeleteTarget(null)}
      />
    </div>
  );
}
