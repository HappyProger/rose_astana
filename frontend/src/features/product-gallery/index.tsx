"use client";

import Image from "next/image";
import { useState } from "react";

import type { ProductImage } from "@/shared/api/types";
import { cn } from "@/shared/lib/cn";

/**
 * Product image gallery.
 *
 * The main image is a real <Image> that swaps source rather than a carousel:
 * a florist's product has three or four photos, and a slider would add
 * gesture handling, autoplay decisions and accessibility work for no gain.
 */
export function ProductGallery({
  images,
  productName,
  label,
}: {
  images: ProductImage[];
  productName: string;
  label: string;
}) {
  const [activeIndex, setActiveIndex] = useState(0);

  if (images.length === 0) {
    return (
      <div className="flex aspect-[4/5] items-center justify-center rounded-[var(--radius-card)] bg-surface-muted text-sm text-foreground-subtle">
        {productName}
      </div>
    );
  }

  const active = images[activeIndex] ?? images[0];

  return (
    <div className="space-y-4">
      <div className="relative aspect-[4/5] overflow-hidden rounded-[var(--radius-card)] bg-surface-muted">
        <Image
          key={active.id}
          src={active.url}
          alt={active.alt || productName}
          fill
          // The product photo is the largest element on this page and is
          // above the fold, so it must not be lazy-loaded.
          priority
          sizes="(max-width: 1024px) 92vw, 45vw"
          className="object-cover"
        />
      </div>

      {images.length > 1 && (
        <ul
          aria-label={label}
          className="grid grid-cols-4 gap-3 sm:grid-cols-5"
        >
          {images.map((image, index) => (
            <li key={image.id}>
              <button
                type="button"
                onClick={() => setActiveIndex(index)}
                aria-current={index === activeIndex ? "true" : undefined}
                className={cn(
                  "relative block aspect-square w-full overflow-hidden rounded-xl border-2 transition-colors",
                  index === activeIndex
                    ? "border-primary"
                    : "border-transparent hover:border-border-strong",
                )}
              >
                <Image
                  src={image.url}
                  alt=""
                  fill
                  sizes="120px"
                  className="object-cover"
                />
                <span className="sr-only">
                  {image.alt || `${productName} ${index + 1}`}
                </span>
              </button>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
