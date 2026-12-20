import HeadingBlock from "@/components/reader/HeadingBlock";
import MarkdownContent from "@/components/reader/MarkdownContent";
import {
  MAU_DAI_THUA,
  MAU_NAM_TONG_KINH_ROI,
  MAU_NAM_TONG_TIEU_BO,
  nhanSoPhamMacDinh,
  nhanTungPhamMacDinh,
} from "@/lib/labels";

import styles from "./admin.module.css";

export interface PreviewMucCon {
  loai: string;
  ten: string;
  nhanGhiDe: string;
  noiDung: string;
}

export interface KinhPreviewProps {
  mauTrinhBay: string;
  tenKinh: string;
  boTen?: string;
  nhomKinhPath?: string[];
  nhanSoKinhGhiDe?: string;
  soThuTuKinh?: number;
  mucCons: PreviewMucCon[];
}

export default function KinhPreview({
  mauTrinhBay,
  tenKinh,
  boTen,
  nhomKinhPath = [],
  nhanSoKinhGhiDe = "",
  soThuTuKinh = 1,
  mucCons,
}: KinhPreviewProps) {
  const mau = mauTrinhBay || MAU_DAI_THUA;
  const ten = tenKinh.trim() || "Tên Kinh";

  if (mau === MAU_NAM_TONG_KINH_ROI) {
    const dongNho = [boTen?.trim() || "BỘ", ...nhomKinhPath]
      .filter(Boolean)
      .join(" • ")
      .toUpperCase();
    const nhanSoKinh = nhanSoKinhGhiDe.trim() || `Kinh số ${soThuTuKinh || 1}`;
    return (
      <div className={styles.previewPaper} data-testid="kinh-preview">
        <HeadingBlock
          labels={{
            mau,
            dongNho,
            tenKinh: ten,
            nhanSoKinh,
          }}
        />
        {mucCons.map((muc, index) => (
          <section key={`${muc.loai}-${index}`}>
            {muc.loai !== "ToanVan" ? (
              <HeadingBlock
                labels={{
                  mau: "TungPham",
                  tenKinh: "",
                  tieuDeMucCon: muc.nhanGhiDe.trim() || nhanTungPhamMacDinh(index + 1),
                }}
              />
            ) : null}
            <MarkdownContent text={muc.noiDung} />
          </section>
        ))}
      </div>
    );
  }

  if (mau === MAU_NAM_TONG_TIEU_BO) {
    return (
      <div className={styles.previewPaper} data-testid="kinh-preview">
        {mucCons.length === 0 ? (
          <HeadingBlock
            labels={{ mau, dongNho: "TIỂU BỘ KINH", tenKinh: ten }}
          />
        ) : (
          mucCons.map((muc, index) => (
            <section key={`tieu-bo-${index}`}>
              <HeadingBlock
                labels={{
                  mau,
                  dongNho: "TIỂU BỘ KINH",
                  tenKinh: ten,
                  tenPham: muc.ten.trim() || "Tên Phẩm",
                  nhanSoPham: muc.nhanGhiDe.trim() || nhanSoPhamMacDinh(index + 1),
                }}
              />
              <MarkdownContent text={muc.noiDung} />
            </section>
          ))
        )}
      </div>
    );
  }

  return (
    <div className={styles.previewPaper} data-testid="kinh-preview">
      {mucCons.length === 0 ? (
        <HeadingBlock labels={{ mau: MAU_DAI_THUA, tenKinh: ten }} />
      ) : (
        mucCons.map((muc, index) => (
          <section key={`dai-thua-${index}`}>
            <HeadingBlock
              labels={{
                mau: MAU_DAI_THUA,
                tenKinh: ten,
                tenPham: muc.ten.trim() || "Tên Phẩm",
                nhanSoPham: muc.nhanGhiDe.trim() || nhanSoPhamMacDinh(index + 1),
              }}
            />
            <MarkdownContent text={muc.noiDung} />
          </section>
        ))
      )}
    </div>
  );
}
