import type { Metadata } from "next";
import { Clock, ExternalLink, Mail, MapPin, Phone } from "lucide-react";
import { getTranslations, setRequestLocale } from "next-intl/server";

import { getSiteSettings } from "@/shared/api/queries";
import { formatPhone } from "@/shared/lib/format";
import { Button } from "@/shared/ui/button";
import { InstagramIcon, WhatsAppIcon } from "@/shared/ui/brand-icons";
import { Card, CardBody } from "@/shared/ui/primitives";

// The shop's card in 2GIS.
//
// The short link is the one the owner shares; everything below it describes
// the same card and comes from where that link resolves —
// 2gis.kz/astana/firm/70000001086736969, Сыганак 14, Астана. Both the embedded
// map and the button read from here, so moving the shop is one edit rather
// than two that can disagree.
const MAP_LINK = "https://go.2gis.com/9Kpf4";

const MAP_EMBED = `https://widgets.2gis.com/widget?type=firmsonmap&options=${encodeURIComponent(
  JSON.stringify({
    pos: { lat: 51.129424, lon: 71.374387, zoom: 16 },
    opt: { city: "astana" },
    org: "70000001086736969",
  }),
)}`;

export async function generateMetadata({
  params,
}: PageProps<"/[locale]/contacts">): Promise<Metadata> {
  const { locale } = await params;
  const t = await getTranslations({ locale, namespace: "contacts" });

  return {
    title: t("title"),
    description: t("subtitle"),
    alternates: {
      canonical: locale === "kk" ? "/kk/bailanys" : "/contacts",
      languages: { ru: "/contacts", kk: "/kk/bailanys" },
    },
  };
}

export default async function ContactsPage({
  params,
}: PageProps<"/[locale]/contacts">) {
  const { locale } = await params;
  setRequestLocale(locale);

  const t = await getTranslations({ locale, namespace: "contacts" });
  const settings = await getSiteSettings().catch(() => null);
  const contacts = settings?.contacts;
  const social = settings?.social;

  const siteUrl = process.env.NEXT_PUBLIC_SITE_URL || "https://gulder.kz";

  return (
    <div className="container-page py-16 md:py-24">
      {/* LocalBusiness markup is what puts a florist's hours, address and
          phone into a local search result rather than a plain link. */}
      {contacts && (
        <script
          type="application/ld+json"
          dangerouslySetInnerHTML={{
            __html: JSON.stringify({
              "@context": "https://schema.org",
              "@type": "Florist",
              name: "Gulder.kz",
              url: siteUrl,
              telephone: contacts.phone,
              email: contacts.email,
              address: {
                "@type": "PostalAddress",
                addressLocality:
                  locale === "kk" ? contacts.address_kk : contacts.address_ru,
                addressCountry: "KZ",
              },
              openingHours:
                locale === "kk" ? contacts.hours_kk : contacts.hours_ru,
            }),
          }}
        />
      )}

      <header className="mx-auto max-w-3xl text-center">
        <h1 className="text-4xl md:text-6xl">{t("title")}</h1>
        <p className="mt-5 text-lg text-foreground-muted">{t("subtitle")}</p>
      </header>

      <div className="mx-auto mt-16 grid max-w-4xl gap-5 md:grid-cols-2">
        {contacts?.phone && (
          <Card>
            <CardBody className="space-y-3">
              <Phone className="size-5 text-primary" aria-hidden="true" />
              <p className="text-xs uppercase tracking-[0.15em] text-foreground-subtle">
                {t("phone")}
              </p>
              <a
                href={`tel:${contacts.phone}`}
                className="block font-display text-2xl transition-colors hover:text-primary"
              >
                {formatPhone(contacts.phone)}
              </a>
              {contacts.phone_secondary && (
                <a
                  href={`tel:${contacts.phone_secondary}`}
                  className="block text-sm text-foreground-muted transition-colors hover:text-primary"
                >
                  {formatPhone(contacts.phone_secondary)}
                </a>
              )}
            </CardBody>
          </Card>
        )}

        {contacts?.email && (
          <Card>
            <CardBody className="space-y-3">
              <Mail className="size-5 text-primary" aria-hidden="true" />
              <p className="text-xs uppercase tracking-[0.15em] text-foreground-subtle">
                {t("email")}
              </p>
              <a
                href={`mailto:${contacts.email}`}
                className="block font-display text-2xl transition-colors hover:text-primary"
              >
                {contacts.email}
              </a>
            </CardBody>
          </Card>
        )}

        {contacts && (
          <Card>
            <CardBody className="space-y-3">
              <MapPin className="size-5 text-primary" aria-hidden="true" />
              <p className="text-xs uppercase tracking-[0.15em] text-foreground-subtle">
                {t("address")}
              </p>
              <p className="font-display text-xl">
                {locale === "kk" ? contacts.address_kk : contacts.address_ru}
              </p>
            </CardBody>
          </Card>
        )}

        {contacts && (
          <Card>
            <CardBody className="space-y-3">
              <Clock className="size-5 text-primary" aria-hidden="true" />
              <p className="text-xs uppercase tracking-[0.15em] text-foreground-subtle">
                {t("hours")}
              </p>
              <p className="font-display text-xl">
                {locale === "kk" ? contacts.hours_kk : contacts.hours_ru}
              </p>
            </CardBody>
          </Card>
        )}
      </div>

      {/* The map is an embed rather than a screenshot so the visitor can pan
          and zoom, and the button hands them off to the 2GIS app, which is
          what actually builds the route on a phone. The button sits outside
          the frame on purpose: if the embed is ever blocked or slow, the way
          to the map is still there. */}
      <section className="mx-auto mt-12 max-w-4xl">
        <h2 className="font-display text-2xl">{t("map")}</h2>

        <Card className="mt-5 overflow-hidden">
          <div className="relative aspect-[4/3] w-full bg-surface-muted sm:aspect-[16/9]">
            <iframe
              src={MAP_EMBED}
              title={t("mapFrame")}
              loading="lazy"
              referrerPolicy="no-referrer-when-downgrade"
              className="absolute inset-0 size-full border-0"
            />
          </div>

          <CardBody className="flex flex-wrap items-center justify-between gap-4">
            <p className="flex items-center gap-2.5 text-sm text-foreground-muted">
              <MapPin className="size-4 shrink-0 text-primary" aria-hidden="true" />
              {locale === "kk" ? contacts?.address_kk : contacts?.address_ru}
            </p>

            <Button asChild variant="outline">
              <a href={MAP_LINK} target="_blank" rel="noopener noreferrer">
                {t("openIn2gis")}
                <ExternalLink className="size-4" aria-hidden="true" />
              </a>
            </Button>
          </CardBody>
        </Card>
      </section>

      {(social?.instagram || contacts?.whatsapp) && (
        <div className="mx-auto mt-12 flex max-w-4xl flex-wrap justify-center gap-3">
          {contacts?.whatsapp && (
            <Button asChild size="lg">
              <a
                href={`https://wa.me/${contacts.whatsapp.replace(/\D/g, "")}`}
                target="_blank"
                rel="noopener noreferrer"
              >
                <WhatsAppIcon className="size-4" />
                WhatsApp
              </a>
            </Button>
          )}
          {social?.instagram && (
            <Button asChild size="lg" variant="outline">
              <a href={social.instagram} target="_blank" rel="noopener noreferrer">
                <InstagramIcon className="size-4" />
                Instagram
              </a>
            </Button>
          )}
        </div>
      )}
    </div>
  );
}
