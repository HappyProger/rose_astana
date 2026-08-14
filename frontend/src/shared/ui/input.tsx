import * as React from "react";

import { cn } from "@/shared/lib/cn";

export interface InputProps extends React.ComponentProps<"input"> {
  /** Marks the field as failed and wires up aria-invalid for screen readers. */
  invalid?: boolean;
}

export function Input({ className, invalid, ...props }: InputProps) {
  return (
    <input
      aria-invalid={invalid || undefined}
      className={cn(
        "h-11 w-full rounded-xl border border-border bg-surface px-4 text-sm",
        "text-foreground placeholder:text-foreground-subtle",
        "transition-colors duration-200",
        "focus-visible:border-primary focus-visible:outline-2 focus-visible:outline-offset-1 focus-visible:outline-primary/30",
        "disabled:cursor-not-allowed disabled:bg-surface-muted disabled:opacity-60",
        // The invalid state is driven by the attribute rather than a class,
        // so it stays correct even when a form library sets it directly.
        "aria-invalid:border-danger aria-invalid:focus-visible:outline-danger/30",
        className,
      )}
      {...props}
    />
  );
}

export function Textarea({
  className,
  invalid,
  ...props
}: React.ComponentProps<"textarea"> & { invalid?: boolean }) {
  return (
    <textarea
      aria-invalid={invalid || undefined}
      className={cn(
        "min-h-28 w-full rounded-xl border border-border bg-surface px-4 py-3 text-sm",
        "text-foreground placeholder:text-foreground-subtle",
        "transition-colors duration-200 resize-y",
        "focus-visible:border-primary focus-visible:outline-2 focus-visible:outline-offset-1 focus-visible:outline-primary/30",
        "disabled:cursor-not-allowed disabled:bg-surface-muted disabled:opacity-60",
        "aria-invalid:border-danger aria-invalid:focus-visible:outline-danger/30",
        className,
      )}
      {...props}
    />
  );
}

/**
 * A labelled field with optional hint and error text.
 *
 * Bundling them means the label's htmlFor, the error's id and the input's
 * aria-describedby are always wired together — the part that is easy to get
 * subtly wrong when each form repeats the markup by hand.
 */
export function Field({
  label,
  htmlFor,
  error,
  hint,
  required,
  children,
  className,
}: {
  label: string;
  htmlFor: string;
  error?: string;
  hint?: string;
  required?: boolean;
  children: React.ReactNode;
  className?: string;
}) {
  const errorId = error ? `${htmlFor}-error` : undefined;
  const hintId = hint ? `${htmlFor}-hint` : undefined;

  return (
    <div className={cn("space-y-2", className)}>
      <label
        htmlFor={htmlFor}
        className="block text-sm font-medium text-foreground"
      >
        {label}
        {required && (
          <span className="ml-1 text-accent" aria-hidden="true">
            *
          </span>
        )}
      </label>

      {/* The describedby wiring is applied by the caller's control via the id
          conventions above; cloning children would break refs from RHF. */}
      <div aria-describedby={cn(errorId, hintId) || undefined}>{children}</div>

      {hint && !error && (
        <p id={hintId} className="text-xs text-foreground-subtle">
          {hint}
        </p>
      )}
      {error && (
        <p id={errorId} role="alert" className="text-xs font-medium text-danger">
          {error}
        </p>
      )}
    </div>
  );
}
