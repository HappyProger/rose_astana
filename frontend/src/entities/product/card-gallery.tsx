"use client";

import { ChevronLeft, ChevronRight } from "lucide-react";
import Image from "next/image";
import { useEffect, useState } from "react";

import { Link } from "@/i18n/navigation";
import type { ProductImage } from "@/shared/api/types";
import { cn } from "@/shared/lib/cn";

/**
 * The photo block of a catalog card.
 *
 * The catalog list endpoint now delivers every photo of a product, so a card
 * can show more than the first one. The interaction is deliberately simple:
 * on pointer hover the photo crossfades to the next on a slow loop, arrows
 * flip manually, and a counter in the corner makes the fact that there are
 * several photos visible without any hovering at all.
 *
 * Touch has no hover to reveal controls with, so on small screens the arrows
 * stay visible and the loop never runs — manual flipping still works.
 */
export function CardGallery({
  images,
  name,
  slug,
  sizes,
  priority,
  inStock,
  prevLabel,
  nextLabel,
}: {
  images: ProductImage[];
  name: string;
  slug: string;
  sizes: string;
  priority: boolean;
  inStock: boolean;
  prevLabel: string;
  nextLabel: string;
}) {
  const count = images.length;
  const [active, setActive] = useState(0);
  const [hovered, setHovered] = useState(false);

  useEffect(() => {
    // Nothing to loop through; pointer hover is what drives the loop, and on
    // touch there is no hover so the visitor flips manually instead.
    if (count < 2 || !hovered) return;

    const timer = setInterval(() => {
      setActive((i) => (i + 1) % count);
    }, 2400);
    return () => clearInterval(timer);
  }, [count, hovered]);

  const shown = active % count;
  const flip = (step: 1 | -1) =>
    setActive((i) => (i + step + count) % count);

  return (
    <div
      className="relative h-full w-full"
      onMouseEnter={() => setHovered(true)}
      onMouseLeave={() => setHovered(false)}
    >
      {count === 0 ? (
        <div className="flex h-full items-center justify-center text-sm text-foreground-subtle">
          {name}
        </div>
      ) : (
        images.map((image, index) => (
          <Image
            key={image.id}
            src={image.url}
            alt={image.alt || name}
            fill
            sizes={sizes}
            priority={priority && index === 0}
            loading={index === 0 ? undefined : "lazy"}
            className={cn(
              "object-cover transition-opacity duration-700 ease-[var(--ease-out-soft)]",
              index === shown ? "opacity-100" : "opacity-0",
            )}
          />
        ))
      )}

      {/* The whole card is clickable via this overlay, which keeps a single
          focusable target for the product. The gallery controls and the
          add-to-cart button sit above it at a higher z-index. */}
      <Link
        href={{ pathname: "/product/[slug]", params: { slug } }}
        className="absolute inset-0 z-10"
      >
        {count > 0 && <span className="sr-only">{name}</span>}
      </Link>

      {count > 1 && (
        <>
          {/* Dim the photos when out of stock once the loop is possible. */}
          {!inStock && <div className="pointer-events-none absolute inset-0 z-10 bg-surface-muted/40" />}

          <div className="pointer-events-none absolute inset-y-0 left-0 z-20 flex w-12 items-center">
            <button
              type="button"
              onClick={(event) => {
                event.preventDefault();
                event.stopPropagation();
                flip(-1);
              }}
              aria-label={prevLabel}
              className={cn(
                "pointer-events-auto ml-1 flex size-9 items-center justify-center rounded-full bg-surface/90 text-foreground shadow-[var(--shadow-soft)] transition-opacity",
                "opacity-100 md:opacity-0 md:group-hover:opacity-100",
              )}
            >
              <ChevronLeft className="size-4" aria-hidden="true" />
            </button>
          </div>

          <div className="pointer-events-none absolute inset-y-0 right-0 z-20 flex w-12 items-center">
            <button
              type="button"
              onClick={(event) => {
                event.preventDefault();
                event.stopPropagation();
                flip(1);
              }}
              aria-label={nextLabel}
              className={cn(
                "pointer-events-auto mr-1 flex size-9 items-center justify-center rounded-full bg-surface/90 text-foreground shadow-[var(--shadow-soft)] transition-opacity",
                "opacity-100 md:opacity-0 md:group-hover:opacity-100",
              )}
            >
              <ChevronRight className="size-4" aria-hidden="true" />
            </button>
          </div>

          <div className="pointer-events-none absolute right-3 top-3 z-20 rounded-full bg-surface/90 px-2.5 py-1 text-xs font-medium tabular-nums text-foreground shadow-[var(--shadow-soft)] backdrop-blur">
            {shown + 1} / {count}
          </div>
        </>
      )}
    </div>
  );
}