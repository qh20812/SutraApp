"use client";

import type { ReactNode } from "react";

import Modal from "./Modal";

export default function Sheet({
  open,
  title,
  onClose,
  children,
  footer,
}: {
  open: boolean;
  title: string;
  onClose: () => void;
  children: ReactNode;
  footer?: ReactNode;
}) {
  return (
    <Modal open={open} title={title} onClose={onClose} footer={footer} variant="sheet">
      {children}
    </Modal>
  );
}
