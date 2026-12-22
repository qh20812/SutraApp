"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";

import styles from "./AdminSidebar.module.css";

const NAV = [
  { href: "/admin", label: "Tổng quan" },
  { href: "/admin/bo", label: "Bộ" },
  { href: "/admin/nhom-kinh", label: "Nhóm kinh" },
  { href: "/admin/kinh", label: "Kinh" },
  { href: "/admin/truyen", label: "Truyện" },
  { href: "/admin/chu-de", label: "Chủ đề" },
  { href: "/admin/than-chu", label: "Thần chú" },
  { href: "/admin/import", label: "Import" },
  { href: "/admin/nguoi-dung", label: "Người dùng" },
];

export default function AdminSidebar() {
  const pathname = usePathname();
  return (
    <aside className={styles.sidebar} aria-label="Điều hướng quản trị">
      <div className={styles.brandBlock}>
        <span className={styles.brand}>SutraApp</span>
        <span className={styles.role}>Quản trị</span>
      </div>
      <nav aria-label="Các mục quản trị">
        <ul className={styles.navList}>
          {NAV.map((item) => {
            const active =
              item.href === "/admin"
                ? pathname === "/admin"
                : pathname === item.href || pathname.startsWith(`${item.href}/`);
            return (
              <li key={item.href}>
                <Link
                  href={item.href}
                  className={`${styles.navLink} ${active ? styles.active : ""}`}
                  aria-current={active ? "page" : undefined}
                >
                  {item.label}
                </Link>
              </li>
            );
          })}
        </ul>
      </nav>
      <div className={styles.footer}>
        <Link href="/" className={styles.publicLink}>
          Xem trang công khai
        </Link>
      </div>
    </aside>
  );
}
