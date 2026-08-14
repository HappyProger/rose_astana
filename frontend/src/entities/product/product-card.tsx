import { getTranslations } from "next-intl/server";

import type { Locale } from "@/i18n/routing";
import type { ProductListItem } from "@/shared/api/types";
import { cn } from "@/shared/lib/cn";
import { discountPercent, formatPrice } from "@/shared/lib/format";
import { Badge, Price } from "@/shared/ui/primitives";

import { AddToCartButton } from "./add-to-cart-button";
import { CardGallery } from "./card-gallery";

/**
 * Sizes tell the browser how wide the image will actually be at each
 * breakpoint, so it downloads a 400px file for a 400px slot instead of the
 * full-width source. Getting this wrong is the single biggest wasted-bytes
 * mistake on an image-heavy catalog.
 */
const CARD_IMAGE_SIZES =
  "(max-width: 640px) 90vw, (max-width: 1024px) 45vw, (max-width: 1280px) 30vw, 22vw";

export async function ProductCard({
  product,
  locale,
  priority = false,
}: {
  product: ProductListItem;
  locale: Locale;
  /** Set on the first row so the largest visible image is not lazy-loaded. */
  priority?: boolean;
}) {
  const t = await getTranslations({ locale, namespace: "product" });
  const discount = discountPercent(product.price, product.old_price);
  const images = product.images?.length ? product.images : [];

  return (
    <article className="group relative flex flex-col">
      <div className="relative aspect-[4/5] overflow-hidden rounded-[var(--radius-card)] bg-surface-muted">
        {/* The gallery renders its own overlay link so it owns both the hover
            state and the navigation target; the add-to-cart button sits above
            them mechanically via a higher z-index. */}
        <CardGallery
          images={images}
          name={product.name}
          slug={product.slug}
          sizes={CARD_IMAGE_SIZES}
          priority={priority}
          inStock={product.in_stock}
          prevLabel={t("photoPrev")}
          nextLabel={t("photoNext")}
        />

        <div className="pointer-events-none absolute left-3 top-3 z-20 flex flex-col items-start gap-1.5">
          {discount && (
            <Badge tone="accent" className="shadow-[var(--shadow-soft)]">
              {t("discount", { percent: discount })}
            </Badge>
          )}
          {!product.in_stock && (
            <Badge tone="solid" className="shadow-[var(--shadow-soft)]">
              {t("outOfStock")}
            </Badge>
          )}
        </div>

        {product.in_stock && (
          <div
            className={cn(
              "absolute inset-x-3 bottom-3 z-20",
              // Revealed on hover for pointer users; always visible on touch,
              // where there is no hover to reveal it with.
              "opacity-100 transition-all duration-300 ease-[var(--ease-out-soft)]",
              "md:translate-y-2 md:opacity-0",
              "md:group-hover:translate-y-0 md:group-hover:opacity-100",
              "md:group-focus-within:translate-y-0 md:group-focus-within:opacity-100",
            )}
          >
            <AddToCartButton
              productId={product.id}
              label={t("addToCart")}
              block
            />
          </div>
        )}
      </div>

      <div className="mt-4 flex flex-1 flex-col gap-1.5">
        <p className="text-xs uppercase tracking-[0.12em] text-foreground-subtle">
          {product.category_name}
        </p>

        <h3 className="font-display text-lg leading-snug text-foreground text-balance-tight transition-colors group-hover:text-primary">
          {product.name}
        </h3>

        <div className="mt-auto pt-2">
          <Price
            value={product.price}
            oldValue={product.old_price}
            format={(amount) => formatPrice(amount, locale)}
          />
        </div>
      </div>
    </article>
  );
}

/** Matches the card's shape so the grid does not reflow when data arrives. */
export function ProductCardSkeleton() {
  return (
    <div className="flex flex-col">
      <div className="aspect-[4/5] animate-pulse rounded-[var(--radius-card)] bg-surface-muted" />
      <div className="mt-4 space-y-2">
        <div className="h-3 w-20 animate-pulse rounded bg-surface-muted" />
        <div className="h-5 w-3/4 animate-pulse rounded bg-surface-muted" />
        <div className="h-5 w-24 animate-pulse rounded bg-surface-muted" />
      </div>
    </div>
  );
}