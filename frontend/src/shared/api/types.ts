/**
 * Wire types for the Gulder API.
 *
 * These mirror the Go DTOs exactly, including which fields are optional. They
 * are hand-written rather than generated: the API surface is small enough that
 * a generator would be more machinery than it saves, and hand-written types
 * carry the domain comments a generator would strip.
 */

// --- envelopes ---------------------------------------------------------------

export interface PaginationMeta {
  page: number;
  per_page: number;
  total: number;
  total_pages: number;
  has_next: boolean;
  has_prev: boolean;
}

export interface Envelope<T> {
  data: T;
  meta?: PaginationMeta;
}

/** Machine-readable failure codes; the frontend branches on these, not on text. */
export type ApiErrorCode =
  | "validation_error"
  | "not_found"
  | "unauthorized"
  | "forbidden"
  | "conflict"
  | "payload_too_large"
  | "unsupported_media_type"
  | "rate_limited"
  | "internal_error";

export interface ApiErrorBody {
  code: ApiErrorCode;
  message: string;
  /** Per-field messages keyed by the JSON field name that failed. */
  fields?: Record<string, string>;
  request_id?: string;
}

// --- catalog -----------------------------------------------------------------

export interface Category {
  id: string;
  slug: string;
  name: string;
  description: string;
  image_url?: string;
  parent_id?: string;
  sort_order: number;
  product_count: number;
}

/** A city the shop delivers to, as shown in the storefront picker. */
export interface City {
  id: string;
  slug: string;
  name: string;
}

export interface ProductListItem {
  id: string;
  slug: string;
  name: string;
  price: number;
  old_price?: number;
  image_url?: string;
  /** All photos, in display order. The first is the primary image. */
  images?: ProductImage[];
  category_slug: string;
  category_name: string;
  in_stock: boolean;
  is_featured: boolean;
  rating_avg: number;
  review_count: number;
}

export interface ProductAttribute {
  key: string;
  label: string;
  value: string;
}

export interface ProductImage {
  id: string;
  url: string;
  alt: string;
}

export interface ProductDetail extends ProductListItem {
  description: string;
  sku?: string;
  stock_quantity: number;
  attributes: ProductAttribute[];
  images: ProductImage[];
}

export interface PriceRange {
  min: number;
  max: number;
}

// --- bouquet constructor -----------------------------------------------------

export interface FlowerOption {
  id: string;
  slug: string;
  name: string;
  price: number;
  image_url?: string;
  /** Swatch shown when a flower has no photo yet. */
  color_hex?: string;
  /** Stems available. The stepper is capped at this. */
  stock_quantity: number;
  min_per_bouquet: number;
  max_per_bouquet: number;
}

export interface WrappingOption {
  id: string;
  slug: string;
  name: string;
  description?: string;
  price: number;
  image_url?: string;
}

export interface BouquetOptions {
  flowers: FlowerOption[];
  wrappings: WrappingOption[];
  min_stems: number;
  max_stems: number;
  max_types: number;
}

export interface AssembleBouquetPayload {
  items: { flower_id: string; quantity: number }[];
  /** null means the bouquet goes without wrapping. */
  wrapping_id: string | null;
}

// --- cart --------------------------------------------------------------------

/** A cart line holds either a catalog product or an assembled bouquet. */
export type CartItemKind = "product" | "bouquet";

export interface CartCompositionLine {
  name: string;
  quantity: number;
  total: number;
}

export interface CartItem {
  kind: CartItemKind;
  /** Set when kind is "product". */
  product_id?: string;
  /** Set when kind is "bouquet". */
  bouquet_id?: string;
  slug?: string;
  name: string;
  image_url?: string;
  price: number;
  old_price?: number;
  quantity: number;
  total: number;
  /** Meaningful for products only. */
  stock_quantity?: number;
  /** False once the product was hidden or sold out after it was added. */
  available: boolean;
  /** Stem breakdown, for bouquet lines. */
  composition?: CartCompositionLine[];
  wrapping?: string;
}

// --- admin: constructor ------------------------------------------------------

export interface AdminFlower {
  id: string;
  slug: string;
  name_ru: string;
  name_kk: string;
  price: number;
  stock_quantity: number;
  image_path?: string;
  image_url?: string;
  color_hex: string;
  min_per_bouquet: number;
  max_per_bouquet: number;
  is_active: boolean;
  sort_order: number;
  created_at: string;
}

export interface AdminWrapping {
  id: string;
  slug: string;
  name_ru: string;
  name_kk: string;
  description_ru: string;
  description_kk: string;
  price: number;
  image_path?: string;
  image_url?: string;
  is_active: boolean;
  sort_order: number;
  created_at: string;
}

export interface Cart {
  items: CartItem[];
  /** Counts available lines only, so it matches what checkout will charge. */
  subtotal: number;
  item_count: number;
  has_unavailable: boolean;
}

// --- orders ------------------------------------------------------------------

export type OrderStatus =
  | "new"
  | "confirmed"
  | "assembling"
  | "delivering"
  | "completed"
  | "cancelled";

export type PaymentMethod =
  | "kaspi"
  | "bank_transfer"
  | "google_pay"
  | "apple_pay"
  // Withdrawn along with the shop's own courier; kept so orders taken back
  // then still type-check when they are read.
  | "cash"
  | "card_on_delivery";

export interface OrderItem {
  product_id?: string;
  name: string;
  slug: string;
  image_url?: string;
  unit_price: number;
  quantity: number;
  total: number;
}

export interface Order {
  id: string;
  order_number: string;
  status: OrderStatus;
  customer_name: string;
  customer_phone: string;
  customer_email?: string;
  delivery_address: string;
  delivery_date: string;
  delivery_time_slot: string;
  payment_method: PaymentMethod;
  comment?: string;
  is_gift: boolean;
  recipient_name?: string;
  recipient_phone?: string;
  subtotal: number;
  delivery_fee: number;
  total: number;
  items: OrderItem[];
  created_at: string;
}

export interface CheckoutPayload {
  customer_name: string;
  customer_phone: string;
  customer_email?: string;
  delivery_address: string;
  delivery_date: string;
  delivery_time_slot: string;
  payment_method: PaymentMethod;
  comment?: string;
  is_gift: boolean;
  recipient_name?: string;
  recipient_phone?: string;
}

// --- reviews -----------------------------------------------------------------

export interface Review {
  id: string;
  author_name: string;
  rating: number;
  body: string;
  product_slug?: string;
  product_name?: string;
  created_at: string;
}

export interface RatingBreakdown {
  rating: number;
  total: number;
}

// --- settings ----------------------------------------------------------------

export interface DeliverySettings {
  fee: number;
  /** Zero disables free delivery entirely. */
  free_from: number;
  time_slots: string[];
  min_lead_hours: number;
  max_days_ahead: number;
}

export interface ContactSettings {
  phone: string;
  phone_secondary: string;
  whatsapp: string;
  email: string;
  address_ru: string;
  address_kk: string;
  hours_ru: string;
  hours_kk: string;
  map_url: string;
}

export interface SocialSettings {
  instagram: string;
  telegram: string;
  tiktok: string;
  facebook: string;
}

export interface SeoSettings {
  title_ru: string;
  title_kk: string;
  description_ru: string;
  description_kk: string;
  og_image: string;
}

/** The homepage's opening block, edited in the panel. */
export interface HeroSettings {
  title_ru: string;
  title_kk: string;
  subtitle_ru: string;
  subtitle_kk: string;
  /** Stored path; what the form saves. */
  image_path: string;
  /** Absolute URL derived by the API on read. */
  image_url?: string;
}

export interface SiteSettings {
  contacts: ContactSettings;
  delivery: DeliverySettings;
  hero: HeroSettings;
  social: SocialSettings;
  seo: SeoSettings;
}

// --- auth --------------------------------------------------------------------

export interface User {
  id: string;
  email: string;
  role: "admin" | "customer";
  full_name: string;
  phone: string;
  created_at: string;
}

export interface AuthResponse {
  access_token: string;
  token_type: string;
  /** Seconds until expiry, not an absolute time — the client's clock may be wrong. */
  expires_in: number;
  user: User;
}

// --- admin -------------------------------------------------------------------

export interface AdminCategory {
  id: string;
  slug: string;
  name_ru: string;
  name_kk: string;
  description_ru: string;
  description_kk: string;
  image_path?: string;
  image_url?: string;
  parent_id?: string;
  sort_order: number;
  is_active: boolean;
  product_count: number;
  created_at: string;
  updated_at: string;
}

export interface AdminCity {
  id: string;
  slug: string;
  name_ru: string;
  name_kk: string;
  sort_order: number;
  is_active: boolean;
  created_at: string;
  updated_at: string;
}

export type BotSubscriberEvent = "new_order" | "order_status_changed";

export interface AdminBotSubscriber {
  id: number;
  chat_id: string;
  name: string;
  kind: "user" | "group";
  events: BotSubscriberEvent[];
  active: boolean;
}

export interface AdminProductListItem {
  id: string;
  slug: string;
  name_ru: string;
  name_kk: string;
  price: number;
  old_price?: number;
  image_url?: string;
  category_id: string;
  category_slug: string;
  category_name: string;
  stock_quantity: number;
  is_active: boolean;
  is_featured: boolean;
  rating_avg: number;
  review_count: number;
  created_at: string;
}

export interface AdminAttribute {
  key: string;
  label_ru: string;
  label_kk: string;
  value_ru: string;
  value_kk: string;
}

export interface AdminProductImage {
  id: string;
  path: string;
  url: string;
  alt_ru: string;
  alt_kk: string;
  sort_order: number;
}

export interface AdminProductDetail {
  id: string;
  slug: string;
  category_id: string;
  sku?: string;
  name_ru: string;
  name_kk: string;
  description_ru: string;
  description_kk: string;
  price: number;
  old_price?: number;
  stock_quantity: number;
  is_active: boolean;
  is_featured: boolean;
  attributes: AdminAttribute[];
  images: AdminProductImage[];
  rating_avg: number;
  review_count: number;
  created_at: string;
  updated_at: string;
}

export interface AdminOrderListItem {
  id: string;
  order_number: string;
  status: OrderStatus;
  customer_name: string;
  customer_phone: string;
  is_gift: boolean;
  delivery_date: string;
  delivery_time_slot: string;
  total: number;
  notification_status: string;
  created_at: string;
}

export interface AdminReview extends Review {
  is_approved: boolean;
}

export interface DashboardStats {
  new_orders: number;
  orders_today: number;
  total_orders: number;
  revenue_this_month: number;
  revenue_total: number;
  average_order: number;
  pending_reviews: number;
}

export interface RevenuePoint {
  day: string;
  orders: number;
  revenue: number;
}

export interface TopProduct {
  product_id?: string;
  name: string;
  slug: string;
  units_sold: number;
  revenue: number;
}

export interface UploadedFile {
  id: string;
  path: string;
  url: string;
  original_name: string;
  mime_type: string;
  size_bytes: number;
  folder: string;
  created_at: string;
}

export interface SettingEntry {
  key: string;
  value: unknown;
  updated_at: string;
}
