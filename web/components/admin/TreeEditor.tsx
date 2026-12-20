"use client";

import { useState } from "react";
import { ChevronDown, ChevronRight } from "lucide-react";

import Button from "@/components/ui/Button";
import type { NhomKinhItem } from "./types";
import styles from "./admin.module.css";

export interface TreeEditorProps {
  nodes: NhomKinhItem[];
  onAddChild?: (node: NhomKinhItem) => void;
  onEdit?: (node: NhomKinhItem) => void;
  onDelete?: (node: NhomKinhItem) => void;
  onMove?: (node: NhomKinhItem, direction: "up" | "down") => void;
}

function TreeNodeRow({
  node,
  depth,
  props,
  collapsed,
  toggle,
}: {
  node: NhomKinhItem;
  depth: number;
  props: TreeEditorProps;
  collapsed: Record<string, boolean>;
  toggle: (id: string) => void;
}) {
  const children = node.children ?? [];
  const isCollapsed = Boolean(collapsed[node.id]);
  return (
    <li>
      <div className={styles.treeRow} data-depth={depth}>
        <div>
          {children.length > 0 ? (
            <button
              type="button"
              aria-label={isCollapsed ? `Mở ${node.ten}` : `Thu gọn ${node.ten}`}
              aria-expanded={!isCollapsed}
              onClick={() => toggle(node.id)}
              style={{ border: 0, background: "transparent", color: "inherit", minHeight: 32 }}
            >
              {isCollapsed ? (
                <ChevronRight size={18} strokeWidth={1.75} aria-hidden="true" />
              ) : (
                <ChevronDown size={18} strokeWidth={1.75} aria-hidden="true" />
              )}
            </button>
          ) : null}
          <span className={styles.treeName}>{node.ten}</span>{" "}
          <span className={styles.treeMeta}>
            {node.slug} · thứ tự {node.thuTu}
          </span>
        </div>
        <div className={styles.itemActions}>
          {props.onAddChild ? (
            <Button variant="secondary" size="small" onClick={() => props.onAddChild?.(node)}>
              Thêm nhóm con
            </Button>
          ) : null}
          {props.onMove ? (
            <>
              <Button variant="ghost" size="small" onClick={() => props.onMove?.(node, "up")}>
                Lên
              </Button>
              <Button variant="ghost" size="small" onClick={() => props.onMove?.(node, "down")}>
                Xuống
              </Button>
            </>
          ) : null}
          {props.onEdit ? (
            <Button variant="ghost" size="small" onClick={() => props.onEdit?.(node)}>
              Sửa
            </Button>
          ) : null}
          {props.onDelete ? (
            <Button variant="ghost" size="small" onClick={() => props.onDelete?.(node)}>
              Xoá
            </Button>
          ) : null}
        </div>
      </div>
      {children.length > 0 && !isCollapsed ? (
        <ul className={styles.treeChildren}>
          {children.map((child) => (
            <TreeNodeRow
              key={child.id}
              node={child}
              depth={depth + 1}
              props={props}
              collapsed={collapsed}
              toggle={toggle}
            />
          ))}
        </ul>
      ) : null}
    </li>
  );
}

export default function TreeEditor(props: TreeEditorProps) {
  const [collapsed, setCollapsed] = useState<Record<string, boolean>>({});
  const toggle = (id: string) => {
    setCollapsed((prev) => ({ ...prev, [id]: !prev[id] }));
  };
  if (props.nodes.length === 0) {
    return <p className={styles.treeMeta}>Chưa có Nhóm kinh nào trong Bộ này.</p>;
  }
  return (
    <ul className={styles.tree} role="tree" aria-label="Cây Nhóm kinh">
      {props.nodes.map((node) => (
        <TreeNodeRow
          key={node.id}
          node={node}
          depth={0}
          props={props}
          collapsed={collapsed}
          toggle={toggle}
        />
      ))}
    </ul>
  );
}
