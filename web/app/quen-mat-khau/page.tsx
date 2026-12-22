import type { Metadata } from "next";

import ForgotPasswordForm from "@/components/auth/ForgotPasswordForm";

export const metadata: Metadata = {
  title: "Quên mật khẩu — SutraApp",
  robots: { index: false, follow: false },
};

export default function QuenMatKhauPage() {
  return <ForgotPasswordForm />;
}
