import { getRequestConfig } from "next-intl/server";
import { hasLocale } from "next-intl";

import { routing } from "./routing";

export default getRequestConfig(async ({ requestLocale }) => {
  const requested = await requestLocale;

  // requestLocale can be undefined or an unknown value on a malformed URL.
  // Falling back keeps the page rendering in the default language instead of
  // throwing, which would turn a bad link into a 500.
  const locale = hasLocale(routing.locales, requested)
    ? requested
    : routing.defaultLocale;

  return {
    locale,
    messages: (await import(`./messages/${locale}.json`)).default,

    // Formatting defaults live here so no component has to remember them.
    formats: {
      dateTime: {
        short: { day: "2-digit", month: "2-digit", year: "numeric" },
        long: { day: "numeric", month: "long", year: "numeric" },
      },
      number: {
        // Tenge amounts are always whole; showing decimals would imply a
        // precision the shop does not price in.
        currency: {
          style: "currency",
          currency: "KZT",
          maximumFractionDigits: 0,
        },
      },
    },

    // The shop and its customers are in Almaty, so relative times and dates
    // must not shift with the server's own timezone.
    timeZone: "Asia/Almaty",
  };
});
