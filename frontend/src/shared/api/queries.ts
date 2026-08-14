import { apiRequest } from "./client";
import type {
  Cart,
  Category,
  City,
  Order,
  PaginationMeta,
  PriceRange,
  ProductDetail,
  ProductListItem,
  RatingBreakdown,
  Review,
  SiteSettings,
} from "./types";

/**
 * Server-side data fetchers for the storefront.
 *
 * Catalog content changes a few times a day, so it is cached and revalidated
 * on a timer rather than fetched per request: a visitor browsing categories
 * should not cause one API round trip per page view. Anything tied to a
 * specific visitor — the cart, an order — is explicitly uncached below.
 */

/** How long catalog responses stay fresh, in seconds. */
const CATALOG_TTL = 60;
/** Settings change rarely and are read on every page, so they last longer. */
const SETTINGS_TTL = 300;

export interface ProductQuery {
  category_id?: string;
  min_price?: number;
  max_price?: number;
  in_stock?: boolean;
  featured?: boolean;
  search?: string;
  sort?: string;
  page?: number;
  per_page?: number;
}

export async function getSiteSettings(): Promise<SiteSettings> {
  const { data } = await apiRequest<SiteSettings>("/settings", {
    next: { revalidate: SETTINGS_TTL, tags: ["settings"] },
  });
  return data;
}

export async function getCategories(locale: string): Promise<Category[]> {
  const { data } = await apiRequest<Category[]>("/categories", {
    locale,
    next: { revalidate: CATALOG_TTL, tags: ["categories"] },
  });
  return data;
}

export async function getCities(locale: string): Promise<City[]> {
  const { data } = await apiRequest<City[]>("/cities", {
    locale,
    next: { revalidate: SETTINGS_TTL, tags: ["cities"] },
  });
  return data;
}

export async function getCategory(
  slug: string,
  locale: string,
): Promise<Category> {
  const { data } = await apiRequest<Category>(`/categories/${slug}`, {
    locale,
    next: { revalidate: CATALOG_TTL, tags: ["categories"] },
  });
  return data;
}

export async function getProducts(
  query: ProductQuery,
  locale: string,
): Promise<{ items: ProductListItem[]; meta: PaginationMeta }> {
  const { data, meta } = await apiRequest<ProductListItem[]>("/products", {
    locale,
    query: query as Record<string, string | number | boolean | undefined>,
    next: { revalidate: CATALOG_TTL, tags: ["products"] },
  });

  return {
    items: data,
    // A missing meta would only happen if the endpoint stopped paginating;
    // defaulting keeps the caller from having to null-check on every page.
    meta: meta ?? {
      page: 1,
      per_page: data.length,
      total: data.length,
      total_pages: 1,
      has_next: false,
      has_prev: false,
    },
  };
}

export async function getProduct(
  slug: string,
  locale: string,
): Promise<ProductDetail> {
  const { data } = await apiRequest<ProductDetail>(`/products/${slug}`, {
    locale,
    next: { revalidate: CATALOG_TTL, tags: ["products", `product:${slug}`] },
  });
  return data;
}

export async function getFeaturedProducts(
  locale: string,
  limit = 8,
): Promise<ProductListItem[]> {
  const { data } = await apiRequest<ProductListItem[]>("/products/featured", {
    locale,
    query: { limit },
    next: { revalidate: CATALOG_TTL, tags: ["products"] },
  });
  return data;
}

export async function getRelatedProducts(
  slug: string,
  locale: string,
  limit = 4,
): Promise<ProductListItem[]> {
  const { data } = await apiRequest<ProductListItem[]>(
    `/products/${slug}/related`,
    {
      locale,
      query: { limit },
      next: { revalidate: CATALOG_TTL, tags: ["products"] },
    },
  );
  return data;
}

export async function getPriceRange(): Promise<PriceRange> {
  const { data } = await apiRequest<PriceRange>("/products/price-range", {
    next: { revalidate: CATALOG_TTL, tags: ["products"] },
  });
  return data;
}

export async function getReviews(
  locale: string,
  options: { onlyShop?: boolean; page?: number; perPage?: number } = {},
): Promise<{ items: Review[]; meta?: PaginationMeta }> {
  const { data, meta } = await apiRequest<Review[]>("/reviews", {
    locale,
    query: {
      only_shop: options.onlyShop,
      page: options.page,
      per_page: options.perPage,
    },
    next: { revalidate: CATALOG_TTL, tags: ["reviews"] },
  });
  return { items: data, meta };
}

export async function getProductReviews(
  slug: string,
  locale: string,
  page = 1,
): Promise<{ items: Review[]; meta?: PaginationMeta }> {
  const { data, meta } = await apiRequest<Review[]>(
    `/products/${slug}/reviews`,
    {
      locale,
      query: { page },
      next: { revalidate: CATALOG_TTL, tags: ["reviews"] },
    },
  );
  return { items: data, meta };
}

export async function getRatingBreakdown(
  slug: string,
): Promise<RatingBreakdown[]> {
  const { data } = await apiRequest<RatingBreakdown[]>(
    `/products/${slug}/reviews/breakdown`,
    { next: { revalidate: CATALOG_TTL, tags: ["reviews"] } },
  );
  return data;
}

/**
 * Fetches the visitor's cart, forwarding their cookie.
 *
 * Explicitly uncached: the cart is per-visitor, and a cached response would
 * show one person's basket to another.
 */
export async function getCart(locale: string, cookie: string): Promise<Cart> {
  const { data } = await apiRequest<Cart>("/cart", {
    locale,
    headers: cookie ? { cookie } : undefined,
    cache: "no-store",
  });
  return data;
}

/** Looks up an order by number and phone. Never cached, for the same reason. */
export async function trackOrder(
  number: string,
  phone: string,
  locale: string,
): Promise<Order> {
  const { data } = await apiRequest<Order>("/orders/track", {
    locale,
    query: { number, phone },
    cache: "no-store",
  });
  return data;
}
