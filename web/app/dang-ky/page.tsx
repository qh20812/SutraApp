import type { Metadata } from "next";
import { Suspense } from "react";

import RegisterForm from "@/components/auth/RegisterForm";

export const metadata: Metadata = {
  title: "Đăng ký — SutraApp",
  robots: { index: false, follow: false },
};

export default function DangKyPage() {
  return (
    <Suspense fallback={null}>
      <RegisterForm />
    </Suspense>
  );
}
