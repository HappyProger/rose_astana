"use client";

import { keepPreviousData, useQuery } from "@tanstack/react-query";
import { Search } from "lucide-react";
import Link from "next/link";
import { useTranslations } from "next-intl";
import { useState } from "react";

import { useAdminLocale } from "@/features/admin-locale/admin-locale-provider";
import { adminList } from "@/shared/api/admin-client";
import type { AdminOrderListItem, PaginationMeta } from "@/shared/api/types";
import {
  dateOnly,
  dateTime,
  ErrorNotice,
  money,
  PageHeader,
  TableShell,
  TableSkeleton,
  Td,
  Th,
} from "@/shared/ui/admin";
import { Button } from "@/shared/ui/button";
import { Input } from "@/shared/ui/input";
import { cn } from "@/shared/lib/cn";
import { Badge } from "@/shared/ui/primitives";

import { ORDER_STATUSES, OrderStatusBadge, useOrderStatuses } from "./status";

const PER_PAGE = 20;

export default function OrdersPage() {
  const t = useTranslations("admin.orders");
  const common = useTranslations("admin.common");
  const { label: statusLabel } = useOrderStatuses();
  const { locale } = useAdminLocale();
  const [status, setStatus] = useState<string>("");
  const [search, setSearch] = useState("");
  // Kept separate from `search` so the list refetches when the admin submits,
  // not on every keystroke.
  const [appliedSearch, setAppliedSearch] = useState("");
  const [page, setPage] = useState(1);

  const orders = useQuery({
    queryKey: ["admin", "orders", { status, search: appliedSearch, page }],
    queryFn: () =>
      adminList<AdminOrderListItem[]>("/admin/orders", {
        query: {
          status: status || undefined,
          search: appliedSearch || undefined,
          page,
          per_page: PER_PAGE,
        },
      }),
    // Keeps the previous page visible while the next one loads, so paging
    // does not blank the table and jump the scroll position.
    placeholderData: keepPreviousData,
  });

  const meta: PaginationMeta | undefined = orders.data?.meta;
  const items = orders.data?.data ?? [];

  function applyFilter(next: { status?: string }) {
    if (next.status !== undefined) setStatus(next.status);
    setPage(1);
  }

  return (
    <>
      <PageHeader
        title={t("title")}
        description={meta ? common("total", { count: meta.total }) : undefined}
      />

      <div className="mb-6 space-y-4">
        <div className="flex flex-wrap gap-2">
          <FilterChip
            active={status === ""}
            onClick={() => applyFilter({ status: "" })}
          >
            {common("all")}
          </FilterChip>
          {ORDER_STATUSES.map((entry) => (
            <FilterChip
              key={entry.value}
              active={status === entry.value}
              onClick={() => applyFilter({ status: entry.value })}
            >
              {statusLabel(entry.value)}
            </FilterChip>
          ))}
        </div>

        <form
          onSubmit={(event) => {
            event.preventDefault();
            setAppliedSearch(search.trim());
            setPage(1);
          }}
          className="flex max-w-md gap-2"
        >
          <Input
            value={search}
            onChange={(event) => setSearch(event.target.value)}
            placeholder={t("searchPlaceholder")}
            aria-label={t("searchAria")}
          />
          <Button type="submit" aria-label={common("find")}>
            <Search aria-hidden="true" />
          </Button>
        </form>
      </div>

      {orders.isError && <ErrorNotice error={orders.error} />}

      <TableShell>
        <thead>
          <tr>
            <Th>{t("colNumber")}</Th>
            <Th>{t("colCustomer")}</Th>
            <Th>{t("colDelivery")}</Th>
            <Th>{t("colStatus")}</Th>
            <Th className="text-right">{t("colAmount")}</Th>
          </tr>
        </thead>

        {orders.isPending ? (
          <TableSkeleton rows={8} cols={5} />
        ) : (
          <tbody>
            {items.length === 0 ? (
              <tr>
                <Td className="py-10 text-center text-foreground-subtle">
                  {t("noResults")}
                </Td>
                <Td /><Td /><Td /><Td />
              </tr>
            ) : (
              items.map((order) => (
                <tr key={order.id} className="transition-colors hover:bg-surface-muted/50">
                  <Td>
                    <Link
                      href={`/admin/orders/${order.id}`}
                      className="font-medium text-primary hover:underline"
                    >
                      {order.order_number}
                    </Link>
                    <p className="text-xs text-foreground-subtle">
                      {dateTime(order.created_at, locale)}
                    </p>
                    {order.notification_status && (
                      <div className="mt-1">
                        <Badge tone={notificationTone(order.notification_status)}>
                          {notificationLabel(t, order.notification_status)}
                        </Badge>
                      </div>
                    )}
                  </Td>

                  <Td>
                    <p>{order.customer_name}</p>
                    <a
                      href={`tel:${order.customer_phone}`}
                      className="text-xs text-foreground-subtle hover:text-primary"
                    >
                      {order.customer_phone}
                    </a>
                    {order.is_gift && (
                      <div className="mt-1">
                        <Badge tone="neutral">🎁 {t("gift")}</Badge>
                      </div>
                    )}
                  </Td>

                  <Td>
                    <p>{dateOnly(order.delivery_date, locale)}</p>
                    <p className="text-xs text-foreground-subtle">
                      {order.delivery_time_slot}
                    </p>
                  </Td>

                  <Td>
                    <OrderStatusBadge status={order.status} />
                  </Td>

                  <Td className="text-right font-medium tabular-nums">
                    {money(order.total, locale)}
                  </Td>
                </tr>
              ))
            )}
          </tbody>
        )}
      </TableShell>

      {meta && meta.total_pages > 1 && (
        <div className="mt-6 flex items-center justify-center gap-3">
          <Button
            variant="outline"
            size="sm"
            disabled={!meta.has_prev}
            onClick={() => setPage((current) => current - 1)}
          >
            {common("prev")}
          </Button>
          <span className="text-sm text-foreground-muted">
            {common("pageOf", { page: meta.page, pages: meta.total_pages })}
          </span>
          <Button
            variant="outline"
            size="sm"
            disabled={!meta.has_next}
            onClick={() => setPage((current) => current + 1)}
          >
            {common("next")}
          </Button>
        </div>
      )}
    </>
  );
}

// Notification badges mirror the announcement lifecycle in the outbox: queued,
// delivered, or rejected. No known status/empty means the order predates the
// bot, so there is simply nothing to show.
function notificationTone(status: string): "success" | "warning" | "danger" {
  switch (status) {
    case "sent":
      return "success";
    case "pending":
      return "warning";
    default:
      return "danger";
  }
}

function notificationLabel(t: (key: string) => string, status: string): string {
  switch (status) {
    case "sent":
      return t("notiSent");
    case "pending":
      return t("notiPending");
    default:
      return t("notiFailed");
  }
}

function FilterChip({
  active,
  onClick,
  children,
}: {
  active: boolean;
  onClick: () => void;
  children: React.ReactNode;
}) {
  return (
    <button
      type="button"
      onClick={onClick}
      aria-pressed={active}
      className={cn(
        "rounded-[var(--radius-pill)] px-4 py-1.5 text-sm transition-colors",
        active
          ? "bg-primary text-primary-foreground"
          : "bg-surface-muted text-foreground-muted hover:text-foreground",
      )}
    >
      {children}
    </button>
  );
}
