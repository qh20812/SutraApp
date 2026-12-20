"use client";

import Link from "next/link";
import { useCallback, useEffect, useState } from "react";

import DataTable, { type DataColumn } from "@/components/admin/DataTable";
import type { ChuDeItem, TruyenListItemData } from "@/components/admin/types";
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

const TRANG_THAI_LABEL: Record<string, string> = {
  Nhap: "Nháp",
  XuatBan: "Xuất bản",
  LuuTru: "Lưu trữ",
};

const PAGE_SIZE = 20;

export default function AdminTruyenListPage() {
  const toast = useToast();
  const [chuDes, setChuDes] = useState<ChuDeItem[]>([]);
  const [items, setItems] = useState<TruyenListItemData[]>([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [q, setQ] = useState("");
  const [chuDe, setChuDe] = useState("");
  const [trangThai, setTrangThaiFilter] = useState("");
  const [loading, setLoading] = useState(true);
  const [loadError, setLoadError] = useState<string | null>(null);
  const [deleteTarget, setDeleteTarget] = useState<TruyenListItemData | null>(null);
  const [deleting, setDeleting] = useState(false);

  useEffect(() => {
    let active = true;
    void apiFetch<{ items: ChuDeItem[] }>("/admin/chu-de")
      .then((res) => {
        if (active) setChuDes(res.items ?? []);
      })
      .catch(() => {
        if (active) setChuDes([]);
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
    if (chuDe) params.set("chuDe", chuDe);
    if (trangThai) params.set("trangThai", trangThai);
    try {
      const res = await apiFetch<{ items: TruyenListItemData[]; total: number }>(
        `/admin/truyen?${params.toString()}`
      );
      setItems(res.items ?? []);
      setTotal(res.total ?? 0);
      setLoadError(null);
    } catch (err) {
      setLoadError(err instanceof ApiError ? err.message : "Không tải được danh sách Truyện.");
    } finally {
      setLoading(false);
    }
  }, [page, q, chuDe, trangThai]);

  useEffect(() => {
    let active = true;
    const run = async () => {
      const params = new URLSearchParams();
      params.set("page", String(page));
      params.set("pageSize", String(PAGE_SIZE));
      if (q.trim()) params.set("q", q.trim());
      if (chuDe) params.set("chuDe", chuDe);
      if (trangThai) params.set("trangThai", trangThai);
      try {
        const res = await apiFetch<{ items: TruyenListItemData[]; total: number }>(
          `/admin/truyen?${params.toString()}`
        );
        if (!active) return;
        setItems(res.items ?? []);
        setTotal(res.total ?? 0);
        setLoadError(null);
      } catch (err) {
        if (!active) return;
        setLoadError(err instanceof ApiError ? err.message : "Không tải được danh sách Truyện.");
      } finally {
        if (active) setLoading(false);
      }
    };
    void run();
    return () => {
      active = false;
    };
  }, [page, q, chuDe, trangThai]);

  const confirmDelete = async () => {
    if (!deleteTarget) return;
    setDeleting(true);
    try {
      await apiFetch<{ status: string }>(`/admin/truyen/${deleteTarget.id}`, { method: "DELETE" });
      setDeleteTarget(null);
      toast.showToast("Đã xoá mềm Truyện.");
      await load();
    } catch (err) {
      toast.showToast(err instanceof ApiError ? err.message : "Không thể xoá Truyện.", "error");
    } finally {
      setDeleting(false);
    }
  };

  const chuDeName = (slug: string) => chuDes.find((item) => item.slug === slug)?.ten ?? slug;

  const columns: Array<DataColumn<TruyenListItemData>> = [
    {
      key: "ten",
      label: "Tên Truyện",
      render: (row) => (
        <Link href={`/admin/truyen/${row.id}`} className={adminStyles.tableLink}>
          {row.ten}
        </Link>
      ),
    },
    {
      key: "chuDe",
      label: "Chủ đề",
      render: (row) => (row.chuDe ?? []).map(chuDeName).join(", "),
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
    { key: "soDoan", label: "Số Đoạn", render: (row) => row.soDoan },
    {
      key: "actions",
      label: "Hành động",
      render: (row) => (
        <div className={adminStyles.cellActions}>
          <Link href={`/admin/truyen/${row.id}`} className={apiButton("secondary")}>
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
          <h1 className={adminStyles.pageTitle}>Truyện</h1>
          <p className={adminStyles.pageSubtitle}>
            Quản lý Truyện gồm Chủ đề, Nguồn/trích dẫn, các Đoạn và ảnh bìa.
          </p>
        </div>
        <div className={adminStyles.actions}>
          <Link href="/admin/truyen/new" className={apiButton("primary")}>
            Thêm Truyện
          </Link>
        </div>
      </div>

      <div className={adminStyles.toolbar}>
        <Input
          label="Tìm kiếm"
          value={q}
          placeholder="Tên Truyện hoặc slug"
          onChange={(event) => {
            setPage(1);
            setQ(event.target.value);
          }}
        />
        <Select
          label="Chủ đề"
          value={chuDe}
          onChange={(event) => {
            setPage(1);
            setChuDe(event.target.value);
          }}
        >
          <option value="">Tất cả</option>
          {chuDes.map((item) => (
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
          title="Chưa có Truyện nào"
          description="Tạo Truyện đầu tiên hoặc thay đổi bộ lọc."
          action={
            <Link href="/admin/truyen/new" className={apiButton("primary")}>
              Thêm Truyện
            </Link>
          }
        />
      ) : (
        <>
          <DataTable columns={columns} rows={items} getRowKey={(row) => row.id} caption="Danh sách Truyện" />
          <Pagination page={page} totalPages={totalPages} onPageChange={setPage} />
        </>
      )}

      <ConfirmDialog
        open={deleteTarget !== null}
        title="Xoá Truyện"
        message="Truyện sẽ bị xoá mềm; dữ liệu cá nhân của Người dùng (Ưa thích, Tủ kinh, Highlight, Ghi chú) được giữ nguyên."
        confirmLabel="Xoá Truyện"
        busy={deleting}
        onConfirm={() => void confirmDelete()}
        onClose={() => setDeleteTarget(null)}
      />
    </div>
  );
}
