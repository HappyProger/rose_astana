"use client";

import { AlertTriangle, Loader2, Trash2 } from "lucide-react";
import { useState, type ReactNode } from "react";
import { useTranslations } from "next-intl";

import { ApiError } from "@/shared/api/client";
import { cn } from "@/shared/lib/cn";
import { Button } from "@/shared/ui/button";
import { Card, CardBody, Skeleton } from "@/shared/ui/primitives";

type LocaleTag = "ru" | "kk";

/** Formats tenge for the panel. */
export const money = (amount: number, locale: LocaleTag = "ru") =>
  new Intl.NumberFormat(locale === "kk" ? "kk-KZ" : "ru-KZ", {
    style: "currency",
    currency: "KZT",
    maximumFractionDigits: 0,
  }).format(amount);

export const dateTime = (value: string, locale: LocaleTag = "ru") =>
  new Intl.DateTimeFormat(locale === "kk" ? "kk-KZ" : "ru-RU", {
    day: "2-digit",
    month: "2-digit",
    year: "numeric",
    hour: "2-digit",
    minute: "2-digit",
    timeZone: "Asia/Almaty",
  }).format(new Date(value));

export const dateOnly = (value: string, locale: LocaleTag = "ru") =>
  new Intl.DateTimeFormat(locale === "kk" ? "kk-KZ" : "ru-RU", {
    day: "2-digit",
    month: "2-digit",
    year: "numeric",
    timeZone: "Asia/Almaty",
  }).format(new Date(value));

export function PageHeader({
  title,
  description,
  action,
}: {
  title: string;
  description?: string;
  action?: ReactNode;
}) {
  return (
    <div className="mb-8 flex flex-wrap items-start justify-between gap-4">
      <div>
        <h1 className="font-display text-3xl">{title}</h1>
        {description && (
          <p className="mt-1.5 text-sm text-foreground-muted">{description}</p>
        )}
      </div>
      {action}
    </div>
  );
}

/**
 * Table shell.
 *
 * The horizontal scroll lives on this wrapper rather than the page, so a wide
 * table scrolls inside its own box instead of making the whole layout slide
 * sideways on a laptop.
 */
export function TableShell({ children }: { children: ReactNode }) {
  return (
    <Card className="overflow-hidden">
      <div className="overflow-x-auto">
        <table className="w-full min-w-[44rem] border-collapse text-sm">
          {children}
        </table>
      </div>
    </Card>
  );
}

export function Th({
  children,
  className,
}: {
  children?: ReactNode;
  className?: string;
}) {
  return (
    <th
      scope="col"
      className={cn(
        "border-b border-border px-4 py-3 text-left text-xs font-semibold uppercase tracking-[0.08em] text-foreground-subtle",
        className,
      )}
    >
      {children}
    </th>
  );
}

export function Td({
  children,
  className,
}: {
  children?: ReactNode;
  className?: string;
}) {
  return (
    <td className={cn("border-b border-border px-4 py-3 align-middle", className)}>
      {children}
    </td>
  );
}

export function StatCard({
  label,
  value,
  hint,
  tone = "neutral",
}: {
  label: string;
  value: string | number;
  hint?: string;
  tone?: "neutral" | "primary" | "accent" | "warning";
}) {
  const tones = {
    neutral: "",
    primary: "text-primary",
    accent: "text-accent",
    warning: "text-warning",
  } as const;

  return (
    <Card>
      <CardBody className="space-y-1.5 p-5">
        <p className="text-xs uppercase tracking-[0.1em] text-foreground-subtle">
          {label}
        </p>
        <p className={cn("font-display text-3xl", tones[tone])}>{value}</p>
        {hint && <p className="text-xs text-foreground-subtle">{hint}</p>}
      </CardBody>
    </Card>
  );
}

/** Placeholder rows that keep the table's height stable while loading. */
export function TableSkeleton({ rows = 5, cols = 4 }: { rows?: number; cols?: number }) {
  return (
    <tbody>
      {Array.from({ length: rows }, (_, rowIndex) => (
        <tr key={rowIndex}>
          {Array.from({ length: cols }, (_, colIndex) => (
            <Td key={colIndex}>
              <Skeleton className="h-4 w-full" />
            </Td>
          ))}
        </tr>
      ))}
    </tbody>
  );
}

export function ErrorNotice({ error }: { error: unknown }) {
  const t = useTranslations("admin.common");
  // A 403 and a dead database need different responses from the reader, so the
  // message says which happened instead of a single "something went wrong".
  const message =
    error instanceof ApiError
      ? error.message
      : t("loadError");

  return (
    <Card className="border-danger/30 bg-danger-soft/40">
      <CardBody className="flex items-start gap-3">
        <AlertTriangle className="mt-0.5 size-5 shrink-0 text-danger" aria-hidden="true" />
        <div>
          <p className="font-medium text-danger">{t("errorTitle")}</p>
          <p className="mt-1 text-sm text-foreground-muted">{message}</p>
        </div>
      </CardBody>
    </Card>
  );
}

/**
 * Delete button with an inline confirmation step.
 *
 * Deleting a product or an order is not undoable, so it takes two deliberate
 * clicks. The confirmation replaces the button in place rather than opening a
 * dialog: it keeps the row context visible, so it is obvious *what* is about
 * to be deleted.
 */
export function ConfirmDelete({
  onConfirm,
  pending,
  label,
  confirmLabel,
}: {
  onConfirm: () => void;
  pending?: boolean;
  label?: string;
  confirmLabel?: string;
}) {
  const t = useTranslations("admin.common");
  const ariaLabel = label ?? t("delete");
  const confirm = confirmLabel ?? t("confirmDelete");
  const [armed, setArmed] = useState(false);

  if (!armed) {
    return (
      <Button
        variant="ghost"
        size="sm"
        onClick={() => setArmed(true)}
        aria-label={ariaLabel}
        className="text-foreground-subtle hover:bg-danger-soft hover:text-danger"
      >
        <Trash2 aria-hidden="true" />
      </Button>
    );
  }

  return (
    <span className="inline-flex items-center gap-1">
      <Button
        variant="danger"
        size="sm"
        disabled={pending}
        onClick={() => {
          setArmed(false);
          onConfirm();
        }}
      >
        {pending && <Loader2 className="animate-spin" aria-hidden="true" />}
        {confirm}
      </Button>
      <Button variant="ghost" size="sm" onClick={() => setArmed(false)}>
        {t("cancel")}
      </Button>
    </span>
  );
}
