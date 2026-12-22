export interface ReaderMucCon {
  id: string;
  loai: string;
  ten: string;
  slug: string | null;
  nhanHienThi: string;
  thuTu: number;
}

export interface ReaderDoan {
  id: string;
  thuTu: number;
  noiDung: string;
}

export interface ReaderLink {
  slug: string;
  ten: string;
}

export interface ReaderRef {
  ten: string;
  slug: string;
}

export interface KinhReaderData {
  kinh: {
    id: string;
    slug: string;
    ten: string;
    hePhai: string;
    mauTrinhBay: string;
    bo: ReaderRef;
    nhomKinhToTien: ReaderRef[];
    nhanSoKinh: string;
    anhBia?: string;
    tags: string[];
  };
  mucCons: ReaderMucCon[];
  mucConHienTai: {
    mucCon: ReaderMucCon;
    doan: ReaderDoan[];
  };
  mucConTruoc: ReaderLink | null;
  mucConKe: ReaderLink | null;
  kinhKeTiep: ReaderLink | null;
  khach: boolean;
}
