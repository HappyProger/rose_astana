"use client";

import { keepPreviousData, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Plus, Search } from "lucide-react";
import Image from "next/image";
import Link from "next/link";
import { useTranslations } from "next-intl";
import { useState } from "react";
import { toast } from "sonner";

import { useAdminLocale } from "@/features/admin-locale/admin-locale-provider";
import { adminApi, adminList } from "@/shared/api/admin-client";
import { ApiError } from "@/shared/api/client";
import type { AdminProductListItem, PaginationMeta } from "@/shared/api/types";
import {
  ConfirmDelete,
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
import { Badge } from "@/shared/ui/primitives";

const PER_PAGE = 20;

export default function ProductsPage() {
  const queryClient = useQueryClient();
  const t = useTranslations("admin.products");
  const common = useTranslations("admin.common");
  const { locale } = useAdminLocale();

  const [search, setSearch] = useState("");
  const [appliedSearch, setAppliedSearch] = useState("");
  const [page, setPage] = useState(1);

  const products = useQuery({
    queryKey: ["admin", "products", { search: appliedSearch, page }],
    queryFn: () =>
      adminList<AdminProductListItem[]>("/admin/products", {
        query: { search: appliedSearch || undefined, page, per_page: PER_PAGE },
      }),
    placeholderData: keepPreviousData,
  });

  const remove = useMutation({
    mutationFn: (id: string) => adminApi.delete(`/admin/products/${id}`),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ["admin", "products"] });
      toast.success(t("deleted"));
    },
    onError: (error) =>
      toast.error(
        error instanceof ApiError ? error.message : t("deleteFailed"),
      ),
  });

  const meta: PaginationMeta | undefined = products.data?.meta;
  const items = products.data?.data ?? [];

  return (
    <>
      <PageHeader
        title={t("title")}
        description={meta ? common("total", { count: meta.total }) : undefined}
        action={
          <Button asChild>
            <Link href="/admin/products/new">
              <Plus aria-hidden="true" />
              {t("new")}
            </Link>
          </Button>
        }
      />

      <form
        onSubmit={(event) => {
          event.preventDefault();
          setAppliedSearch(search.trim());
          setPage(1);
        }}
        className="mb-6 flex max-w-md gap-2"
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

      {products.isError && <ErrorNotice error={products.error} />}

      <TableShell>
        <thead>
          <tr>
            <Th className="w-16" />
            <Th>{t("colName")}</Th>
            <Th>{t("colCategory")}</Th>
            <Th className="text-right">{t("colPrice")}</Th>
            <Th className="text-right">{t("colStock")}</Th>
            <Th>{common("Status")}</Th>
            <Th className="w-24" />
          </tr>
        </thead>

        {products.isPending ? (
          <TableSkeleton rows={8} cols={7} />
        ) : (
          <tbody>
            {items.length === 0 ? (
              <tr>
                <Td className="py-10 text-center text-foreground-subtle">
                  {t("noResults")}
                </Td>
                <Td /><Td /><Td /><Td /><Td /><Td />
              </tr>
            ) : (
              items.map((product) => (
                <tr
                  key={product.id}
                  className="transition-colors hover:bg-surface-muted/50"
                >
                  <Td>
                    <div className="relative size-12 overflow-hidden rounded-lg bg-surface-muted">
                      {product.image_url && (
                        <Image
                          src={product.image_url}
                          alt=""
                          fill
                          sizes="48px"
                          className="object-cover"
                        />
                      )}
                    </div>
                  </Td>

                  <Td>
                    <Link
                      href={`/admin/products/${product.id}`}
                      className="font-medium text-primary hover:underline"
                    >
                      {product.name_ru}
                    </Link>
                    <p className="text-xs text-foreground-subtle">
                      {product.name_kk}
                    </p>
                  </Td>

                  <Td className="text-foreground-muted">
                    {product.category_name}
                  </Td>

                  <Td className="text-right tabular-nums">
                    {money(product.price, locale)}
                    {product.old_price && (
                      <p className="text-xs text-foreground-subtle line-through">
                        {money(product.old_price, locale)}
                      </p>
                    )}
                  </Td>

                  <Td
                    className={
                      product.stock_quantity === 0
                        ? "text-right font-medium tabular-nums text-danger"
                        : "text-right tabular-nums"
                    }
                  >
                    {product.stock_quantity}
                  </Td>

                  <Td>
                    <div className="flex flex-wrap gap-1">
                      <Badge tone={product.is_active ? "success" : "neutral"}>
                        {product.is_active ? common("active") : common("hidden")}
                      </Badge>
                      {product.is_featured && (
                        <Badge tone="accent">{common("featured")}</Badge>
                      )}
                    </div>
                  </Td>

                  <Td className="text-right">
                    <ConfirmDelete
                      onConfirm={() => remove.mutate(product.id)}
                      pending={remove.isPending && remove.variables === product.id}
                    />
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
