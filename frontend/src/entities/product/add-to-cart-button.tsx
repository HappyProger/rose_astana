"use client";

import { Check, Loader2, ShoppingBag } from "lucide-react";
import { useTranslations } from "next-intl";
import { useEffect, useState } from "react";
import { toast } from "sonner";

import { useAddToCart } from "@/entities/cart/use-cart";
import { ApiError } from "@/shared/api/client";
import { Button, type ButtonProps } from "@/shared/ui/button";

export function AddToCartButton({
  productId,
  quantity = 1,
  label,
  block,
  variant = "primary",
  size = "sm",
  disabled,
}: {
  productId: string;
  quantity?: number;
  label: string;
  block?: boolean;
  variant?: ButtonProps["variant"];
  size?: ButtonProps["size"];
  disabled?: boolean;
}) {
  const t = useTranslations("errors");
  const [justAdded, setJustAdded] = useState(false);

  const { mutate, isPending } = useAddToCart({
    onSuccess: () => {
      setJustAdded(true);
    },
    onError: (error) => {
      // Field-level messages from the API are the specific ones worth
      // showing ("only 3 left in stock"); anything else falls back to a
      // generic message rather than exposing internals.
      if (error instanceof ApiError) {
        const detail = error.fields ? Object.values(error.fields)[0] : null;
        toast.error(detail ?? error.message);
        return;
      }
      toast.error(t("generic"));
    },
  });

  // The confirmation tick is temporary; without resetting it the button would
  // read "added" forever and stop inviting the next click.
  useEffect(() => {
    if (!justAdded) return;
    const timer = setTimeout(() => setJustAdded(false), 1800);
    return () => clearTimeout(timer);
  }, [justAdded]);

  return (
    <Button
      variant={variant}
      size={size}
      block={block}
      disabled={disabled || isPending}
      onClick={(event) => {
        // The card wraps an overlay link; without this the click would also
        // navigate to the product page.
        event.preventDefault();
        event.stopPropagation();
        mutate({ productId, quantity });
      }}
      aria-live="polite"
    >
      {isPending ? (
        <Loader2 className="animate-spin" aria-hidden="true" />
      ) : justAdded ? (
        <Check aria-hidden="true" />
      ) : (
        <ShoppingBag aria-hidden="true" />
      )}
      {label}
    </Button>
  );
}
