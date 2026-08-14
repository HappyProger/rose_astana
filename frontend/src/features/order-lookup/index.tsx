"use client";

import { useMutation } from "@tanstack/react-query";
import { Loader2, Search } from "lucide-react";
import { useTranslations } from "next-intl";
import { useState } from "react";

import type { Locale } from "@/i18n/routing";
import { ApiError, apiGet } from "@/shared/api/client";
import type { Order, OrderStatus } from "@/shared/api/types";
import { formatDate, formatPrice, normalisePhone } from "@/shared/lib/format";
import { Button } from "@/shared/ui/button";
import { Field, Input } from "@/shared/ui/input";
import { PhoneInput } from "@/shared/ui/phone-input";
import { Badge, Separator } from "@/shared/ui/primitives";

const STATUS_TONE: Record<
  OrderStatus,
  "neutral" | "primary" | "success" | "warning" | "danger"
> = {
  new: "primary",
  confirmed: "primary",
  assembling: "warning",
  delivering: "warning",
  completed: "success",
  cancelled: "danger",
};

/**
 * Looks up an order by number and phone.
 *
 * Both are required by the API on purpose: order numbers are sequential, so a
 * number alone would let anyone walk the range and read other customers'
 * addresses and phone numbers.
 */
export function OrderLookup({
  locale,
  defaultNumber = "",
}: {
  locale: Locale;
  defaultNumber?: string;
}) {
  const t = useTranslations("order");
  const te = useTranslations("errors");

  const [number, setNumber] = useState(defaultNumber);
  const [phone, setPhone] = useState("");
  const [notFound, setNotFound] = useState(false);

  const lookup = useMutation({
    mutationFn: () =>
      apiGet<Order>("/orders/track", {
        locale,
        query: { number: number.trim(), phone: normalisePhone(phone) },
      }),
    onMutate: () => setNotFound(false),
    onError: (error) => {
      // A wrong number-and-phone pair is the expected case here, not a
      // failure worth a toast; it is shown inline instead.
      if (error instanceof ApiError && error.code === "not_found") {
        setNotFound(true);
      }
    },
  });

  const order = lookup.data;

  return (
    <div className="space-y-6">
      <div>
        <h2 className="font-display text-2xl">{t("trackTitle")}</h2>
        <p className="mt-1.5 text-sm text-foreground-muted">{t("trackHint")}</p>
      </div>

      <form
        onSubmit={(event) => {
          event.preventDefault();
          if (number.trim() && phone.trim()) lookup.mutate();
        }}
        className="grid gap-4 sm:grid-cols-2"
      >
        <Field label={t("orderNumber")} htmlFor="order-number" required>
          <Input
            id="order-number"
            value={number}
            onChange={(event) => setNumber(event.target.value)}
            placeholder="GLD-260807-0001"
            autoComplete="off"
          />
        </Field>

        <Field label={t("phone")} htmlFor="order-phone" required>
          <PhoneInput id="order-phone" value={phone} onChange={setPhone} />
        </Field>

        <div className="sm:col-span-2">
          <Button
            type="submit"
            disabled={lookup.isPending || !number.trim() || !phone.trim()}
          >
            {lookup.isPending ? (
              <Loader2 className="animate-spin" aria-hidden="true" />
            ) : (
              <Search aria-hidden="true" />
            )}
            {t("track")}
          </Button>
        </div>
      </form>

      {notFound && (
        <p role="alert" className="rounded-lg bg-danger-soft px-4 py-3 text-sm text-danger">
          {t("notFound")}
        </p>
      )}

      {lookup.isError && !notFound && (
        <p role="alert" className="rounded-lg bg-danger-soft px-4 py-3 text-sm text-danger">
          {te("generic")}
        </p>
      )}

      {order && (
        <div className="space-y-4">
          <Separator />

          <div className="flex flex-wrap items-center justify-between gap-3">
            <span className="font-display text-xl">{order.order_number}</span>
            <Badge tone={STATUS_TONE[order.status]}>
              {t(
                `status${order.status[0].toUpperCase()}${order.status.slice(1)}` as
                  | "statusNew"
                  | "statusConfirmed"
                  | "statusAssembling"
                  | "statusDelivering"
                  | "statusCompleted"
                  | "statusCancelled",
              )}
            </Badge>
          </div>

          <dl className="space-y-2 text-sm">
            <div className="flex justify-between gap-4">
              <dt className="text-foreground-muted">{t("deliveryTo")}</dt>
              <dd className="text-right">
                {formatDate(order.delivery_date, locale)},{" "}
                {order.delivery_time_slot}
              </dd>
            </div>
            <div className="flex justify-between gap-4">
              <dt className="text-foreground-muted">{t("placedAt")}</dt>
              <dd>{formatDate(order.created_at, locale)}</dd>
            </div>
          </dl>

          <Separator />

          <ul className="space-y-2 text-sm">
            {order.items.map((item, index) => (
              <li key={`${item.slug}-${index}`} className="flex justify-between gap-4">
                <span className="text-foreground-muted">
                  {item.name}
                  <span className="text-foreground-subtle"> × {item.quantity}</span>
                </span>
                <span className="shrink-0">{formatPrice(item.total, locale)}</span>
              </li>
            ))}
          </ul>

          <Separator />

          <div className="flex justify-between text-base font-medium">
            <span>{order.order_number}</span>
            <span>{formatPrice(order.total, locale)}</span>
          </div>
        </div>
      )}
    </div>
  );
}
