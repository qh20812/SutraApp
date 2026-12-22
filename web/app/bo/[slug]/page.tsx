import type { Metadata } from "next";
import Link from "next/link";
import { cookies } from "next/headers";
import { notFound, permanentRedirect } from "next/navigation";

import { ApiError, ApiRedirectError, serverApi } from "@/lib/api/client";

import styles from "./page.module.css";

interface BoDetailData {
  bo: { slug: string; ten: string; hePhai: string; mauTrinhBay: string; soKinh: number };
  mauTrinhBay: string;
  danhSachKinh: {
    items: Array<{ id: string; slug: string; ten: string; nhanSoKinh: string; soPham: number }>;
    page: number;
    pageSize: number;
    total: number;
  };
  cayNhomKinh?: Array<{
    id: string;
    ten: string;
    slug: string;
    con?: Array<{
      id: string;
      ten: string;
      slug: string;
      kinh: Array<{ id: string; slug: string; ten: string; nhanSoKinh: string; soPham: number }>;
      con?: unknown[];
    }>;
    kinh: Array<{ id: string; slug: string; ten: string; nhanSoKinh: string; soPham: number }>;
  }>;
}

export const dynamic = "force-dynamic";

export const metadata: Metadata = {
  title: "Bộ Kinh — SutraApp",
};

async function loadBo(slug: string): Promise<BoDetailData> {
  const cookieStore = await cookies();
  try {
    return await serverApi<BoDetailData>(`/bo/${encodeURIComponent(slug)}`, {
      cookie: cookieStore.toString(),
      cache: "no-store",
    });
  } catch (err) {
    if (err instanceof ApiRedirectError) {
      const loc = err.location;
      if (loc) {
        const rest = loc.startsWith("/api/v1") ? loc.slice("/api/v1".length) : loc;
        permanentRedirect(rest.startsWith("/") ? rest : `/${rest}`);
      }
    }
    if (err instanceof ApiError && err.status === 404) notFound();
    throw err;
  }
}

type KinhSummary = {
  id: string;
  slug: string;
  ten: string;
  nhanSoKinh: string;
  soPham: number;
};

function KinhRow({ item }: { item: KinhSummary }) {
  return (
    <li>
      <Link href={`/kinh/${item.slug}`} className={styles.linkRow}>
        <span>{item.ten}</span>
        <span className={styles.meta}>
          {item.nhanSoKinh ? `${item.nhanSoKinh} · ` : ""}
          {item.soPham} mục con
        </span>
      </Link>
    </li>
  );
}

export default async function BoPage({ params }: { params: Promise<{ slug: string }> }) {
  const { slug } = await params;
  const detail = await loadBo(slug);
  return (
    <main id="main" className={styles.page}>
      <header className={styles.header}>
        <h1 className={styles.title}>{detail.bo.ten}</h1>
        <p className={styles.subtitle}>
          {detail.bo.soKinh} Kinh đã Xuất bản · {detail.bo.hePhai}
        </p>
      </header>

      {detail.cayNhomKinh && detail.cayNhomKinh.length > 0 ? (
        <div>
          {detail.cayNhomKinh.map((node) => (
            <section key={node.id} className={styles.panel}>
              <h2 className={styles.sectionTitle}>{node.ten}</h2>
              {node.kinh.length > 0 ? (
                <ul className={styles.list}>
                  {node.kinh.map((item) => (
                    <KinhRow key={item.id} item={item} />
                  ))}
                </ul>
              ) : null}
              {node.con?.map((child) => (
                <div key={child.id} className={styles.group}>
                  <h3 className={styles.groupTitle}>{child.ten}</h3>
                  <ul className={styles.list}>
                    {child.kinh.map((item) => (
                      <KinhRow key={item.id} item={item} />
                    ))}
                  </ul>
                </div>
              ))}
            </section>
          ))}
          {detail.danhSachKinh.items.length > 0 ? (
            <section className={styles.panel}>
              <h2 className={styles.sectionTitle}>Kinh trực tiếp dưới Bộ</h2>
              <ul className={styles.list}>
                {detail.danhSachKinh.items.map((item) => (
                  <KinhRow key={item.id} item={item} />
                ))}
              </ul>
            </section>
          ) : null}
        </div>
      ) : (
        <section className={styles.panel}>
          <h2 className={styles.sectionTitle}>Danh sách Kinh</h2>
          {detail.danhSachKinh.items.length > 0 ? (
            <ul className={styles.list}>
              {detail.danhSachKinh.items.map((item) => (
                <KinhRow key={item.id} item={item} />
              ))}
            </ul>
          ) : (
            <p className={styles.empty}>Nội dung đang được cập nhật.</p>
          )}
        </section>
      )}
    </main>
  );
}
