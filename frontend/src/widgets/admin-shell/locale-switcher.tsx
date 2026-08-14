"use client";

import { useAdminLocale } from "@/features/admin-locale/admin-locale-provider";
import { cn } from "@/shared/lib/cn";

/**
 * Language toggle for the panel.
 *
 * Lives in the shell header so the choice is visible everywhere, and stores to
 * localStorage via the provider rather than touching the URL.
 */
export function AdminLocaleSwitcher() {
  const { locale, setLocale } = useAdminLocale();

  return (
    <div className="flex items-center rounded-full border border-border bg-surface p-0.5 text-xs font-medium">
      {(["ru", "kk"] as const).map((code) => (
        <button
          key={code}
          type="button"
          onClick={() => setLocale(code)}
          aria-pressed={locale === code}
          className={cn(
            "rounded-full px-2.5 py-1 uppercase transition-colors",
            locale === code
              ? "bg-primary text-primary-foreground"
              : "text-foreground-muted hover:text-foreground",
          )}
        >
          {code}
        </button>
      ))}
    </div>
  );
}