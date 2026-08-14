import type { Metadata } from "next";
import { MessageSquareQuote } from "lucide-react";
import { getTranslations, setRequestLocale } from "next-intl/server";

import { ReviewForm } from "@/features/review-form";
import type { Locale } from "@/i18n/routing";
import { getReviews } from "@/shared/api/queries";
import { formatDate } from "@/shared/lib/format";
import { Pagination } from "@/shared/ui/pagination";
import { Card, CardBody, EmptyState } from "@/shared/ui/primitives";
import { StarRating } from "@/shared/ui/star-rating";

export async function generateMetadata({
  params,
}: PageProps<"/[locale]/reviews">): Promise<Metadata> {
  const { locale } = await params;
  const t = await getTranslations({ locale, namespace: "reviews" });

  return {
    title: t("title"),
    description: t("subtitle"),
    alternates: {
      canonical: locale === "kk" ? "/kk/pikirler" : "/reviews",
      languages: { ru: "/reviews", kk: "/kk/pikirler" },
    },
  };
}

export default async function ReviewsPage({
  params,
  searchParams,
}: PageProps<"/[locale]/reviews">) {
  const { locale } = await params;
  setRequestLocale(locale);

  const typedLocale = locale as Locale;
  const query = await searchParams;
  const t = await getTranslations({ locale, namespace: "reviews" });

  const page = Number(query.page) || 1;
  const { items, meta } = await getReviews(locale, { page, perPage: 12 }).catch(
    () => ({ items: [], meta: undefined }),
  );

  return (
    <div className="container-page py-16 md:py-24">
      <header className="mx-auto max-w-3xl text-center">
        <h1 className="text-4xl md:text-6xl">{t("title")}</h1>
        <p className="mt-5 text-lg text-foreground-muted">{t("subtitle")}</p>
      </header>

      <div className="mt-14 grid gap-12 lg:grid-cols-[1fr_22rem] lg:gap-16">
        <div>
          {items.length === 0 ? (
            <EmptyState
              icon={<MessageSquareQuote className="size-10" aria-hidden="true" />}
              title={t("empty")}
            />
          ) : (
            <>
              <ul className="grid gap-5 sm:grid-cols-2">
                {items.map((review) => (
                  <li key={review.id}>
                    <Card className="h-full">
                      <CardBody className="flex h-full flex-col gap-3">
                        <StarRating value={review.rating} size="sm" />

                        <p className="flex-1 leading-relaxed text-foreground-muted">
                          {review.body}
                        </p>

                        <div className="flex items-baseline justify-between gap-3 pt-2">
                          <span className="text-sm font-medium">
                            {review.author_name}
                          </span>
                          <span className="text-xs text-foreground-subtle">
                            {formatDate(review.created_at, typedLocale)}
                          </span>
                        </div>

                        {review.product_name && (
                          <p className="text-xs text-foreground-subtle">
                            {t("aboutProduct")}: {review.product_name}
                          </p>
                        )}
                      </CardBody>
                    </Card>
                  </li>
                ))}
              </ul>

              {meta && <Pagination meta={meta} className="mt-14" />}
            </>
          )}
        </div>

        <aside className="lg:sticky lg:top-28 lg:self-start">
          <Card>
            <CardBody>
              <ReviewForm locale={typedLocale} />
            </CardBody>
          </Card>
        </aside>
      </div>
    </div>
  );
}
