"use client";

import { useState, type FormEvent } from "react";

import Button from "@/components/ui/Button";
import Input from "@/components/ui/Input";
import Select from "@/components/ui/Select";
import ReducedTransparencyToggle from "@/components/layout/ReducedTransparencyToggle";
import ThemeToggle from "@/components/layout/ThemeToggle";
import { ApiError, apiFetch } from "@/lib/api/client";
import { useAuth } from "@/lib/auth/AuthProvider";
import type { AuthUser } from "@/lib/auth/types";

import styles from "./auth.module.css";

const TIMEZONES = [
  "Asia/Ho_Chi_Minh",
  "Asia/Tokyo",
  "Asia/Seoul",
  "Asia/Bangkok",
  "Asia/Kolkata",
  "UTC",
  "Europe/London",
  "Europe/Paris",
  "America/New_York",
  "America/Los_Angeles",
];

function policyError(password: string): string | null {
  if (!password) return "Mật khẩu không được để trống.";
  const length = [...password].length;
  if (length < 8 || length > 128) return "Mật khẩu phải từ 8 đến 128 ký tự.";
  if (!/[a-zA-ZÀ-ỹ]/.test(password) || !/[0-9]/.test(password)) {
    return "Mật khẩu phải gồm ít nhất một chữ cái và một chữ số.";
  }
  return null;
}

export default function ProfileContent() {
  const { user, setUser, logout } = useAuth();

  const [tenHienThi, setTenHienThi] = useState(user?.tenHienThi ?? "");
  const [muiGio, setMuiGio] = useState(user?.muiGio || "Asia/Ho_Chi_Minh");
  const [profileErrors, setProfileErrors] = useState<Record<string, string>>({});
  const [profileError, setProfileError] = useState<string | null>(null);
  const [profileSaved, setProfileSaved] = useState<string | null>(null);
  const [profileBusy, setProfileBusy] = useState(false);

  const [resendBusy, setResendBusy] = useState(false);
  const [resendMessage, setResendMessage] = useState<string | null>(null);
  const [resendError, setResendError] = useState<string | null>(null);

  const [passwordOpen, setPasswordOpen] = useState(false);
  const [currentPassword, setCurrentPassword] = useState("");
  const [newPassword, setNewPassword] = useState("");
  const [confirmPassword, setConfirmPassword] = useState("");
  const [passwordErrors, setPasswordErrors] = useState<Record<string, string>>({});
  const [passwordError, setPasswordError] = useState<string | null>(null);
  const [passwordMessage, setPasswordMessage] = useState<string | null>(null);
  const [passwordBusy, setPasswordBusy] = useState(false);
  const [logoutBusy, setLogoutBusy] = useState(false);

  if (!user) return null;

  const timezoneOptions = TIMEZONES.includes(muiGio) ? TIMEZONES : [muiGio, ...TIMEZONES];
  const displayName = user.tenHienThi?.trim() || user.email;
  const initial = displayName.charAt(0).toUpperCase();

  const saveProfile = async (event: FormEvent) => {
    event.preventDefault();
    setProfileSaved(null);
    setProfileError(null);
    setProfileErrors({});
    setProfileBusy(true);
    try {
      const updated = await apiFetch<AuthUser>("/me/profile", {
        method: "PATCH",
        body: { tenHienThi: tenHienThi.trim(), muiGio },
      });
      setUser(updated);
      setTenHienThi(updated.tenHienThi ?? "");
      setMuiGio(updated.muiGio || muiGio);
      setProfileSaved("Đã lưu hồ sơ.");
    } catch (err) {
      if (err instanceof ApiError && err.code === "VALIDATION_ERROR" && Array.isArray(err.details)) {
        const next: Record<string, string> = {};
        for (const item of err.details as Array<{ field?: string; message?: string }>) {
          if (item.field && item.message) next[item.field] = item.message;
        }
        setProfileErrors(next);
        setProfileError(err.message);
      } else {
        setProfileError(err instanceof ApiError ? err.message : "Không thể lưu hồ sơ. Vui lòng thử lại.");
      }
    } finally {
      setProfileBusy(false);
    }
  };

  const resendVerification = async () => {
    setResendBusy(true);
    setResendError(null);
    setResendMessage(null);
    try {
      await apiFetch<{ status: string }>("/auth/verify-email/resend", { method: "POST", body: {} });
      setResendMessage("Đã gửi lại email xác minh.");
    } catch (err) {
      setResendError(err instanceof ApiError ? err.message : "Không thể gửi lại email xác minh.");
    } finally {
      setResendBusy(false);
    }
  };

  const savePassword = async (event: FormEvent) => {
    event.preventDefault();
    setPasswordMessage(null);
    setPasswordError(null);
    const errors: Record<string, string> = {};
    if (!currentPassword) errors.currentPassword = "Mật khẩu hiện tại không được để trống.";
    const policy = policyError(newPassword);
    if (policy) errors.newPassword = policy;
    if (newPassword !== confirmPassword) errors.confirmPassword = "Mật khẩu nhập lại không khớp.";
    setPasswordErrors(errors);
    if (Object.keys(errors).length > 0) return;
    setPasswordBusy(true);
    try {
      await apiFetch<{ status: string }>("/me/change-password", {
        method: "POST",
        body: { currentPassword, newPassword },
      });
      setPasswordOpen(false);
      setCurrentPassword("");
      setNewPassword("");
      setConfirmPassword("");
      setPasswordMessage("Đã đổi mật khẩu. Các phiên khác đã được đăng xuất.");
    } catch (err) {
      if (err instanceof ApiError && err.code === "VALIDATION_ERROR" && Array.isArray(err.details)) {
        const next: Record<string, string> = {};
        for (const item of err.details as Array<{ field?: string; message?: string }>) {
          if (item.field && item.message) next[item.field] = item.message;
        }
        setPasswordErrors(next);
        if (Object.keys(next).length === 0) setPasswordError(err.message);
      } else {
        setPasswordError(err instanceof ApiError ? err.message : "Không thể đổi mật khẩu. Vui lòng thử lại.");
      }
    } finally {
      setPasswordBusy(false);
    }
  };

  const handleLogout = async () => {
    setLogoutBusy(true);
    try {
      await logout();
      // eslint-disable-next-line @next/next/no-location-assign-relative-destination -- đăng xuất cần tải lại sạch để xoá mọi trạng thái client
      window.location.href = "/";
    } catch {
      setLogoutBusy(false);
    }
  };

  return (
    <main id="main" className={styles.profileMain}>
      <div className={styles.profileHeader}>
        <h1 className={styles.profileTitle}>Hồ sơ</h1>
        <p className={styles.profileSubtitle}>Quản lý thông tin cá nhân, bảo mật và giao diện đọc.</p>
      </div>

      {!user.emailDaXacMinh ? (
        <div className={`${styles.banner} ${styles.warningBanner}`} role="status">
          <span>Email của bạn chưa được xác minh.</span>
          <Button variant="secondary" size="small" onClick={() => void resendVerification()} disabled={resendBusy}>
            {resendBusy ? "Đang gửi…" : "Gửi lại email"}
          </Button>
        </div>
      ) : null}
      {resendMessage ? (
        <div className={`${styles.banner} ${styles.successBanner}`} role="status">
          {resendMessage}
        </div>
      ) : null}
      {resendError ? (
        <div className={`${styles.banner} ${styles.errorBanner}`} role="alert">
          {resendError}
        </div>
      ) : null}

      <section className={styles.profileCard} aria-labelledby="profile-info-title">
        <h2 id="profile-info-title" className={styles.sectionTitle}>
          Thông tin cá nhân
        </h2>
        <div className={styles.profileIdentity}>
          <span className={styles.avatar} aria-hidden="true">
            {initial}
          </span>
          <p className={styles.profileEmail}>{user.email}</p>
        </div>
        {profileError ? (
          <div className={`${styles.banner} ${styles.errorBanner}`} role="alert">
            {profileError}
          </div>
        ) : null}
        {profileSaved ? (
          <div className={`${styles.banner} ${styles.successBanner}`} role="status">
            {profileSaved}
          </div>
        ) : null}
        <form onSubmit={(event) => void saveProfile(event)} noValidate>
          <Input
            label="Email"
            value={user.email}
            readOnly
            helper="Email không thay đổi được trong phiên bản này."
          />
          <Input
            label="Tên hiển thị"
            value={tenHienThi}
            error={profileErrors.tenHienThi}
            onChange={(event) => setTenHienThi(event.target.value)}
          />
          <div className={styles.row}>
            <Select
              label="Múi giờ"
              value={muiGio}
              error={profileErrors.muiGio}
              onChange={(event) => setMuiGio(event.target.value)}
            >
              {timezoneOptions.map((tz) => (
                <option key={tz} value={tz}>
                  {tz}
                </option>
              ))}
            </Select>
          </div>
          <div className={styles.formActions}>
            <Button type="submit" disabled={profileBusy}>
              {profileBusy ? "Đang lưu…" : "Lưu thay đổi"}
            </Button>
          </div>
        </form>
      </section>

      <section className={styles.profileCard} aria-labelledby="profile-security-title">
        <h2 id="profile-security-title" className={styles.sectionTitle}>
          Bảo mật
        </h2>
        {user.coMatKhau ? (
          <>
            <p className={styles.sectionNote}>Đổi mật khẩu sẽ đăng xuất các phiên khác.</p>
            {passwordMessage ? (
              <div className={`${styles.banner} ${styles.successBanner}`} role="status">
                {passwordMessage}
              </div>
            ) : null}
            {!passwordOpen ? (
              <div className={styles.formActions}>
                <Button variant="secondary" onClick={() => setPasswordOpen(true)}>
                  Đổi mật khẩu
                </Button>
              </div>
            ) : (
              <form onSubmit={(event) => void savePassword(event)} noValidate>
                {passwordError ? (
                  <div className={`${styles.banner} ${styles.errorBanner}`} role="alert">
                    {passwordError}
                  </div>
                ) : null}
                <Input
                  label="Mật khẩu hiện tại"
                  type="password"
                  autoComplete="current-password"
                  value={currentPassword}
                  error={passwordErrors.currentPassword}
                  onChange={(event) => setCurrentPassword(event.target.value)}
                />
                <div className={styles.row}>
                  <Input
                    label="Mật khẩu mới"
                    type="password"
                    autoComplete="new-password"
                    value={newPassword}
                    error={passwordErrors.newPassword}
                    onChange={(event) => setNewPassword(event.target.value)}
                  />
                  <Input
                    label="Nhập lại mật khẩu mới"
                    type="password"
                    autoComplete="new-password"
                    value={confirmPassword}
                    error={passwordErrors.confirmPassword}
                    onChange={(event) => setConfirmPassword(event.target.value)}
                  />
                </div>
                <div className={styles.formActions}>
                  <Button type="submit" disabled={passwordBusy}>
                    {passwordBusy ? "Đang lưu…" : "Lưu mật khẩu"}
                  </Button>
                  <Button variant="ghost" onClick={() => setPasswordOpen(false)} disabled={passwordBusy}>
                    Huỷ
                  </Button>
                </div>
              </form>
            )}
          </>
        ) : (
          <p className={styles.note}>Tài khoản đăng nhập bằng Google không có mật khẩu để đổi.</p>
        )}
        <div className={styles.formActions}>
          <Button variant="secondary" onClick={() => void handleLogout()} disabled={logoutBusy}>
            {logoutBusy ? "Đang đăng xuất…" : "Đăng xuất"}
          </Button>
        </div>
      </section>

      <section className={styles.profileCard} aria-labelledby="profile-appearance-title">
        <h2 id="profile-appearance-title" className={styles.sectionTitle}>
          Giao diện
        </h2>
        <div className={styles.appearanceRow}>
          <ThemeToggle />
          <ReducedTransparencyToggle />
        </div>
      </section>
    </main>
  );
}
