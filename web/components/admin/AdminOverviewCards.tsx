"use client";

import Link from "next/link";
import { useCallback, useEffect, useState } from "react";

import adminStyles from "@/components/admin/admin.module.css";
import { ErrorState, Skeleton } from "@/components/ui/States";
import { ApiError, apiFetch } from "@/lib/api/client";
import { formatNumberVi } from "@/lib/format";
import { apiButton } from "@/lib/ui";

import styles from "./AdminOverviewCards.module.css";

interface ContentCounts {
  tong: number;
  nhap: number;
  xuatBan: number;
  luuTru: number;
}

interface UserCounts {
  tong: number;
  dangHoatDong: number;
  biKhoa: number;
}

interface Overview {
  kinh: ContentCounts;
  truyen: ContentCounts;
  thanChu: ContentCounts;
  nguoiDung: UserCounts;
}

interface ContentMetric {
  key: string;
  title: string;
  listHref: string;
  counts: ContentCounts;
}

export default function AdminOverviewCards() {
  const [data, setData] = useState<Overview | null>(null);
  const [loading, setLoading] = useState(true);
  const [loadError, setLoadError] = useState<string | null>(null);

  const fetchOverview = useCallback(async () => {
    try {
      const res = await apiFetch<Overview>("/admin/tong-quan");
      setData(res);
      setLoadError(null);
    } catch (err) {
      setLoadError(err instanceof ApiError ? err.message : "Không tải được số liệu Tổng quan.");
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    let active = true;
    const run = async () => {
      try {
        const res = await apiFetch<Overview>("/admin/tong-quan");
        if (!active) return;
        setData(res);
        setLoadError(null);
      } catch (err) {
        if (!active) return;
        setLoadError(err instanceof ApiError ? err.message : "Không tải được số liệu Tổng quan.");
      } finally {
        if (active) setLoading(false);
      }
    };
    void run();
    return () => {
      active = false;
    };
  }, []);

  const retry = () => {
    setLoading(true);
    void fetchOverview();
  };

  const metrics: ContentMetric[] = data
    ? [
        { key: "kinh", title: "Kinh", listHref: "/admin/kinh", counts: data.kinh },
        { key: "truyen", title: "Truyện", listHref: "/admin/truyen", counts: data.truyen },
        { key: "than-chu", title: "Thần chú", listHref: "/admin/than-chu", counts: data.thanChu },
      ]
    : [];

  return (
    <div>
      <div className={adminStyles.pageHeader}>
        <div>
          <h1 className={adminStyles.pageTitle}>Tổng quan</h1>
          <p className={adminStyles.pageSubtitle}>
            Số liệu Kinh, Truyện, Thần chú theo trạng thái và Người dùng đang hoạt động hoặc bị khoá.
          </p>
        </div>
      </div>

      {loading ? (
        <div className={styles.metrics} aria-hidden="true">
          {[0, 1, 2, 3].map((item) => (
            <div key={item} className={styles.metric}>
              <Skeleton width="40%" height={18} />
              <Skeleton width="70%" height={40} />
              <Skeleton width="90%" height={16} />
              <Skeleton width="80%" height={16} />
            </div>
          ))}
        </div>
      ) : loadError || !data ? (
        <ErrorState
          title="Không tải được Tổng quan"
          description={loadError ?? "Không tải được số liệu Tổng quan."}
          onRetry={retry}
        />
      ) : (
        <>
          <section className={styles.metrics} aria-label="Số liệu tổng quan">
            {metrics.map((metric) => (
              <article key={metric.key} className={styles.metric} data-testid={`overview-${metric.key}`}>
                <h2 className={styles.metricTitle}>{metric.title}</h2>
                <Link href={metric.listHref} className={styles.totalLink}>
                  <span className={styles.totalLabel}>Tổng:</span>{" "}
                  <span className={styles.totalValue}>{formatNumberVi(metric.counts.tong)}</span>
                </Link>
                <div className={styles.breakdown}>
                  <Link href={`${metric.listHref}?trangThai=Nhap`} className={styles.breakdownLink}>
                    Nháp: {formatNumberVi(metric.counts.nhap)}
                  </Link>
                  <Link href={`${metric.listHref}?trangThai=XuatBan`} className={styles.breakdownLink}>
                    Xuất bản: {formatNumberVi(metric.counts.xuatBan)}
                  </Link>
                  <Link href={`${metric.listHref}?trangThai=LuuTru`} className={styles.breakdownLink}>
                    Lưu trữ: {formatNumberVi(metric.counts.luuTru)}
                  </Link>
                </div>
              </article>
            ))}
            <article className={styles.metric} data-testid="overview-nguoi-dung">
              <h2 className={styles.metricTitle}>Người dùng</h2>
              <Link href="/admin/nguoi-dung" className={styles.totalLink}>
                <span className={styles.totalLabel}>Tổng:</span>{" "}
                <span className={styles.totalValue}>{formatNumberVi(data.nguoiDung.tong)}</span>
              </Link>
              <div className={styles.breakdown}>
                <Link href="/admin/nguoi-dung?biKhoa=false" className={styles.breakdownLink}>
                  Đang hoạt động: {formatNumberVi(data.nguoiDung.dangHoatDong)}
                </Link>
                <Link href="/admin/nguoi-dung?biKhoa=true" className={styles.breakdownLink}>
                  Bị khoá: {formatNumberVi(data.nguoiDung.biKhoa)}
                </Link>
              </div>
            </article>
          </section>

          <section className={styles.quickTasks} aria-labelledby="overview-quick-title">
            <h2 id="overview-quick-title" className={styles.sectionTitle}>
              Việc nhanh
            </h2>
            <div className={styles.quickGrid}>
              <Link href="/admin/kinh/new" className={apiButton("secondary")}>
                Thêm Kinh
              </Link>
              <Link href="/admin/truyen/new" className={apiButton("secondary")}>
                Thêm Truyện
              </Link>
              <Link href="/admin/than-chu/new" className={apiButton("secondary")}>
                Thêm Thần chú
              </Link>
              <Link href="/admin/import" className={apiButton("secondary")}>
                Import
              </Link>
            </div>
            <p className={styles.note}>
              Số liệu chỉ tính nội dung chưa xoá mềm; bản ghi Lưu trữ vẫn được giữ và có thể Xuất bản lại.
            </p>
          </section>
        </>
      )}
    </div>
  );
}
