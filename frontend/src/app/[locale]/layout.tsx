import type { Metadata } from "next";
import { notFound } from "next/navigation";
import { NextIntlClientProvider, hasLocale } from "next-intl";
import { getTranslations, setRequestLocale } from "next-intl/server";
import { Cormorant_Garamond, Inter } from "next/font/google";
import { Toaster } from "sonner";

import { routing, type Locale } from "@/i18n/routing";
import { getSiteSettings } from "@/shared/api/queries";
import { QueryProvider } from "@/shared/providers/query-provider";
import { SiteFooter } from "@/widgets/site-footer";
import { SiteHeader } from "@/widgets/site-header";

import "../globals.css";

// Both families are loaded with the Cyrillic subset — without it the Russian
// and Kazakh text falls back to a system font and the whole page loses its
// typographic identity. display:swap shows text immediately in the fallback
// rather than leaving a blank block while the font downloads.
const inter = Inter({
  subsets: ["latin", "cyrillic"],
  variable: "--font-inter",
  display: "swap",
});

const cormorant = Cormorant_Garamond({
  subsets: ["latin", "cyrillic"],
  weight: ["300", "400", "500", "600"],
  variable: "--font-cormorant",
  display: "swap",
});

// The storefront is intentionally rendered at request time rather than
// pre-rendered at build time: its content (hero, settings, cities,
// catalog) lives in the API and is fetched through the Data Cache with
// revalidate tags on the storefront pages. Statically generating the locale
// routes at `next build` would bake whatever the API returned during the
// build — in the Docker build the API is not running yet, so every fetch
// falls back to empty data and the baked pages show a stale, blank site
// until a full page load forces a background ISR rebuild. Rendering on
// demand means each locale switch and navigation reads from the current
// Data Cache, which the admin revalidation webhook keeps fresh.

export async function generateMetadata({
  params,
}: LayoutProps<"/[locale]">): Promise<Metadata> {
  const { locale } = await params;
  const t = await getTranslations({ locale, namespace: "common" });

  const settings = await getSiteSettings().catch(() => null);
  const seo = settings?.seo;

  const title =
    (locale === "kk" ? seo?.title_kk : seo?.title_ru) ?? "Gulder.kz";
  const description =
    (locale === "kk" ? seo?.description_kk : seo?.description_ru) ?? "";

  const siteUrl = process.env.NEXT_PUBLIC_SITE_URL || "https://gulder.kz";

  return {
    metadataBase: new URL(siteUrl),
    title: {
      default: title,
      // Every page contributes its own name; the brand is appended once here
      // rather than repeated in each page's metadata.
      template: `%s — ${t("brandFull")}`,
    },
    description,
    // Tells search engines which URL is authoritative and where the other
    // language lives, so ru and kk are not treated as duplicate content.
    alternates: {
      canonical: locale === routing.defaultLocale ? "/" : `/${locale}`,
      languages: {
        ru: "/",
        kk: "/kk",
      },
    },
    openGraph: {
      type: "website",
      siteName: t("brandFull"),
      locale: locale === "kk" ? "kk_KZ" : "ru_RU",
      alternateLocale: locale === "kk" ? "ru_RU" : "kk_KZ",
      title,
      description,
      images: seo?.og_image ? [{ url: seo.og_image }] : undefined,
    },
    twitter: {
      card: "summary_large_image",
      title,
      description,
      images: seo?.og_image ? [seo.og_image] : undefined,
    },
    robots: {
      index: true,
      follow: true,
      googleBot: { index: true, follow: true, "max-image-preview": "large" },
    },
  };
}

export default async function LocaleLayout({
  children,
  params,
}: LayoutProps<"/[locale]">) {
  const { locale } = await params;

  // A URL with an unknown locale segment must 404 rather than render the
  // default language under a wrong-looking address.
  if (!hasLocale(routing.locales, locale)) {
    notFound();
  }

  // Opts this subtree into static rendering; without it every page below
  // becomes dynamic as soon as it reads a translation.
  setRequestLocale(locale);

  return (
    <html lang={locale} className={`${inter.variable} ${cormorant.variable}`}>
      <body className="flex min-h-dvh flex-col antialiased">
        <NextIntlClientProvider>
          <QueryProvider>
            {/* Lets a keyboard user reach the content without tabbing through
                the whole navigation on every page. */}
            <a
              href="#main"
              className="sr-only focus:not-sr-only focus:absolute focus:left-4 focus:top-4 focus:z-50 focus:rounded-full focus:bg-primary focus:px-5 focus:py-2.5 focus:text-sm focus:text-primary-foreground"
            >
              {locale === "kk" ? "Мазмұнға өту" : "К содержимому"}
            </a>

            <SiteHeader locale={locale as Locale} />

            <main id="main" className="flex-1">
              {children}
            </main>

            <SiteFooter locale={locale as Locale} />

            <Toaster
              position="bottom-right"
              closeButton
              toastOptions={{
                classNames: {
                  toast:
                    "rounded-xl border border-border bg-surface text-foreground shadow-[var(--shadow-lifted)]",
                },
              }}
            />
          </QueryProvider>
        </NextIntlClientProvider>
      </body>
    </html>
  );
}
