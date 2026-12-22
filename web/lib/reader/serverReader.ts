import { cookies } from "next/headers";
import { notFound, permanentRedirect } from "next/navigation";

import { ApiError, ApiRedirectError, serverApi } from "@/lib/api/client";
import type { KinhReaderData, ThanChuDetailData, TruyenDetailData } from "@/lib/reader/types";

function toWebPath(location: string | null): string | null {
  if (!location) return null;
  if (location.startsWith("/api/v1")) {
    const rest = location.slice("/api/v1".length);
    return rest.startsWith("/") ? rest : `/${rest}`;
  }
  return location;
}

async function loadPublic<T>(apiPath: string): Promise<T> {
  const cookieStore = await cookies();
  try {
    return await serverApi<T>(apiPath, {
      cookie: cookieStore.toString(),
      cache: "no-store",
    });
  } catch (err) {
    if (err instanceof ApiRedirectError) {
      const target = toWebPath(err.location);
      if (target) permanentRedirect(target);
    }
    if (err instanceof ApiError && err.status === 404) {
      notFound();
    }
    throw err;
  }
}

export async function loadKinhReader(apiPath: string): Promise<KinhReaderData> {
  return loadPublic<KinhReaderData>(apiPath);
}

export async function loadTruyenDetail(slug: string): Promise<TruyenDetailData> {
  return loadPublic<TruyenDetailData>(`/truyen/${encodeURIComponent(slug)}`);
}

export async function loadThanChuDetail(slug: string): Promise<ThanChuDetailData> {
  return loadPublic<ThanChuDetailData>(`/than-chu/${encodeURIComponent(slug)}`);
}
