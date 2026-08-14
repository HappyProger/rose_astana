import type { Metadata } from "next";
import { getTranslations, setRequestLocale } from "next-intl/server";

import { CartView } from "@/features/cart-view";
import type { Locale } from "@/i18n/routing";

export async function generateMetadata({
  params,
}: PageProps<"/[locale]/cart">): Promise<Metadata> {
  const { locale } = await params;
  const t = await getTranslations({ locale, namespace: "cart" });

  return {
    title: t("title"),
    // A basket is per-visitor and has nothing to offer a search engine.
    robots: { index: false, follow: true },
  };
}

export default async function CartPage({ params }: PageProps<"/[locale]/cart">) {
  const { locale } = await params;
  setRequestLocale(locale);

  const t = await getTranslations({ locale, namespace: "cart" });

  return (
    <div className="container-page py-12 md:py-16">
      <h1 className="text-4xl md:text-5xl">{t("title")}</h1>

      <CartView locale={locale as Locale} />
    </div>
  );
}
