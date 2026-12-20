export const MAU_DAI_THUA = "DaiThua";
export const MAU_NAM_TONG_KINH_ROI = "NamTongKinhRoi";
export const MAU_NAM_TONG_TIEU_BO = "NamTongTieuBo";

const UNITS = ["", "Một", "Hai", "Ba", "Bốn", "Năm", "Sáu", "Bảy", "Tám", "Chín"];

export function soThanhChuVN(n: number): string {
  if (!Number.isInteger(n) || n < 1 || n > 999) return "";
  const parts: string[] = [];
  const hundreds = Math.floor(n / 100);
  const rem = n % 100;
  if (hundreds > 0) parts.push(UNITS[hundreds], "Trăm");
  if (rem === 0) return parts.join(" ");
  if (hundreds > 0 && rem < 10) {
    parts.push("Linh", UNITS[rem]);
    return parts.join(" ");
  }
  const tens = Math.floor(rem / 10);
  const units = rem % 10;
  if (tens === 1) {
    parts.push("Mười");
    if (units > 0) parts.push(units === 5 ? "Lăm" : UNITS[units]);
  } else if (tens >= 2) {
    parts.push(UNITS[tens], "Mươi");
    if (units > 0) {
      if (units === 1) parts.push("Mốt");
      else if (units === 4) parts.push("Tư");
      else if (units === 5) parts.push("Lăm");
      else parts.push(UNITS[units]);
    }
  } else {
    parts.push(UNITS[units]);
  }
  return parts.join(" ");
}

export function nhanSoPhamMacDinh(index: number): string {
  if (index < 1) return "";
  const words = index === 1 ? "Nhất" : index === 4 ? "Tư" : soThanhChuVN(index);
  return words ? `Phẩm Thứ ${words}` : "";
}

export function laMa(n: number): string {
  if (!Number.isInteger(n) || n < 1 || n >= 4000) return "";
  const values = [1000, 900, 500, 400, 100, 90, 50, 40, 10, 9, 5, 4, 1];
  const symbols = ["M", "CM", "D", "CD", "C", "XC", "L", "XL", "X", "IX", "V", "IV", "I"];
  let out = "";
  let rest = n;
  for (let i = 0; i < values.length; i++) {
    while (rest >= values[i]) {
      out += symbols[i];
      rest -= values[i];
    }
  }
  return out;
}

export function nhanTungPhamMacDinh(index: number): string {
  const roman = laMa(index);
  return roman ? `TỤNG PHẨM ${roman}` : "";
}

export function nhanMucConMacDinh(loai: string, index: number): string {
  if (loai === "TungPham") return nhanTungPhamMacDinh(index);
  if (loai === "ToanVan") return "";
  return nhanSoPhamMacDinh(index);
}
