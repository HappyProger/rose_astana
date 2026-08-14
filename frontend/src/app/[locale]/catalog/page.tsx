import type { Metadata } from "next";
import { SearchX } from "lucide-react";
import { getTranslations, setRequestLocale } from "next-intl/server";

import { ProductCard } from "@/entities/product/product-card";
import {
  CatalogFilters,
  type CatalogSearchParams,
} from "@/features/catalog-filters";
import { Link } from "@/i18n/navigation";
import type { Locale } from "@/i18n/routing";
import { getCategories, getPriceRange, getProducts } from "@/shared/api/queries";
import { Button } from "@/shared/ui/button";
import { EmptyState } from "@/shared/ui/primitives";
import { Pagination } from "@/shared/ui/pagination";

export async function generateMetadata({
  params,
}: PageProps<"/[locale]/catalog">): Promise<Metadata> {
  const { locale } = await params;
  const t = await getTranslations({ locale, namespace: "catalog" });

  return {
    title: t("title"),
    description: t("subtitle"),
    alternates: {
      canonical: locale === "kk" ? "/kk/katalog" : "/catalog",
      languages: { ru: "/catalog", kk: "/kk/katalog" },
    },
  };
}

export default async function CatalogPage({
  params,
  searchParams,
}: PageProps<"/[locale]/catalog">) {
  const { locale } = await params;
  setRequestLocale(locale);

  const typedLocale = locale as Locale;
  const query = (await searchParams) as CatalogSearchParams;
  const t = await getTranslations({ locale, namespace: "catalog" });

  const page = Number(query.page) || 1;

  const [categories, priceRange, results] = await Promise.all([
    getCategories(locale).catch(() => []),
    getPriceRange().catch(() => ({ min: 0, max: 0 })),
    getProducts(
      {
        category_id: query.category_id,
        min_price: query.min_price ? Number(query.min_price) : undefined,
        max_price: query.max_price ? Number(query.max_price) : undefined,
        in_stock: query.in_stock === "true" ? true : undefined,
        search: query.search,
        sort: query.sort,
        page,
        per_page: 12,
      },
      locale,
    ),
  ]);

  return (
    <div className="container-page py-12 md:py-16">
      <header className="max-w-2xl">
        <h1 className="text-4xl md:text-5xl">{t("title")}</h1>
        <p className="mt-3 text-foreground-muted">{t("subtitle")}</p>
      </header>

      <div className="mt-10 lg:grid lg:grid-cols-[16rem_1fr] lg:gap-12">
        {/* On desktop the filter column is a sibling of the results and stays
            in place while the grid scrolls. */}
        <aside className="lg:sticky lg:top-28 lg:self-start">
          {/* One instance for both breakpoints — the component collapses
              itself behind a toggle below lg. Rendering it twice would
              duplicate its form controls and their labels. */}
          <CatalogFilters
            categories={categories}
            priceRange={priceRange}
            current={query}
          />
        </aside>

        <div className="mt-8 lg:mt-0">
          <p className="mb-6 text-sm text-foreground-muted" aria-live="polite">
            {t("found", { count: results.meta.total })}
          </p>

          {results.items.length === 0 ? (
            <EmptyState
              icon={<SearchX className="size-10" aria-hidden="true" />}
              title={t("empty")}
              description={t("emptyHint")}
              action={
                <Button asChild variant="outline">
                  <Link href="/catalog">{t("resetFilters")}</Link>
                </Button>
              }
            />
          ) : (
            <>
              <div className="grid gap-x-5 gap-y-10 sm:grid-cols-2 xl:grid-cols-3">
                {results.items.map((product, index) => (
                  <ProductCard
                    key={product.id}
                    product={product}
                    locale={typedLocale}
                    priority={index < 3}
                  />
                ))}
              </div>

              <Pagination meta={results.meta} className="mt-16" />
            </>
          )}
        </div>
      </div>
    </div>
  );
}
