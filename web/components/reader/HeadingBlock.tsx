import styles from "./HeadingBlock.module.css";

export interface KinhHeadingLabels {
  mau: string;
  dongNho?: string;
  tenKinh: string;
  tenPham?: string;
  nhanSoPham?: string;
  nhanSoKinh?: string;
  tieuDeMucCon?: string;
}

export default function HeadingBlock({ labels }: { labels: KinhHeadingLabels }) {
  return (
    <header className={styles.heading} data-mau={labels.mau}>
      {labels.dongNho ? <p className={styles.dongNho}>{labels.dongNho}</p> : null}
      {labels.tenKinh ? <p className={styles.tenKinh}>{labels.tenKinh}</p> : null}
      {labels.tenPham ? <p className={styles.tenPham}>{labels.tenPham}</p> : null}
      {labels.nhanSoPham ? <p className={styles.nhanSo}>{labels.nhanSoPham}</p> : null}
      {labels.nhanSoKinh ? <p className={styles.nhanSo}>{labels.nhanSoKinh}</p> : null}
      {labels.tieuDeMucCon ? <p className={styles.tungPham}>{labels.tieuDeMucCon}</p> : null}
    </header>
  );
}
