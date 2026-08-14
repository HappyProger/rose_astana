import type { MetadataRoute } from "next";

const siteUrl = process.env.NEXT_PUBLIC_SITE_URL || "https://gulder.kz";

export default function robots(): MetadataRoute.Robots {
  return {
    rules: [
      {
        userAgent: "*",
        allow: "/",
        // These are either per-visitor or staff-only. Keeping them out of the
        // index avoids leaking order pages and wasting crawl budget on pages
        // that render nothing useful to an anonymous crawler.
        disallow: ["/admin", "/kk/admin", "/cart", "/checkout", "/order/", "/api/"],
      },
    ],
    sitemap: `${siteUrl}/sitemap.xml`,
    host: siteUrl,
  };
}
