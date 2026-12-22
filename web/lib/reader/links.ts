import type { ReaderLink, ReaderMucCon } from "./types";

export function mucHref(kinhSlug: string, muc: ReaderMucCon, all: ReaderMucCon[]): string {
  const index = all.findIndex((m) => m.id === muc.id);
  if (muc.loai === "ToanVan" || !muc.slug || index === 0) {
    return `/kinh/${kinhSlug}`;
  }
  return `/kinh/${kinhSlug}/${muc.slug}`;
}

export function readerLinkHref(
  kinhSlug: string,
  link: ReaderLink | null,
  all: ReaderMucCon[]
): string | null {
  if (!link) return null;
  const index = all.findIndex((m) => m.slug === link.slug);
  if (index === 0) return `/kinh/${kinhSlug}`;
  if (!link.slug) return `/kinh/${kinhSlug}`;
  return `/kinh/${kinhSlug}/${link.slug}`;
}
