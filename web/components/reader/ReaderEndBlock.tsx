import Link from "next/link";

import { readerLinkHref } from "@/lib/reader/links";
import type { KinhReaderData, ReaderVariant } from "@/lib/reader/types";

import FinishButton from "./FinishButton";
import styles from "./reader.module.css";

export default function ReaderEndBlock({
  data,
  variant = "kinh",
}: {
  data: KinhReaderData;
  variant?: ReaderVariant;
}) {
  const muc = data.mucConHienTai.mucCon;
  if (variant === "truyen") {
    return (
      <div className={styles.endBlock}>
        <div className={styles.endActions}>
          <FinishButton muc={muc} label="Đã đọc xong" />
        </div>
      </div>
    );
  }
  const prevHref = readerLinkHref(data.kinh.slug, data.mucConTruoc, data.mucCons);
  const nextHref = readerLinkHref(data.kinh.slug, data.mucConKe, data.mucCons);
  return (
    <div className={styles.endBlock}>
      <div className={styles.endActions}>
        <FinishButton muc={muc} />
      </div>
      <div className={styles.endActions}>
        {data.mucConTruoc && prevHref ? (
          <Link href={prevHref} className={styles.endLink}>
            Mục con trước: {data.mucConTruoc.ten}
          </Link>
        ) : null}
        {data.mucConKe && nextHref ? (
          <Link href={nextHref} className={styles.endLink}>
            Mục con tiếp theo: {data.mucConKe.ten}
          </Link>
        ) : null}
        {data.kinhKeTiep ? (
          <Link href={`/kinh/${data.kinhKeTiep.slug}`} className={styles.endLink}>
            Kinh kế tiếp: {data.kinhKeTiep.ten}
          </Link>
        ) : null}
      </div>
    </div>
  );
}
