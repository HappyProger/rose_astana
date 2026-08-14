import { defineRouting } from "next-intl/routing";

export const locales = ["ru", "kk"] as const;
export type Locale = (typeof locales)[number];

export const defaultLocale: Locale = "ru";

export const routing = defineRouting({
  locales,
  defaultLocale,

  // "as-needed" keeps Russian on bare paths (/catalog) and prefixes only
  // Kazakh (/kk/catalog). Russian is the primary audience, so its URLs stay
  // the short canonical ones and existing links never gain a redirect.
  localePrefix: "as-needed",

  // Localised pathnames: a Kazakh visitor sees Kazakh words in the address
  // bar, and each locale gets its own indexable URL rather than one path
  // serving two languages.
  pathnames: {
    "/": "/",
    "/catalog": { ru: "/catalog", kk: "/katalog" },
    "/constructor": { ru: "/constructor", kk: "/konstruktor" },
    "/catalog/[slug]": { ru: "/catalog/[slug]", kk: "/katalog/[slug]" },
    "/product/[slug]": { ru: "/product/[slug]", kk: "/onim/[slug]" },
    "/cart": { ru: "/cart", kk: "/sebet" },
    "/checkout": { ru: "/checkout", kk: "/tapsyrys" },
    "/about": { ru: "/about", kk: "/biz-turaly" },
    "/contacts": { ru: "/contacts", kk: "/bailanys" },
    "/delivery": { ru: "/delivery", kk: "/zhetkizu" },
    "/reviews": { ru: "/reviews", kk: "/pikirler" },
    "/faq": { ru: "/faq", kk: "/saq" },
    "/privacy": { ru: "/privacy", kk: "/qupiyalyq" },
    "/terms": { ru: "/terms", kk: "/sharttar" },
    "/order/[number]": { ru: "/order/[number]", kk: "/tapsyrys/[number]" },
    "/track": { ru: "/track", kk: "/baqylau" },
  },
});

/**
 * The set of routes declared above.
 *
 * Typing a link target against this rather than against `string` turns a
 * mistyped href into a build error instead of a 404 someone finds later.
 */
export type AppPathname = keyof typeof routing.pathnames;

/**
 * Routes with no dynamic segments, which can be passed to Link as a plain
 * string. A parameterised route needs `{ pathname, params }` instead, so
 * excluding those here makes the difference a compile-time distinction rather
 * than a runtime surprise.
 */
export type StaticPathname = Exclude<AppPathname, `${string}[${string}`>;
