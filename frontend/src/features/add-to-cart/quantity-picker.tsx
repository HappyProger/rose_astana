"use client";

import { Minus, Plus } from "lucide-react";
import { useTranslations } from "next-intl";
import { useState } from "react";

import { AddToCartButton } from "@/entities/product/add-to-cart-button";

/** Matches the per-line cap the API enforces, so the UI cannot offer more. */
const MAX_QUANTITY = 99;

export function QuantityPicker({
  productId,
  stockQuantity,
  addLabel,
  quantityLabel,
}: {
  productId: string;
  stockQuantity: number;
  addLabel: string;
  quantityLabel: string;
}) {
  const t = useTranslations("product");
  const max = Math.min(stockQuantity, MAX_QUANTITY);
  const [quantity, setQuantity] = useState(1);

  function step(delta: number) {
    setQuantity((current) => Math.min(Math.max(current + delta, 1), max));
  }

  return (
    <div className="flex flex-col gap-4 sm:flex-row sm:items-center">
      <div
        role="group"
        aria-label={quantityLabel}
        className="inline-flex h-13 items-center rounded-[var(--radius-pill)] border border-border-strong"
      >
        <button
          type="button"
          onClick={() => step(-1)}
          disabled={quantity <= 1}
          aria-label={`${quantityLabel} −1`}
          className="inline-flex size-12 items-center justify-center rounded-full text-foreground-muted transition-colors hover:text-primary disabled:opacity-40"
        >
          <Minus className="size-4" aria-hidden="true" />
        </button>

        {/* aria-live so a screen reader announces the new count without the
            user having to move focus to check it. */}
        <span
          aria-live="polite"
          className="w-10 text-center text-base font-medium tabular-nums"
        >
          {quantity}
        </span>

        <button
          type="button"
          onClick={() => step(1)}
          disabled={quantity >= max}
          aria-label={`${quantityLabel} +1`}
          className="inline-flex size-12 items-center justify-center rounded-full text-foreground-muted transition-colors hover:text-primary disabled:opacity-40"
        >
          <Plus className="size-4" aria-hidden="true" />
        </button>
      </div>

      <div className="flex-1">
        <AddToCartButton
          productId={productId}
          quantity={quantity}
          label={addLabel}
          size="lg"
          block
        />
      </div>

      {/* Only shown when the shelf is nearly empty, where it is genuine
          information rather than manufactured urgency. */}
      {stockQuantity > 0 && stockQuantity <= 5 && (
        <p className="text-sm text-warning sm:hidden">
          {t("lowStock", { count: stockQuantity })}
        </p>
      )}
    </div>
  );
}
