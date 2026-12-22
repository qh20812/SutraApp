import type { KinhReaderData, ReaderVariant, TruyenMeta } from "@/lib/reader/types";

import styles from "./reader.module.css";

export default function ReaderHeaderBlock({
  data,
  variant = "kinh",
  truyenMeta,
}: {
  data: KinhReaderData;
  variant?: ReaderVariant;
  truyenMeta?: TruyenMeta;
}) {
  const { kinh, mucConHienTai } = data;
  const muc = mucConHienTai.mucCon;
  const mau = kinh.mauTrinhBay;

  if (variant === "truyen") {
    const chuDe = truyenMeta?.chuDe ?? [];
    const nguon = truyenMeta?.nguonTrichDan ?? "";
    return (
      <header className={`${styles.headerBlock} ${styles.headerLeft}`} data-testid="truyen-header">
        <h1 className={`${styles.tenKinh} ${styles.tenTruyen}`}>{kinh.ten}</h1>
        {chuDe.length > 0 || nguon ? (
          <div className={styles.truyenMeta}>
            {chuDe.map((slug) => (
              <span key={slug} className={styles.chuDeBadge}>
                {slug}
              </span>
            ))}
            {nguon ? <span className={styles.truyenNguon}>{nguon}</span> : null}
          </div>
        ) : null}
      </header>
    );
  }

  if (mau === "NamTongKinhRoi") {
    if (muc.loai === "TungPham") {
      const title = muc.nhanHienThi || muc.ten;
      return (
        <header className={styles.headerBlock}>
          <h1 className={styles.tenPham}>{title}</h1>
          {muc.ten && muc.ten !== title ? <p className={styles.headerSmall}>{muc.ten}</p> : null}
          <span className={styles.headerRule} aria-hidden="true" />
        </header>
      );
    }
    const dongNho = [kinh.bo.ten, ...kinh.nhomKinhToTien.map((n) => n.ten)]
      .map((part) => part.trim())
      .filter(Boolean)
      .map((part) => part.toLocaleUpperCase("vi-VN"))
      .join(" • ");
    return (
      <header className={styles.headerBlock}>
        {dongNho ? <p className={styles.headerSmall}>{dongNho}</p> : null}
        <h1 className={styles.tenKinh}>{kinh.ten}</h1>
        {kinh.nhanSoKinh ? (
          <p className={styles.headerNhan}>{kinh.nhanSoKinh.toLocaleUpperCase("vi-VN")}</p>
        ) : null}
        <span className={styles.headerRule} aria-hidden="true" />
      </header>
    );
  }

  if (mau === "NamTongTieuBo") {
    return (
      <header className={styles.headerBlock}>
        <p className={styles.headerSmall}>TIỂU BỘ KINH</p>
        <h1 className={styles.tenKinh}>{kinh.ten}</h1>
        {muc.loai !== "ToanVan" && muc.ten ? <h2 className={styles.tenPham}>{muc.ten}</h2> : null}
        {muc.nhanHienThi ? <p className={styles.headerNhan}>{muc.nhanHienThi}</p> : null}
        <span className={styles.headerRule} aria-hidden="true" />
      </header>
    );
  }

  return (
    <header className={styles.headerBlock}>
      <h1 className={styles.tenKinh}>{kinh.ten}</h1>
      {muc.loai !== "ToanVan" && muc.ten ? <h2 className={styles.tenPham}>{muc.ten}</h2> : null}
      {muc.nhanHienThi ? <p className={styles.headerNhan}>{muc.nhanHienThi}</p> : null}
      <span className={styles.headerRule} aria-hidden="true" />
    </header>
  );
}
