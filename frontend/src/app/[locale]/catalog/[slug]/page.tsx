import type { Metadata } from "next";
import { SearchX } from "lucide-react";
import { notFound } from "next/navigation";
import { getTranslations, setRequestLocale } from "next-intl/server";

import { ProductCard } from "@/entities/product/product-card";
import {
  CatalogFilters,
  type CatalogSearchParams,
} from "@/features/catalog-filters";
import { Link } from "@/i18n/navigation";
import type { Locale } from "@/i18n/routing";
import { ApiError } from "@/shared/api/client";
import {
  getCategories,
  getCategory,
  getPriceRange,
  getProducts,
} from "@/shared/api/queries";
import { Button } from "@/shared/ui/button";
import { Breadcrumbs } from "@/shared/ui/breadcrumbs";
import { EmptyState } from "@/shared/ui/primitives";
import { Pagination } from "@/shared/ui/pagination";

export async function generateMetadata({
  params,
}: PageProps<"/[locale]/catalog/[slug]">): Promise<Metadata> {
  const { locale, slug } = await params;

  const category = await getCategory(slug, locale).catch(() => null);
  if (!category) return {};

  return {
    title: category.name,
    description: category.description || undefined,
    alternates: {
      canonical: locale === "kk" ? `/kk/katalog/${slug}` : `/catalog/${slug}`,
      languages: { ru: `/catalog/${slug}`, kk: `/kk/katalog/${slug}` },
    },
    openGraph: {
      title: category.name,
      description: category.description || undefined,
      images: category.image_url ? [{ url: category.image_url }] : undefined,
    },
  };
}

export default async function CategoryPage({
  params,
  searchParams,
}: PageProps<"/[locale]/catalog/[slug]">) {
  const { locale, slug } = await params;
  setRequestLocale(locale);

  const typedLocale = locale as Locale;
  const query = (await searchParams) as CatalogSearchParams;
  const t = await getTranslations({ locale, namespace: "catalog" });
  const tn = await getTranslations({ locale, namespace: "nav" });

  let category;
  try {
    category = await getCategory(slug, locale);
  } catch (error) {
    // A missing category is a 404, not a 500; anything else is a real fault
    // and should surface as an error boundary rather than be hidden.
    if (error instanceof ApiError && error.code === "not_found") notFound();
    throw error;
  }

  const page = Number(query.page) || 1;

  const [categories, priceRange, results] = await Promise.all([
    getCategories(locale).catch(() => []),
    getPriceRange().catch(() => ({ min: 0, max: 0 })),
    getProducts(
      {
        category_id: category.id,
        min_price: query.min_price ? Number(query.min_price) : undefined,
        max_price: query.max_price ? Number(query.max_price) : undefined,
        in_stock: query.in_stock === "true" ? true : undefined,
        sort: query.sort,
        page,
        per_page: 12,
      },
      locale,
    ),
  ]);

  return (
    <div className="container-page py-12 md:py-16">
      <Breadcrumbs
        items={[
          { label: tn("catalog"), href: "/catalog" },
          { label: category.name },
        ]}
      />

      <header className="mt-6 max-w-2xl">
        <h1 className="text-4xl md:text-5xl">{category.name}</h1>
        {category.description && (
          <p className="mt-3 text-foreground-muted">{category.description}</p>
        )}
      </header>

      <div className="mt-10 lg:grid lg:grid-cols-[16rem_1fr] lg:gap-12">
        <aside className="lg:sticky lg:top-28 lg:self-start">
          <CatalogFilters
            categories={categories}
            priceRange={priceRange}
            // category_id is intentionally absent: the category is fixed by
            // the URL here, so showing it as a removable filter would offer a
            // control that cannot do anything.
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
                  <Link href="/catalog">{t("allCategories")}</Link>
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
