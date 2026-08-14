import type { Metadata } from "next";
import { CheckCircle2 } from "lucide-react";
import { getTranslations, setRequestLocale } from "next-intl/server";

import { OrderLookup } from "@/features/order-lookup";
import { Link } from "@/i18n/navigation";
import type { Locale } from "@/i18n/routing";
import { Button } from "@/shared/ui/button";
import { Card, CardBody } from "@/shared/ui/primitives";

export async function generateMetadata({
  params,
}: PageProps<"/[locale]/order/[number]">): Promise<Metadata> {
  const { locale, number } = await params;
  const t = await getTranslations({ locale, namespace: "order" });

  return {
    title: t("title", { number }),
    // An order page is personal and must never appear in a search index.
    robots: { index: false, follow: false },
  };
}

export default async function OrderPage({
  params,
}: PageProps<"/[locale]/order/[number]">) {
  const { locale, number } = await params;
  setRequestLocale(locale);

  const t = await getTranslations({ locale, namespace: "checkout" });

  return (
    <div className="container-page py-16 md:py-24">
      <div className="mx-auto max-w-2xl">
        <div className="text-center">
          <span className="inline-flex size-16 items-center justify-center rounded-full bg-success-soft text-success">
            <CheckCircle2 className="size-8" aria-hidden="true" />
          </span>

          <h1 className="mt-6 text-4xl md:text-5xl">{t("successTitle")}</h1>

          <p className="mt-4 text-foreground-muted">
            {t("successText", { number })}
          </p>
          <p className="mt-2 text-sm text-foreground-subtle">
            {t("successHint")}
          </p>

          <div className="mt-8 flex flex-wrap justify-center gap-3">
            <Button asChild variant="outline">
              <Link href="/">{t("backHome")}</Link>
            </Button>
            <Button asChild variant="ghost">
              <Link href="/track">{t("trackOrder")}</Link>
            </Button>
          </div>
        </div>

        {/* The order details need the phone as well as the number: without
            both, anyone who guessed a sequential order number could read a
            stranger's address. The lookup asks for it rather than trusting
            the URL alone. */}
        <Card className="mt-12">
          <CardBody>
            <OrderLookup
              locale={locale as Locale}
              defaultNumber={number}
            />
          </CardBody>
        </Card>
      </div>
    </div>
  );
}
