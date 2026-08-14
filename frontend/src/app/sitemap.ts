import type { MetadataRoute } from "next";

import { getCategories, getProducts } from "@/shared/api/queries";

const siteUrl = (
  process.env.NEXT_PUBLIC_SITE_URL || "https://gulder.kz"
).replace(/\/$/, "");

/**
 * Static pages, with the Kazakh path each one is served under.
 *
 * Every entry carries hreflang alternates so a search engine understands that
 * /catalog and /kk/katalog are the same page in two languages rather than
 * duplicate content competing with each other.
 */
const STATIC_ROUTES: {
  ru: string;
  kk: string;
  priority: number;
  changeFrequency: MetadataRoute.Sitemap[number]["changeFrequency"];
}[] = [
  { ru: "", kk: "", priority: 1, changeFrequency: "daily" },
  { ru: "/catalog", kk: "/katalog", priority: 0.9, changeFrequency: "daily" },
  { ru: "/delivery", kk: "/zhetkizu", priority: 0.7, changeFrequency: "monthly" },
  { ru: "/reviews", kk: "/pikirler", priority: 0.7, changeFrequency: "weekly" },
  { ru: "/about", kk: "/biz-turaly", priority: 0.6, changeFrequency: "monthly" },
  { ru: "/contacts", kk: "/bailanys", priority: 0.6, changeFrequency: "monthly" },
  { ru: "/faq", kk: "/saq", priority: 0.5, changeFrequency: "monthly" },
  { ru: "/privacy", kk: "/qupiyalyq", priority: 0.2, changeFrequency: "yearly" },
  { ru: "/terms", kk: "/sharttar", priority: 0.2, changeFrequency: "yearly" },
];

export default async function sitemap(): Promise<MetadataRoute.Sitemap> {
  const now = new Date();

  const entries: MetadataRoute.Sitemap = STATIC_ROUTES.map((route) => ({
    url: `${siteUrl}${route.ru}` || siteUrl,
    lastModified: now,
    changeFrequency: route.changeFrequency,
    priority: route.priority,
    alternates: {
      languages: {
        ru: `${siteUrl}${route.ru}` || siteUrl,
        kk: `${siteUrl}/kk${route.kk}`,
      },
    },
  }));

  // The catalog is fetched at build time. A failure must not break the whole
  // sitemap — a partial one listing the static pages is far better than none.
  try {
    const categories = await getCategories("ru");

    for (const category of categories) {
      entries.push({
        url: `${siteUrl}/catalog/${category.slug}`,
        lastModified: now,
        changeFrequency: "daily",
        priority: 0.8,
        alternates: {
          languages: {
            ru: `${siteUrl}/catalog/${category.slug}`,
            kk: `${siteUrl}/kk/katalog/${category.slug}`,
          },
        },
      });
    }
  } catch {
    // Left out of the sitemap this run; the next revalidation picks them up.
  }

  try {
    // One large page rather than paging through the catalog: a florist's
    // range is in the hundreds, and Google's own limit is 50,000 URLs.
    const { items } = await getProducts({ per_page: 100 }, "ru");

    for (const product of items) {
      entries.push({
        url: `${siteUrl}/product/${product.slug}`,
        lastModified: now,
        changeFrequency: "weekly",
        priority: 0.7,
        alternates: {
          languages: {
            ru: `${siteUrl}/product/${product.slug}`,
            kk: `${siteUrl}/kk/onim/${product.slug}`,
          },
        },
      });
    }
  } catch {
    // As above.
  }

  return entries;
}
