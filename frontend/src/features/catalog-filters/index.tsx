"use client";

import { SlidersHorizontal, X } from "lucide-react";
import { useTranslations } from "next-intl";
import { useState } from "react";

// next/navigation rather than the locale-aware router: these controls only
// rewrite the query string of the page the visitor is already on, so the real
// resolved path (which already carries any locale prefix) is exactly what
// should be pushed back. next-intl's typed router cannot narrow a pathname
// obtained from a hook to one route, and none of that machinery is needed
// when the route itself is not changing.
import { usePathname, useRouter } from "next/navigation";

import type { Category, PriceRange } from "@/shared/api/types";
import { cn } from "@/shared/lib/cn";
import { withQuery } from "@/shared/lib/query-string";
import { Button } from "@/shared/ui/button";
import { Input } from "@/shared/ui/input";

export interface CatalogSearchParams {
  category_id?: string;
  min_price?: string;
  max_price?: string;
  in_stock?: string;
  sort?: string;
  search?: string;
  page?: string;
}

const SORT_KEYS = [
  "newest",
  "price_asc",
  "price_desc",
  "rating",
  "popular",
  "name",
] as const;

/**
 * Catalog filters.
 *
 * State lives in the URL rather than in component state, so a filtered view is
 * shareable, survives a refresh, and works with the browser's back button —
 * all of which local state would break. Every change is a navigation, which
 * also lets the server re-render the results.
 */
export function CatalogFilters({
  categories,
  priceRange,
  current,
}: {
  categories: Category[];
  priceRange: PriceRange;
  current: CatalogSearchParams;
}) {
  const t = useTranslations("catalog");
  const router = useRouter();
  const pathname = usePathname();

  const [open, setOpen] = useState(false);
  const [minPrice, setMinPrice] = useState(current.min_price ?? "");
  const [maxPrice, setMaxPrice] = useState(current.max_price ?? "");

  function apply(changes: Partial<CatalogSearchParams>) {
    const next: Record<string, string> = {};

    for (const [key, value] of Object.entries({ ...current, ...changes })) {
      if (value !== undefined && value !== "" && value !== null) {
        next[key] = String(value);
      }
    }

    // Any filter change invalidates the current page number: page 4 of the
    // old result set is usually out of range for the new one.
    delete next.page;

    router.push(withQuery(pathname, next));
    setOpen(false);
  }

  function reset() {
    setMinPrice("");
    setMaxPrice("");
    // The search term is deliberately preserved: it is what the visitor
    // typed, not a filter they picked.
    router.push(
      withQuery(pathname, current.search ? { search: current.search } : {}),
    );
    setOpen(false);
  }

  const activeCount = [
    current.category_id,
    current.min_price,
    current.max_price,
    current.in_stock,
  ].filter(Boolean).length;

  return (
    <>
      <div className="flex flex-wrap items-center gap-3">
        <Button
          variant="outline"
          size="sm"
          onClick={() => setOpen((value) => !value)}
          className="lg:hidden"
        >
          <SlidersHorizontal aria-hidden="true" />
          {t("filters")}
          {activeCount > 0 && (
            <span className="ml-1 inline-flex size-5 items-center justify-center rounded-full bg-accent text-[0.6875rem] text-accent-foreground">
              {activeCount}
            </span>
          )}
        </Button>

        <label className="ml-auto flex items-center gap-2 text-sm text-foreground-muted">
          <span className="hidden sm:inline">{t("sort")}</span>
          <select
            value={current.sort ?? "newest"}
            onChange={(event) => apply({ sort: event.target.value })}
            className="h-10 rounded-[var(--radius-pill)] border border-border bg-surface px-4 text-sm text-foreground focus-visible:border-primary"
          >
            {SORT_KEYS.map((key) => (
              <option key={key} value={key}>
                {t(
                  `sort${key
                    .split("_")
                    .map((part) => part[0].toUpperCase() + part.slice(1))
                    .join("")}` as
                    | "sortNewest"
                    | "sortPriceAsc"
                    | "sortPriceDesc"
                    | "sortRating"
                    | "sortPopular"
                    | "sortName",
                )}
              </option>
            ))}
          </select>
        </label>
      </div>

      <div
        className={cn(
          "mt-6 grid gap-8 rounded-[var(--radius-card)] border border-border bg-surface p-6 lg:mt-0 lg:block lg:border-0 lg:bg-transparent lg:p-0",
          !open && "hidden lg:block",
        )}
      >
        <div className="flex items-center justify-between lg:hidden">
          <span className="font-medium">{t("filters")}</span>
          <button
            type="button"
            onClick={() => setOpen(false)}
            aria-label={t("hideFilters")}
            className="inline-flex size-9 items-center justify-center rounded-full text-foreground-muted hover:bg-surface-muted"
          >
            <X className="size-4" aria-hidden="true" />
          </button>
        </div>

        <fieldset className="space-y-3 lg:mb-8">
          <legend className="mb-3 text-xs font-semibold uppercase tracking-[0.15em] text-foreground">
            {t("category")}
          </legend>

          <button
            type="button"
            onClick={() => apply({ category_id: undefined })}
            className={cn(
              "block w-full rounded-lg px-3 py-2 text-left text-sm transition-colors",
              !current.category_id
                ? "bg-primary-soft font-medium text-primary"
                : "text-foreground-muted hover:bg-surface-muted",
            )}
          >
            {t("allCategories")}
          </button>

          {categories.map((category) => (
            <button
              key={category.id}
              type="button"
              onClick={() => apply({ category_id: category.id })}
              className={cn(
                "flex w-full items-center justify-between rounded-lg px-3 py-2 text-left text-sm transition-colors",
                current.category_id === category.id
                  ? "bg-primary-soft font-medium text-primary"
                  : "text-foreground-muted hover:bg-surface-muted",
              )}
            >
              <span>{category.name}</span>
              <span className="text-xs text-foreground-subtle">
                {category.product_count}
              </span>
            </button>
          ))}
        </fieldset>

        <fieldset className="lg:mb-8">
          <legend className="mb-3 text-xs font-semibold uppercase tracking-[0.15em] text-foreground">
            {t("price")}
          </legend>

          <div className="flex items-center gap-2">
            <Input
              type="number"
              inputMode="numeric"
              min={priceRange.min}
              max={priceRange.max}
              value={minPrice}
              onChange={(event) => setMinPrice(event.target.value)}
              placeholder={String(priceRange.min)}
              aria-label={t("priceFrom")}
              className="h-10"
            />
            <span className="text-foreground-subtle">—</span>
            <Input
              type="number"
              inputMode="numeric"
              min={priceRange.min}
              max={priceRange.max}
              value={maxPrice}
              onChange={(event) => setMaxPrice(event.target.value)}
              placeholder={String(priceRange.max)}
              aria-label={t("priceTo")}
              className="h-10"
            />
          </div>

          <Button
            variant="subtle"
            size="sm"
            block
            className="mt-3"
            onClick={() =>
              apply({
                min_price: minPrice || undefined,
                max_price: maxPrice || undefined,
              })
            }
          >
            {t("applyFilters")}
          </Button>
        </fieldset>

        <fieldset className="lg:mb-8">
          <label className="flex cursor-pointer items-center gap-3 text-sm text-foreground">
            <input
              type="checkbox"
              checked={current.in_stock === "true"}
              onChange={(event) =>
                apply({ in_stock: event.target.checked ? "true" : undefined })
              }
              className="size-4 rounded border-border-strong text-primary focus-visible:outline-primary"
            />
            {t("inStockOnly")}
          </label>
        </fieldset>

        {activeCount > 0 && (
          <Button variant="ghost" size="sm" block onClick={reset}>
            {t("resetFilters")}
          </Button>
        )}
      </div>
    </>
  );
}
