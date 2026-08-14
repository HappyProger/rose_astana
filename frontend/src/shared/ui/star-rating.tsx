import { Star } from "lucide-react";

import { cn } from "@/shared/lib/cn";

/**
 * A five-star rating.
 *
 * Rendered as an image with an aria-label rather than five separate icons, so
 * a screen reader announces "4.5 out of 5" once instead of reading five
 * unlabelled stars.
 */
export function StarRating({
  value,
  size = "md",
  showValue = false,
  className,
}: {
  value: number;
  size?: "sm" | "md";
  showValue?: boolean;
  className?: string;
}) {
  const rounded = Math.round(value * 2) / 2;
  const iconSize = size === "sm" ? "size-3.5" : "size-4";

  return (
    <span
      role="img"
      aria-label={`${value.toFixed(1)} / 5`}
      className={cn("inline-flex items-center gap-1", className)}
    >
      {[1, 2, 3, 4, 5].map((position) => {
        const filled = rounded >= position;
        // A half star is drawn as a filled icon clipped to half its width,
        // which avoids needing a second icon asset.
        const half = !filled && rounded >= position - 0.5;

        return (
          <span key={position} className="relative inline-flex">
            <Star
              className={cn(iconSize, "text-border-strong")}
              aria-hidden="true"
            />
            {(filled || half) && (
              <span
                className="absolute inset-0 overflow-hidden"
                style={half ? { width: "50%" } : undefined}
                aria-hidden="true"
              >
                <Star
                  className={cn(iconSize, "fill-accent text-accent")}
                  aria-hidden="true"
                />
              </span>
            )}
          </span>
        );
      })}

      {showValue && (
        <span className="ml-1 text-sm text-foreground-muted">
          {value.toFixed(1)}
        </span>
      )}
    </span>
  );
}
