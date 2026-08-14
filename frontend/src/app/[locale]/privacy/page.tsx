import type { Metadata } from "next";
import { getTranslations, setRequestLocale } from "next-intl/server";

import { LegalDocument } from "@/widgets/legal-document";
import { privacySections } from "@/widgets/legal-document/content";

export async function generateMetadata({
  params,
}: PageProps<"/[locale]/privacy">): Promise<Metadata> {
  const { locale } = await params;
  const t = await getTranslations({ locale, namespace: "legal" });

  return {
    title: t("privacyTitle"),
    alternates: {
      canonical: locale === "kk" ? "/kk/qupiyalyq" : "/privacy",
      languages: { ru: "/privacy", kk: "/kk/qupiyalyq" },
    },
  };
}

export default async function PrivacyPage({
  params,
}: PageProps<"/[locale]/privacy">) {
  const { locale } = await params;
  setRequestLocale(locale);

  const t = await getTranslations({ locale, namespace: "legal" });

  return (
    <LegalDocument
      title={t("privacyTitle")}
      sections={privacySections[locale === "kk" ? "kk" : "ru"]}
      updatedLabel={t("lastUpdated", { date: "07.08.2026" })}
    />
  );
}
