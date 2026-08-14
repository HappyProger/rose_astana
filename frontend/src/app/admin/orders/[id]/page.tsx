"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { ArrowLeft, Loader2 } from "lucide-react";
import Link from "next/link";
import { useParams } from "next/navigation";
import { useTranslations } from "next-intl";
import { toast } from "sonner";

import { useAdminLocale } from "@/features/admin-locale/admin-locale-provider";
import { adminApi } from "@/shared/api/admin-client";
import { ApiError } from "@/shared/api/client";
import type { Order, OrderStatus } from "@/shared/api/types";
import {
  dateOnly,
  dateTime,
  ErrorNotice,
  money,
  PageHeader,
} from "@/shared/ui/admin";

import { Card, CardBody, Separator, Skeleton } from "@/shared/ui/primitives";

import { ORDER_STATUSES, OrderStatusBadge, useOrderStatuses } from "../status";

export default function OrderDetailPage() {
  const params = useParams<{ id: string }>();
  const queryClient = useQueryClient();
  const t = useTranslations("admin.orders");
  const payment = useTranslations("admin.paymentMethods");
  const { label: statusLabel } = useOrderStatuses();
  const { locale } = useAdminLocale();

  const order = useQuery({
    queryKey: ["admin", "order", params.id],
    queryFn: () => adminApi.get<Order>(`/admin/orders/${params.id}`),
  });

  const updateStatus = useMutation({
    mutationFn: (status: OrderStatus) =>
      adminApi.patch<Order>(`/admin/orders/${params.id}/status`, {
        body: { status },
      }),

    onSuccess: (updated) => {
      queryClient.setQueryData(["admin", "order", params.id], updated);
      // The list and the dashboard counters both show status, so they are
      // stale the moment this changes.
      void queryClient.invalidateQueries({ queryKey: ["admin", "orders"] });
      void queryClient.invalidateQueries({ queryKey: ["admin", "stats"] });
      toast.success(t("statusUpdated"));
    },

    onError: (error) =>
      toast.error(
        error instanceof ApiError ? error.message : t("statusUpdateFailed"),
      ),
  });

  if (order.isPending) {
    return (
      <>
        <Skeleton className="h-9 w-64" />
        <Skeleton className="mt-8 h-96 w-full" />
      </>
    );
  }

  if (order.isError) return <ErrorNotice error={order.error} />;

  const data = order.data;

  return (
    <>
      <Link
        href="/admin/orders"
        className="mb-4 inline-flex items-center gap-1.5 text-sm text-foreground-muted transition-colors hover:text-primary"
      >
        <ArrowLeft className="size-4" aria-hidden="true" />
        {t("backToList")}
      </Link>

      <PageHeader
        title={data.order_number}
        description={t("placed", { date: dateTime(data.created_at, locale) })}
        action={<OrderStatusBadge status={data.status} />}
      />

      <div className="grid gap-6 lg:grid-cols-[1fr_20rem]">
        <div className="space-y-6">
          <Card>
            <CardBody>
              <h2 className="font-display text-xl">{t("orderItems")}</h2>

              <ul className="mt-4 divide-y divide-border">
                {data.items.map((item, index) => (
                  <li
                    key={`${item.slug}-${index}`}
                    className="flex items-baseline justify-between gap-4 py-3"
                  >
                    <div className="min-w-0">
                      <p className="truncate">{item.name}</p>
                      <p className="text-xs text-foreground-subtle">
                        {money(item.unit_price, locale)} × {item.quantity}
                      </p>
                    </div>
                    <span className="shrink-0 font-medium tabular-nums">
                      {money(item.total, locale)}
                    </span>
                  </li>
                ))}
              </ul>

              <Separator className="my-4" />

              <dl className="space-y-2 text-sm">
                <div className="flex justify-between">
                  <dt className="text-foreground-muted">{t("subtotal")}</dt>
                  <dd className="tabular-nums">{money(data.subtotal, locale)}</dd>
                </div>
                <div className="flex justify-between">
                  <dt className="text-foreground-muted">{t("delivery")}</dt>
                  <dd className="tabular-nums">
                    {data.delivery_fee === 0
                      ? t("free")
                      : money(data.delivery_fee, locale)}
                  </dd>
                </div>
                <div className="flex justify-between pt-2 text-base font-medium">
                  <dt>{t("total")}</dt>
                  <dd className="tabular-nums">{money(data.total, locale)}</dd>
                </div>
              </dl>
            </CardBody>
          </Card>

          {data.comment && (
            <Card>
              <CardBody>
                <h2 className="font-display text-xl">{t("clientComment")}</h2>
                <p className="mt-3 whitespace-pre-line text-sm text-foreground-muted">
                  {data.comment}
                </p>
              </CardBody>
            </Card>
          )}
        </div>

        <div className="space-y-6">
          <Card>
            <CardBody>
              <h2 className="font-display text-xl">{t("status")}</h2>

              <div className="mt-4 space-y-2">
                {ORDER_STATUSES.map((entry) => {
                  const current = entry.value === data.status;

                  return (
                    <button
                      key={entry.value}
                      type="button"
                      disabled={current || updateStatus.isPending}
                      onClick={() => updateStatus.mutate(entry.value)}
                      className={
                        current
                          ? "flex w-full items-center gap-2 rounded-xl bg-primary-soft px-3 py-2.5 text-sm font-medium text-primary"
                          : "flex w-full items-center gap-2 rounded-xl px-3 py-2.5 text-sm text-foreground-muted transition-colors hover:bg-surface-muted hover:text-foreground disabled:opacity-50"
                      }
                    >
                      {updateStatus.isPending &&
                        updateStatus.variables === entry.value && (
                          <Loader2 className="size-3.5 animate-spin" aria-hidden="true" />
                        )}
                      {statusLabel(entry.value)}
                      {current && (
                        <span className="ml-auto text-xs">{t("current")}</span>
                      )}
                    </button>
                  );
                })}
              </div>
            </CardBody>
          </Card>

          <Card>
            <CardBody className="space-y-4">
              <h2 className="font-display text-xl">{t("customer")}</h2>

              <div className="space-y-3 text-sm">
                <Detail label={t("name")} value={data.customer_name} />

                <div>
                  <p className="text-xs uppercase tracking-[0.1em] text-foreground-subtle">
                    {t("phone")}
                  </p>
                  <a
                    href={`tel:${data.customer_phone}`}
                    className="text-primary hover:underline"
                  >
                    {data.customer_phone}
                  </a>
                </div>

                {data.customer_email && (
                  <div>
                    <p className="text-xs uppercase tracking-[0.1em] text-foreground-subtle">
                      {t("email")}
                    </p>
                    <a
                      href={`mailto:${data.customer_email}`}
                      className="text-primary hover:underline"
                    >
                      {data.customer_email}
                    </a>
                  </div>
                )}
              </div>
            </CardBody>
          </Card>

          {data.is_gift && data.recipient_name && (
            <Card>
              <CardBody className="space-y-4">
                <h2 className="font-display text-xl">🎁 {t("gift")}</h2>

                <div className="space-y-3 text-sm">
                  <Detail label={t("giftRecipient")} value={data.recipient_name} />

                  {data.recipient_phone && (
                    <div>
                      <p className="text-xs uppercase tracking-[0.1em] text-foreground-subtle">
                        {t("giftPhone")}
                      </p>
                      <a
                        href={`tel:${data.recipient_phone}`}
                        className="text-primary hover:underline"
                      >
                        {data.recipient_phone}
                      </a>
                    </div>
                  )}
                </div>
              </CardBody>
            </Card>
          )}

          <Card>
            <CardBody className="space-y-4">
              <h2 className="font-display text-xl">{t("delivery")}</h2>

              <div className="space-y-3 text-sm">
                <Detail label={t("address")} value={data.delivery_address} />
                <Detail
                  label={t("dateTime")}
                  value={`${dateOnly(
                    data.delivery_date,
                    locale,
                  )}, ${data.delivery_time_slot}`}
                />
                <Detail
                  label={t("payment")}
                  value={payment(data.payment_method)}
                />
              </div>
            </CardBody>
          </Card>
        </div>
      </div>
    </>
  );
}

function Detail({ label, value }: { label: string; value: string }) {
  return (
    <div>
      <p className="text-xs uppercase tracking-[0.1em] text-foreground-subtle">
        {label}
      </p>
      <p className="mt-0.5">{value}</p>
    </div>
  );
}
