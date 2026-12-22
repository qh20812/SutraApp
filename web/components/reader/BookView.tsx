"use client";

import { useRouter } from "next/navigation";
import {
  useCallback,
  useEffect,
  useLayoutEffect,
  useRef,
  useState,
  type PointerEvent as ReactPointerEvent,
} from "react";

import { renderMarkdownLight } from "@/lib/reader/markdown";
import { readerLinkHref } from "@/lib/reader/links";
import {
  createBlockMeasurer,
  firstDoanOnSpread,
  paginateDoans,
  spreadCount,
  spreadForDoan,
  visiblePageIndices,
  type BookPageData,
} from "@/lib/reader/pagination";
import type { ReaderTypeface } from "@/lib/reader/prefs";
import type { KinhReaderData, ReaderVariant, TruyenMeta } from "@/lib/reader/types";

import PageFlip from "./PageFlip";
import ReaderEndBlock from "./ReaderEndBlock";
import ReaderHeaderBlock from "./ReaderHeaderBlock";
import styles from "./reader.module.css";

export interface BookViewProps {
  data: KinhReaderData;
  fontSize: number;
  typeface: ReaderTypeface;
  hashDoanId: string | null;
  selectedDoanId: string | null;
  onSelectDoan: (id: string) => void;
  variant?: ReaderVariant;
  truyenMeta?: TruyenMeta;
}

export default function BookView({
  data,
  fontSize,
  typeface,
  hashDoanId,
  selectedDoanId,
  onSelectDoan,
  variant = "kinh",
  truyenMeta,
}: BookViewProps) {
  const router = useRouter();
  const doans = data.mucConHienTai.doan;
  const kinhSlug = data.kinh.slug;

  const [isDesktop, setIsDesktop] = useState(
    () => typeof window !== "undefined" && window.innerWidth >= 768
  );
  const [reducedMotion, setReducedMotion] = useState(
    () =>
      typeof window !== "undefined" &&
      window.matchMedia("(prefers-reduced-motion: reduce)").matches
  );
  const [pages, setPages] = useState<BookPageData[]>([]);
  const [spread, setSpread] = useState(0);
  const [flip, setFlip] = useState<{ direction: "next" | "prev"; token: number } | null>(null);

  const frameRef = useRef<HTMLDivElement>(null);
  const measureHostRef = useRef<HTMLDivElement>(null);
  const mirrorRef = useRef<HTMLDivElement>(null);
  const headerMeasureRef = useRef<HTMLDivElement>(null);
  const runningMeasureRef = useRef<HTMLDivElement>(null);
  const pagesRef = useRef<BookPageData[]>([]);
  const spreadRef = useRef(0);
  const anchorRef = useRef<string | null>(null);
  const isDesktopRef = useRef(isDesktop);
  const lastHashRef = useRef<string | null>(null);
  const flipTimerRef = useRef<number | null>(null);
  const pointerStartRef = useRef<{ x: number; y: number; pointerId: number; doanId?: string } | null>(
    null
  );

  useEffect(() => {
    isDesktopRef.current = isDesktop;
  }, [isDesktop]);

  const paginateNow = useCallback(
    (desktop: boolean, initial: boolean) => {
      const frame = frameRef.current;
      const mirror = mirrorRef.current;
      if (!frame || !mirror) return;
      const frameWidth = frame.clientWidth;
      const frameHeight = frame.clientHeight;
      if (frameWidth <= 0 || frameHeight <= 0) return;
      const cs = window.getComputedStyle(frame);
      const padX = Number.parseFloat(cs.getPropertyValue("--page-pad-x")) || 20;
      const padY = Number.parseFloat(cs.getPropertyValue("--page-pad-y")) || 20;
      const leafWidth = (desktop ? frameWidth / 2 : frameWidth) - 2;
      const innerWidth = Math.max(120, leafWidth - 2 * padX);
      const innerHeight = Math.max(120, frameHeight - 2 - 2 * padY);

      const headerEl = headerMeasureRef.current;
      const runningEl = runningMeasureRef.current;
      if (headerEl) headerEl.style.width = `${innerWidth}px`;
      if (runningEl) runningEl.style.width = `${innerWidth}px`;
      const headerHeight = headerEl ? headerEl.getBoundingClientRect().height : 0;
      const runningHeight = runningEl ? runningEl.getBoundingClientRect().height : 0;

      const measure = createBlockMeasurer(mirror, innerWidth, styles.doan);
      const nextPages = paginateDoans(doans, {
        capacityFirst: innerHeight - headerHeight,
        capacityNext: innerHeight - runningHeight,
        measure,
      });
      mirror.innerHTML = "";
      const prevPages = pagesRef.current;
      const previousSpread = spreadRef.current;
      const previousAnchor = anchorRef.current ?? firstDoanOnSpread(prevPages, previousSpread, desktop);
      const useHash = Boolean(hashDoanId) && (initial || lastHashRef.current !== hashDoanId);

      let targetSpread = previousSpread;
      if (initial || prevPages.length === 0) {
        targetSpread = 0;
      } else if (previousAnchor) {
        const found = spreadForDoan(nextPages, previousAnchor, desktop);
        if (found !== null) targetSpread = found;
      }
      if (useHash && hashDoanId) {
        const hashSpread = spreadForDoan(nextPages, hashDoanId, desktop);
        if (hashSpread !== null) {
          targetSpread = hashSpread;
          lastHashRef.current = hashDoanId;
        }
      }
      const maxSpread = Math.max(0, spreadCount(nextPages.length, desktop) - 1);
      targetSpread = Math.max(0, Math.min(maxSpread, targetSpread));

      pagesRef.current = nextPages;
      setPages(nextPages);
      spreadRef.current = targetSpread;
      setSpread(targetSpread);
      anchorRef.current =
        (useHash && hashDoanId ? hashDoanId : null) ??
        previousAnchor ??
        firstDoanOnSpread(nextPages, targetSpread, desktop);
    },
    [doans, hashDoanId]
  );

  useLayoutEffect(() => {
    paginateNow(isDesktop, pagesRef.current.length === 0);
    // fontSize/typeface/hashDoanId thay đổi phải đo lại; paginateNow đã phụ thuộc hashDoanId.
  }, [isDesktop, fontSize, typeface, doans, hashDoanId, paginateNow]);

  useEffect(() => {
    const mqDesktop = window.matchMedia("(min-width: 768px)");
    const mqReduced = window.matchMedia("(prefers-reduced-motion: reduce)");
    const syncViewport = () => {
      const desktop = window.innerWidth >= 768;
      isDesktopRef.current = desktop;
      setIsDesktop(desktop);
      paginateNow(desktop, false);
    };
    const syncReduced = () => setReducedMotion(mqReduced.matches);
    mqDesktop.addEventListener("change", syncViewport);
    mqReduced.addEventListener("change", syncReduced);
    window.addEventListener("resize", syncViewport);
    return () => {
      mqDesktop.removeEventListener("change", syncViewport);
      mqReduced.removeEventListener("change", syncReduced);
      window.removeEventListener("resize", syncViewport);
    };
  }, [paginateNow]);

  useEffect(() => {
    let active = true;
    const rerun = () => {
      if (active) paginateNow(isDesktopRef.current, false);
    };
    if (typeof document !== "undefined" && document.fonts) {
      void document.fonts.ready.then(rerun);
      document.fonts.addEventListener("loadingdone", rerun);
    }
    return () => {
      active = false;
      document.fonts?.removeEventListener("loadingdone", rerun);
    };
  }, [paginateNow]);

  useEffect(() => {
    return () => {
      if (flipTimerRef.current !== null) window.clearTimeout(flipTimerRef.current);
    };
  }, []);

  const navigate = useCallback(
    (direction: "next" | "prev") => {
      const currentPages = pagesRef.current;
      if (currentPages.length === 0) return;
      const desktop = isDesktopRef.current;
      const maxSpread = Math.max(0, spreadCount(currentPages.length, desktop) - 1);
      if (direction === "next") {
        if (spreadRef.current < maxSpread) {
          const next = spreadRef.current + 1;
          spreadRef.current = next;
          setSpread(next);
          anchorRef.current = firstDoanOnSpread(currentPages, next, desktop);
          if (!reducedMotion) {
            setFlip({ direction: "next", token: Date.now() });
            if (flipTimerRef.current !== null) window.clearTimeout(flipTimerRef.current);
            flipTimerRef.current = window.setTimeout(() => setFlip(null), 380);
          }
        } else if (data.mucConKe?.slug) {
          const target = readerLinkHref(kinhSlug, data.mucConKe, data.mucCons);
          if (target) router.push(target);
        }
      } else if (spreadRef.current > 0) {
        const prev = spreadRef.current - 1;
        spreadRef.current = prev;
        setSpread(prev);
        anchorRef.current = firstDoanOnSpread(currentPages, prev, desktop);
        if (!reducedMotion) {
          setFlip({ direction: "prev", token: Date.now() });
          if (flipTimerRef.current !== null) window.clearTimeout(flipTimerRef.current);
          flipTimerRef.current = window.setTimeout(() => setFlip(null), 380);
        }
      } else if (data.mucConTruoc?.slug) {
        const target = readerLinkHref(kinhSlug, data.mucConTruoc, data.mucCons);
        if (target) router.push(target);
      }
    },
    [data.mucConKe, data.mucConTruoc, data.mucCons, kinhSlug, reducedMotion, router]
  );

  useEffect(() => {
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.defaultPrevented) return;
      const target = event.target as HTMLElement | null;
      if (
        target &&
        target.closest("input, textarea, select, [contenteditable='true'], [role='dialog']")
      ) {
        return;
      }
      if (event.key === "ArrowLeft") {
        event.preventDefault();
        navigate("prev");
      } else if (event.key === "ArrowRight" || event.key === "PageDown") {
        event.preventDefault();
        navigate("next");
      } else if (event.key === " " || event.key === "Spacebar") {
        if (target && target.closest("button, a, [role='button']")) return;
        event.preventDefault();
        navigate("next");
      }
    };
    window.addEventListener("keydown", onKeyDown);
    return () => window.removeEventListener("keydown", onKeyDown);
  }, [navigate]);

  const onPointerDown = (event: ReactPointerEvent<HTMLDivElement>) => {
    if (event.pointerType === "mouse" && event.button !== 0) return;
    const target = event.target as HTMLElement | null;
    if (target?.closest("button, a, input, textarea, select, [role='dialog']")) return;
    // tránh bôi chọn văn bản khi kéo lật trang trên desktop
    event.preventDefault();
    try {
      event.currentTarget.setPointerCapture(event.pointerId);
    } catch {
      // trình duyệt cũ không hỗ trợ pointer capture
    }
    const doanEl = target?.closest<HTMLElement>("[data-doan-id]");
    pointerStartRef.current = {
      x: event.clientX,
      y: event.clientY,
      pointerId: event.pointerId,
      doanId: doanEl?.dataset.doanId,
    };
  };

  const onPointerUp = (event: ReactPointerEvent<HTMLDivElement>) => {
    const start = pointerStartRef.current;
    pointerStartRef.current = null;
    try {
      event.currentTarget.releasePointerCapture(event.pointerId);
    } catch {
      // bỏ qua
    }
    if (!start) return;
    const dx = event.clientX - start.x;
    const dy = event.clientY - start.y;
    if (Math.abs(dx) >= 40 && Math.abs(dx) > Math.abs(dy) * 1.2) {
      navigate(dx < 0 ? "next" : "prev");
    } else if (Math.abs(dx) < 8 && Math.abs(dy) < 8 && start.doanId) {
      onSelectDoan(start.doanId);
    }
  };

  const maxSpread = Math.max(0, spreadCount(pages.length, isDesktop) - 1);
  const visibleSet = new Set(visiblePageIndices(spread, pages.length, isDesktop));
  const runningLabel =
    variant === "truyen"
      ? data.kinh.ten
      : data.mucConHienTai.mucCon.loai === "ToanVan"
        ? data.kinh.ten
        : data.mucConHienTai.mucCon.ten;
  const nextDisabled = spread >= maxSpread && !data.mucConKe?.slug;
  const prevDisabled = spread <= 0 && !data.mucConTruoc?.slug;

  return (
    <div className={styles.bookArea} data-page-count={pages.length}>
      <div
        ref={measureHostRef}
        className={styles.measureHost}
        aria-hidden="true"
      >
        <div ref={headerMeasureRef} className={styles.measureInner}>
          <ReaderHeaderBlock data={data} variant={variant} truyenMeta={truyenMeta} />
        </div>
        <div ref={runningMeasureRef} className={`${styles.measureInner} ${styles.runningHeader}`}>
          <span>{runningLabel}</span>
          <span>Trang 99/…</span>
        </div>
        <div ref={mirrorRef} className={styles.measureInner} />
      </div>

      <div
        ref={frameRef}
        className={styles.bookFrame}
        data-testid="book-frame"
        data-layout={isDesktop ? "desktop" : "mobile"}
        data-flip-motion={reducedMotion ? "reduced" : "3d"}
        onPointerDown={onPointerDown}
        onPointerUp={onPointerUp}
        onDragStart={(event) => event.preventDefault()}
        onPointerCancel={() => {
          pointerStartRef.current = null;
        }}
      >
        {isDesktop && spread === 0 ? (
          <div className={styles.blankLeaf} data-testid="blank-leaf" aria-hidden="true" />
        ) : null}
        {pages.map((page) => {
          const visible = visibleSet.has(page.index);
          return (
            <article
              key={page.index}
              className={`${styles.leaf} ${visible ? styles.leafVisible : styles.leafHidden}`}
              data-testid="book-page"
              data-page-index={page.index}
              style={visible ? undefined : { display: "none" }}
              inert={!visible ? true : undefined}
              aria-hidden={!visible ? true : undefined}
            >
              <PageFlip
                motion={reducedMotion ? "reduced" : "3d"}
                direction={flip?.direction ?? null}
                token={flip?.token ?? 0}
              >
                <div className={styles.pageInner}>
                  {page.index === 0 ? (
                    <ReaderHeaderBlock data={data} variant={variant} truyenMeta={truyenMeta} />
                  ) : (
                    <div className={styles.runningHeader} data-testid="running-header">
                      <span>{runningLabel}</span>
                      <span>Trang {page.index + 1}/…</span>
                    </div>
                  )}
                  {page.blocks.map((block) => (
                    <div
                      key={block.key}
                      id={block.partIndex === 0 ? `doan-${block.doanId}` : undefined}
                      data-doan-id={block.doanId}
                      data-doan-part={block.partIndex > 0 ? block.partIndex : undefined}
                      className={`${styles.doan} ${
                        selectedDoanId === block.doanId ? styles.doanSelected : ""
                      }`}
                      dangerouslySetInnerHTML={{ __html: renderMarkdownLight(block.text) }}
                    />
                  ))}
                  {page.index === pages.length - 1 ? (
                    <ReaderEndBlock data={data} variant={variant} />
                  ) : null}
                </div>
              </PageFlip>
            </article>
          );
        })}
      </div>

      <div className={styles.navControls}>
        <button
          type="button"
          className={styles.toolbarButton}
          disabled={prevDisabled}
          onClick={() => navigate("prev")}
        >
          Trang trước
        </button>
        <span className={styles.pageStatus}>
          Trang {Math.min(pages.length, spread === 0 ? 1 : isDesktop ? 2 * spread : spread + 1)}/
          {pages.length || 1}
        </span>
        <button
          type="button"
          className={styles.toolbarButton}
          disabled={nextDisabled}
          onClick={() => navigate("next")}
        >
          Trang sau
        </button>
      </div>
      <span className="visually-hidden" aria-live="polite">
        Trang {spread + 1} trên {Math.max(1, spreadCount(pages.length, isDesktop))}
      </span>
    </div>
  );
}
