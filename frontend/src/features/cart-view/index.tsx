"use client";

import { Minus, Plus, ShoppingBag, Trash2 } from "lucide-react";
import Image from "next/image";
import { useTranslations } from "next-intl";

import {
  useCart,
  useClearCart,
  useRemoveCartBouquet,
  useRemoveCartItem,
  useUpdateCartBouquet,
  useUpdateCartItem,
} from "@/entities/cart/use-cart";
import { useSiteSettings } from "@/entities/settings/use-site-settings";
import { Link } from "@/i18n/navigation";
import type { Locale } from "@/i18n/routing";
import type { CartItem } from "@/shared/api/types";
import { formatPrice } from "@/shared/lib/format";
import { Button } from "@/shared/ui/button";
import {
  Badge,
  Card,
  CardBody,
  EmptyState,
  Price,
  Separator,
  Skeleton,
} from "@/shared/ui/primitives";

export function CartView({ locale }: { locale: Locale }) {
  const t = useTranslations("cart");
  const { data: cart, isPending } = useCart();
  const { data: settings } = useSiteSettings();
  const clearCart = useClearCart();

  const delivery = settings?.delivery ?? null;
  const money = (amount: number) => formatPrice(amount, locale);

  if (isPending) {
    return (
      <div className="mt-10 grid gap-10 lg:grid-cols-[1fr_22rem]">
        <div className="space-y-4" aria-busy="true">
          {[0, 1, 2].map((index) => (
            <Skeleton key={index} className="h-32 w-full" />
          ))}
        </div>
        <Skeleton className="h-64 w-full" />
      </div>
    );
  }

  if (!cart || cart.items.length === 0) {
    return (
      <EmptyState
        className="mt-10"
        icon={<ShoppingBag className="size-10" aria-hidden="true" />}
        title={t("empty")}
        description={t("emptyHint")}
        action={
          <Button asChild>
            <Link href="/catalog">{t("goToCatalog")}</Link>
          </Button>
        }
      />
    );
  }

  // When the settings snapshot has not loaded yet the fee is unknown. A null
  // here renders a placeholder rather than a guess, so a transient fetch
  // failure can never accidentally present delivery as free.
  const deliveryFee =
    delivery === null
      ? null
      : delivery.free_from > 0 && cart.subtotal >= delivery.free_from
        ? 0
        : delivery.fee;

  const remainingForFree =
    delivery && delivery.free_from > 0 && cart.subtotal < delivery.free_from
      ? delivery.free_from - cart.subtotal
      : 0;

  return (
    <div className="mt-10 grid gap-10 lg:grid-cols-[1fr_22rem] lg:gap-16">
      <div>
        <ul className="divide-y divide-border">
          {cart.items.map((item) => (
            <CartRow
              // A line is identified by whichever id its kind carries; the two
              // never collide because they come from different tables.
              key={item.product_id ?? item.bouquet_id}
              item={item}
              money={money}
            />
          ))}
        </ul>

        <div className="mt-8 flex flex-wrap gap-3">
          <Button asChild variant="ghost">
            <Link href="/catalog">{t("continueShopping")}</Link>
          </Button>
          <Button
            variant="ghost"
            onClick={() => clearCart.mutate()}
            disabled={clearCart.isPending}
            className="text-danger hover:bg-danger-soft"
          >
            <Trash2 aria-hidden="true" />
            {t("clear")}
          </Button>
        </div>
      </div>

      <aside className="lg:sticky lg:top-28 lg:self-start">
        <Card>
          <CardBody className="space-y-4">
            <h2 className="font-display text-2xl">{t("grandTotal")}</h2>

            <dl className="space-y-2.5 text-sm">
              <div className="flex justify-between">
                <dt className="text-foreground-muted">{t("subtotal")}</dt>
                <dd className="font-medium">{money(cart.subtotal)}</dd>
              </div>
              <div className="flex justify-between">
                <dt className="text-foreground-muted">{t("deliveryFee")}</dt>
                <dd className="font-medium">
                  {deliveryFee === null ? (
                    <Skeleton className="h-4 w-14" />
                  ) : deliveryFee === 0 ? (
                    <span className="text-success">{t("deliveryFree")}</span>
                  ) : (
                    money(deliveryFee)
                  )}
                </dd>
              </div>
            </dl>

            {remainingForFree > 0 && (
              <p className="rounded-lg bg-primary-soft px-3 py-2.5 text-xs text-primary">
                {t("freeDeliveryLeft", { amount: money(remainingForFree) })}
              </p>
            )}

            <Separator />

            <div className="flex items-baseline justify-between">
              <span className="text-base font-medium">{t("grandTotal")}</span>
              <Price
                value={cart.subtotal + (deliveryFee ?? 0)}
                size="md"
                format={money}
              />
            </div>

            {cart.has_unavailable && (
              <p className="rounded-lg bg-warning-soft px-3 py-2.5 text-xs text-warning">
                {t("unavailableHint")}
              </p>
            )}

            <Button
              asChild
              size="lg"
              block
              // Checkout would fail server-side anyway; disabling here
              // explains why instead of letting the visitor hit an error.
              className={cart.has_unavailable ? "pointer-events-none opacity-50" : ""}
            >
              <Link href="/checkout">{t("checkout")}</Link>
            </Button>
          </CardBody>
        </Card>
      </aside>
    </div>
  );
}

function CartRow({
  item,
  money,
}: {
  item: CartItem;
  money: (amount: number) => string;
}) {
  const t = useTranslations("cart");
  const updateItem = useUpdateCartItem();
  const removeItem = useRemoveCartItem();
  const updateBouquet = useUpdateCartBouquet();
  const removeBouquet = useRemoveCartBouquet();

  const isBouquet = item.kind === "bouquet";

  const busy =
    updateItem.isPending ||
    removeItem.isPending ||
    updateBouquet.isPending ||
    removeBouquet.isPending;

  // One pair of callbacks so the markup below does not branch at every button.
  const setQuantity = (quantity: number) => {
    if (isBouquet && item.bouquet_id) {
      updateBouquet.mutate({ bouquetId: item.bouquet_id, quantity });
    } else if (item.product_id) {
      updateItem.mutate({ productId: item.product_id, quantity });
    }
  };

  const remove = () => {
    if (isBouquet && item.bouquet_id) {
      removeBouquet.mutate(item.bouquet_id);
    } else if (item.product_id) {
      removeItem.mutate(item.product_id);
    }
  };

  // An assembled bouquet has no stock of its own: whether its stems are still
  // available is settled at checkout, so the stepper is capped by the per-line
  // limit rather than by a product's remaining count.
  const maxQuantity = isBouquet ? 99 : (item.stock_quantity ?? 99);

  return (
    <li className="flex gap-4 py-6">
      <div className="relative size-24 shrink-0 overflow-hidden rounded-xl bg-surface-muted sm:size-28">
        {item.image_url && (
          <Image
            src={item.image_url}
            alt=""
            fill
            sizes="112px"
            className={item.available ? "object-cover" : "object-cover opacity-50"}
          />
        )}
      </div>

      <div className="flex min-w-0 flex-1 flex-col gap-2">
        <div className="flex items-start justify-between gap-4">
          <div className="min-w-0">
            {isBouquet || !item.slug ? (
              <p className="font-display text-lg leading-snug">
                {t("customBouquet")}
              </p>
            ) : (
              <Link
                href={{ pathname: "/product/[slug]", params: { slug: item.slug } }}
                className="font-display text-lg leading-snug transition-colors hover:text-primary"
              >
                {item.name}
              </Link>
            )}

            {/* The stem breakdown is what makes a custom line recognisable —
                without it every bouquet reads as the same wrapping name. */}
            {item.composition && item.composition.length > 0 && (
              <ul className="mt-1.5 space-y-0.5">
                {item.composition.map((line, index) => (
                  <li key={index} className="text-xs text-foreground-subtle">
                    {line.name} × {line.quantity}
                  </li>
                ))}
                {item.wrapping && (
                  <li className="text-xs text-foreground-subtle">
                    {item.wrapping}
                  </li>
                )}
              </ul>
            )}
            {!item.available && (
              <Badge tone="warning" className="mt-1.5">
                {t("unavailable")}
              </Badge>
            )}
          </div>

          <button
            type="button"
            onClick={remove}
            disabled={busy}
            aria-label={`${t("remove")}: ${item.name}`}
            className="shrink-0 rounded-full p-2 text-foreground-subtle transition-colors hover:bg-danger-soft hover:text-danger disabled:opacity-40"
          >
            <Trash2 className="size-4" aria-hidden="true" />
          </button>
        </div>

        <div className="mt-auto flex flex-wrap items-center justify-between gap-3">
          <div className="inline-flex h-10 items-center rounded-[var(--radius-pill)] border border-border">
            <button
              type="button"
              onClick={() => setQuantity(item.quantity - 1)}
              // At one, decrementing would send quantity=0, which the API
              // rejects; removing is the correct action and has its own button.
              disabled={busy || item.quantity <= 1}
              aria-label="−1"
              className="inline-flex size-9 items-center justify-center rounded-full text-foreground-muted transition-colors hover:text-primary disabled:opacity-40"
            >
              <Minus className="size-3.5" aria-hidden="true" />
            </button>

            <span className="w-8 text-center text-sm tabular-nums">
              {item.quantity}
            </span>

            <button
              type="button"
              onClick={() => setQuantity(item.quantity + 1)}
              disabled={busy || item.quantity >= maxQuantity}
              aria-label="+1"
              className="inline-flex size-9 items-center justify-center rounded-full text-foreground-muted transition-colors hover:text-primary disabled:opacity-40"
            >
              <Plus className="size-3.5" aria-hidden="true" />
            </button>
          </div>

          <Price value={item.total} format={money} />
        </div>
      </div>
    </li>
  );
}
