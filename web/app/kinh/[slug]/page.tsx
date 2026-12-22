import type { Metadata } from "next";

import ReaderShell from "@/components/reader/ReaderShell";
import { loadKinhReader } from "@/lib/reader/serverReader";

export const dynamic = "force-dynamic";

export const metadata: Metadata = {
  title: "Đọc Kinh — SutraApp",
  description: "Đọc Kinh với hai chế độ Cuộn và Sách, giữ trọn từng Đoạn.",
};

export default async function KinhReaderPage({
  params,
}: {
  params: Promise<{ slug: string }>;
}) {
  const { slug } = await params;
  const data = await loadKinhReader(`/kinh/${encodeURIComponent(slug)}`);
  return <ReaderShell key={`${data.kinh.slug}-${data.mucConHienTai.mucCon.id}`} data={data} />;
}
