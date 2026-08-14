import * as React from "react";
import { Slot } from "@radix-ui/react-slot";
import { cva, type VariantProps } from "class-variance-authority";

import { cn } from "@/shared/lib/cn";

const buttonVariants = cva(
  // Shared behaviour: the focus ring, the disabled state, and the icon sizing
  // live here so no variant can accidentally drop them.
  [
    "inline-flex items-center justify-center gap-2 whitespace-nowrap",
    "font-medium transition-all duration-200 ease-[var(--ease-out-soft)]",
    "focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary",
    "disabled:pointer-events-none disabled:opacity-50",
    "[&_svg]:pointer-events-none [&_svg]:shrink-0 [&_svg]:size-[1.125em]",
    "cursor-pointer select-none",
  ],
  {
    variants: {
      variant: {
        primary:
          "bg-primary text-primary-foreground hover:bg-primary-hover shadow-[var(--shadow-soft)] hover:shadow-[var(--shadow-lifted)]",
        accent:
          "bg-accent text-accent-foreground hover:bg-accent-hover shadow-[var(--shadow-soft)]",
        outline:
          "border border-border-strong bg-transparent text-foreground hover:bg-surface-muted",
        ghost: "bg-transparent text-foreground hover:bg-surface-muted",
        subtle:
          "bg-surface-muted text-foreground hover:bg-primary-soft hover:text-primary",
        danger: "bg-danger text-white hover:opacity-90",
        link: "bg-transparent text-primary underline-offset-4 hover:underline p-0 h-auto",
      },
      size: {
        sm: "h-9 rounded-[var(--radius-pill)] px-4 text-sm",
        md: "h-11 rounded-[var(--radius-pill)] px-6 text-sm",
        lg: "h-13 rounded-[var(--radius-pill)] px-8 text-base",
        icon: "size-11 rounded-full",
      },
      block: {
        true: "w-full",
      },
    },
    defaultVariants: {
      variant: "primary",
      size: "md",
    },
  },
);

export interface ButtonProps
  extends React.ComponentProps<"button">,
    VariantProps<typeof buttonVariants> {
  /**
   * Render as the child element instead of a <button>. Used to make a Link
   * look like a button without nesting an anchor inside a button, which is
   * invalid HTML and breaks keyboard activation.
   */
  asChild?: boolean;
}

export function Button({
  className,
  variant,
  size,
  block,
  asChild = false,
  type,
  ...props
}: ButtonProps) {
  const Component = asChild ? Slot : "button";

  return (
    <Component
      // A button inside a form defaults to type="submit", which silently
      // submits when someone meant it as a plain control.
      type={asChild ? undefined : (type ?? "button")}
      className={cn(buttonVariants({ variant, size, block }), className)}
      {...props}
    />
  );
}

export { buttonVariants };
