"use client";

import { useState } from "react";
import { useTranslations } from "next-intl";

import { useAdminLocale } from "@/features/admin-locale/admin-locale-provider";
import type { RevenuePoint } from "@/shared/api/types";
import { money } from "@/shared/ui/admin";

/**
 * Daily revenue.
 *
 * One series, drawn as bars: a day's takings is a discrete quantity, and bars
 * say that where a line would imply money flowing continuously between
 * midnights.
 *
 * Order count deliberately does not get a second y-axis. Two scales on one
 * plot let the author choose where the lines cross, which is the single most
 * misleading thing a chart can do — the count lives in the tooltip instead,
 * where it is exact and cannot be visually compared against a different unit.
 *
 * Drawn as inline SVG rather than with a charting library: one bar chart does
 * not justify a dependency, and this way the marks follow the design tokens
 * exactly.
 */

const VIEW_W = 800;
const VIEW_H = 240;
const PAD = { top: 16, right: 8, bottom: 28, left: 56 };

const PLOT_W = VIEW_W - PAD.left - PAD.right;
const PLOT_H = VIEW_H - PAD.top - PAD.bottom;

/** A 2px gap keeps adjacent bars from reading as one solid block. */
const BAR_GAP = 2;
const CORNER = 4;

export function RevenueChart({ points }: { points: RevenuePoint[] }) {
  const { locale } = useAdminLocale();
  const t = useTranslations("admin.chart");
  const [hovered, setHovered] = useState<number | null>(null);

  if (points.length === 0) {
    return (
      <div className="flex h-60 items-center justify-center text-sm text-foreground-subtle">
        {t("noData")}
      </div>
    );
  }

  const maxRevenue = Math.max(...points.map((p) => p.revenue), 1);
  const ticks = axisTicks(maxRevenue);
  // The axis is scaled to the top tick, not to the tallest bar, so the highest
  // bar does not touch the ceiling and the gridlines land on round numbers.
  const scaleMax = ticks[ticks.length - 1];

  const slot = PLOT_W / points.length;
  const barWidth = Math.max(slot - BAR_GAP, 1);

  const totalRevenue = points.reduce((sum, p) => sum + p.revenue, 0);
  const totalOrders = points.reduce((sum, p) => sum + p.orders, 0);

  return (
    <figure className="m-0">
      <div className="relative">
        <svg
          viewBox={`0 0 ${VIEW_W} ${VIEW_H}`}
          className="w-full"
          role="img"
          aria-label={t("ariaLabel", {
            revenue: money(totalRevenue, locale),
            days: points.length,
            orders: totalOrders,
          })}
        >
          {/* Gridlines sit behind the data and stay recessive — they are a
              reading aid, not content. */}
          {ticks.map((tick) => {
            const y = PAD.top + PLOT_H - (tick / scaleMax) * PLOT_H;
            return (
              <g key={tick}>
                <line
                  x1={PAD.left}
                  x2={VIEW_W - PAD.right}
                  y1={y}
                  y2={y}
                  className="stroke-border"
                  strokeWidth={1}
                />
                <text
                  x={PAD.left - 10}
                  y={y}
                  textAnchor="end"
                  dominantBaseline="middle"
                  className="fill-[var(--color-foreground-subtle)] text-[11px]"
                >
                  {compact(tick, t("million"), t("thousand"))}
                </text>
              </g>
            );
          })}

          {points.map((point, index) => {
            const height = (point.revenue / scaleMax) * PLOT_H;
            const x = PAD.left + index * slot + BAR_GAP / 2;
            const y = PAD.top + PLOT_H - height;
            const active = hovered === index;

            return (
              <g key={point.day}>
                <path
                  d={roundedTopBar(x, y, barWidth, height, CORNER)}
                  className={
                    active
                      ? "fill-[var(--color-primary-hover)]"
                      : "fill-[var(--color-primary)]"
                  }
                />

                {/* A full-height transparent target: a 3px-tall bar for a slow
                    day would otherwise be almost impossible to hover. */}
                <rect
                  x={PAD.left + index * slot}
                  y={PAD.top}
                  width={slot}
                  height={PLOT_H}
                  fill="transparent"
                  onMouseEnter={() => setHovered(index)}
                  onMouseLeave={() => setHovered(null)}
                />
              </g>
            );
          })}

          {/* Baseline last, so it sits over the foot of every bar. */}
          <line
            x1={PAD.left}
            x2={VIEW_W - PAD.right}
            y1={PAD.top + PLOT_H}
            y2={PAD.top + PLOT_H}
            className="stroke-border-strong"
            strokeWidth={1}
          />

          {points.map((point, index) => {
            // Roughly six labels regardless of range, so 7 days and 365 days
            // both stay legible.
            const step = Math.ceil(points.length / 6);
            if (index % step !== 0) return null;

            return (
              <text
                key={point.day}
                x={PAD.left + index * slot + slot / 2}
                y={VIEW_H - 8}
                textAnchor="middle"
                className="fill-[var(--color-foreground-subtle)] text-[11px]"
              >
                {shortDate(point.day)}
              </text>
            );
          })}
        </svg>

        {hovered !== null && (
          <div
            className="pointer-events-none absolute -translate-x-1/2 -translate-y-full rounded-lg border border-border bg-surface px-3 py-2 text-xs shadow-[var(--shadow-lifted)]"
            style={{
              left: `${((PAD.left + hovered * slot + slot / 2) / VIEW_W) * 100}%`,
              top: `${((PAD.top + PLOT_H - (points[hovered].revenue / scaleMax) * PLOT_H) / VIEW_H) * 100}%`,
            }}
          >
            <p className="font-medium">{fullDate(points[hovered].day, locale)}</p>
            <p className="mt-0.5 text-foreground-muted">
              {money(points[hovered].revenue, locale)}
            </p>
            <p className="text-foreground-subtle">
              {t("ordersCount", { count: points[hovered].orders })}
            </p>
          </div>
        )}
      </div>

      {/* Every value in text form. A chart that cannot be read another way is
          unusable for anyone who cannot see it, and awkward for anyone who
          wants to copy a number out. */}
      <details className="mt-4">
        <summary className="cursor-pointer text-xs text-foreground-subtle hover:text-foreground">
          {t("showTable")}
        </summary>
        <div className="mt-3 max-h-64 overflow-y-auto">
          <table className="w-full text-sm">
            <thead className="sticky top-0 bg-surface">
              <tr>
                <th scope="col" className="py-1.5 text-left text-xs font-semibold uppercase tracking-[0.08em] text-foreground-subtle">
                  {t("date")}
                </th>
                <th scope="col" className="py-1.5 text-right text-xs font-semibold uppercase tracking-[0.08em] text-foreground-subtle">
                  {t("orders")}
                </th>
                <th scope="col" className="py-1.5 text-right text-xs font-semibold uppercase tracking-[0.08em] text-foreground-subtle">
                  {t("revenue")}
                </th>
              </tr>
            </thead>
            <tbody>
              {points.map((point) => (
                <tr key={point.day} className="border-t border-border">
                  <td className="py-1.5">{fullDate(point.day, locale)}</td>
                  <td className="py-1.5 text-right tabular-nums">{point.orders}</td>
                  <td className="py-1.5 text-right tabular-nums">
                    {money(point.revenue, locale)}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </details>
    </figure>
  );
}

/**
 * A bar with only its top corners rounded.
 *
 * A plain rect with rx would round the foot too, lifting the bar off the
 * baseline and making short bars look like floating pills.
 */
function roundedTopBar(
  x: number,
  y: number,
  width: number,
  height: number,
  radius: number,
): string {
  if (height <= 0) return "";
  const r = Math.min(radius, width / 2, height);

  return [
    `M ${x} ${y + height}`,
    `L ${x} ${y + r}`,
    `Q ${x} ${y} ${x + r} ${y}`,
    `L ${x + width - r} ${y}`,
    `Q ${x + width} ${y} ${x + width} ${y + r}`,
    `L ${x + width} ${y + height}`,
    "Z",
  ].join(" ");
}

/** Gridline values at a round step above the data's maximum. */
function axisTicks(max: number): number[] {
  const rough = max / 3;
  const magnitude = 10 ** Math.floor(Math.log10(rough));
  const step = [1, 2, 2.5, 5, 10].find((m) => m * magnitude >= rough)! * magnitude;

  const ticks: number[] = [];
  for (let value = 0; value <= max + step; value += step) {
    ticks.push(value);
  }
  return ticks;
}

/** 120000 → "120 тыс" — axis labels must not out-shout the data. */
function compact(value: number, million: string, thousand: string): string {
  if (value === 0) return "0";
  if (value >= 1_000_000)
    return `${(value / 1_000_000).toFixed(1)} ${million}`;
  if (value >= 1_000) return `${Math.round(value / 1_000)} ${thousand}`;
  return String(value);
}

function shortDate(day: string): string {
  const [, month, date] = day.split("-");
  return `${date}.${month}`;
}

function fullDate(day: string, locale: "ru" | "kk"): string {
  return new Intl.DateTimeFormat(locale === "kk" ? "kk-KZ" : "ru-RU", {
    day: "2-digit",
    month: "long",
    timeZone: "Asia/Almaty",
  }).format(new Date(day));
}
