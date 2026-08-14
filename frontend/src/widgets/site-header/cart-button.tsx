"use client";

import { ShoppingBag } from "lucide-react";
import { AnimatePresence, motion } from "motion/react";

import { useCart } from "@/entities/cart/use-cart";
import { Link } from "@/i18n/navigation";
import { cn } from "@/shared/lib/cn";

export function CartButton({ label }: { label: string }) {
  const { data: cart } = useCart();
  const count = cart?.item_count ?? 0;

  return (
    <Link
      href="/cart"
      aria-label={count > 0 ? `${label} (${count})` : label}
      className={cn(
        "relative inline-flex size-11 items-center justify-center rounded-full",
        "text-foreground transition-colors hover:bg-surface-muted hover:text-primary",
      )}
    >
      <ShoppingBag className="size-5" aria-hidden="true" />

      <AnimatePresence>
        {count > 0 && (
          <motion.span
            // The badge scales in from nothing so adding an item is visibly
            // acknowledged even when the cart page is not open.
            initial={{ scale: 0, opacity: 0 }}
            animate={{ scale: 1, opacity: 1 }}
            exit={{ scale: 0, opacity: 0 }}
            transition={{ type: "spring", stiffness: 500, damping: 25 }}
            className={cn(
              "absolute -right-0.5 -top-0.5 flex min-w-5 items-center justify-center",
              "rounded-full bg-accent px-1.5 text-[0.6875rem] font-semibold leading-5",
              "text-accent-foreground",
            )}
          >
            {count > 99 ? "99+" : count}
          </motion.span>
        )}
      </AnimatePresence>
    </Link>
  );
}
