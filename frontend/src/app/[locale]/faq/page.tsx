import type { Metadata } from "next";
import { getTranslations, setRequestLocale } from "next-intl/server";

import { Link } from "@/i18n/navigation";
import { Button } from "@/shared/ui/button";
import { FaqAccordion } from "@/shared/ui/faq-accordion";

/** Question and answer keys, kept in one place so both the page and its
 *  structured data render the same list. */
const FAQ_KEYS = ["1", "2", "3", "4", "5", "6", "7"] as const;

export async function generateMetadata({
  params,
}: PageProps<"/[locale]/faq">): Promise<Metadata> {
  const { locale } = await params;
  const t = await getTranslations({ locale, namespace: "faq" });

  return {
    title: t("title"),
    description: t("subtitle"),
    alternates: {
      canonical: locale === "kk" ? "/kk/saq" : "/faq",
      languages: { ru: "/faq", kk: "/kk/saq" },
    },
  };
}

export default async function FaqPage({ params }: PageProps<"/[locale]/faq">) {
  const { locale } = await params;
  setRequestLocale(locale);

  const t = await getTranslations({ locale, namespace: "faq" });

  const items = FAQ_KEYS.map((key) => ({
    id: key,
    question: t(`q${key}` as `q${typeof key}`),
    answer: t(`a${key}` as `a${typeof key}`),
  }));

  return (
    <div className="container-page py-16 md:py-24">
      {/* FAQPage markup can surface these answers directly in search results,
          which for a shop means answering "do you deliver anonymously?"
          before the visitor even arrives. */}
      <script
        type="application/ld+json"
        dangerouslySetInnerHTML={{
          __html: JSON.stringify({
            "@context": "https://schema.org",
            "@type": "FAQPage",
            mainEntity: items.map((item) => ({
              "@type": "Question",
              name: item.question,
              acceptedAnswer: { "@type": "Answer", text: item.answer },
            })),
          }),
        }}
      />

      <header className="mx-auto max-w-3xl text-center">
        <h1 className="text-4xl md:text-6xl">{t("title")}</h1>
        <p className="mt-5 text-lg text-foreground-muted">{t("subtitle")}</p>
      </header>

      <div className="mx-auto mt-14 max-w-3xl">
        <FaqAccordion items={items} />

        <div className="mt-14 rounded-[var(--radius-card)] bg-surface-muted/60 p-8 text-center">
          <p className="font-display text-2xl">{t("stillHaveQuestions")}</p>
          <Button asChild className="mt-5">
            <Link href="/contacts">{t("askUs")}</Link>
          </Button>
        </div>
      </div>
    </div>
  );
}
