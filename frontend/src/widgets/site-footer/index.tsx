import { Mail, MapPin, Phone, Send } from "lucide-react";
import { getTranslations } from "next-intl/server";

import { Link } from "@/i18n/navigation";
import type { Locale } from "@/i18n/routing";
import { getCategories, getSiteSettings } from "@/shared/api/queries";
import { formatPhone } from "@/shared/lib/format";
import { InstagramIcon } from "@/shared/ui/brand-icons";

export async function SiteFooter({ locale }: { locale: Locale }) {
  const t = await getTranslations({ locale, namespace: "footer" });
  const tn = await getTranslations({ locale, namespace: "nav" });
  const tc = await getTranslations({ locale, namespace: "common" });

  const [categories, settings] = await Promise.all([
    getCategories(locale).catch(() => []),
    getSiteSettings().catch(() => null),
  ]);

  const contacts = settings?.contacts;
  const social = settings?.social;

  return (
    <footer className="mt-24 border-t border-border bg-surface-muted/50">
      <div className="container-page py-16">
        <div className="grid gap-12 md:grid-cols-2 lg:grid-cols-4">
          <div className="space-y-4">
            <span className="font-display text-2xl text-primary">
              {tc("brand")}
            </span>
            <p className="max-w-xs text-sm leading-relaxed text-foreground-muted">
              {t("about")}
            </p>

            {(social?.instagram || social?.telegram) && (
              <div className="flex gap-2 pt-2">
                {social.instagram && (
                  <a
                    href={social.instagram}
                    target="_blank"
                    // noreferrer alongside noopener keeps the referrer out of
                    // the outbound request as well as severing window.opener.
                    rel="noopener noreferrer"
                    aria-label="Instagram"
                    className="inline-flex size-10 items-center justify-center rounded-full border border-border bg-surface text-foreground-muted transition-colors hover:border-primary hover:text-primary"
                  >
                    <InstagramIcon className="size-4" />
                  </a>
                )}
                {social.telegram && (
                  <a
                    href={social.telegram}
                    target="_blank"
                    rel="noopener noreferrer"
                    aria-label="Telegram"
                    className="inline-flex size-10 items-center justify-center rounded-full border border-border bg-surface text-foreground-muted transition-colors hover:border-primary hover:text-primary"
                  >
                    <Send className="size-4" aria-hidden="true" />
                  </a>
                )}
              </div>
            )}
          </div>

          <div>
            <h3 className="font-sans text-xs font-semibold uppercase tracking-[0.15em] text-foreground">
              {t("shop")}
            </h3>
            <ul className="mt-4 space-y-2.5">
              {categories.slice(0, 6).map((category) => (
                <li key={category.id}>
                  <Link
                    href={{
                      pathname: "/catalog/[slug]",
                      params: { slug: category.slug },
                    }}
                    className="text-sm text-foreground-muted transition-colors hover:text-primary"
                  >
                    {category.name}
                  </Link>
                </li>
              ))}
            </ul>
          </div>

          <div>
            <h3 className="font-sans text-xs font-semibold uppercase tracking-[0.15em] text-foreground">
              {t("info")}
            </h3>
            <ul className="mt-4 space-y-2.5">
              {(
                [
                  { href: "/track", label: tn("trackOrder") },
                  { href: "/about", label: tn("about") },
                  { href: "/delivery", label: tn("delivery") },
                  { href: "/faq", label: tn("faq") },
                  { href: "/reviews", label: tn("reviews") },
                  { href: "/privacy", label: t("privacy") },
                  { href: "/terms", label: t("terms") },
                ] as const
              ).map((link) => (
                <li key={link.href}>
                  <Link
                    href={link.href}
                    className="text-sm text-foreground-muted transition-colors hover:text-primary"
                  >
                    {link.label}
                  </Link>
                </li>
              ))}
            </ul>
          </div>

          <div>
            <h3 className="font-sans text-xs font-semibold uppercase tracking-[0.15em] text-foreground">
              {t("contacts")}
            </h3>
            <ul className="mt-4 space-y-3 text-sm text-foreground-muted">
              {contacts?.phone && (
                <li>
                  <a
                    href={`tel:${contacts.phone}`}
                    className="flex items-center gap-2.5 transition-colors hover:text-primary"
                  >
                    <Phone className="size-4 shrink-0" aria-hidden="true" />
                    {formatPhone(contacts.phone)}
                  </a>
                </li>
              )}
              {contacts?.email && (
                <li>
                  <a
                    href={`mailto:${contacts.email}`}
                    className="flex items-center gap-2.5 transition-colors hover:text-primary"
                  >
                    <Mail className="size-4 shrink-0" aria-hidden="true" />
                    {contacts.email}
                  </a>
                </li>
              )}
              {contacts && (
                <li className="flex items-start gap-2.5">
                  <MapPin className="mt-0.5 size-4 shrink-0" aria-hidden="true" />
                  <span>
                    {locale === "kk" ? contacts.address_kk : contacts.address_ru}
                  </span>
                </li>
              )}
            </ul>
          </div>
        </div>

        <div className="mt-14 border-t border-border pt-8">
          <p className="text-xs text-foreground-subtle">
            {t("rights", { year: new Date().getFullYear() })}
          </p>
        </div>
      </div>
    </footer>
  );
}
