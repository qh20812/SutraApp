import type { Metadata } from "next";
import Link from "next/link";

import ThanChuBoDemNhanh from "@/components/personal/ThanChuBoDemNhanh";
import { loadThanChuDetail } from "@/lib/reader/serverReader";

import styles from "./page.module.css";

export const dynamic = "force-dynamic";

export const metadata: Metadata = {
  title: "Thần chú — SutraApp",
  description: "Trang Thần chú tĩnh với Lời chú giữ nguyên xuống dòng và Bộ đếm nhanh.",
};

const LOAI_CHU_LABEL: Record<string, string> = {
  ThanChu: "Thần chú",
  DaLaNi: "Đà-la-ni",
  ChanNgon: "Chân ngôn",
};

export default async function ThanChuPage({
  params,
}: {
  params: Promise<{ slug: string }>;
}) {
  const { slug } = await params;
  const data = await loadThanChuDetail(slug);
  return (
    <main id="main" className={styles.page}>
      <article className={styles.paper}>
        <Link href="/than-chu" className={styles.backLink}>
          Quay lại Thần chú
        </Link>
        <header className={styles.header}>
          <h1 className={styles.title}>{data.ten}</h1>
          <div className={styles.badges}>
            <span className={styles.badge}>
              {LOAI_CHU_LABEL[data.loaiChu] ?? data.loaiChu}
            </span>
            {data.tags.map((tag) => (
              <span key={tag} className={styles.badge}>
                {tag}
              </span>
            ))}
          </div>
        </header>

        <p className={styles.loiChu} data-testid="loi-chu">
          {data.loiChu}
        </p>

        <ThanChuBoDemNhanh />

        {data.yNghiaCongDung ? (
          <section className={styles.section} aria-labelledby="y-nghia-title">
            <h2 id="y-nghia-title" className={styles.sectionTitle}>
              Ý nghĩa/công dụng
            </h2>
            <p>{data.yNghiaCongDung}</p>
          </section>
        ) : null}

        {data.cachTung ? (
          <section className={styles.section} aria-labelledby="cach-tung-title">
            <h2 id="cach-tung-title" className={styles.sectionTitle}>
              Cách tụng
            </h2>
            <p>{data.cachTung}</p>
            <p className={styles.soLan}>Số lần gợi ý: {data.soLanGoiY}</p>
          </section>
        ) : null}

        {data.nguon ? <p className={styles.nguon}>Nguồn: {data.nguon}</p> : null}

        {data.kinhLienQuan ? (
          <section className={styles.relatedSection} aria-labelledby="kinh-lien-quan-title">
            <h2 id="kinh-lien-quan-title" className={styles.sectionTitle}>
              Kinh liên quan
            </h2>
            <Link href={`/kinh/${data.kinhLienQuan.slug}`} className={styles.relatedLink}>
              <span>{data.kinhLienQuan.ten}</span>
              <span className={styles.relatedCta}>Đọc Kinh</span>
            </Link>
          </section>
        ) : null}
      </article>
    </main>
  );
}
