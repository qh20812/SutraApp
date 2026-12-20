"use client";

import { useCallback, useEffect, useState, type FormEvent } from "react";

import TreeEditor from "@/components/admin/TreeEditor";
import type { BoItem, NhomKinhItem } from "@/components/admin/types";
import adminStyles from "@/components/admin/admin.module.css";
import Button from "@/components/ui/Button";
import ConfirmDialog from "@/components/ui/ConfirmDialog";
import Input from "@/components/ui/Input";
import Modal from "@/components/ui/Modal";
import Select from "@/components/ui/Select";
import { EmptyState, ErrorState, Skeleton } from "@/components/ui/States";
import { useToast } from "@/components/ui/Toast";
import { ApiError, apiFetch } from "@/lib/api/client";

interface NhomForm {
  boId: string;
  chaId: string;
  ten: string;
  slug: string;
  thuTu: string;
}

function flattenNodes(nodes: NhomKinhItem[], depth = 0): Array<{ id: string; label: string }> {
  const out: Array<{ id: string; label: string }> = [];
  for (const node of nodes) {
    out.push({ id: node.id, label: `${"– ".repeat(depth)}${node.ten}` });
    if (node.children?.length) out.push(...flattenNodes(node.children, depth + 1));
  }
  return out;
}

function findSiblings(nodes: NhomKinhItem[], parentId: string): NhomKinhItem[] {
  if (!parentId) return nodes;
  for (const node of nodes) {
    if (node.id === parentId) return node.children ?? [];
    const found = findSiblings(node.children ?? [], parentId);
    if (found.length > 0) return found;
  }
  return [];
}

export default function AdminNhomKinhPage() {
  const toast = useToast();
  const [bos, setBos] = useState<BoItem[]>([]);
  const [boId, setBoId] = useState("");
  const [nodes, setNodes] = useState<NhomKinhItem[]>([]);
  const [loadingBos, setLoadingBos] = useState(true);
  const [loadingTree, setLoadingTree] = useState(false);
  const [loadError, setLoadError] = useState<string | null>(null);
  const [modalOpen, setModalOpen] = useState(false);
  const [editing, setEditing] = useState<NhomKinhItem | null>(null);
  const [form, setForm] = useState<NhomForm>({ boId: "", chaId: "", ten: "", slug: "", thuTu: "0" });
  const [fieldErrors, setFieldErrors] = useState<Record<string, string>>({});
  const [formError, setFormError] = useState<string | null>(null);
  const [saving, setSaving] = useState(false);
  const [deleteTarget, setDeleteTarget] = useState<NhomKinhItem | null>(null);
  const [deleting, setDeleting] = useState(false);

  useEffect(() => {
    let active = true;
    const run = async () => {
      try {
        const res = await apiFetch<{ items: BoItem[] }>("/admin/bo");
        if (!active) return;
        const eligible = (res.items ?? []).filter((bo) => bo.mauTrinhBay === "NamTongKinhRoi");
        setBos(eligible);
        setLoadError(null);
        setBoId((prev) => (prev && eligible.some((b) => b.id === prev) ? prev : (eligible[0]?.id ?? "")));
      } catch (err) {
        if (!active) return;
        setLoadError(err instanceof ApiError ? err.message : "Không tải được danh sách Bộ.");
      } finally {
        if (active) setLoadingBos(false);
      }
    };
    void run();
    return () => {
      active = false;
    };
  }, []);

  const loadTree = useCallback(async (targetBoId: string) => {
    if (!targetBoId) {
      setNodes([]);
      return;
    }
    try {
      const res = await apiFetch<{ items: NhomKinhItem[] }>(`/admin/nhom-kinh?boId=${encodeURIComponent(targetBoId)}`);
      setNodes(res.items ?? []);
      setLoadError(null);
    } catch (err) {
      setLoadError(err instanceof ApiError ? err.message : "Không tải được cây Nhóm kinh.");
    } finally {
      setLoadingTree(false);
    }
  }, []);

  useEffect(() => {
    if (!boId) return;
    let active = true;
    const run = async () => {
      try {
        const res = await apiFetch<{ items: NhomKinhItem[] }>(`/admin/nhom-kinh?boId=${encodeURIComponent(boId)}`);
        if (!active) return;
        setNodes(res.items ?? []);
        setLoadError(null);
      } catch (err) {
        if (!active) return;
        setLoadError(err instanceof ApiError ? err.message : "Không tải được cây Nhóm kinh.");
      } finally {
        if (active) setLoadingTree(false);
      }
    };
    void run();
    return () => {
      active = false;
    };
  }, [boId]);

  const openCreate = (parent?: NhomKinhItem) => {
    setEditing(null);
    setForm({
      boId: parent?.boId ?? boId,
      chaId: parent?.id ?? "",
      ten: "",
      slug: "",
      thuTu: "0",
    });
    setFieldErrors({});
    setFormError(null);
    setModalOpen(true);
  };

  const openEdit = (node: NhomKinhItem) => {
    setEditing(node);
    setForm({
      boId: node.boId,
      chaId: node.chaId ?? "",
      ten: node.ten,
      slug: node.slug,
      thuTu: String(node.thuTu ?? 0),
    });
    setFieldErrors({});
    setFormError(null);
    setModalOpen(true);
  };

  const submit = async (event: FormEvent) => {
    event.preventDefault();
    const errors: Record<string, string> = {};
    if (!form.ten.trim()) errors.ten = "Tên Nhóm kinh không được để trống.";
    setFieldErrors(errors);
    if (Object.keys(errors).length > 0) return;
    setSaving(true);
    setFormError(null);
    const body = {
      boId: form.boId,
      chaId: form.chaId || null,
      ten: form.ten.trim(),
      slug: form.slug.trim(),
      thuTu: Number(form.thuTu) || 0,
    };
    try {
      if (editing) {
        await apiFetch<NhomKinhItem>(`/admin/nhom-kinh/${editing.id}`, { method: "PUT", body });
      } else {
        await apiFetch<NhomKinhItem>("/admin/nhom-kinh", { method: "POST", body });
      }
      setModalOpen(false);
      toast.showToast("Đã lưu Nhóm kinh.");
      await loadTree(form.boId);
    } catch (err) {
      setFormError(err instanceof ApiError ? err.message : "Không thể lưu Nhóm kinh.");
    } finally {
      setSaving(false);
    }
  };

  const confirmDelete = async () => {
    if (!deleteTarget) return;
    setDeleting(true);
    try {
      await apiFetch<{ status: string }>(`/admin/nhom-kinh/${deleteTarget.id}`, { method: "DELETE" });
      setDeleteTarget(null);
      toast.showToast("Đã xoá mềm Nhóm kinh.");
      await loadTree(boId);
    } catch (err) {
      toast.showToast(err instanceof ApiError ? err.message : "Không thể xoá Nhóm kinh.", "error");
    } finally {
      setDeleting(false);
    }
  };

  const moveNode = async (node: NhomKinhItem, direction: "up" | "down") => {
    const siblings = findSiblings(nodes, node.chaId ?? "").slice().sort((a, b) => a.thuTu - b.thuTu || a.id.localeCompare(b.id));
    const index = siblings.findIndex((item) => item.id === node.id);
    const swapIndex = direction === "up" ? index - 1 : index + 1;
    if (index < 0 || swapIndex < 0 || swapIndex >= siblings.length) return;
    const other = siblings[swapIndex];
    try {
      await apiFetch(`/admin/nhom-kinh/${node.id}`, {
        method: "PUT",
        body: { boId: node.boId, chaId: node.chaId ?? null, ten: node.ten, slug: node.slug, thuTu: other.thuTu },
      });
      await apiFetch(`/admin/nhom-kinh/${other.id}`, {
        method: "PUT",
        body: { boId: other.boId, chaId: other.chaId ?? null, ten: other.ten, slug: other.slug, thuTu: node.thuTu },
      });
      await loadTree(boId);
    } catch (err) {
      toast.showToast(err instanceof ApiError ? err.message : "Không thể đổi thứ tự Nhóm kinh.", "error");
    }
  };

  if (loadingBos) {
    return (
      <div>
        <h1 className={adminStyles.pageTitle}>Nhóm kinh</h1>
        <Skeleton height={48} />
      </div>
    );
  }

  return (
    <div>
      <div className={adminStyles.pageHeader}>
        <div>
          <h1 className={adminStyles.pageTitle}>Nhóm kinh</h1>
          <p className={adminStyles.pageSubtitle}>
            Quản lý cây Nhóm kinh cho các Bộ Nam tông — Kinh rời.
          </p>
        </div>
        <div className={adminStyles.actions}>
          <Button onClick={() => openCreate()} disabled={bos.length === 0}>
            Thêm Nhóm kinh
          </Button>
        </div>
      </div>

      {bos.length === 0 ? (
        <EmptyState
          title="Chưa có Bộ Nam tông — Kinh rời"
          description="Tạo Bộ với Hệ phái Nam tông và mẫu Nam tông — Kinh rời trước khi thêm Nhóm kinh."
        />
      ) : (
        <>
          <div className={adminStyles.toolbar}>
            <Select label="Bộ" value={boId} onChange={(event) => setBoId(event.target.value)}>
              {bos.map((bo) => (
                <option key={bo.id} value={bo.id}>
                  {bo.ten}
                </option>
              ))}
            </Select>
          </div>
          {loadError ? (
            <ErrorState description={loadError} onRetry={() => void loadTree(boId)} />
          ) : loadingTree ? (
            <Skeleton height={64} />
          ) : (
            <TreeEditor
              nodes={nodes}
              onAddChild={openCreate}
              onEdit={openEdit}
              onDelete={setDeleteTarget}
              onMove={(node, direction) => void moveNode(node, direction)}
            />
          )}
        </>
      )}

      <Modal
        open={modalOpen}
        title={editing ? "Sửa Nhóm kinh" : "Thêm Nhóm kinh"}
        onClose={() => setModalOpen(false)}
      >
        {formError ? (
          <div className={`${adminStyles.banner} ${adminStyles.conflictBanner}`} role="alert">
            {formError}
          </div>
        ) : null}
        <form onSubmit={submit} noValidate>
          <Select label="Bộ" value={form.boId} onChange={(event) => setForm((prev) => ({ ...prev, boId: event.target.value }))}>
            {bos.map((bo) => (
              <option key={bo.id} value={bo.id}>
                {bo.ten}
              </option>
            ))}
          </Select>
          <Select
            label="Nhóm kinh cha"
            value={form.chaId}
            onChange={(event) => setForm((prev) => ({ ...prev, chaId: event.target.value }))}
          >
            <option value="">Trực tiếp dưới Bộ</option>
            {flattenNodes(nodes)
              .filter((node) => node.id !== editing?.id)
              .map((node) => (
                <option key={node.id} value={node.id}>
                  {node.label}
                </option>
              ))}
          </Select>
          <Input
            label="Tên Nhóm kinh"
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
          <Input label="Slug" value={form.slug} helper="Để trống để tự sinh." onChange={(event) => setForm((prev) => ({ ...prev, slug: event.target.value }))} />
          <Input label="Thứ tự" type="number" value={form.thuTu} onChange={(event) => setForm((prev) => ({ ...prev, thuTu: event.target.value }))} />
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
        title="Xoá Nhóm kinh"
        message="Nhóm kinh sẽ bị xoá mềm nếu không còn nhóm con hoặc Kinh tham chiếu."
        confirmLabel="Xoá Nhóm kinh"
        busy={deleting}
        onConfirm={() => void confirmDelete()}
        onClose={() => setDeleteTarget(null)}
      />
    </div>
  );
}
