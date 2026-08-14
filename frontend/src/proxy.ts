import createMiddleware from "next-intl/middleware";

import { routing } from "@/i18n/routing";

// Next.js 16 renamed middleware.ts to proxy.ts and the exported function to
// `proxy`; the edge runtime is no longer available here. next-intl's factory
// returns a plain request handler, so it is simply re-exported under the new
// name.
//
// This runs on every matched request to detect the locale, apply the
// localised pathnames from routing.ts, and set the NEXT_LOCALE cookie.
export const proxy = createMiddleware(routing);

export const config = {
  // Everything except Next's own assets, the API proxy routes, uploaded
  // files, and anything with a file extension. Matching those would add a
  // pointless locale round trip to every image request.
  //
  // /admin is excluded too: it is a staff tool with a single language and its
  // own root layout, so a locale prefix there would be noise — /admin and
  // /kk/admin would be the same Russian interface at two URLs.
  matcher: ["/((?!api|admin|_next|_vercel|uploads|.*\\..*).*)"],
};
