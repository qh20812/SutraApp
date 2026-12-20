"use client";

import Link from "next/link";
import { useCallback, useEffect, useState } from "react";

import DataTable, { type DataColumn } from "@/components/admin/DataTable";
import type { TagItem, ThanChuListItemData } from "@/components/admin/types";
import adminStyles from "@/components/admin/admin.module.css";
import Badge from "@/components/ui/Badge";
import Button from "@/components/ui/Button";
import ConfirmDialog from "@/components/ui/ConfirmDialog";
import Input from "@/components/ui/Input";
import Pagination from "@/components/ui/Pagination";
import Select from "@/components/ui/Select";
import { EmptyState, ErrorState, Skeleton } from "@/components/ui/States";
import { useToast } from "@/components/ui/Toast";
import { ApiError, apiFetch } from "@/lib/api/client";
import { apiButton } from "@/lib/ui";

const LOAI_CHU_LABEL: Record<string, string> = {
  ThanChu: "Thần chú",
  DaLaNi: "Đà-la-ni",
  ChanNgon: "Chân ngôn",
};

const TRANG_THAI_LABEL: Record<string, string> = {
  Nhap: "Nháp",
  XuatBan: "Xuất bản",
  LuuTru: "Lưu trữ",
};

const PAGE_SIZE = 20;

export default function AdminThanChuListPage() {
  const toast = useToast();
  const [tags, setTags] = useState<TagItem[]>([]);
  const [items, setItems] = useState<ThanChuListItemData[]>([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [q, setQ] = useState("");
  const [loaiChu, setLoaiChu] = useState("");
  const [tag, setTag] = useState("");
  const [trangThai, setTrangThaiFilter] = useState("");
  const [loading, setLoading] = useState(true);
  const [loadError, setLoadError] = useState<string | null>(null);
  const [deleteTarget, setDeleteTarget] = useState<ThanChuListItemData | null>(null);
  const [deleting, setDeleting] = useState(false);

  useEffect(() => {
    let active = true;
    void apiFetch<{ items: TagItem[] }>("/admin/tag")
      .then((res) => {
        if (active) setTags(res.items ?? []);
      })
      .catch(() => {
        if (active) setTags([]);
      });
    return () => {
      active = false;
    };
  }, []);

  const load = useCallback(async () => {
    const params = new URLSearchParams();
    params.set("page", String(page));
    params.set("pageSize", String(PAGE_SIZE));
    if (q.trim()) params.set("q", q.trim());
    if (loaiChu) params.set("loaiChu", loaiChu);
    if (tag) params.set("tag", tag);
    if (trangThai) params.set("trangThai", trangThai);
    try {
      const res = await apiFetch<{ items: ThanChuListItemData[]; total: number }>(
        `/admin/than-chu?${params.toString()}`
      );
      setItems(res.items ?? []);
      setTotal(res.total ?? 0);
      setLoadError(null);
    } catch (err) {
      setLoadError(err instanceof ApiError ? err.message : "Không tải được danh sách Thần chú.");
    } finally {
      setLoading(false);
    }
  }, [page, q, loaiChu, tag, trangThai]);

  useEffect(() => {
    let active = true;
    const run = async () => {
      const params = new URLSearchParams();
      params.set("page", String(page));
      params.set("pageSize", String(PAGE_SIZE));
      if (q.trim()) params.set("q", q.trim());
      if (loaiChu) params.set("loaiChu", loaiChu);
      if (tag) params.set("tag", tag);
      if (trangThai) params.set("trangThai", trangThai);
      try {
        const res = await apiFetch<{ items: ThanChuListItemData[]; total: number }>(
          `/admin/than-chu?${params.toString()}`
        );
        if (!active) return;
        setItems(res.items ?? []);
        setTotal(res.total ?? 0);
        setLoadError(null);
      } catch (err) {
        if (!active) return;
        setLoadError(err instanceof ApiError ? err.message : "Không tải được danh sách Thần chú.");
      } finally {
        if (active) setLoading(false);
      }
    };
    void run();
    return () => {
      active = false;
    };
  }, [page, q, loaiChu, tag, trangThai]);

  const confirmDelete = async () => {
    if (!deleteTarget) return;
    setDeleting(true);
    try {
      await apiFetch<{ status: string }>(`/admin/than-chu/${deleteTarget.id}`, { method: "DELETE" });
      setDeleteTarget(null);
      toast.showToast("Đã xoá mềm Thần chú.");
      await load();
    } catch (err) {
      toast.showToast(err instanceof ApiError ? err.message : "Không thể xoá Thần chú.", "error");
    } finally {
      setDeleting(false);
    }
  };

  const tagName = (id: string) => tags.find((item) => item.id === id)?.ten ?? id;

  const columns: Array<DataColumn<ThanChuListItemData>> = [
    {
      key: "ten",
      label: "Tên Thần chú",
      render: (row) => (
        <Link href={`/admin/than-chu/${row.id}`} className={adminStyles.tableLink}>
          {row.ten}
        </Link>
      ),
    },
    {
      key: "loaiChu",
      label: "Loại chú",
      render: (row) => <Badge>{LOAI_CHU_LABEL[row.loaiChu] ?? row.loaiChu}</Badge>,
    },
    { key: "soLanGoiY", label: "Số lần gợi ý", render: (row) => row.soLanGoiY },
    {
      key: "tag",
      label: "Tag",
      render: (row) => (row.tagIds ?? []).map(tagName).join(", "),
    },
    {
      key: "trangThai",
      label: "Trạng thái",
      render: (row) => (
        <Badge tone={row.trangThai === "XuatBan" ? "success" : "default"}>
          {TRANG_THAI_LABEL[row.trangThai] ?? row.trangThai}
        </Badge>
      ),
    },
    { key: "thuTu", label: "Thứ tự", render: (row) => row.thuTu },
    {
      key: "actions",
      label: "Hành động",
      render: (row) => (
        <div className={adminStyles.cellActions}>
          <Link href={`/admin/than-chu/${row.id}`} className={apiButton("secondary")}>
            Sửa
          </Link>
          <Button variant="ghost" size="small" onClick={() => setDeleteTarget(row)}>
            Xoá
          </Button>
        </div>
      ),
    },
  ];

  const totalPages = Math.max(1, Math.ceil(total / PAGE_SIZE));

  return (
    <div>
      <div className={adminStyles.pageHeader}>
        <div>
          <h1 className={adminStyles.pageTitle}>Thần chú</h1>
          <p className={adminStyles.pageSubtitle}>
            Quản lý Thần chú gồm Loại chú, Lời chú, Ý nghĩa/công dụng, Cách tụng, Số lần gợi ý, liên kết Kinh và Tag.
          </p>
        </div>
        <div className={adminStyles.actions}>
          <Link href="/admin/than-chu/new" className={apiButton("primary")}>
            Thêm Thần chú
          </Link>
        </div>
      </div>

      <div className={adminStyles.toolbar}>
        <Input
          label="Tìm kiếm"
          value={q}
          placeholder="Tên Thần chú hoặc slug"
          onChange={(event) => {
            setPage(1);
            setQ(event.target.value);
          }}
        />
        <Select
          label="Loại chú"
          value={loaiChu}
          onChange={(event) => {
            setPage(1);
            setLoaiChu(event.target.value);
          }}
        >
          <option value="">Tất cả</option>
          <option value="ThanChu">Thần chú</option>
          <option value="DaLaNi">Đà-la-ni</option>
          <option value="ChanNgon">Chân ngôn</option>
        </Select>
        <Select
          label="Tag"
          value={tag}
          onChange={(event) => {
            setPage(1);
            setTag(event.target.value);
          }}
        >
          <option value="">Tất cả</option>
          {tags.map((item) => (
            <option key={item.id} value={item.slug}>
              {item.ten}
            </option>
          ))}
        </Select>
        <Select
          label="Trạng thái"
          value={trangThai}
          onChange={(event) => {
            setPage(1);
            setTrangThaiFilter(event.target.value);
          }}
        >
          <option value="">Tất cả</option>
          <option value="Nhap">Nháp</option>
          <option value="XuatBan">Xuất bản</option>
          <option value="LuuTru">Lưu trữ</option>
        </Select>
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
          title="Chưa có Thần chú nào"
          description="Tạo Thần chú đầu tiên hoặc thay đổi bộ lọc."
          action={
            <Link href="/admin/than-chu/new" className={apiButton("primary")}>
              Thêm Thần chú
            </Link>
          }
        />
      ) : (
        <>
          <DataTable columns={columns} rows={items} getRowKey={(row) => row.id} caption="Danh sách Thần chú" />
          <Pagination page={page} totalPages={totalPages} onPageChange={setPage} />
        </>
      )}

      <ConfirmDialog
        open={deleteTarget !== null}
        title="Xoá Thần chú"
        message="Thần chú sẽ bị xoá mềm; dữ liệu cá nhân của Người dùng (Ưa thích, Tủ kinh, Lịch tụng) được giữ nguyên."
        confirmLabel="Xoá Thần chú"
        busy={deleting}
        onConfirm={() => void confirmDelete()}
        onClose={() => setDeleteTarget(null)}
      />
    </div>
  );
}
