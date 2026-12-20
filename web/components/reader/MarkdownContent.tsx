import type { ReactNode } from "react";

import styles from "./MarkdownContent.module.css";

export function splitDoan(text: string): string[] {
  return text
    .replace(/\r\n/g, "\n")
    .replace(/\r/g, "\n")
    .split(/\n(?:[ \t]*\n)+/)
    .map((part) => part.trim())
    .filter(Boolean);
}

function renderInline(raw: string, keyPrefix: string): ReactNode[] {
  const nodes: ReactNode[] = [];
  const re = /\*\*([^*]+)\*\*|\*([^*]+)\*/g;
  let last = 0;
  let match: RegExpExecArray | null;
  let idx = 0;
  while ((match = re.exec(raw)) !== null) {
    if (match.index > last) {
      nodes.push(raw.slice(last, match.index));
    }
    if (match[1] !== undefined) {
      nodes.push(<strong key={`${keyPrefix}-strong-${idx++}`}>{match[1]}</strong>);
    } else if (match[2] !== undefined) {
      nodes.push(<em key={`${keyPrefix}-em-${idx++}`}>{match[2]}</em>);
    }
    last = match.index + match[0].length;
  }
  if (last < raw.length) nodes.push(raw.slice(last));
  return nodes;
}

function renderLines(lines: string[], keyPrefix: string): ReactNode[] {
  const nodes: ReactNode[] = [];
  lines.forEach((line, index) => {
    if (index > 0) nodes.push(<br key={`${keyPrefix}-br-${index}`} />);
    nodes.push(...renderInline(line, `${keyPrefix}-${index}`));
  });
  return nodes;
}

export default function MarkdownContent({ text }: { text: string }) {
  const blocks = splitDoan(text);
  if (blocks.length === 0) {
    return <p className={styles.markdownPlaceholder}>Chưa có nội dung.</p>;
  }
  return (
    <div className={styles.markdown}>
      {blocks.map((block, blockIndex) => {
        const lines = block.split("\n");
        const groups: Array<{ quote: boolean; lines: string[] }> = [];
        for (const line of lines) {
          const trimmedStart = line.replace(/^[ \t]+/, "");
          const isQuote = trimmedStart.startsWith(">");
          const content = isQuote
            ? trimmedStart.replace(/^>\s?/, "").trim()
            : line;
          const last = groups[groups.length - 1];
          if (last && last.quote === isQuote) {
            last.lines.push(content);
          } else {
            groups.push({ quote: isQuote, lines: [content] });
          }
        }
        return (
          <div key={`block-${blockIndex}`}>
            {groups.map((group, groupIndex) =>
              group.quote ? (
                <blockquote key={`q-${blockIndex}-${groupIndex}`}>
                  {renderLines(group.lines, `q-${blockIndex}-${groupIndex}`)}
                </blockquote>
              ) : (
                <p key={`p-${blockIndex}-${groupIndex}`}>
                  {renderLines(group.lines, `p-${blockIndex}-${groupIndex}`)}
                </p>
              )
            )}
          </div>
        );
      })}
    </div>
  );
}
