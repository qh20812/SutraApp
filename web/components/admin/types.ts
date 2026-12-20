export interface BoItem {
  id: string;
  slug: string;
  ten: string;
  hePhai: string;
  mauTrinhBay: string;
  thuTu: number;
  daXoa?: boolean;
}

export interface NhomKinhItem {
  id: string;
  boId: string;
  chaId?: string | null;
  ten: string;
  slug: string;
  toTienIds?: string[];
  thuTu: number;
  children?: NhomKinhItem[];
}

export interface KinhDoan {
  id?: string;
  noiDung: string;
}

export interface KinhMucCon {
  id?: string;
  loai: string;
  ten: string;
  nhanGhiDe?: string;
  slug?: string;
  thuTu?: number;
  doan?: KinhDoan[];
}

export interface KinhDetailData {
  id?: string;
  slug: string;
  ten: string;
  boId: string;
  nhomKinhId?: string | null;
  nhanSoKinh?: string;
  anhBia?: string;
  tagIds?: string[];
  trangThai: string;
  thuTu: number;
  phienBan: number;
  mucCons: KinhMucCon[];
  nhomKinhToTien?: NhomKinhItem[];
}

export interface KinhListItemData {
  id: string;
  slug: string;
  ten: string;
  boId: string;
  boTen: string;
  hePhai: string;
  mauTrinhBay: string;
  trangThai: string;
  thuTu: number;
  soMucCon: number;
}

export interface ChuDeItem {
  id: string;
  slug: string;
  ten: string;
  thuTu: number;
  daXoa?: boolean;
}

export interface TagItem {
  id: string;
  slug: string;
  ten: string;
  daXoa?: boolean;
}

export interface TruyenDoan {
  id?: string;
  noiDung: string;
}

export interface TruyenDetailData {
  id?: string;
  slug: string;
  ten: string;
  nguonTrichDan?: string;
  chuDe: string[];
  anhBia?: string;
  trangThai: string;
  thuTu: number;
  phienBan: number;
  xuatBanLuc?: string;
  doan: TruyenDoan[];
}

export interface TruyenListItemData {
  id: string;
  slug: string;
  ten: string;
  chuDe: string[];
  trangThai: string;
  thuTu: number;
  soDoan: number;
  xuatBanLuc?: string;
}

export interface ThanChuDetailData {
  id?: string;
  slug: string;
  ten: string;
  loaiChu: string;
  loiChu: string;
  yNghiaCongDung: string;
  cachTung: string;
  soLanGoiY: number;
  nguon: string;
  kinhLienQuanId?: string | null;
  kinhLienQuan?: { id: string; slug: string; ten: string; anhBia?: string } | null;
  tagIds?: string[];
  anhBia?: string;
  trangThai: string;
  thuTu: number;
  phienBan: number;
  xuatBanLuc?: string;
}

export interface ThanChuListItemData {
  id: string;
  slug: string;
  ten: string;
  loaiChu: string;
  loiChu: string;
  yNghiaCongDung: string;
  cachTung: string;
  soLanGoiY: number;
  nguon: string;
  kinhLienQuanId?: string | null;
  tagIds?: string[];
  anhBia?: string;
  trangThai: string;
  thuTu: number;
}

export interface KinhOptionItem {
  id: string;
  ten: string;
  slug?: string;
}
