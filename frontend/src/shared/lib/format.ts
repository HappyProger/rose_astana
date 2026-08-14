import type { Locale } from "@/i18n/routing";

/**
 * Formats a tenge amount for display.
 *
 * Amounts are whole tenge integers end to end — the API stores and returns
 * them that way — so no division or rounding happens here. Fraction digits are
 * pinned to zero because a florist prices in whole tenge and "18 500,00 ₸"
 * would imply a precision that does not exist.
 */
export function formatPrice(amount: number, locale: Locale): string {
  return new Intl.NumberFormat(locale === "kk" ? "kk-KZ" : "ru-KZ", {
    style: "currency",
    currency: "KZT",
    maximumFractionDigits: 0,
  }).format(amount);
}

/** Formats a YYYY-MM-DD date string for display. */
export function formatDate(value: string | Date, locale: Locale): string {
  const date = typeof value === "string" ? new Date(value) : value;

  return new Intl.DateTimeFormat(locale === "kk" ? "kk-KZ" : "ru-RU", {
    day: "numeric",
    month: "long",
    year: "numeric",
    timeZone: "Asia/Almaty",
  }).format(date);
}

export function formatDateTime(value: string | Date, locale: Locale): string {
  const date = typeof value === "string" ? new Date(value) : value;

  return new Intl.DateTimeFormat(locale === "kk" ? "kk-KZ" : "ru-RU", {
    day: "2-digit",
    month: "2-digit",
    year: "numeric",
    hour: "2-digit",
    minute: "2-digit",
    timeZone: "Asia/Almaty",
  }).format(date);
}

/**
 * Percentage saved against the old price, for a sale badge.
 *
 * Returns null rather than 0 when there is no discount, so a caller renders
 * nothing instead of a "−0%" badge.
 */
export function discountPercent(
  price: number,
  oldPrice: number | null | undefined,
): number | null {
  if (!oldPrice || oldPrice <= price) return null;
  return Math.round(((oldPrice - price) / oldPrice) * 100);
}

/**
 * Normalises a typed phone number to the +7XXXXXXXXXX form the API validates.
 *
 * Kazakh numbers are written locally as 8 (727) ... and internationally as
 * +7 727 ...; both reach the API as the same canonical string, so a customer
 * is never rejected for punctuation.
 */
export function normalisePhone(input: string): string {
  const digits = input.replace(/\D/g, "");

  if (digits.length === 11 && (digits.startsWith("8") || digits.startsWith("7"))) {
    return `+7${digits.slice(1)}`;
  }
  if (digits.length === 10) {
    return `+7${digits}`;
  }
  return input.trim();
}

/** Renders +77011234567 as +7 (701) 123-45-67 for display. */
export function formatPhone(phone: string): string {
  const digits = phone.replace(/\D/g, "");
  if (digits.length !== 11) return phone;

  return `+${digits[0]} (${digits.slice(1, 4)}) ${digits.slice(4, 7)}-${digits.slice(7, 9)}-${digits.slice(9)}`;
}
