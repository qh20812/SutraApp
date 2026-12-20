#!/usr/bin/env node
// Kiểm tra tương phản WCAG 2.2 AA cho các cặp token Sáng/Tối trong styles/tokens.css
// theo bảng màu đã chốt tại docs/design/DESIGN.md §2.1–2.2.
import { readFileSync } from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";

const here = path.dirname(fileURLToPath(import.meta.url));
const tokensPath = path.join(here, "..", "styles", "tokens.css");

let css;
try {
  css = readFileSync(tokensPath, "utf8");
} catch (err) {
  console.error(`Không đọc được ${tokensPath}: ${err.message}`);
  process.exit(1);
}

const stripped = css.replace(/\/\*[\s\S]*?\*\//g, "");

function parseBlocks(source) {
  const blocks = [];
  const re = /([^{}]+)\{([^{}]*)\}/g;
  let m;
  while ((m = re.exec(source)) !== null) {
    const selector = m[1].trim();
    const body = m[2];
    const vars = {};
    const varRe = /(--[a-z0-9-]+)\s*:\s*([^;]+);/gi;
    let v;
    while ((v = varRe.exec(body)) !== null) {
      vars[v[1].trim()] = v[2].trim();
    }
    blocks.push({ selector, vars });
  }
  return blocks;
}

const blocks = parseBlocks(stripped);
const lightBlock = blocks.find((b) => b.selector.includes('[data-theme="light"]'));
const darkBlock = blocks.find((b) => b.selector.includes('[data-theme="dark"]'));
const systemDarkBlock = blocks.find(
  (b) => b.selector.includes(":not([data-theme])") && b.vars["--canvas"]
);

if (!lightBlock || !darkBlock || !systemDarkBlock) {
  console.error("tokens.css thiếu block Sáng, Tối thủ công hoặc Tối theo hệ thống.");
  process.exit(1);
}

function parseColor(raw) {
  if (!raw) return null;
  const value = raw.trim();
  const hex = value.match(/^#([0-9a-f]{3}|[0-9a-f]{6})$/i);
  if (hex) {
    let h = hex[1];
    if (h.length === 3) h = h.split("").map((c) => c + c).join("");
    return [parseInt(h.slice(0, 2), 16), parseInt(h.slice(2, 4), 16), parseInt(h.slice(4, 6), 16), 1];
  }
  const rgb = value.match(/^rgba?\(\s*(\d+)[\s,]+(\d+)[\s,]+(\d+)(?:[\s,/]+([\d.]+))?\s*\)$/i);
  if (rgb) {
    return [Number(rgb[1]), Number(rgb[2]), Number(rgb[3]), rgb[4] === undefined ? 1 : Number(rgb[4])];
  }
  return null;
}

function luminance([r, g, b]) {
  const lin = (c) => {
    const s = c / 255;
    return s <= 0.04045 ? s / 12.92 : ((s + 0.055) / 1.055) ** 2.4;
  };
  return 0.2126 * lin(r) + 0.7152 * lin(g) + 0.0722 * lin(b);
}

function contrast(fg, bg) {
  const l1 = luminance(fg);
  const l2 = luminance(bg);
  const [hi, lo] = l1 >= l2 ? [l1, l2] : [l2, l1];
  return (hi + 0.05) / (lo + 0.05);
}

const pairs = [
  ["--ink", "--paper"],
  ["--ink-muted", "--paper"],
  ["--accent-tea", "--paper"],
  ["--ink", "--canvas"],
  ["--ink-muted", "--glass-fallback"],
  ["--accent-tea", "--glass-fallback"],
  ["--success-text", "--paper"],
  ["--danger-text", "--paper"],
  ["--warning-text", "--paper"],
  ["--info-text", "--paper"],
  ["--success-text", "--glass-fallback"],
  ["--danger-text", "--glass-fallback"],
  ["--ink", "--accent-tea-soft"],
];
const minRatio = 4.5;
const themes = [
  ["light", lightBlock.vars],
  ["dark", darkBlock.vars],
  ["dark-system", systemDarkBlock.vars],
];

let failed = 0;
for (const [theme, vars] of themes) {
  for (const [fgName, bgName] of pairs) {
    const fgRaw = vars[fgName];
    const bgRaw = vars[bgName];
    const fg = parseColor(fgRaw);
    const bg = parseColor(bgRaw);
    if (!fg || !bg) {
      console.error(`[FAIL] ${theme}: thiếu hoặc sai màu ${fgName}=${fgRaw} / ${bgName}=${bgRaw}`);
      failed++;
      continue;
    }
    const ratio = contrast(fg, bg);
    const pass = ratio >= minRatio;
    if (!pass) failed++;
    console.log(
      `${pass ? "PASS" : "FAIL"} ${theme.padEnd(11)} ${fgName} trên ${bgName}: ${ratio.toFixed(2)}:1 (yêu cầu ≥ ${minRatio}:1)`
    );
  }
}

if (failed > 0) {
  console.error(`Contrast check thất bại: ${failed} cặp không đạt WCAG AA.`);
  process.exit(1);
}
console.log("Contrast check đạt: toàn bộ cặp token Sáng/Tối ≥ WCAG 2.2 AA (4.5:1).");
