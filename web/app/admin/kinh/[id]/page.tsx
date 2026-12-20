"use client";

import { useParams } from "next/navigation";
import { useEffect, useState } from "react";

import KinhEditorForm from "@/components/admin/KinhEditorForm";
import type { BoItem, KinhDetailData } from "@/components/admin/types";
import adminStyles from "@/components/admin/admin.module.css";
import { ErrorState, Skeleton } from "@/components/ui/States";
import { ApiError, apiFetch } from "@/lib/api/client";

export default function AdminKinhEditPage() {
  const params = useParams<{ id: string }>();
  const rawId = params?.id;
  const id = Array.isArray(rawId) ? rawId[0] : rawId;
  const isNew = id === "new";
  const [bos, setBos] = useState<BoItem[]>([]);
  const [detail, setDetail] = useState<KinhDetailData | null>(null);
  const [loading, setLoading] = useState(true);
  const [loadError, setLoadError] = useState<string | null>(null);

  useEffect(() => {
    let active = true;
    const load = async () => {
      try {
        const bosRes = await apiFetch<{ items: BoItem[] }>("/admin/bo");
        let detailRes: KinhDetailData | null = null;
        if (!isNew && id) {
          detailRes = await apiFetch<KinhDetailData>(`/admin/kinh/${id}`);
        }
        if (!active) return;
        setBos(bosRes.items ?? []);
        setDetail(detailRes);
        setLoadError(null);
      } catch (err) {
        if (!active) return;
        setLoadError(err instanceof ApiError ? err.message : "Không tải được thông tin Kinh.");
      } finally {
        if (active) setLoading(false);
      }
    };
    void load();
    return () => {
      active = false;
    };
  }, [id, isNew]);

  return (
    <div>
      <div className={adminStyles.pageHeader}>
        <div>
          <h1 className={adminStyles.pageTitle}>{isNew ? "Thêm Kinh" : "Sửa Kinh"}</h1>
          <p className={adminStyles.pageSubtitle}>
            Form cấu trúc theo mẫu trình bày của Bộ; đầu đề và định dạng do hệ thống kiểm soát.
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
        <KinhEditorForm key={detail?.id ?? "new"} initial={detail} bos={bos} />
      )}
    </div>
  );
}
