import { cookies } from "next/headers";
import { notFound, permanentRedirect } from "next/navigation";

import { ApiError, ApiRedirectError, serverApi } from "@/lib/api/client";
import type { KinhReaderData } from "@/lib/reader/types";

function toWebPath(location: string | null): string | null {
  if (!location) return null;
  if (location.startsWith("/api/v1")) {
    const rest = location.slice("/api/v1".length);
    return rest.startsWith("/") ? rest : `/${rest}`;
  }
  return location;
}

export async function loadKinhReader(apiPath: string): Promise<KinhReaderData> {
  const cookieStore = await cookies();
  try {
    return await serverApi<KinhReaderData>(apiPath, {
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
