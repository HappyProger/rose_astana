import type { Metadata } from "next";
import { getTranslations, setRequestLocale } from "next-intl/server";

import { Reveal } from "@/shared/ui/reveal";
import { Card, CardBody, SectionHeading } from "@/shared/ui/primitives";

export async function generateMetadata({
  params,
}: PageProps<"/[locale]/about">): Promise<Metadata> {
  const { locale } = await params;
  const t = await getTranslations({ locale, namespace: "about" });

  return {
    title: t("title"),
    description: t("lead"),
    alternates: {
      canonical: locale === "kk" ? "/kk/biz-turaly" : "/about",
      languages: { ru: "/about", kk: "/kk/biz-turaly" },
    },
  };
}

export default async function AboutPage({ params }: PageProps<"/[locale]/about">) {
  const { locale } = await params;
  setRequestLocale(locale);

  const t = await getTranslations({ locale, namespace: "about" });

  const values = [
    { title: "value1Title", text: "value1Text" },
    { title: "value2Title", text: "value2Text" },
    { title: "value3Title", text: "value3Text" },
  ] as const;

  return (
    <div className="container-page py-16 md:py-24">
      <header className="mx-auto max-w-3xl text-center">
        <h1 className="text-4xl md:text-6xl">{t("title")}</h1>
        <p className="mt-6 text-lg leading-relaxed text-foreground-muted text-balance-tight">
          {t("lead")}
        </p>
      </header>

      <section className="mx-auto mt-20 max-w-3xl">
        <h2 className="text-3xl">{t("storyTitle")}</h2>
        <p className="mt-5 text-lg leading-relaxed text-foreground-muted">
          {t("storyText")}
        </p>
      </section>

      <section className="mt-24">
        <SectionHeading title={t("valuesTitle")} />

        <div className="mt-12 grid gap-5 md:grid-cols-3">
          {values.map((value, index) => (
            <Reveal key={value.title} delay={index * 0.07}>
              <Card className="h-full">
                <CardBody className="space-y-3">
                  <h3 className="font-display text-xl">{t(value.title)}</h3>
                  <p className="text-sm leading-relaxed text-foreground-muted">
                    {t(value.text)}
                  </p>
                </CardBody>
              </Card>
            </Reveal>
          ))}
        </div>
      </section>
    </div>
  );
}
