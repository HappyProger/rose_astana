"use client";

import { Check } from "lucide-react";
import { useTranslations } from "next-intl";

import { cn } from "@/shared/lib/cn";
import { Input } from "@/shared/ui/input";

/** Six-digit hex is what the API stores and what a native picker returns. */
export const HEX_COLOR = /^#[0-9a-fA-F]{6}$/;

/**
 * Ready-made swatches, in the order a florist thinks about colour: the reds
 * and pinks that most of the catalogue is, then the neutrals, then the rest.
 * Picking one is a single click, which is what this control is for — the hex
 * field beside it is the escape hatch, not the main road.
 */
const PRESETS = [
  "#C0392B",
  "#E74C3C",
  "#E8B4B8",
  "#F2C9D1",
  "#F5F0E8",
  "#FFFFFF",
  "#F4D03F",
  "#E8A33D",
  "#8E5FA8",
  "#B7A7D9",
  "#8E9BC4",
  "#7D9471",
];

/**
 * Colour control: a swatch that opens the browser's picker, a row of presets
 * and the hex value.
 *
 * The swatch is the native input itself rather than a div with the input
 * hidden behind it — an overlay painted on top of a colour input swallows the
 * click, and the field then only accepts a typed hex code.
 */
export function ColorInput({
  id,
  value,
  onChange,
  onBlur,
  name,
  inputRef,
}: {
  id: string;
  value: string;
  onChange: (value: string) => void;
  onBlur?: () => void;
  name?: string;
  inputRef?: React.Ref<HTMLInputElement>;
}) {
  const t = useTranslations("admin.common");
  const valid = HEX_COLOR.test(value);

  return (
    <div className="space-y-2.5">
      <div className="flex gap-2">
        <input
          type="color"
          value={valid ? value : "#FFFFFF"}
          onChange={(event) => onChange(event.target.value.toUpperCase())}
          aria-label={t("chooseColor")}
          // A colour input draws its own swatch; appearance-none plus a
          // transparent background lets the border and radius here be the
          // ones the rest of the form uses.
          className="size-11 shrink-0 cursor-pointer appearance-none rounded-xl border border-border bg-transparent p-1"
        />

        <Input
          id={id}
          name={name}
          ref={inputRef}
          value={value}
          onChange={(event) => onChange(event.target.value)}
          onBlur={onBlur}
          placeholder="#C0392B"
          className="flex-1 font-mono uppercase"
          invalid={value !== "" && !valid}
        />
      </div>

      <div className="flex flex-wrap gap-1.5">
        {PRESETS.map((preset) => {
          const selected = value.toUpperCase() === preset;
          return (
            <button
              key={preset}
              type="button"
              onClick={() => onChange(preset)}
              aria-label={preset}
              aria-pressed={selected}
              title={preset}
              className={cn(
                "flex size-7 items-center justify-center rounded-lg border transition-transform",
                "hover:scale-110 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary/40",
                selected ? "border-foreground" : "border-border",
              )}
              style={{ backgroundColor: preset }}
            >
              {selected && (
                // Dark tick on light swatches, light on dark ones, so the
                // selected preset is visible on both ends of the row.
                <Check
                  className={cn(
                    "size-4",
                    preset === "#FFFFFF" || preset === "#F5F0E8"
                      ? "text-foreground"
                      : "text-white",
                  )}
                  aria-hidden="true"
                />
              )}
            </button>
          );
        })}
      </div>
    </div>
  );
}
