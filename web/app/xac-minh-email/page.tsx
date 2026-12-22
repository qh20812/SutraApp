import type { Metadata } from "next";
import { Suspense } from "react";

import VerifyEmailForm from "@/components/auth/VerifyEmailForm";

export const metadata: Metadata = {
  title: "Xác minh email — SutraApp",
  robots: { index: false, follow: false },
};

export default function XacMinhEmailPage() {
  return (
    <Suspense fallback={null}>
      <VerifyEmailForm />
    </Suspense>
  );
}
