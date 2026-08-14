"use client";

import { useTranslations } from "next-intl";

import type { OrderStatus } from "@/shared/api/types";
import { Badge } from "@/shared/ui/primitives";

/**
 * The fulfilment workflow, in the order it actually happens.
 *
 * Mirrors the CHECK constraint on orders.status. Keeping the labels and tones
 * in one map means a status can never be shown with one wording on the list
 * and another on the detail page.
 */
export const ORDER_STATUSES: {
  value: OrderStatus;
  tone: "neutral" | "primary" | "accent" | "success" | "warning" | "danger";
}[] = [
  { value: "new", tone: "accent" },
  { value: "confirmed", tone: "primary" },
  { value: "assembling", tone: "warning" },
  { value: "delivering", tone: "warning" },
  { value: "completed", tone: "success" },
  { value: "cancelled", tone: "danger" },
];

/** Translated labels for every status, driven by the same source of truth. */
export function useOrderStatuses() {
  const t = useTranslations("admin.orderStatus");
  return {
    statuses: ORDER_STATUSES,
    label: (status: OrderStatus) => t(status),
  };
}

export function orderStatusLabel(status: OrderStatus): string {
  return status;
}

export function OrderStatusBadge({ status }: { status: OrderStatus }) {
  const t = useTranslations("admin.orderStatus");
  const entry = ORDER_STATUSES.find((item) => item.value === status);
  return <Badge tone={entry?.tone ?? "neutral"}>{t(status)}</Badge>;
}
