export function doanAnchor(doanId: string): string {
  return `doan-${doanId}`;
}

export function parseDoanHash(hash: string | null | undefined): string | null {
  if (!hash) return null;
  const raw = hash.startsWith("#") ? hash.slice(1) : hash;
  if (!raw.startsWith("doan-")) return null;
  const id = raw.slice("doan-".length).trim();
  return id.length > 0 ? id : null;
}

export function scrollToDoan(doanId: string, behavior: ScrollBehavior = "auto"): boolean {
  if (typeof document === "undefined") return false;
  const el = document.getElementById(doanAnchor(doanId));
  if (!el) return false;
  el.scrollIntoView({ block: "center", inline: "nearest", behavior });
  return true;
}
