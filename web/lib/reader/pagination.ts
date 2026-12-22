import { renderMarkdownLight } from "./markdown";
import type { ReaderDoan } from "./types";

export interface PageBlock {
  key: string;
  doanId: string;
  text: string;
  partIndex: number;
}

export interface BookPageData {
  index: number;
  blocks: PageBlock[];
}

export interface PaginateOptions {
  capacityFirst: number;
  capacityNext: number;
  measure: (text: string) => number;
}

/**
 * Tạo hàm đo chiều cao một Đoạn trong mirror ẩn cùng typography với trang đọc.
 * Mirror phải nằm trong cây DOM kế thừa font-size/line-height/font-family của trình đọc.
 */
export function createBlockMeasurer(
  mirrorHost: HTMLElement,
  innerWidth: number,
  doanClassName: string
): (text: string) => number {
  mirrorHost.style.width = `${Math.max(120, innerWidth)}px`;
  return (text: string) => {
    const html = renderMarkdownLight(text) || "<p></p>";
    mirrorHost.innerHTML = `<div class="${doanClassName}">${html}</div>`;
    const el = mirrorHost.firstElementChild as HTMLElement | null;
    if (!el) return 0;
    const style = window.getComputedStyle(el);
    const margin = Number.parseFloat(style.marginBottom || "0") || 0;
    return el.getBoundingClientRect().height + margin;
  };
}

function splitTokens(text: string): string[] {
  return text.match(/\S+\s*|\s+/g) ?? [text];
}

/**
 * Xếp các Đoạn vào trang Sách: mỗi trang chứa trọn từng Đoạn, chấp nhận khoảng trắng cuối trang.
 * Chỉ Đoạn nào cao hơn cả một trang mới bị cắt thành nhiều phần (giữ nguyên data-doan-id).
 */
export function paginateDoans(doans: ReaderDoan[], opts: PaginateOptions): BookPageData[] {
  const pages: BookPageData[] = [];
  let blocks: PageBlock[] = [];
  let used = 0;

  const capacityForCurrentPage = () => {
    const base = pages.length === 0 ? opts.capacityFirst : opts.capacityNext;
    return Math.max(80, base);
  };

  const commitPage = () => {
    pages.push({ index: pages.length, blocks });
    blocks = [];
    used = 0;
  };

  const addBlock = (doanId: string, text: string, partIndex: number) => {
    blocks.push({
      key: `${doanId}-${partIndex}-${blocks.length}`,
      doanId,
      text,
      partIndex,
    });
    used += opts.measure(text);
  };

  for (const d of doans) {
    const fullHeight = opts.measure(d.noiDung);
    let capacity = capacityForCurrentPage();
    if (used + fullHeight <= capacity) {
      addBlock(d.id, d.noiDung, 0);
      continue;
    }
    if (blocks.length > 0) {
      commitPage();
      capacity = capacityForCurrentPage();
    }
    if (fullHeight <= capacity) {
      addBlock(d.id, d.noiDung, 0);
      continue;
    }
    if (
      blocks.length === 0 &&
      pages.length === 0 &&
      capacity === Math.max(80, opts.capacityFirst) &&
      opts.capacityNext > capacity &&
      fullHeight <= opts.capacityNext
    ) {
      // Đoạn vừa trang thường nhưng không vừa phần còn lại sau khối đầu đề của trang đầu:
      // giữ trọn Đoạn ở trang kế (trang đầu chỉ có đầu đề) thay vì cắt Đoạn.
      commitPage();
      addBlock(d.id, d.noiDung, 0);
      continue;
    }

    // Đoạn dài hơn một trang: cắt theo token (giữ nguyên khoảng trắng) thành nhiều phần.
    const tokens = splitTokens(d.noiDung);
    let i = 0;
    let part = 0;
    while (i < tokens.length) {
      capacity = capacityForCurrentPage();
      const remaining = Math.max(32, capacity - used);
      let lo = i + 1;
      let hi = tokens.length;
      let best = i;
      while (lo <= hi) {
        const mid = Math.floor((lo + hi) / 2);
        const candidate = tokens.slice(i, mid).join("");
        if (opts.measure(candidate) <= remaining) {
          best = mid;
          lo = mid + 1;
        } else {
          hi = mid - 1;
        }
      }
      if (best === i) {
        if (blocks.length > 0) {
          commitPage();
          continue;
        }
        best = i + 1;
      }
      const segment = tokens.slice(i, best).join("");
      addBlock(d.id, segment, part);
      part += 1;
      i = best;
      if (i < tokens.length) {
        commitPage();
      }
    }
  }
  if (blocks.length > 0 || pages.length === 0) {
    commitPage();
  }
  return pages;
}

export function spreadForPage(pageIndex: number, isDesktop: boolean): number {
  if (pageIndex <= 0) return 0;
  if (!isDesktop) return pageIndex;
  return Math.ceil(pageIndex / 2);
}

export function spreadCount(pageCount: number, isDesktop: boolean): number {
  if (pageCount <= 1) return 1;
  const last = pageCount - 1;
  return spreadForPage(last, isDesktop) + 1;
}

export function visiblePageIndices(spread: number, pageCount: number, isDesktop: boolean): number[] {
  if (pageCount <= 0) return [];
  if (!isDesktop) {
    return spread >= 0 && spread < pageCount ? [spread] : [];
  }
  if (spread <= 0) return [0];
  const left = 2 * spread - 1;
  const right = 2 * spread;
  const out: number[] = [];
  if (left < pageCount) out.push(left);
  if (right < pageCount) out.push(right);
  return out;
}

export function firstDoanOnSpread(pages: BookPageData[], spread: number, isDesktop: boolean): string | null {
  for (const pageIndex of visiblePageIndices(spread, pages.length, isDesktop)) {
    const page = pages[pageIndex];
    if (!page) continue;
    for (const block of page.blocks) {
      if (block.doanId) return block.doanId;
    }
  }
  return null;
}

export function spreadForDoan(pages: BookPageData[], doanId: string, isDesktop: boolean): number | null {
  for (const page of pages) {
    if (page.blocks.some((b) => b.doanId === doanId)) {
      return spreadForPage(page.index, isDesktop);
    }
  }
  return null;
}
