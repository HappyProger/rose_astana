import { ArrowRight, Clock, Flower2, HandHeart, ShieldCheck } from "lucide-react";
import Image from "next/image";
import { getTranslations, setRequestLocale } from "next-intl/server";

import { ProductCard } from "@/entities/product/product-card";
import { Link } from "@/i18n/navigation";
import type { Locale } from "@/i18n/routing";
import {
  getCategories,
  getFeaturedProducts,
  getReviews,
  getSiteSettings,
} from "@/shared/api/queries";
import { Button } from "@/shared/ui/button";
import { Card, CardBody, SectionHeading } from "@/shared/ui/primitives";
import { Reveal } from "@/shared/ui/reveal";
import { StarRating } from "@/shared/ui/star-rating";

export default async function HomePage({ params }: PageProps<"/[locale]">) {
  const { locale } = await params;
  setRequestLocale(locale);

  const typedLocale = locale as Locale;
  const t = await getTranslations({ locale, namespace: "home" });

  // Fetched together rather than in sequence: four dependent awaits would
  // make the page as slow as the sum of the requests instead of the slowest.
  // Each falls back to empty so one unavailable section cannot blank the page.
  const [settings, categories, featured, reviews] = await Promise.all([
    getSiteSettings().catch(() => null),
    getCategories(locale).catch(() => []),
    getFeaturedProducts(locale, 8).catch(() => []),
    getReviews(locale, { perPage: 3 }).catch(() => ({ items: [] })),
  ]);

  // The hero's copy and photo are edited in the panel. Every field is
  // optional: an empty one falls back to the translated default, so the page
  // reads correctly before anyone has opened the editor.
  const hero = settings?.hero;
  const heroImage = hero?.image_url;
  const heroTitle =
    (locale === "kk" ? hero?.title_kk : hero?.title_ru) || t("heroTitle");
  const heroSubtitle =
    (locale === "kk" ? hero?.subtitle_kk : hero?.subtitle_ru) ||
    t("heroSubtitle");

  return (
    <>
      {/* --- hero ------------------------------------------------------- */}
      <section className="relative isolate overflow-hidden">
        <div className="absolute inset-0 -z-10">
          {heroImage ? (
            <>
              <Image
                src={heroImage}
                alt=""
                fill
                // The hero is the largest contentful paint on the homepage,
                // so it must not wait behind lazy-loading.
                priority
                sizes="100vw"
                className="object-cover"
              />
              {/* Keeps the headline readable whatever photograph is uploaded,
                  which a plain image cannot guarantee. */}
              <div className="absolute inset-0 bg-gradient-to-r from-foreground/70 via-foreground/40 to-transparent" />
            </>
          ) : (
            <div className="h-full w-full bg-gradient-to-br from-primary-soft via-background to-accent-soft" />
          )}
        </div>

        <div className="container-page flex min-h-[min(80vh,44rem)] items-center py-24">
          <Reveal className="max-w-2xl">
            <h1
              className={
                heroImage
                  ? "text-5xl text-white md:text-6xl lg:text-7xl text-balance-tight"
                  : "text-5xl text-foreground md:text-6xl lg:text-7xl text-balance-tight"
              }
            >
              {heroTitle}
            </h1>

            <p
              className={
                heroImage
                  ? "mt-6 max-w-xl text-lg text-white/85"
                  : "mt-6 max-w-xl text-lg text-foreground-muted"
              }
            >
              {heroSubtitle}
            </p>

            <div className="mt-10 flex flex-wrap gap-3">
              <Button asChild size="lg">
                <Link href="/catalog">
                  {t("heroCta")}
                  <ArrowRight aria-hidden="true" />
                </Link>
              </Button>

              <Button
                asChild
                size="lg"
                variant={heroImage ? "outline" : "subtle"}
                className={
                  heroImage
                    ? "border-white/40 text-white hover:bg-white/10"
                    : undefined
                }
              >
                <Link href="/constructor">{t("heroSecondary")}</Link>
              </Button>
            </div>
          </Reveal>
        </div>
      </section>

      {/* --- categories -------------------------------------------------- */}
      {categories.length > 0 && (
        <section className="container-page py-22">
          <SectionHeading
            title={t("categoriesTitle")}
            subtitle={t("categoriesSubtitle")}
          />

          <div className="mt-12 grid gap-5 sm:grid-cols-2 lg:grid-cols-4">
            {categories.slice(0, 8).map((category, index) => (
              <Reveal key={category.id} delay={index * 0.05}>
                <Link
                  href={{
                    pathname: "/catalog/[slug]",
                    params: { slug: category.slug },
                  }}
                  className="group relative block aspect-[3/4] overflow-hidden rounded-[var(--radius-card)] bg-surface-muted"
                >
                  {category.image_url ? (
                    <Image
                      src={category.image_url}
                      alt=""
                      fill
                      sizes="(max-width: 640px) 90vw, (max-width: 1024px) 45vw, 24vw"
                      className="object-cover hover-zoom"
                    />
                  ) : (
                    <div className="h-full w-full bg-gradient-to-br from-primary-soft to-accent-soft" />
                  )}

                  <div className="absolute inset-0 bg-gradient-to-t from-foreground/75 via-foreground/10 to-transparent" />

                  <div className="absolute inset-x-0 bottom-0 p-5">
                    <h3 className="font-display text-xl text-white">
                      {category.name}
                    </h3>
                    <p className="mt-1 text-xs text-white/70">
                      {category.product_count}
                    </p>
                  </div>
                </Link>
              </Reveal>
            ))}
          </div>
        </section>
      )}

      {/* --- featured ---------------------------------------------------- */}
      {featured.length > 0 && (
        <section className="container-page py-22">
          <div className="flex flex-wrap items-end justify-between gap-6">
            <SectionHeading
              align="left"
              title={t("featuredTitle")}
              subtitle={t("featuredSubtitle")}
              className="mx-0"
            />
            <Button asChild variant="ghost">
              <Link href="/catalog">
                {t("heroCta")}
                <ArrowRight aria-hidden="true" />
              </Link>
            </Button>
          </div>

          <div className="mt-12 grid gap-x-5 gap-y-10 sm:grid-cols-2 lg:grid-cols-4">
            {featured.map((product, index) => (
              <ProductCard
                key={product.id}
                product={product}
                locale={typedLocale}
                // Only the first row is above the fold on a desktop viewport.
                priority={index < 4}
              />
            ))}
          </div>
        </section>
      )}

      {/* --- advantages -------------------------------------------------- */}
      <section className="bg-surface-muted/50 py-22">
        <div className="container-page">
          <SectionHeading title={t("advantagesTitle")} />

          <div className="mt-12 grid gap-5 md:grid-cols-2 lg:grid-cols-4">
            {(
              [
                { Icon: Flower2, title: "advantageFreshTitle", text: "advantageFreshText" },
                { Icon: Clock, title: "advantageFastTitle", text: "advantageFastText" },
                { Icon: HandHeart, title: "advantageCraftTitle", text: "advantageCraftText" },
                { Icon: ShieldCheck, title: "advantageCareTitle", text: "advantageCareText" },
              ] as const
            ).map(({ Icon, title, text }, index) => (
              <Reveal key={title} delay={index * 0.06}>
                <Card className="h-full">
                  <CardBody className="space-y-4">
                    <span className="inline-flex size-12 items-center justify-center rounded-full bg-primary-soft text-primary">
                      <Icon className="size-5" aria-hidden="true" />
                    </span>
                    <h3 className="font-display text-xl">{t(title)}</h3>
                    <p className="text-sm leading-relaxed text-foreground-muted">
                      {t(text)}
                    </p>
                  </CardBody>
                </Card>
              </Reveal>
            ))}
          </div>
        </div>
      </section>

      {/* --- reviews ----------------------------------------------------- */}
      {reviews.items.length > 0 && (
        <section className="container-page py-22">
          <SectionHeading
            title={t("reviewsTitle")}
            subtitle={t("reviewsSubtitle")}
          />

          <div className="mt-12 grid gap-5 md:grid-cols-3">
            {reviews.items.map((review, index) => (
              <Reveal key={review.id} delay={index * 0.06}>
                <Card className="h-full">
                  <CardBody className="flex h-full flex-col gap-4">
                    <StarRating value={review.rating} />
                    <p className="flex-1 text-sm leading-relaxed text-foreground-muted">
                      “{review.body}”
                    </p>
                    <p className="text-sm font-medium text-foreground">
                      {review.author_name}
                    </p>
                  </CardBody>
                </Card>
              </Reveal>
            ))}
          </div>

          <div className="mt-10 text-center">
            <Button asChild variant="outline">
              <Link href="/reviews">{t("reviewsTitle")}</Link>
            </Button>
          </div>
        </section>
      )}

      {/* --- closing call to action -------------------------------------- */}
      <section className="container-page pb-22">
        <Card className="overflow-hidden border-0 bg-primary text-primary-foreground">
          <CardBody className="flex flex-col items-center gap-6 px-8 py-16 text-center md:px-16">
            <h2 className="max-w-2xl text-3xl text-primary-foreground md:text-4xl text-balance-tight">
              {t("ctaTitle")}
            </h2>
            <p className="max-w-xl text-primary-foreground/75">{t("ctaText")}</p>
            <Button asChild variant="accent" size="lg">
              <Link href="/contacts">{t("ctaButton")}</Link>
            </Button>
          </CardBody>
        </Card>
      </section>
    </>
  );
}
