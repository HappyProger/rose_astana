import type { Metadata } from "next";
import { getTranslations, setRequestLocale } from "next-intl/server";

import { OrderLookup } from "@/features/order-lookup";
import type { Locale } from "@/i18n/routing";
import { Card, CardBody } from "@/shared/ui/primitives";

export async function generateMetadata({
  params,
}: PageProps<"/[locale]/track">): Promise<Metadata> {
  const { locale } = await params;
  const t = await getTranslations({ locale, namespace: "order" });

  return {
    title: t("trackTitle"),
    // The number alone is useless without the buyer's phone, so this page has
    // nothing worth showing a crawler.
    robots: { index: false, follow: false },
  };
}

export default async function TrackOrderPage({
  params,
}: PageProps<"/[locale]/track">) {
  const { locale } = await params;
  setRequestLocale(locale);

  const t = await getTranslations({ locale, namespace: "order" });

  return (
    <div className="container-page py-12 md:py-20">
      <div className="mx-auto max-w-2xl">
        <h1 className="text-4xl md:text-5xl">{t("trackPageTitle")}</h1>
        <p className="mt-3 text-foreground-muted">{t("trackPageHint")}</p>

        <Card className="mt-10">
          <CardBody>
            <OrderLookup locale={locale as Locale} />
          </CardBody>
        </Card>
      </div>
    </div>
  );
}