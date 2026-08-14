"use client";

import { useMutation } from "@tanstack/react-query";
import { ImagePlus, Loader2, X } from "lucide-react";
import Image from "next/image";
import { useTranslations } from "next-intl";
import { useRef, useState } from "react";
import { toast } from "sonner";

import { uploadFile } from "@/shared/api/admin-client";
import { ApiError } from "@/shared/api/client";
import { cn } from "@/shared/lib/cn";

type Folder =
  | "products"
  | "categories"
  | "hero"
  | "avatars"
  | "flowers"
  | "wrappings";

/** Mirrors the API's own limit, so an oversized file is rejected before it is
 *  uploaded rather than after a slow round trip. */
const MAX_BYTES = 5 * 1024 * 1024;
const ACCEPT = "image/jpeg,image/png,image/webp,image/avif";

/**
 * Uploads one image and reports back its stored path.
 *
 * The path — not a URL — is what every form field stores: it is what the API
 * expects, and it survives a move to a CDN or a different bucket, which an
 * absolute URL baked into a row would not.
 */
export function ImagePicker({
  value,
  previewUrl,
  folder,
  onChange,
  label,
}: {
  /** Stored path, e.g. "products/2026/08/<uuid>.webp". */
  value: string | null | undefined;
  /** Absolute URL for the current value, when the API already gave us one. */
  previewUrl?: string | null;
  folder: Folder;
  onChange: (path: string | null, url: string | null) => void;
  label?: string;
}) {
  const t = useTranslations("admin.imagePicker");
  const inputRef = useRef<HTMLInputElement>(null);
  const [dragging, setDragging] = useState(false);
  const [localPreview, setLocalPreview] = useState<string | null>(null);

  const upload = useMutation({
    mutationFn: (file: File) => uploadFile(file, folder),
    onSuccess: (uploaded) => onChange(uploaded.path, uploaded.url),
    onError: (error) => {
      setLocalPreview(null);
      toast.error(
        error instanceof ApiError ? error.message : t("uploadFailed"),
      );
    },
  });

  function accept(file: File | undefined) {
    if (!file) return;

    if (file.size > MAX_BYTES) {
      toast.error(t("tooLarge"));
      return;
    }

    // Shows the picked file straight away; a 3 MB upload over a slow
    // connection would otherwise look like nothing happened.
    setLocalPreview(URL.createObjectURL(file));
    upload.mutate(file);
  }

  const preview = localPreview ?? previewUrl ?? null;

  return (
    <div>
      <p className="mb-2 text-sm font-medium">{label ?? t("label")}</p>

      <div
        onDragOver={(event) => {
          event.preventDefault();
          setDragging(true);
        }}
        onDragLeave={() => setDragging(false)}
        onDrop={(event) => {
          event.preventDefault();
          setDragging(false);
          accept(event.dataTransfer.files[0]);
        }}
        className={cn(
          "relative flex aspect-[4/3] w-full max-w-xs items-center justify-center overflow-hidden",
          "rounded-[var(--radius-card)] border-2 border-dashed transition-colors",
          dragging
            ? "border-primary bg-primary-soft"
            : "border-border bg-surface-muted/40",
        )}
      >
        {preview ? (
          <>
            {/* A blob: URL cannot go through next/image, and a plain img is
                correct for a transient local preview anyway. */}
            {localPreview ? (
              // eslint-disable-next-line @next/next/no-img-element
              <img
                src={localPreview}
                alt=""
                className="h-full w-full object-cover"
              />
            ) : (
              <Image
                src={preview}
                alt=""
                fill
                sizes="320px"
                className="object-cover"
              />
            )}

            <button
              type="button"
              onClick={() => {
                setLocalPreview(null);
                onChange(null, null);
              }}
              aria-label={t("remove")}
              className="absolute right-2 top-2 inline-flex size-8 items-center justify-center rounded-full bg-foreground/70 text-background transition-colors hover:bg-danger"
            >
              <X className="size-4" aria-hidden="true" />
            </button>
          </>
        ) : (
          <button
            type="button"
            onClick={() => inputRef.current?.click()}
            className="flex flex-col items-center gap-2 p-6 text-center text-sm text-foreground-subtle transition-colors hover:text-primary"
          >
            <ImagePlus className="size-7" aria-hidden="true" />
            {t("dropzone")}
            <span className="text-xs">{t("maxSize")}</span>
          </button>
        )}

        {upload.isPending && (
          <div className="absolute inset-0 flex items-center justify-center bg-surface/70">
            <Loader2 className="size-6 animate-spin text-primary" aria-hidden="true" />
          </div>
        )}
      </div>

      <input
        ref={inputRef}
        type="file"
        accept={ACCEPT}
        className="sr-only"
        onChange={(event) => {
          accept(event.target.files?.[0]);
          // Reset so re-picking the same file after a failure still fires
          // a change event.
          event.target.value = "";
        }}
      />

      {value && (
        <p className="mt-2 truncate text-xs text-foreground-subtle">{value}</p>
      )}
    </div>
  );
}
