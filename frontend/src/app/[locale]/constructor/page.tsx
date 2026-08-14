import type { Metadata } from "next";
import { getTranslations, setRequestLocale } from "next-intl/server";

import { BouquetBuilder } from "@/features/bouquet-builder";
import type { Locale } from "@/i18n/routing";

export async function generateMetadata({
  params,
}: PageProps<"/[locale]/constructor">): Promise<Metadata> {
  const { locale } = await params;
  const t = await getTranslations({ locale, namespace: "constructor" });

  return {
    title: t("title"),
    description: t("subtitle"),
    alternates: {
      canonical: locale === "kk" ? "/kk/konstruktor" : "/constructor",
      languages: { ru: "/constructor", kk: "/kk/konstruktor" },
    },
  };
}

export default async function ConstructorPage({
  params,
}: PageProps<"/[locale]/constructor">) {
  const { locale } = await params;
  setRequestLocale(locale);

  const t = await getTranslations({ locale, namespace: "constructor" });

  return (
    <div className="container-page py-12 md:py-16">
      <header className="max-w-2xl">
        <h1 className="text-4xl md:text-5xl">{t("title")}</h1>
        <p className="mt-3 text-foreground-muted">{t("subtitle")}</p>
      </header>

      {/* The palette and its stock come from the API on the client, because
          what is available changes through the day and a page cached for a
          minute would offer stems that are already gone. */}
      <BouquetBuilder locale={locale as Locale} />
    </div>
  );
}
