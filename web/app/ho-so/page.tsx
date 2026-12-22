import type { Metadata } from "next";

import AuthGate from "@/components/auth/AuthGate";
import ProfileContent from "@/components/auth/ProfileContent";

export const metadata: Metadata = {
  title: "Hồ sơ — SutraApp",
  robots: { index: false, follow: false },
};

export default function HoSoPage() {
  return (
    <AuthGate mode="auth">
      <ProfileContent />
    </AuthGate>
  );
}
