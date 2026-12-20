export const DEFAULT_TIME_ZONE = "Asia/Ho_Chi_Minh";

function toDate(value: string | Date): Date | null {
  const date = value instanceof Date ? value : new Date(value);
  return Number.isNaN(date.getTime()) ? null : date;
}

interface DateParts {
  year: string;
  month: string;
  day: string;
  hour: string;
  minute: string;
}

function partsFor(date: Date, timeZone: string): DateParts | null {
  try {
    const formatter = new Intl.DateTimeFormat("en-GB", {
      timeZone,
      year: "numeric",
      month: "2-digit",
      day: "2-digit",
      hour: "2-digit",
      minute: "2-digit",
      hourCycle: "h23",
    });
    const parts: Record<string, string> = {};
    for (const part of formatter.formatToParts(date)) {
      if (part.type !== "literal") parts[part.type] = part.value;
    }
    return {
      year: parts.year ?? "",
      month: parts.month ?? "",
      day: parts.day ?? "",
      hour: parts.hour ?? "",
      minute: parts.minute ?? "",
    };
  } catch {
    return null;
  }
}

export function formatDateVi(value: string | Date, timeZone: string = DEFAULT_TIME_ZONE): string {
  const date = toDate(value);
  if (!date) return "";
  const parts = partsFor(date, timeZone);
  if (!parts) return "";
  return `${parts.day}/${parts.month}/${parts.year}`;
}

export function formatDateTimeVi(value: string | Date, timeZone: string = DEFAULT_TIME_ZONE): string {
  const date = toDate(value);
  if (!date) return "";
  const parts = partsFor(date, timeZone);
  if (!parts) return "";
  return `${parts.day}/${parts.month}/${parts.year} ${parts.hour}:${parts.minute}`;
}

export function dateKeyInTimeZone(value: string | Date, timeZone: string = DEFAULT_TIME_ZONE): string {
  const date = toDate(value);
  if (!date) return "";
  const parts = partsFor(date, timeZone);
  if (!parts) return "";
  return `${parts.year}-${parts.month}-${parts.day}`;
}

export function formatNumberVi(value: number): string {
  return new Intl.NumberFormat("vi-VN").format(value);
}
