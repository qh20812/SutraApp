"use client";

import Link from "next/link";
import { useCallback, useEffect, useState } from "react";

import DataTable, { type DataColumn } from "@/components/admin/DataTable";
import type { BoItem, KinhListItemData } from "@/components/admin/types";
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

export default function AdminKinhListPage() {
  const toast = useToast();
  const [bos, setBos] = useState<BoItem[]>([]);
  const [items, setItems] = useState<KinhListItemData[]>([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [pageSize] = useState(20);
  const [q, setQ] = useState("");
  const [hePhai, setHePhai] = useState("");
  const [bo, setBo] = useState("");
  const [trangThai, setTrangThai] = useState("");
  const [loading, setLoading] = useState(true);
  const [loadError, setLoadError] = useState<string | null>(null);
  const [deleteTarget, setDeleteTarget] = useState<KinhListItemData | null>(null);
  const [deleting, setDeleting] = useState(false);

  useEffect(() => {
    void apiFetch<{ items: BoItem[] }>("/admin/bo")
      .then((res) => setBos(res.items ?? []))
      .catch(() => setBos([]));
  }, []);

  const load = useCallback(async () => {
    const params = new URLSearchParams();
    params.set("page", String(page));
    params.set("pageSize", String(pageSize));
    if (q.trim()) params.set("q", q.trim());
    if (hePhai) params.set("hePhai", hePhai);
    if (bo) params.set("bo", bo);
    if (trangThai) params.set("trangThai", trangThai);
    try {
      const res = await apiFetch<{ items: KinhListItemData[]; total: number }>(`/admin/kinh?${params.toString()}`);
      setItems(res.items ?? []);
      setTotal(res.total ?? 0);
      setLoadError(null);
    } catch (err) {
      setLoadError(err instanceof ApiError ? err.message : "Không tải được danh sách Kinh.");
    } finally {
      setLoading(false);
    }
  }, [page, pageSize, q, hePhai, bo, trangThai]);

  useEffect(() => {
    let active = true;
    const run = async () => {
      const params = new URLSearchParams();
      params.set("page", String(page));
      params.set("pageSize", String(pageSize));
      if (q.trim()) params.set("q", q.trim());
      if (hePhai) params.set("hePhai", hePhai);
      if (bo) params.set("bo", bo);
      if (trangThai) params.set("trangThai", trangThai);
      try {
        const res = await apiFetch<{ items: KinhListItemData[]; total: number }>(`/admin/kinh?${params.toString()}`);
        if (!active) return;
        setItems(res.items ?? []);
        setTotal(res.total ?? 0);
        setLoadError(null);
      } catch (err) {
        if (!active) return;
        setLoadError(err instanceof ApiError ? err.message : "Không tải được danh sách Kinh.");
      } finally {
        if (active) setLoading(false);
      }
    };
    void run();
    return () => {
      active = false;
    };
  }, [page, pageSize, q, hePhai, bo, trangThai]);

  const confirmDelete = async () => {
    if (!deleteTarget) return;
    setDeleting(true);
    try {
      await apiFetch<{ status: string }>(`/admin/kinh/${deleteTarget.id}`, { method: "DELETE" });
      setDeleteTarget(null);
      toast.showToast("Đã xoá mềm Kinh.");
      await load();
    } catch (err) {
      toast.showToast(err instanceof ApiError ? err.message : "Không thể xoá Kinh.", "error");
    } finally {
      setDeleting(false);
    }
  };

  const columns: Array<DataColumn<KinhListItemData>> = [
    {
      key: "ten",
      label: "Tên Kinh",
      render: (row) => (
        <Link href={`/admin/kinh/${row.id}`} className={adminStyles.tableLink}>
          {row.ten}
        </Link>
      ),
    },
    { key: "bo", label: "Bộ", render: (row) => row.boTen },
    { key: "mau", label: "Mẫu trình bày", render: (row) => row.mauTrinhBay },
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
    { key: "soMucCon", label: "Số mục con", render: (row) => row.soMucCon },
    {
      key: "actions",
      label: "Hành động",
      render: (row) => (
        <div className={adminStyles.cellActions}>
          <Link href={`/admin/kinh/${row.id}`} className={apiButton("secondary")}>
            Sửa
          </Link>
          <Button variant="ghost" size="small" onClick={() => setDeleteTarget(row)}>
            Xoá
          </Button>
        </div>
      ),
    },
  ];

  const totalPages = Math.max(1, Math.ceil(total / pageSize));
  const showEmpty = !loading && !loadError && items.length === 0;

  return (
    <div>
      <div className={adminStyles.pageHeader}>
        <div>
          <h1 className={adminStyles.pageTitle}>Kinh</h1>
          <p className={adminStyles.pageSubtitle}>Quản lý Kinh theo ba mẫu trình bày và Phẩm/Tụng phẩm/Toàn văn.</p>
        </div>
        <div className={adminStyles.actions}>
          <Link href="/admin/kinh/new" className={apiButton("primary")}>
            Thêm Kinh
          </Link>
        </div>
      </div>

      <div className={adminStyles.toolbar}>
        <Input
          label="Tìm kiếm"
          value={q}
          placeholder="Tên Kinh hoặc slug"
          onChange={(event) => {
            setPage(1);
            setQ(event.target.value);
          }}
        />
        <Select
          label="Hệ phái"
          value={hePhai}
          onChange={(event) => {
            setPage(1);
            setHePhai(event.target.value);
          }}
        >
          <option value="">Tất cả</option>
          <option value="DaiThua">Đại thừa</option>
          <option value="NamTong">Nam tông</option>
        </Select>
        <Select
          label="Bộ"
          value={bo}
          onChange={(event) => {
            setPage(1);
            setBo(event.target.value);
          }}
        >
          <option value="">Tất cả</option>
          {bos.map((item) => (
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
            setTrangThai(event.target.value);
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
      ) : showEmpty ? (
        <EmptyState
          title="Chưa có Kinh nào"
          description="Tạo Kinh đầu tiên hoặc thay đổi bộ lọc."
          action={
            <Link href="/admin/kinh/new" className={apiButton("primary")}>
              Thêm Kinh
            </Link>
          }
        />
      ) : (
        <>
          <DataTable columns={columns} rows={items} getRowKey={(row) => row.id} caption="Danh sách Kinh" />
          <Pagination page={page} totalPages={totalPages} onPageChange={setPage} />
        </>
      )}

      <ConfirmDialog
        open={deleteTarget !== null}
        title="Xoá Kinh"
        message="Kinh sẽ bị xoá mềm; dữ liệu cá nhân của Người dùng (Ưa thích, Tủ kinh, Tiến độ đọc, Highlight, Ghi chú) được giữ nguyên."
        confirmLabel="Xoá Kinh"
        busy={deleting}
        onConfirm={() => void confirmDelete()}
        onClose={() => setDeleteTarget(null)}
      />
    </div>
  );
}
