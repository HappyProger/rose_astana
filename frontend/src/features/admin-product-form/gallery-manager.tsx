"use client";

import { useMutation, useQueryClient } from "@tanstack/react-query";
import { ArrowLeft, ArrowRight, ImagePlus, Loader2, Trash2 } from "lucide-react";
import Image from "next/image";
import { useTranslations } from "next-intl";
import { useRef, useState } from "react";
import { toast } from "sonner";

import { adminApi, uploadFile } from "@/shared/api/admin-client";
import { ApiError } from "@/shared/api/client";
import type { AdminProductDetail, AdminProductImage } from "@/shared/api/types";
import { Button } from "@/shared/ui/button";
import { Badge, Card, CardBody } from "@/shared/ui/primitives";

const MAX_BYTES = 5 * 1024 * 1024;

/**
 * The product gallery.
 *
 * Images are a sub-resource with their own endpoints, so this panel talks to
 * the API directly instead of being part of the product form's payload —
 * uploading a photo should not require saving the whole form, and losing an
 * upload because a price field was invalid would be maddening.
 *
 * Order matters: the first image is what the catalog card and the OpenGraph
 * preview use, which is why reordering is offered rather than left to upload
 * order.
 */
export function ProductGalleryManager({
  product,
}: {
  product: AdminProductDetail;
}) {
  const queryClient = useQueryClient();
  const t = useTranslations("admin.productGallery");
  const inputRef = useRef<HTMLInputElement>(null);
  const [images, setImages] = useState<AdminProductImage[]>(product.images);

  const invalidate = () => {
    void queryClient.invalidateQueries({
      queryKey: ["admin", "product", product.id],
    });
    void queryClient.invalidateQueries({ queryKey: ["admin", "products"] });
  };

  const add = useMutation({
    mutationFn: async (file: File) => {
      const uploaded = await uploadFile(file, "products");

      return adminApi.post<AdminProductImage>(
        `/admin/products/${product.id}/images`,
        {
          body: {
            path: uploaded.path,
            alt_ru: product.name_ru,
            alt_kk: product.name_kk,
            sort_order: images.length,
          },
        },
      );
    },
    onSuccess: (image) => {
      setImages((current) => [...current, image]);
      invalidate();
      toast.success(t("added"));
    },
    onError: (error) =>
      toast.error(
        error instanceof ApiError ? error.message : t("uploadFailed"),
      ),
  });

  const remove = useMutation({
    mutationFn: (imageId: string) =>
      adminApi.delete(`/admin/products/${product.id}/images/${imageId}`),
    onSuccess: (_result, imageId) => {
      setImages((current) => current.filter((image) => image.id !== imageId));
      invalidate();
    },
    onError: () => toast.error(t("removeFailed")),
  });

  const reorder = useMutation({
    mutationFn: (ids: string[]) =>
      adminApi.put(`/admin/products/${product.id}/images/order`, {
        body: { image_ids: ids },
      }),
    onSuccess: invalidate,
    onError: () => {
      // The optimistic move already happened, so the local order is now a lie;
      // resetting to the server's copy is the honest recovery.
      setImages(product.images);
      toast.error(t("reorderFailed"));
    },
  });

  function move(index: number, direction: -1 | 1) {
    const target = index + direction;
    if (target < 0 || target >= images.length) return;

    const next = [...images];
    [next[index], next[target]] = [next[target], next[index]];

    setImages(next);
    reorder.mutate(next.map((image) => image.id));
  }

  function accept(file: File | undefined) {
    if (!file) return;
    if (file.size > MAX_BYTES) {
      toast.error(t("tooLarge"));
      return;
    }
    add.mutate(file);
  }

  return (
    <Card>
      <CardBody className="space-y-4">
        <div className="flex items-center justify-between">
          <h2 className="font-display text-xl">{t("title")}</h2>
          <Button
            variant="subtle"
            size="sm"
            disabled={add.isPending}
            onClick={() => inputRef.current?.click()}
          >
            {add.isPending ? (
              <Loader2 className="animate-spin" aria-hidden="true" />
            ) : (
              <ImagePlus aria-hidden="true" />
            )}
            {t("add")}
          </Button>
        </div>

        {images.length === 0 ? (
          <p className="rounded-xl border border-dashed border-border bg-surface-muted/40 px-4 py-8 text-center text-sm text-foreground-subtle">
            {t("empty")}
          </p>
        ) : (
          <ul className="grid grid-cols-2 gap-3 sm:grid-cols-4">
            {images.map((image, index) => (
              <li key={image.id} className="group relative">
                <div className="relative aspect-square overflow-hidden rounded-xl bg-surface-muted">
                  <Image
                    src={image.url}
                    alt={image.alt_ru}
                    fill
                    sizes="160px"
                    className="object-cover"
                  />

                  {index === 0 && (
                    <Badge tone="primary" className="absolute left-2 top-2">
                      {t("main")}
                    </Badge>
                  )}
                </div>

                <div className="mt-2 flex items-center justify-between gap-1">
                  <div className="flex gap-0.5">
                    <button
                      type="button"
                      onClick={() => move(index, -1)}
                      disabled={index === 0 || reorder.isPending}
                      aria-label={t("moveLeft")}
                      className="rounded-full p-1.5 text-foreground-subtle hover:bg-surface-muted hover:text-primary disabled:opacity-30"
                    >
                      <ArrowLeft className="size-3.5" aria-hidden="true" />
                    </button>
                    <button
                      type="button"
                      onClick={() => move(index, 1)}
                      disabled={index === images.length - 1 || reorder.isPending}
                      aria-label={t("moveRight")}
                      className="rounded-full p-1.5 text-foreground-subtle hover:bg-surface-muted hover:text-primary disabled:opacity-30"
                    >
                      <ArrowRight className="size-3.5" aria-hidden="true" />
                    </button>
                  </div>

                  <button
                    type="button"
                    onClick={() => remove.mutate(image.id)}
                    disabled={remove.isPending}
                    aria-label={t("removePhoto")}
                    className="rounded-full p-1.5 text-foreground-subtle hover:bg-danger-soft hover:text-danger disabled:opacity-40"
                  >
                    <Trash2 className="size-3.5" aria-hidden="true" />
                  </button>
                </div>
              </li>
            ))}
          </ul>
        )}

        <input
          ref={inputRef}
          type="file"
          accept="image/jpeg,image/png,image/webp,image/avif"
          className="sr-only"
          onChange={(event) => {
            accept(event.target.files?.[0]);
            event.target.value = "";
          }}
        />
      </CardBody>
    </Card>
  );
}
