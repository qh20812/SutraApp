"use client";

import { useParams } from "next/navigation";
import { useEffect, useState } from "react";

import TruyenEditorForm from "@/components/admin/TruyenEditorForm";
import type { ChuDeItem, TruyenDetailData } from "@/components/admin/types";
import adminStyles from "@/components/admin/admin.module.css";
import { ErrorState, Skeleton } from "@/components/ui/States";
import { ApiError, apiFetch } from "@/lib/api/client";

export default function AdminTruyenEditPage() {
  const params = useParams<{ id: string }>();
  const rawId = params?.id;
  const id = Array.isArray(rawId) ? rawId[0] : rawId;
  const isNew = id === "new";
  const [chuDes, setChuDes] = useState<ChuDeItem[]>([]);
  const [detail, setDetail] = useState<TruyenDetailData | null>(null);
  const [loading, setLoading] = useState(true);
  const [loadError, setLoadError] = useState<string | null>(null);

  useEffect(() => {
    let active = true;
    const run = async () => {
      try {
        const chuDeRes = await apiFetch<{ items: ChuDeItem[] }>("/admin/chu-de");
        let detailRes: TruyenDetailData | null = null;
        if (!isNew && id) {
          detailRes = await apiFetch<TruyenDetailData>(`/admin/truyen/${id}`);
        }
        if (!active) return;
        setChuDes(chuDeRes.items ?? []);
        setDetail(detailRes);
        setLoadError(null);
      } catch (err) {
        if (!active) return;
        setLoadError(err instanceof ApiError ? err.message : "Không tải được thông tin Truyện.");
      } finally {
        if (active) setLoading(false);
      }
    };
    void run();
    return () => {
      active = false;
    };
  }, [id, isNew]);

  return (
    <div>
      <div className={adminStyles.pageHeader}>
        <div>
          <h1 className={adminStyles.pageTitle}>{isNew ? "Thêm Truyện" : "Sửa Truyện"}</h1>
          <p className={adminStyles.pageSubtitle}>
            Form cấu trúc cho Truyện: đầu đề căn trái, Chủ đề, Nguồn/trích dẫn và các Đoạn; không có Phẩm hay Nhãn số.
          </p>
        </div>
      </div>
      {loading ? (
        <div style={{ display: "grid", gap: "var(--space-3)" }}>
          <Skeleton height={48} />
          <Skeleton height={160} />
          <Skeleton height={160} />
        </div>
      ) : loadError ? (
        <ErrorState description={loadError} onRetry={() => window.location.reload()} />
      ) : (
        <TruyenEditorForm key={detail?.id ?? "new"} initial={detail} chuDes={chuDes} />
      )}
    </div>
  );
}
