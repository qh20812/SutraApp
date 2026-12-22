"use client";

import { useCallback, useEffect, useState, type ChangeEvent } from "react";

import DataTable, { type DataColumn } from "@/components/admin/DataTable";
import adminStyles from "@/components/admin/admin.module.css";
import Badge from "@/components/ui/Badge";
import Button from "@/components/ui/Button";
import Input from "@/components/ui/Input";
import Modal from "@/components/ui/Modal";
import Pagination from "@/components/ui/Pagination";
import Select from "@/components/ui/Select";
import { EmptyState, ErrorState, Skeleton } from "@/components/ui/States";
import { useToast } from "@/components/ui/Toast";
import { ApiError, apiFetch } from "@/lib/api/client";
import { formatDateVi } from "@/lib/format";

import styles from "./AdminUsers.module.css";

interface UserItem {
  id: string;
  email: string;
  vaiTro: string;
  biKhoa: boolean;
  emailDaXacMinh?: boolean;
  tenHienThi?: string;
  anhDaiDien?: string | null;
  muiGio?: string;
  createdAt: string;
  updatedAt?: string;
}

interface UserListResponse {
  items: UserItem[];
  total: number;
  page: number;
  pageSize: number;
}

type ModalKind = "lock" | "unlock" | "role";

interface ModalState {
  kind: ModalKind;
  user: UserItem;
}

const ROLE_LABEL: Record<string, string> = {
  admin: "Admin",
  user: "Người dùng",
};

function LoadErrorText(err: unknown, fallback: string): string {
  return err instanceof ApiError ? err.message : fallback;
}

export default function AdminUsers() {
  const toast = useToast();
  const [items, setItems] = useState<UserItem[]>([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [pageSize] = useState(20);
  const [q, setQ] = useState("");
  const [vaiTro, setVaiTro] = useState("");
  const [trangThai, setTrangThai] = useState("");
  const [loading, setLoading] = useState(true);
  const [loadError, setLoadError] = useState<string | null>(null);

  const [modal, setModal] = useState<ModalState | null>(null);
  const [roleValue, setRoleValue] = useState("user");
  const [modalError, setModalError] = useState<string | null>(null);
  const [saving, setSaving] = useState(false);

  const load = useCallback(async () => {
    const params = new URLSearchParams();
    params.set("page", String(page));
    params.set("pageSize", String(pageSize));
    if (q.trim()) params.set("q", q.trim());
    if (vaiTro) params.set("vaiTro", vaiTro);
    if (trangThai) params.set("biKhoa", trangThai);
    try {
      const res = await apiFetch<UserListResponse>(`/admin/nguoi-dung?${params.toString()}`);
      setItems(res.items ?? []);
      setTotal(res.total ?? 0);
      setLoadError(null);
    } catch (err) {
      setLoadError(LoadErrorText(err, "Không tải được danh sách Người dùng."));
    } finally {
      setLoading(false);
    }
  }, [page, pageSize, q, vaiTro, trangThai]);

  useEffect(() => {
    let active = true;
    const run = async () => {
      const params = new URLSearchParams();
      params.set("page", String(page));
      params.set("pageSize", String(pageSize));
      if (q.trim()) params.set("q", q.trim());
      if (vaiTro) params.set("vaiTro", vaiTro);
      if (trangThai) params.set("biKhoa", trangThai);
      try {
        const res = await apiFetch<UserListResponse>(`/admin/nguoi-dung?${params.toString()}`);
        if (!active) return;
        setItems(res.items ?? []);
        setTotal(res.total ?? 0);
        setLoadError(null);
      } catch (err) {
        if (!active) return;
        setLoadError(LoadErrorText(err, "Không tải được danh sách Người dùng."));
      } finally {
        if (active) setLoading(false);
      }
    };
    void run();
    return () => {
      active = false;
    };
  }, [page, pageSize, q, vaiTro, trangThai]);

  const openLockModal = (user: UserItem) => {
    setModal({ kind: user.biKhoa ? "unlock" : "lock", user });
    setModalError(null);
  };

  const openRoleModal = (user: UserItem) => {
    setModal({ kind: "role", user });
    setRoleValue(user.vaiTro === "admin" ? "admin" : "user");
    setModalError(null);
  };

  const closeModal = () => {
    if (saving) return;
    setModal(null);
    setModalError(null);
  };

  const confirmLock = async () => {
    if (!modal || modal.kind === "role") return;
    const nextLocked = modal.kind === "lock";
    setSaving(true);
    setModalError(null);
    try {
      await apiFetch<UserItem>(`/admin/nguoi-dung/${modal.user.id}/khoa`, {
        method: "PATCH",
        body: { biKhoa: nextLocked },
      });
      setModal(null);
      toast.showToast(nextLocked ? "Đã khoá Người dùng." : "Đã mở khoá Người dùng.");
      await load();
    } catch (err) {
      setModalError(LoadErrorText(err, "Không thể cập nhật trạng thái Người dùng."));
    } finally {
      setSaving(false);
    }
  };

  const confirmRole = async () => {
    if (!modal || modal.kind !== "role") return;
    setSaving(true);
    setModalError(null);
    try {
      await apiFetch<UserItem>(`/admin/nguoi-dung/${modal.user.id}/vai-tro`, {
        method: "PATCH",
        body: { vaiTro: roleValue },
      });
      setModal(null);
      toast.showToast("Đã đổi vai trò Người dùng.");
      await load();
    } catch (err) {
      setModalError(LoadErrorText(err, "Không thể đổi vai trò Người dùng."));
    } finally {
      setSaving(false);
    }
  };

  const resetFilters = () => {
    setPage(1);
    setQ("");
    setVaiTro("");
    setTrangThai("");
  };

  const columns: Array<DataColumn<UserItem>> = [
    {
      key: "email",
      label: "Email",
      render: (row) => <span className={styles.emailCell}>{row.email}</span>,
    },
    {
      key: "tenHienThi",
      label: "Tên hiển thị",
      render: (row) => row.tenHienThi?.trim() || "Chưa đặt",
    },
    {
      key: "vaiTro",
      label: "Vai trò",
      render: (row) => <Badge>{ROLE_LABEL[row.vaiTro] ?? row.vaiTro}</Badge>,
    },
    {
      key: "trangThai",
      label: "Trạng thái",
      render: (row) => (
        <Badge tone={row.biKhoa ? "danger" : "success"}>
          {row.biKhoa ? "Bị khoá" : "Đang hoạt động"}
        </Badge>
      ),
    },
    {
      key: "createdAt",
      label: "Ngày tham gia",
      render: (row) => formatDateVi(row.createdAt) || "Không rõ",
    },
    {
      key: "actions",
      label: "Hành động",
      render: (row) => (
        <div className={adminStyles.cellActions}>
          <Button variant="ghost" size="small" onClick={() => openLockModal(row)}>
            {row.biKhoa ? "Mở khoá" : "Khoá"}
          </Button>
          <Button variant="ghost" size="small" onClick={() => openRoleModal(row)}>
            Đổi vai trò
          </Button>
        </div>
      ),
    },
  ];

  const totalPages = Math.max(1, Math.ceil(total / pageSize));
  const hasFilters = Boolean(q.trim() || vaiTro || trangThai);

  return (
    <div>
      <div className={adminStyles.pageHeader}>
        <div>
          <h1 className={adminStyles.pageTitle}>Người dùng</h1>
          <p className={adminStyles.pageSubtitle}>
            Xem danh sách tài khoản, khoá hoặc mở khoá và đổi vai trò Người dùng. Tài khoản không bị xoá cứng.
          </p>
        </div>
      </div>

      <div className={adminStyles.toolbar}>
        <Input
          label="Tìm kiếm"
          value={q}
          placeholder="Email hoặc tên hiển thị"
          onChange={(event: ChangeEvent<HTMLInputElement>) => {
            setPage(1);
            setQ(event.target.value);
          }}
        />
        <Select
          label="Vai trò"
          value={vaiTro}
          onChange={(event) => {
            setPage(1);
            setVaiTro(event.target.value);
          }}
        >
          <option value="">Tất cả</option>
          <option value="admin">Admin</option>
          <option value="user">Người dùng</option>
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
          <option value="false">Đang hoạt động</option>
          <option value="true">Bị khoá</option>
        </Select>
      </div>

      {loading ? (
        <div className={styles.skeletonStack}>
          <Skeleton height={48} />
          <Skeleton height={48} />
          <Skeleton height={48} />
        </div>
      ) : loadError ? (
        <ErrorState
          title="Không tải được Người dùng"
          description={loadError}
          onRetry={() => void load()}
        />
      ) : items.length === 0 ? (
        <EmptyState
          title="Không có Người dùng phù hợp"
          description={
            hasFilters
              ? "Thử từ khoá khác hoặc xoá bộ lọc để xem toàn bộ Người dùng."
              : "Người dùng sẽ xuất hiện ở đây sau khi tạo tài khoản."
          }
          action={
            hasFilters ? (
              <Button variant="secondary" onClick={resetFilters}>
                Xoá bộ lọc
              </Button>
            ) : undefined
          }
        />
      ) : (
        <>
          <DataTable columns={columns} rows={items} getRowKey={(row) => row.id} caption="Danh sách Người dùng" />
          <Pagination page={page} totalPages={totalPages} onPageChange={setPage} />
        </>
      )}

      <Modal
        open={modal !== null}
        title={
          modal?.kind === "lock"
            ? "Khoá Người dùng"
            : modal?.kind === "unlock"
              ? "Mở khoá Người dùng"
              : "Đổi vai trò"
        }
        onClose={closeModal}
        footer={
          <>
            <Button variant="secondary" onClick={closeModal} disabled={saving}>
              Huỷ
            </Button>
            {modal?.kind === "role" ? (
              <Button variant="primary" onClick={() => void confirmRole()} disabled={saving}>
                {saving ? "Đang lưu..." : "Lưu vai trò"}
              </Button>
            ) : (
              <Button
                variant={modal?.kind === "lock" ? "danger" : "primary"}
                onClick={() => void confirmLock()}
                disabled={saving}
              >
                {saving
                  ? "Đang xử lý..."
                  : modal?.kind === "lock"
                    ? "Khoá Người dùng"
                    : "Mở khoá Người dùng"}
              </Button>
            )}
          </>
        }
      >
        {modal?.kind === "lock" ? (
          <div className={styles.modalBody}>
            <p>
              Người dùng <strong>{modal.user.email}</strong> sẽ bị đăng xuất khỏi mọi phiên và không
              đăng nhập được cho đến khi mở khoá.
            </p>
            <p className={styles.modalNote}>Dữ liệu cá nhân của Người dùng vẫn được giữ nguyên.</p>
          </div>
        ) : null}
        {modal?.kind === "unlock" ? (
          <div className={styles.modalBody}>
            <p>
              Người dùng <strong>{modal.user.email}</strong> sẽ có thể đăng nhập lại.
            </p>
            <p className={styles.modalNote}>
              Các phiên cũ đã bị thu hồi không tự khôi phục; Người dùng cần đăng nhập lại.
            </p>
          </div>
        ) : null}
        {modal?.kind === "role" ? (
          <div className={styles.modalBody}>
            <p>
              Tài khoản: <strong>{modal.user.email}</strong>
            </p>
            <Select
              label="Vai trò"
              value={roleValue}
              onChange={(event) => setRoleValue(event.target.value)}
            >
              <option value="user">Người dùng</option>
              <option value="admin">Admin</option>
            </Select>
            <p className={styles.modalNote}>
              {roleValue === "admin"
                ? "Admin có thể quản trị nội dung và Người dùng."
                : "Người dùng không truy cập được khu vực quản trị."}
            </p>
            <p className={styles.modalNote}>Admin cuối cùng không thể bị hạ quyền hoặc khoá.</p>
          </div>
        ) : null}
        {modalError ? (
          <p className={styles.modalError} role="alert" data-testid="user-modal-error">
            {modalError}
          </p>
        ) : null}
      </Modal>
    </div>
  );
}
