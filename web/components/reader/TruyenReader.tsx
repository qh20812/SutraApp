"use client";

import { useMemo } from "react";

import ReaderShell from "@/components/reader/ReaderShell";
import type { KinhReaderData, TruyenDetailData, TruyenMeta } from "@/lib/reader/types";

export default function TruyenReader({ truyen }: { truyen: TruyenDetailData }) {
  const data = useMemo<KinhReaderData>(() => {
    const mucCon = {
      id: truyen.id,
      loai: "Truyen",
      ten: "",
      slug: null,
      nhanHienThi: "",
      thuTu: 1,
    };
    return {
      kinh: {
        id: truyen.id,
        slug: truyen.slug,
        ten: truyen.ten,
        hePhai: "",
        mauTrinhBay: "Truyen",
        bo: { ten: "", slug: "" },
        nhomKinhToTien: [],
        nhanSoKinh: "",
        anhBia: truyen.anhBia,
        tags: [],
      },
      mucCons: [mucCon],
      mucConHienTai: { mucCon, doan: truyen.doan },
      mucConTruoc: null,
      mucConKe: null,
      kinhKeTiep: null,
      khach: true,
    };
  }, [truyen]);

  const truyenMeta = useMemo<TruyenMeta>(
    () => ({ chuDe: truyen.chuDe ?? [], nguonTrichDan: truyen.nguonTrichDan }),
    [truyen]
  );

  return <ReaderShell data={data} variant="truyen" truyenMeta={truyenMeta} />;
}
