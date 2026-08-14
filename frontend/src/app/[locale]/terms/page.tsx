import type { Metadata } from "next";
import { getTranslations, setRequestLocale } from "next-intl/server";

import { LegalDocument } from "@/widgets/legal-document";
import { termsSections } from "@/widgets/legal-document/content";

export async function generateMetadata({
  params,
}: PageProps<"/[locale]/terms">): Promise<Metadata> {
  const { locale } = await params;
  const t = await getTranslations({ locale, namespace: "legal" });

  return {
    title: t("termsTitle"),
    alternates: {
      canonical: locale === "kk" ? "/kk/sharttar" : "/terms",
      languages: { ru: "/terms", kk: "/kk/sharttar" },
    },
  };
}

export default async function TermsPage({
  params,
}: PageProps<"/[locale]/terms">) {
  const { locale } = await params;
  setRequestLocale(locale);

  const t = await getTranslations({ locale, namespace: "legal" });

  return (
    <LegalDocument
      title={t("termsTitle")}
      sections={termsSections[locale === "kk" ? "kk" : "ru"]}
      updatedLabel={t("lastUpdated", { date: "07.08.2026" })}
    />
  );
}
