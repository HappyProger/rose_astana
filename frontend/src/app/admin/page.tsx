"use client";

import { useQuery } from "@tanstack/react-query";
import Link from "next/link";
import { useTranslations } from "next-intl";

import { useAdminLocale } from "@/features/admin-locale/admin-locale-provider";
import { adminApi } from "@/shared/api/admin-client";
import type {
  AdminOrderListItem,
  DashboardStats,
  RevenuePoint,
  TopProduct,
} from "@/shared/api/types";
import {
  dateTime,
  ErrorNotice,
  money,
  PageHeader,
  StatCard,
  TableShell,
  Td,
  Th,
} from "@/shared/ui/admin";
import { Card, CardBody, Skeleton } from "@/shared/ui/primitives";
import { RevenueChart } from "@/widgets/admin-shell/revenue-chart";

import { OrderStatusBadge } from "./orders/status";

const REVENUE_DAYS = 30;

export default function DashboardPage() {
  const t = useTranslations("admin.dashboard");
  const { locale } = useAdminLocale();
  const stats = useQuery({
    queryKey: ["admin", "stats"],
    queryFn: () => adminApi.get<DashboardStats>("/admin/dashboard/stats"),
  });

  const revenue = useQuery({
    queryKey: ["admin", "revenue", REVENUE_DAYS],
    queryFn: () =>
      adminApi.get<RevenuePoint[]>("/admin/dashboard/revenue", {
        query: { days: REVENUE_DAYS },
      }),
  });

  const topProducts = useQuery({
    queryKey: ["admin", "top-products"],
    queryFn: () =>
      adminApi.get<TopProduct[]>("/admin/dashboard/top-products", {
        query: { days: REVENUE_DAYS, limit: 5 },
      }),
  });

  const recentOrders = useQuery({
    queryKey: ["admin", "orders", "recent"],
    queryFn: () =>
      adminApi.get<AdminOrderListItem[]>("/admin/orders", {
        query: { per_page: 6 },
      }),
  });

  return (
    <>
      <PageHeader
        title={t("title")}
        description={t("summary", { days: REVENUE_DAYS })}
      />

      {stats.isError && <ErrorNotice error={stats.error} />}

      <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
        {stats.isPending
          ? Array.from({ length: 4 }, (_, index) => (
              <Skeleton key={index} className="h-28 w-full" />
            ))
          : stats.data && (
              <>
                <StatCard
                  label={t("newOrders")}
                  value={stats.data.new_orders}
                  hint={t("newOrdersHint")}
                  tone={stats.data.new_orders > 0 ? "accent" : "neutral"}
                />
                <StatCard
                  label={t("ordersToday")}
                  value={stats.data.orders_today}
                  hint={t("totalOrders", { count: stats.data.total_orders })}
                />
                <StatCard
                  label={t("revenueMonth")}
                  value={money(stats.data.revenue_this_month, locale)}
                  tone="primary"
                />
                <StatCard
                  label={t("averageOrder")}
                  value={money(stats.data.average_order, locale)}
                />
              </>
            )}
      </div>

      {/* Moderation is easy to forget, so a pending queue is surfaced on the
          dashboard rather than waiting to be discovered in the reviews tab. */}
      {!!stats.data?.pending_reviews && (
        <Link href="/admin/reviews?approved=false" className="mt-4 block">
          <Card className="border-warning/40 bg-warning-soft/40 transition-colors hover:bg-warning-soft/60">
            <CardBody className="flex items-center justify-between py-4">
              <span className="text-sm">
                {t("pendingReviews", { count: stats.data.pending_reviews })}
              </span>
              <span className="text-sm text-primary">{t("checkReviews")}</span>
            </CardBody>
          </Card>
        </Link>
      )}

      <Card className="mt-8">
        <CardBody>
          <h2 className="font-display text-xl">{t("revenueChart")}</h2>

          {revenue.isPending ? (
            <Skeleton className="mt-4 h-60 w-full" />
          ) : revenue.isError ? (
            <ErrorNotice error={revenue.error} />
          ) : (
            <div className="mt-4">
              <RevenueChart points={revenue.data ?? []} />
            </div>
          )}
        </CardBody>
      </Card>

      <div className="mt-8 grid gap-6 xl:grid-cols-2">
        <div>
          <h2 className="mb-4 font-display text-xl">{t("topProducts")}</h2>

          <TableShell>
            <thead>
              <tr>
                <Th>{t("colProduct")}</Th>
                <Th className="text-right">{t("colSold")}</Th>
                <Th className="text-right">{t("colRevenue")}</Th>
              </tr>
            </thead>
            <tbody>
              {topProducts.data?.length ? (
                topProducts.data.map((product) => (
                  <tr key={product.slug}>
                    <Td>{product.name}</Td>
                    <Td className="text-right tabular-nums">
                      {product.units_sold}
                    </Td>
                    <Td className="text-right tabular-nums">
                      {money(product.revenue, locale)}
                    </Td>
                  </tr>
                ))
              ) : (
                <tr>
                  <Td className="text-center text-foreground-subtle">
                    {t("noSales")}
                  </Td>
                  <Td />
                  <Td />
                </tr>
              )}
            </tbody>
          </TableShell>
        </div>

        <div>
          <div className="mb-4 flex items-center justify-between">
            <h2 className="font-display text-xl">{t("recentOrders")}</h2>
            <Link
              href="/admin/orders"
              className="text-sm text-primary hover:underline"
            >
              {t("allOrders")}
            </Link>
          </div>

          <TableShell>
            <thead>
              <tr>
                <Th>{t("colNumber")}</Th>
                <Th>{t("colCustomer")}</Th>
                <Th>{t("colStatus")}</Th>
                <Th className="text-right">{t("colAmount")}</Th>
              </tr>
            </thead>
            <tbody>
              {recentOrders.data?.length ? (
                recentOrders.data.map((order) => (
                  <tr key={order.id}>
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
                    </Td>
                    <Td>{order.customer_name}</Td>
                    <Td>
                      <OrderStatusBadge status={order.status} />
                    </Td>
                    <Td className="text-right tabular-nums">
                      {money(order.total, locale)}
                    </Td>
                  </tr>
                ))
              ) : (
                <tr>
                  <Td className="text-center text-foreground-subtle">
                    {t("noOrders")}
                  </Td>
                  <Td />
                  <Td />
                  <Td />
                </tr>
              )}
            </tbody>
          </TableShell>
        </div>
      </div>
    </>
  );
}
