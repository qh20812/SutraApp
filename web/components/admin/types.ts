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
