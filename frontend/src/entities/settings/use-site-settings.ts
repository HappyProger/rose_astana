"use client";

import { useQuery } from "@tanstack/react-query";
import { useLocale } from "next-intl";

import { apiGet } from "@/shared/api/client";
import type { SiteSettings } from "@/shared/api/types";

export const settingsKey = (locale: string) => ["settings", locale] as const;

/**
 * The site-wide settings (contacts, delivery policy, SEO) fetched on the
 * client.
 *
 * Everything here changes rarely but matters to a visitor mid-checkout, so it
 * is kept fresh on a short stale window rather than cached by Next on the
 * server. That also removes the fail-open where a missing settings snapshot
 * silently rendered delivery as "free".
 */
export function useSiteSettings() {
  const locale = useLocale();

  return useQuery({
    queryKey: settingsKey(locale),
    queryFn: () => apiGet<SiteSettings>("/settings", { locale }),
    staleTime: 60_000,
    retry: 2,
  });
}
