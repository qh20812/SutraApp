import type { Metadata } from "next";
import type { ReactNode } from "react";

import ReducedTransparencyToggle from "@/components/layout/ReducedTransparencyToggle";
import ThemeToggle from "@/components/layout/ThemeToggle";
import UserMenu from "@/components/layout/UserMenu";
import { AuthProvider } from "@/lib/auth/AuthProvider";

import "../styles/fonts.css";
import "../styles/tokens.css";
import "../styles/globals.css";
import "../styles/surfaces.css";
import styles from "./layout.module.css";

export const metadata: Metadata = {
  title: "SutraApp",
  description: "Nền tảng đọc Kinh, Truyện và Thần chú tiếng Việt.",
};

// Chạy đồng bộ trong <head> trước paint để tránh nháy theme/độ trong suốt.
const themeInitScript = `(function(){try{var t=localStorage.getItem("sutraapp-theme");if(t==="light"||t==="dark"){document.documentElement.setAttribute("data-theme",t);}else{document.documentElement.removeAttribute("data-theme");}if(localStorage.getItem("sutraapp-reduced-transparency")==="true"){document.documentElement.setAttribute("data-reduced-transparency","true");}}catch(e){}})();`;

export default function RootLayout({ children }: { children: ReactNode }) {
  return (
    <html lang="vi" suppressHydrationWarning>
      <head>
        <meta name="color-scheme" content="light dark" />
        <link
          rel="preload"
          href="/fonts/BeVietnamPro-400-latin.woff2"
          as="font"
          type="font/woff2"
          crossOrigin="anonymous"
        />
        <link
          rel="preload"
          href="/fonts/NotoSerif-latin.woff2"
          as="font"
          type="font/woff2"
          crossOrigin="anonymous"
        />
        <script dangerouslySetInnerHTML={{ __html: themeInitScript }} />
      </head>
      <body>
        <AuthProvider>
          <a className="skip-link" href="#main">
            Bỏ qua tới nội dung chính
          </a>
          <header className={`glass ${styles.header}`} data-testid="app-header">
            <div className={styles.inner}>
              <span className={styles.brand}>SutraApp</span>
              <div className={styles.controls}>
                <UserMenu />
                <ThemeToggle />
                <ReducedTransparencyToggle />
              </div>
            </div>
          </header>
          {children}
        </AuthProvider>
      </body>
    </html>
  );
}
