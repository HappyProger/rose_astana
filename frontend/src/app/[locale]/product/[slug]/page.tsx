import type { Metadata } from "next";
import { notFound } from "next/navigation";
import { getTranslations, setRequestLocale } from "next-intl/server";

import { ProductCard } from "@/entities/product/product-card";
import { QuantityPicker } from "@/features/add-to-cart/quantity-picker";
import { ProductGallery } from "@/features/product-gallery";
import type { Locale } from "@/i18n/routing";
import { ApiError } from "@/shared/api/client";
import {
  getProduct,
  getProductReviews,
  getRelatedProducts,
  getSiteSettings,
} from "@/shared/api/queries";
import { discountPercent, formatPrice } from "@/shared/lib/format";
import { Breadcrumbs } from "@/shared/ui/breadcrumbs";
import { Badge, Card, CardBody, Price, Separator } from "@/shared/ui/primitives";
import { StarRating } from "@/shared/ui/star-rating";

export async function generateMetadata({
  params,
}: PageProps<"/[locale]/product/[slug]">): Promise<Metadata> {
  const { locale, slug } = await params;

  const product = await getProduct(slug, locale).catch(() => null);
  if (!product) return {};

  const path = locale === "kk" ? `/kk/onim/${slug}` : `/product/${slug}`;

  return {
    title: product.name,
    // Truncated because a description longer than ~160 characters is cut off
    // in results anyway, and a mid-word cut looks careless.
    description: product.description.slice(0, 160),
    alternates: {
      canonical: path,
      languages: { ru: `/product/${slug}`, kk: `/kk/onim/${slug}` },
    },
    openGraph: {
      type: "website",
      title: product.name,
      description: product.description.slice(0, 200),
      images: product.image_url ? [{ url: product.image_url }] : undefined,
    },
  };
}

export default async function ProductPage({
  params,
}: PageProps<"/[locale]/product/[slug]">) {
  const { locale, slug } = await params;
  setRequestLocale(locale);

  const typedLocale = locale as Locale;
  const t = await getTranslations({ locale, namespace: "product" });
  const tn = await getTranslations({ locale, namespace: "nav" });
  const tr = await getTranslations({ locale, namespace: "reviews" });

  let product;
  try {
    product = await getProduct(slug, locale);
  } catch (error) {
    if (error instanceof ApiError && error.code === "not_found") notFound();
    throw error;
  }

  const [related, reviews, settings] = await Promise.all([
    getRelatedProducts(slug, locale, 4).catch(() => []),
    getProductReviews(slug, locale).catch(() => ({ items: [] })),
    getSiteSettings().catch(() => null),
  ]);

  const discount = discountPercent(product.price, product.old_price);
  const siteUrl = process.env.NEXT_PUBLIC_SITE_URL || "https://gulder.kz";

  return (
    <div className="container-page py-8 md:py-12">
      {/* Structured data lets a product appear in search with its price,
          availability and rating rather than as a plain blue link. */}
      <script
        type="application/ld+json"
        dangerouslySetInnerHTML={{
          __html: JSON.stringify({
            "@context": "https://schema.org",
            "@type": "Product",
            name: product.name,
            description: product.description,
            image: product.images.map((image) => image.url),
            sku: product.sku ?? product.id,
            category: product.category_name,
            offers: {
              "@type": "Offer",
              price: product.price,
              priceCurrency: "KZT",
              availability: product.in_stock
                ? "https://schema.org/InStock"
                : "https://schema.org/OutOfStock",
              url: `${siteUrl}${locale === "kk" ? `/kk/onim/${slug}` : `/product/${slug}`}`,
            },
            // Omitted entirely when there are no reviews: an aggregateRating
            // with a zero count is invalid structured data.
            ...(product.review_count > 0
              ? {
                  aggregateRating: {
                    "@type": "AggregateRating",
                    ratingValue: product.rating_avg,
                    reviewCount: product.review_count,
                  },
                }
              : {}),
          }),
        }}
      />

      <Breadcrumbs
        items={[
          { label: tn("catalog"), href: "/catalog" },
          { label: product.category_name },
          { label: product.name },
        ]}
      />

      <div className="mt-8 grid gap-10 lg:grid-cols-2 lg:gap-16">
        <ProductGallery
          images={product.images}
          productName={product.name}
          label={t("gallery")}
        />

        <div>
          <div className="flex flex-wrap items-center gap-3">
            {discount && (
              <Badge tone="accent">{t("discount", { percent: discount })}</Badge>
            )}
            <Badge tone={product.in_stock ? "success" : "neutral"}>
              {product.in_stock ? t("inStock") : t("outOfStock")}
            </Badge>
          </div>

          <h1 className="mt-4 text-4xl md:text-5xl text-balance-tight">
            {product.name}
          </h1>

          {product.review_count > 0 && (
            <div className="mt-4 flex items-center gap-3">
              <StarRating value={product.rating_avg} showValue />
              <span className="text-sm text-foreground-muted">
                {t("reviewCount", { count: product.review_count })}
              </span>
            </div>
          )}

          <div className="mt-6">
            <Price
              value={product.price}
              oldValue={product.old_price}
              size="lg"
              format={(amount) => formatPrice(amount, typedLocale)}
            />
          </div>

          {product.in_stock ? (
            <div className="mt-8">
              <QuantityPicker
                productId={product.id}
                stockQuantity={product.stock_quantity}
                addLabel={t("addToCart")}
                quantityLabel={t("quantity")}
              />
              {product.stock_quantity <= 5 && (
                <p className="mt-3 hidden text-sm text-warning sm:block">
                  {t("lowStock", { count: product.stock_quantity })}
                </p>
              )}
            </div>
          ) : (
            <p className="mt-8 rounded-xl bg-surface-muted px-5 py-4 text-sm text-foreground-muted">
              {t("outOfStock")}
            </p>
          )}

          {product.description && (
            <div className="mt-10">
              <h2 className="font-sans text-xs font-semibold uppercase tracking-[0.15em] text-foreground">
                {t("description")}
              </h2>
              <p className="mt-3 whitespace-pre-line leading-relaxed text-foreground-muted">
                {product.description}
              </p>
            </div>
          )}

          {product.attributes.length > 0 && (
            <div className="mt-10">
              <h2 className="font-sans text-xs font-semibold uppercase tracking-[0.15em] text-foreground">
                {t("characteristics")}
              </h2>
              <dl className="mt-4 divide-y divide-border">
                {product.attributes.map((attribute) => (
                  <div
                    key={attribute.key}
                    className="flex items-baseline justify-between gap-6 py-3"
                  >
                    <dt className="text-sm text-foreground-muted">
                      {attribute.label}
                    </dt>
                    <dd className="text-sm font-medium text-foreground">
                      {attribute.value}
                    </dd>
                  </div>
                ))}
              </dl>
            </div>
          )}

          {settings?.delivery && (
            <Card className="mt-10 bg-surface-muted/60">
              <CardBody className="space-y-2 py-5 text-sm text-foreground-muted">
                <p className="font-medium text-foreground">{t("delivery")}</p>
                <p>
                  {settings.delivery.free_from > 0
                    ? `${formatPrice(settings.delivery.fee, typedLocale)} · ${formatPrice(settings.delivery.free_from, typedLocale)}+`
                    : formatPrice(settings.delivery.fee, typedLocale)}
                </p>
              </CardBody>
            </Card>
          )}
        </div>
      </div>

      {reviews.items.length > 0 && (
        <section className="mt-24">
          <Separator className="mb-12" />
          <h2 className="text-3xl">{tr("title")}</h2>

          <div className="mt-8 grid gap-5 md:grid-cols-2 lg:grid-cols-3">
            {reviews.items.map((review) => (
              <Card key={review.id}>
                <CardBody className="space-y-3">
                  <StarRating value={review.rating} size="sm" />
                  <p className="text-sm leading-relaxed text-foreground-muted">
                    {review.body}
                  </p>
                  <p className="text-sm font-medium">{review.author_name}</p>
                </CardBody>
              </Card>
            ))}
          </div>
        </section>
      )}

      {related.length > 0 && (
        <section className="mt-24">
          <Separator className="mb-12" />
          <h2 className="text-3xl">{t("relatedTitle")}</h2>

          <div className="mt-8 grid gap-x-5 gap-y-10 sm:grid-cols-2 lg:grid-cols-4">
            {related.map((item) => (
              <ProductCard key={item.id} product={item} locale={typedLocale} />
            ))}
          </div>
        </section>
      )}
    </div>
  );
}
