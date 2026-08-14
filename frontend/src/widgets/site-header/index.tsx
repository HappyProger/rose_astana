import { getTranslations } from "next-intl/server";

import { Link } from "@/i18n/navigation";
import type { Locale } from "@/i18n/routing";
import { getCategories, getCities, getSiteSettings } from "@/shared/api/queries";
import { formatPhone } from "@/shared/lib/format";

import { CartButton } from "./cart-button";
import { CityPicker } from "./city-picker";
import { DesktopNav } from "./desktop-nav";
import { LocaleSwitcher } from "./locale-switcher";
import { MobileNav } from "./mobile-nav";
import { SearchBox } from "./search-box";

export async function SiteHeader({ locale }: { locale: Locale }) {
  const t = await getTranslations({ locale, namespace: "nav" });
  const tc = await getTranslations({ locale, namespace: "common" });

  // Both are optional decoration: a header must still render if the API is
  // briefly unavailable, otherwise one failing request takes down every page.
  const [categories, settings, cities] = await Promise.all([
    getCategories(locale).catch(() => []),
    getSiteSettings().catch(() => null),
    getCities(locale).catch(() => []),
  ]);

  // Mirrors the backend's defaultContacts(): when the settings fetch fails the
  // contact strip must not vanish, because the phone number is the primary
  // conversion path. Once settings load normally this fallback is never used.
  const contacts = settings?.contacts ?? {
    phone: "+77000000000",
    hours_ru: "Ежедневно 09:00 – 21:00",
    hours_kk: "Күн сайын 09:00 – 21:00",
    address_ru: "Алматы",
    address_kk: "Алматы",
  };

  const navLinks = [
    { href: "/catalog", label: t("catalog") },
    { href: "/constructor", label: t("constructor") },
    { href: "/delivery", label: t("delivery") },
    { href: "/reviews", label: t("reviews") },
    { href: "/track", label: t("trackOrder") },
    { href: "/about", label: t("about") },
    { href: "/contacts", label: t("contacts") },
  ] as const;

  return (
    <header className="sticky top-0 z-40 border-b border-border bg-background/85 backdrop-blur-md">
      {/* Contact strip: the phone number is the primary conversion path for a
          florist, so it stays visible above the fold on desktop. */}
      {contacts.phone && (
        <div className="hidden border-b border-border/60 md:block">
          <div className="container-page flex h-10 items-center justify-between text-xs text-foreground-muted">
            <span>{locale === "kk" ? contacts.hours_kk : contacts.hours_ru}</span>
            <div className="flex items-center gap-6">
              {cities.length > 0 ? (
                <CityPicker cities={cities} label={tc("city")} />
              ) : (
                <span>
                  {locale === "kk"
                    ? contacts.address_kk
                    : contacts.address_ru}
                </span>
              )}
              <a
                href={`tel:${contacts.phone}`}
                className="font-medium text-foreground transition-colors hover:text-primary"
              >
                {formatPhone(contacts.phone)}
              </a>
            </div>
          </div>
        </div>
      )}

      <div className="container-page flex h-18 items-center gap-4">
        <MobileNav
          links={navLinks}
          categories={categories}
          menuLabel={tc("menu")}
          catalogLabel={t("catalog")}
        />

        <Link
          href="/"
          className="flex shrink-0 items-baseline gap-1.5 transition-opacity hover:opacity-80"
        >
          <span className="font-display text-2xl font-medium tracking-tight text-primary">
            {tc("brand")}
          </span>
          <span className="hidden text-[0.7rem] uppercase tracking-[0.2em] text-foreground-subtle sm:inline">
            {tc("tagline")}
          </span>
        </Link>

        <DesktopNav links={navLinks} />

        <div className="ml-auto flex items-center gap-1 sm:gap-2">
          <SearchBox placeholder={tc("searchPlaceholder")} label={tc("search")} />
          <LocaleSwitcher currentLocale={locale} label={tc("language")} />
          <CartButton label={t("cart")} />
        </div>
      </div>
    </header>
  );
}
