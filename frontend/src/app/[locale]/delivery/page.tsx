import type { Metadata } from "next";
import { Camera, CreditCard, EyeOff, RotateCcw, Truck } from "lucide-react";
import { getTranslations, setRequestLocale } from "next-intl/server";

import type { Locale } from "@/i18n/routing";
import { getSiteSettings } from "@/shared/api/queries";
import { formatPrice } from "@/shared/lib/format";
import { Badge, Card, CardBody } from "@/shared/ui/primitives";

export async function generateMetadata({
  params,
}: PageProps<"/[locale]/delivery">): Promise<Metadata> {
  const { locale } = await params;
  const t = await getTranslations({ locale, namespace: "delivery" });

  return {
    title: t("title"),
    description: t("subtitle"),
    alternates: {
      canonical: locale === "kk" ? "/kk/zhetkizu" : "/delivery",
      languages: { ru: "/delivery", kk: "/kk/zhetkizu" },
    },
  };
}

export default async function DeliveryPage({
  params,
}: PageProps<"/[locale]/delivery">) {
  const { locale } = await params;
  setRequestLocale(locale);

  const typedLocale = locale as Locale;
  const t = await getTranslations({ locale, namespace: "delivery" });

  const settings = await getSiteSettings().catch(() => null);
  const delivery = settings?.delivery;

  const money = (amount: number) => formatPrice(amount, typedLocale);

  return (
    <div className="container-page py-16 md:py-24">
      <header className="mx-auto max-w-3xl text-center">
        <h1 className="text-4xl md:text-6xl">{t("title")}</h1>
        <p className="mt-5 text-lg text-foreground-muted">{t("subtitle")}</p>
      </header>

      <div className="mx-auto mt-16 max-w-3xl space-y-5">
        <Card>
          <CardBody className="space-y-4">
            <div className="flex items-center gap-3">
              <span className="inline-flex size-11 items-center justify-center rounded-full bg-primary-soft text-primary">
                <Truck className="size-5" aria-hidden="true" />
              </span>
              <h2 className="font-display text-2xl">{t("deliveryTitle")}</h2>
            </div>

            {/* Prices and slots come from the settings the shop edits, so this
                page can never contradict what checkout actually charges. */}
            {delivery && (
              <>
                <p className="text-foreground-muted">
                  {t("deliveryZones", {
                    fee: money(delivery.fee),
                    freeFrom: money(delivery.free_from),
                  })}
                </p>
                <p className="text-foreground-muted">
                  {t("deliveryTime", { hours: delivery.min_lead_hours })}
                </p>

                <div>
                  <p className="text-sm font-medium">{t("deliverySlots")}</p>
                  <div className="mt-3 flex flex-wrap gap-2">
                    {delivery.time_slots.map((slot) => (
                      <Badge key={slot} tone="primary">
                        {slot}
                      </Badge>
                    ))}
                  </div>
                </div>
              </>
            )}
          </CardBody>
        </Card>

        <div className="grid gap-5 sm:grid-cols-2">
          <Card>
            <CardBody className="space-y-3">
              <Camera className="size-5 text-primary" aria-hidden="true" />
              <p className="text-sm leading-relaxed text-foreground-muted">
                {t("deliveryPhoto")}
              </p>
            </CardBody>
          </Card>

          <Card>
            <CardBody className="space-y-3">
              <EyeOff className="size-5 text-primary" aria-hidden="true" />
              <p className="text-sm leading-relaxed text-foreground-muted">
                {t("deliveryAnonymous")}
              </p>
            </CardBody>
          </Card>
        </div>

        <Card>
          <CardBody className="space-y-4">
            <div className="flex items-center gap-3">
              <span className="inline-flex size-11 items-center justify-center rounded-full bg-primary-soft text-primary">
                <CreditCard className="size-5" aria-hidden="true" />
              </span>
              <h2 className="font-display text-2xl">{t("paymentTitle")}</h2>
            </div>
            <p className="text-foreground-muted">{t("paymentText")}</p>
          </CardBody>
        </Card>

        <Card>
          <CardBody className="space-y-4">
            <div className="flex items-center gap-3">
              <span className="inline-flex size-11 items-center justify-center rounded-full bg-accent-soft text-accent">
                <RotateCcw className="size-5" aria-hidden="true" />
              </span>
              <h2 className="font-display text-2xl">{t("returnsTitle")}</h2>
            </div>
            <p className="text-foreground-muted">{t("returnsText")}</p>
          </CardBody>
        </Card>
      </div>
    </div>
  );
}
