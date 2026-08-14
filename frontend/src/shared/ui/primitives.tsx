import * as React from "react";
import { cva, type VariantProps } from "class-variance-authority";

import { cn } from "@/shared/lib/cn";

/**
 * Small presentational primitives that are one element each.
 *
 * They live together rather than in eight one-export files: each is a handful
 * of lines with no state, and grouping them keeps imports short without
 * creating the kind of grab-bag module that accumulates unrelated logic.
 */

// --- card --------------------------------------------------------------------

export function Card({ className, ...props }: React.ComponentProps<"div">) {
  return (
    <div
      className={cn(
        "rounded-[var(--radius-card)] border border-border bg-surface",
        "shadow-[var(--shadow-soft)]",
        className,
      )}
      {...props}
    />
  );
}

export function CardBody({ className, ...props }: React.ComponentProps<"div">) {
  return <div className={cn("p-6", className)} {...props} />;
}

// --- badge -------------------------------------------------------------------

const badgeVariants = cva(
  "inline-flex items-center gap-1 rounded-[var(--radius-pill)] px-3 py-1 text-xs font-medium",
  {
    variants: {
      tone: {
        neutral: "bg-surface-muted text-foreground-muted",
        primary: "bg-primary-soft text-primary",
        accent: "bg-accent-soft text-accent",
        success: "bg-success-soft text-success",
        warning: "bg-warning-soft text-warning",
        danger: "bg-danger-soft text-danger",
        solid: "bg-foreground text-background",
      },
    },
    defaultVariants: { tone: "neutral" },
  },
);

export function Badge({
  className,
  tone,
  ...props
}: React.ComponentProps<"span"> & VariantProps<typeof badgeVariants>) {
  return <span className={cn(badgeVariants({ tone }), className)} {...props} />;
}

// --- skeleton ----------------------------------------------------------------

export function Skeleton({ className, ...props }: React.ComponentProps<"div">) {
  return (
    <div
      // aria-hidden because a screen reader announcing "loading" boxes is
      // noise; the surrounding region carries aria-busy instead.
      aria-hidden="true"
      className={cn("animate-pulse rounded-lg bg-surface-muted", className)}
      {...props}
    />
  );
}

// --- separator ---------------------------------------------------------------

export function Separator({
  className,
  orientation = "horizontal",
  ...props
}: React.ComponentProps<"div"> & { orientation?: "horizontal" | "vertical" }) {
  return (
    <div
      role="separator"
      aria-orientation={orientation}
      className={cn(
        "bg-border",
        orientation === "horizontal" ? "h-px w-full" : "h-full w-px",
        className,
      )}
      {...props}
    />
  );
}

// --- section heading ---------------------------------------------------------

export function SectionHeading({
  title,
  subtitle,
  align = "center",
  className,
}: {
  title: string;
  subtitle?: string;
  align?: "left" | "center";
  className?: string;
}) {
  return (
    <div
      className={cn(
        "max-w-2xl space-y-3",
        align === "center" && "mx-auto text-center",
        className,
      )}
    >
      <h2 className="text-3xl md:text-4xl text-balance-tight">{title}</h2>
      {subtitle && (
        <p className="text-base text-foreground-muted text-balance-tight">
          {subtitle}
        </p>
      )}
    </div>
  );
}

// --- empty state -------------------------------------------------------------

export function EmptyState({
  icon,
  title,
  description,
  action,
  className,
}: {
  icon?: React.ReactNode;
  title: string;
  description?: string;
  action?: React.ReactNode;
  className?: string;
}) {
  return (
    <div
      className={cn(
        "flex flex-col items-center justify-center gap-4 rounded-[var(--radius-card)]",
        "border border-dashed border-border bg-surface-muted/40 px-6 py-16 text-center",
        className,
      )}
    >
      {icon && <div className="text-foreground-subtle">{icon}</div>}
      <div className="space-y-1.5">
        <p className="font-display text-xl text-foreground">{title}</p>
        {description && (
          <p className="mx-auto max-w-sm text-sm text-foreground-muted">
            {description}
          </p>
        )}
      </div>
      {action}
    </div>
  );
}

// --- price -------------------------------------------------------------------

/**
 * A price with its optional struck-through original.
 *
 * The old price is marked up with <s> rather than a line-through class so it
 * is announced as removed content rather than read as the current price.
 */
export function Price({
  value,
  oldValue,
  format,
  size = "md",
  className,
}: {
  value: number;
  oldValue?: number | null;
  format: (amount: number) => string;
  size?: "sm" | "md" | "lg";
  className?: string;
}) {
  const sizes = {
    sm: "text-sm",
    md: "text-lg",
    lg: "text-2xl md:text-3xl",
  } as const;

  return (
    <span className={cn("inline-flex items-baseline gap-2", className)}>
      <span className={cn("font-medium text-foreground", sizes[size])}>
        {format(value)}
      </span>
      {oldValue != null && oldValue > value && (
        <s className="text-sm text-foreground-subtle">{format(oldValue)}</s>
      )}
    </span>
  );
}
