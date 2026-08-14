"use client";

import { useParams } from "next/navigation";
import { useTransition } from "react";

import { usePathname, useRouter } from "@/i18n/navigation";
import { locales, type Locale } from "@/i18n/routing";
import { cn } from "@/shared/lib/cn";

const labels: Record<Locale, string> = {
  ru: "RU",
  kk: "ҚАЗ",
};

export function LocaleSwitcher({
  currentLocale,
  label,
}: {
  currentLocale: Locale;
  label: string;
}) {
  const router = useRouter();
  const pathname = usePathname();
  const params = useParams();
  const [isPending, startTransition] = useTransition();

  function switchTo(locale: Locale) {
    if (locale === currentLocale) return;

    // pathname here is the locale-independent route (e.g. /product/[slug]),
    // so passing it back with the new locale re-resolves the localised
    // pathname and keeps the visitor on the same page rather than sending
    // them to the homepage.
    startTransition(() => {
      router.replace(
        // @ts-expect-error -- params are validated by the route that produced
        // this pathname; next-intl cannot narrow them generically here.
        { pathname, params },
        { locale },
      );
    });
  }

  return (
    <div
      role="group"
      aria-label={label}
      className={cn(
        "hidden items-center rounded-[var(--radius-pill)] bg-surface-muted p-0.5 sm:inline-flex",
        isPending && "opacity-60",
      )}
    >
      {locales.map((locale) => (
        <button
          key={locale}
          type="button"
          onClick={() => switchTo(locale)}
          aria-current={locale === currentLocale ? "true" : undefined}
          disabled={isPending}
          className={cn(
            "rounded-[var(--radius-pill)] px-3 py-1.5 text-xs font-medium transition-colors",
            locale === currentLocale
              ? "bg-surface text-primary shadow-[var(--shadow-soft)]"
              : "text-foreground-muted hover:text-foreground",
          )}
        >
          {labels[locale]}
        </button>
      ))}
    </div>
  );
}
