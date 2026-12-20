"use client";

import { useParams } from "next/navigation";
import { useEffect, useState } from "react";

import ThanChuEditorForm from "@/components/admin/ThanChuEditorForm";
import type { KinhOptionItem, TagItem, ThanChuDetailData } from "@/components/admin/types";
import adminStyles from "@/components/admin/admin.module.css";
import { ErrorState, Skeleton } from "@/components/ui/States";
import { ApiError, apiFetch } from "@/lib/api/client";

export default function AdminThanChuEditPage() {
  const params = useParams<{ id: string }>();
  const rawId = params?.id;
  const id = Array.isArray(rawId) ? rawId[0] : rawId;
  const isNew = id === "new";
  const [tags, setTags] = useState<TagItem[]>([]);
  const [kinhOptions, setKinhOptions] = useState<KinhOptionItem[]>([]);
  const [detail, setDetail] = useState<ThanChuDetailData | null>(null);
  const [loading, setLoading] = useState(true);
  const [loadError, setLoadError] = useState<string | null>(null);

  useEffect(() => {
    let active = true;
    const run = async () => {
      try {
        const [tagRes, kinhRes] = await Promise.all([
          apiFetch<{ items: TagItem[] }>("/admin/tag"),
          apiFetch<{ items: Array<{ id: string; ten: string; slug?: string }> }>(
            "/admin/kinh?pageSize=100"
          ),
        ]);
        let detailRes: ThanChuDetailData | null = null;
        if (!isNew && id) {
          detailRes = await apiFetch<ThanChuDetailData>(`/admin/than-chu/${id}`);
        }
        if (!active) return;
        setTags(tagRes.items ?? []);
        setKinhOptions((kinhRes.items ?? []).map((item) => ({ id: item.id, ten: item.ten, slug: item.slug })));
        setDetail(detailRes);
        setLoadError(null);
      } catch (err) {
        if (!active) return;
        setLoadError(err instanceof ApiError ? err.message : "Không tải được thông tin Thần chú.");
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
          <h1 className={adminStyles.pageTitle}>{isNew ? "Thêm Thần chú" : "Sửa Thần chú"}</h1>
          <p className={adminStyles.pageSubtitle}>
            Form cấu trúc cho Thần chú; Lời chú giữ nguyên cách xuống dòng và không có Phẩm, Đoạn hay Tiến độ đọc.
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
        <ThanChuEditorForm
          key={detail?.id ?? "new"}
          initial={detail}
          tags={tags}
          kinhOptions={kinhOptions}
        />
      )}
    </div>
  );
}
