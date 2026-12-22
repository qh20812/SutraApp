export interface AuthUser {
  id: string;
  email: string;
  vaiTro: "user" | "admin" | string;
  tenHienThi: string | null;
  anhDaiDien: string | null;
  muiGio: string;
  emailDaXacMinh: boolean;
  coMatKhau: boolean;
  coGoogle: boolean;
  biKhoa: boolean;
}

export interface LoginInput {
  email: string;
  password: string;
}

export interface RegisterInput {
  email: string;
  password: string;
  tenHienThi?: string;
}
