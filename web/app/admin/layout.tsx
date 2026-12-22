import type { Metadata } from "next";
import type { ReactNode } from "react";

import AuthGate from "@/components/auth/AuthGate";
import AdminSidebar from "@/components/layout/AdminSidebar";
import { ToastProvider } from "@/components/ui/Toast";

import styles from "./layout.module.css";

export const metadata: Metadata = {
  title: "Quản trị — SutraApp",
  robots: { index: false, follow: false },
};

export default function AdminLayout({ children }: { children: ReactNode }) {
  return (
    <ToastProvider>
      <AuthGate mode="admin">
        <div className={styles.shell}>
          <AdminSidebar />
          <div className={styles.content}>
            <main id="main" className={styles.main}>
              {children}
            </main>
          </div>
        </div>
      </AuthGate>
    </ToastProvider>
  );
}
