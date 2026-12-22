import type { Metadata } from "next";

import TruyenReader from "@/components/reader/TruyenReader";
import { loadTruyenDetail } from "@/lib/reader/serverReader";

export const dynamic = "force-dynamic";

export const metadata: Metadata = {
  title: "Đọc Truyện — SutraApp",
  description: "Đọc Truyện Phật giáo với hai chế độ Cuộn và Sách.",
};

export default async function TruyenReaderPage({
  params,
}: {
  params: Promise<{ slug: string }>;
}) {
  const { slug } = await params;
  const truyen = await loadTruyenDetail(slug);
  return <TruyenReader key={truyen.id} truyen={truyen} />;
}
