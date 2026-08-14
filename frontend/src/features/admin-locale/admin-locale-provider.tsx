"use client";

import { NextIntlClientProvider } from "next-intl";
import {
  createContext,
  useContext,
  useEffect,
  useMemo,
  useState,
} from "react";

import type { Locale } from "@/i18n/routing";
import kkMessages from "@/i18n/messages/kk.json";
import ruMessages from "@/i18n/messages/ru.json";

// The storefront reads its language from the URL, but the admin panel sits
// outside the i18n proxy and keeps a stable address (/admin). Its language
// lives in localStorage instead: a staff member who sets the panel to Kazakh
// expects it to stay Kazakh until they say otherwise.

const STORAGE_KEY = "admin-locale";

// The panel formats money and dates by hand rather than through this provider
// (see src/shared/ui/admin.tsx), but next-intl still needs a timezone on the
// server so a useTranslations call during a static pre-render cannot complain.
// Almaty is the shop's home: nothing on the panel may shift with the server's
// own clock either.
const timeZone = "Asia/Almaty";

const MESSAGES: Record<Locale, typeof ruMessages> = {
  ru: ruMessages,
  kk: kkMessages,
};

const AdminLocaleContext = createContext<{
  locale: Locale;
  setLocale: (locale: Locale) => void;
}>({ locale: "ru", setLocale: () => {} });

export function useAdminLocale() {
  return useContext(AdminLocaleContext);
}

export function AdminLocaleProvider({
  children,
}: {
  children: React.ReactNode;
}) {
  // The stored choice seeds the initial state; on the server this renders as
  // the "ru" default, matching the first client paint.
  const [locale, setLocale] = useState<Locale>(() => {
    if (typeof window === "undefined") {
      return "ru";
    }
    const stored = localStorage.getItem(STORAGE_KEY);
    return stored === "kk" || stored === "ru" ? stored : "ru";
  });

  useEffect(() => {
    document.documentElement.lang = locale;
  }, [locale]);

  const value = useMemo(
    () => ({
      locale,
      setLocale: (next: Locale) => {
        setLocale(next);
        localStorage.setItem(STORAGE_KEY, next);
        document.documentElement.lang = next;
      },
    }),
    [locale],
  );

  return (
    <AdminLocaleContext.Provider value={value}>
      <NextIntlClientProvider
        locale={locale}
        messages={MESSAGES[locale]}
        timeZone={timeZone}
      >
        {children}
      </NextIntlClientProvider>
    </AdminLocaleContext.Provider>
  );
}