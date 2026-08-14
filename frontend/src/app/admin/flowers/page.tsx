"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Loader2, Pencil, Plus, X } from "lucide-react";
import Image from "next/image";
import { useTranslations } from "next-intl";
import { useMemo, useState } from "react";
import { Controller, useForm } from "react-hook-form";
import { toast } from "sonner";
import { z } from "zod";

import { ImagePicker } from "@/features/admin-upload/image-picker";
import { adminApi } from "@/shared/api/admin-client";
import { ApiError } from "@/shared/api/client";
import type { AdminFlower } from "@/shared/api/types";
import {
  ConfirmDelete,
  ErrorNotice,
  money,
  PageHeader,
  TableShell,
  TableSkeleton,
  Td,
  Th,
} from "@/shared/ui/admin";
import { Button } from "@/shared/ui/button";
import { ColorInput, HEX_COLOR } from "@/shared/ui/color-input";
import { Field, Input } from "@/shared/ui/input";
import { Badge, Card, CardBody } from "@/shared/ui/primitives";

import { useAdminLocale } from "@/features/admin-locale/admin-locale-provider";

function buildSchema(v: (key: string) => string) {
  return z
    .object({
      slug: z
        .string()
        .trim()
        .min(1, v("required"))
        .max(120)
        .regex(/^[a-z0-9]+(?:-[a-z0-9]+)*$/, v("slugLast")),
      name_ru: z.string().trim().min(1, v("required")).max(160),
      name_kk: z.string().trim().min(1, v("required")).max(160),
      price: z.coerce.number().int().positive(v("positive")),
      stock_quantity: z.coerce.number().int().min(0, v("notNegative")),
      color_hex: z
        .string()
        .trim()
        .min(1, v("required"))
        .regex(HEX_COLOR, v("colorFormat")),
      min_per_bouquet: z.coerce.number().int().min(1).max(201),
      max_per_bouquet: z.coerce.number().int().min(1).max(201),
      is_active: z.boolean(),
      sort_order: z.coerce.number().int().min(0).max(10000),
    })
    .superRefine((values, ctx) => {
      // The API enforces the same invariant and reports it on this field; being
      // explicit here saves the round trip.
      if (values.max_per_bouquet < values.min_per_bouquet) {
        ctx.addIssue({
          code: "custom",
          path: ["max_per_bouquet"],
          message: v("minMaxLimit"),
        });
      }
    });
}

type FormValues = z.input<ReturnType<typeof buildSchema>>;

const EMPTY: FormValues = {
  slug: "",
  name_ru: "",
  name_kk: "",
  price: 0,
  stock_quantity: 0,
  color_hex: "",
  min_per_bouquet: 1,
  max_per_bouquet: 101,
  is_active: true,
  sort_order: 0,
};

export default function FlowersPage() {
  const queryClient = useQueryClient();
  const t = useTranslations("admin.flowers");
  const common = useTranslations("admin.common");
  const validation = useTranslations("admin.validation");
  const { locale } = useAdminLocale();
  const [editing, setEditing] = useState<AdminFlower | null>(null);
  const [creating, setCreating] = useState(false);
  const [imagePath, setImagePath] = useState<string | null>(null);
  const [imageUrl, setImageUrl] = useState<string | null>(null);

  const schema = useMemo(
    () => buildSchema(validation as (key: string) => string),
    [validation],
  );

  const flowers = useQuery({
    queryKey: ["admin", "flowers"],
    queryFn: () => adminApi.get<AdminFlower[]>("/admin/flowers"),
  });

  const {
    register,
    handleSubmit,
    reset,
    control,
    setError,
    formState: { errors },
  } = useForm<FormValues>({ resolver: zodResolver(schema), defaultValues: EMPTY });

  // The form is seeded from the click that opens it rather than from an effect
  // watching the selection — the state change happens where it is caused.
  function openEdit(flower: AdminFlower) {
    setCreating(false);
    setEditing(flower);
    reset({
      slug: flower.slug,
      name_ru: flower.name_ru,
      name_kk: flower.name_kk,
      price: flower.price,
      stock_quantity: flower.stock_quantity,
      color_hex: flower.color_hex,
      min_per_bouquet: flower.min_per_bouquet,
      max_per_bouquet: flower.max_per_bouquet,
      is_active: flower.is_active,
      sort_order: flower.sort_order,
    });
    setImagePath(flower.image_path ?? null);
    setImageUrl(flower.image_url ?? null);
  }

  function openCreate() {
    setEditing(null);
    setCreating(true);
    reset(EMPTY);
    setImagePath(null);
    setImageUrl(null);
  }

  const close = () => {
    setEditing(null);
    setCreating(false);
  };

  const save = useMutation({
    mutationFn: (values: FormValues) => {
      const body = { ...values, image_path: imagePath ?? undefined };

      return editing
        ? adminApi.put<AdminFlower>(`/admin/flowers/${editing.id}`, { body })
        : adminApi.post<AdminFlower>("/admin/flowers", { body });
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ["admin", "flowers"] });
      toast.success(editing ? common("saved") : t("created"));
      close();
    },
    onError: (error) => {
      if (error instanceof ApiError && error.fields) {
        for (const [field, message] of Object.entries(error.fields)) {
          setError(field as keyof FormValues, { message });
        }
        return;
      }
      toast.error(
        error instanceof ApiError ? error.message : common("createFailed"),
      );
    },
  });

  const remove = useMutation({
    mutationFn: (id: string) => adminApi.delete(`/admin/flowers/${id}`),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ["admin", "flowers"] });
      toast.success(t("deleted"));
    },
    onError: (error) =>
      // The API refuses to delete a flower that holds assembled bouquets and
      // says how many; that message is more useful than a generic one.
      toast.error(
        error instanceof ApiError ? error.message : common("deleteFailed"),
      ),
  });

  const formOpen = creating || !!editing;

  return (
    <>
      <PageHeader
        title={t("title")}
        description={t("subtitle")}
        action={
          <Button onClick={openCreate}>
            <Plus aria-hidden="true" />
            {t("new")}
          </Button>
        }
      />

      {flowers.isError && <ErrorNotice error={flowers.error} />}

      <div className={formOpen ? "grid gap-6 xl:grid-cols-[1fr_24rem]" : ""}>
        <TableShell>
          <thead>
            <tr>
              <Th className="w-16" />
              <Th>{t("colName")}</Th>
              <Th className="text-right">{t("colPrice")}</Th>
              <Th className="text-right">{t("colStock")}</Th>
              <Th className="text-right">{t("colRange")}</Th>
              <Th className="text-right">{t("colOrder")}</Th>
              <Th>{common("Status")}</Th>
              <Th className="w-28" />
            </tr>
          </thead>

          {flowers.isPending ? (
            <TableSkeleton rows={5} cols={8} />
          ) : (
            <tbody>
              {flowers.data?.map((flower) => (
                <tr
                  key={flower.id}
                  className="transition-colors hover:bg-surface-muted/50"
                >
                  <Td>
                    <div className="relative size-12 overflow-hidden rounded-lg bg-surface-muted">
                      {flower.image_url ? (
                        <Image
                          src={flower.image_url}
                          alt=""
                          fill
                          sizes="48px"
                          className="object-cover"
                        />
                      ) : (
                        <div
                          className="absolute inset-0"
                          style={{
                            backgroundColor: flower.color_hex || undefined,
                          }}
                        />
                      )}
                    </div>
                  </Td>

                  <Td>
                    <p className="font-medium">{flower.name_ru}</p>
                    <p className="text-xs text-foreground-subtle">
                      {flower.name_kk}
                    </p>
                  </Td>

                  <Td className="text-right tabular-nums">
                    {money(flower.price, locale)}
                  </Td>

                  <Td
                    className={
                      flower.stock_quantity === 0
                        ? "text-right font-medium tabular-nums text-danger"
                        : "text-right tabular-nums"
                    }
                  >
                    {flower.stock_quantity}
                  </Td>

                  <Td className="text-right tabular-nums text-foreground-subtle">
                    {flower.min_per_bouquet}–{flower.max_per_bouquet}
                  </Td>

                  <Td className="text-right tabular-nums text-foreground-subtle">
                    {flower.sort_order}
                  </Td>

                  <Td>
                    <Badge tone={flower.is_active ? "success" : "neutral"}>
                      {flower.is_active ? common("active") : common("hidden")}
                    </Badge>
                  </Td>

                  <Td>
                    <div className="flex justify-end gap-1">
                      <Button
                        variant="ghost"
                        size="sm"
                        aria-label={common("edit")}
                        onClick={() => openEdit(flower)}
                      >
                        <Pencil aria-hidden="true" />
                      </Button>
                      <ConfirmDelete
                        onConfirm={() => remove.mutate(flower.id)}
                        pending={
                          remove.isPending && remove.variables === flower.id
                        }
                      />
                    </div>
                  </Td>
                </tr>
              ))}
            </tbody>
          )}
        </TableShell>

        {formOpen && (
          <Card className="xl:sticky xl:top-24 xl:self-start">
            <CardBody>
              <div className="mb-5 flex items-center justify-between">
                <h2 className="font-display text-xl">
                  {editing ? t("editing") : t("new")}
                </h2>
                <button
                  type="button"
                  onClick={close}
                  aria-label={common("close")}
                  className="rounded-full p-1.5 text-foreground-subtle hover:bg-surface-muted"
                >
                  <X className="size-4" aria-hidden="true" />
                </button>
              </div>

              <form
                onSubmit={handleSubmit((values) => save.mutate(values))}
                className="space-y-4"
                noValidate
              >
                <Field
                  label={common("nameRu")}
                  htmlFor="fl_name_ru"
                  required
                  error={errors.name_ru?.message}
                >
                  <Input id="fl_name_ru" {...register("name_ru")} />
                </Field>

                <Field
                  label={common("nameKk")}
                  htmlFor="fl_name_kk"
                  required
                  error={errors.name_kk?.message}
                >
                  <Input id="fl_name_kk" {...register("name_kk")} />
                </Field>

                <Field
                  label={common("slug")}
                  htmlFor="fl_slug"
                  required
                  error={errors.slug?.message}
                >
                  <Input id="fl_slug" {...register("slug")} />
                </Field>

                <div className="grid grid-cols-2 gap-3">
                  <Field
                    label={t("pricePerStem")}
                    htmlFor="fl_price"
                    required
                    error={errors.price?.message}
                  >
                    <Input
                      id="fl_price"
                      type="number"
                      min={1}
                      {...register("price")}
                    />
                  </Field>

                  <Field
                    label={t("colStock")}
                    htmlFor="fl_stock"
                    error={errors.stock_quantity?.message}
                  >
                    <Input
                      id="fl_stock"
                      type="number"
                      min={0}
                      {...register("stock_quantity")}
                    />
                  </Field>
                </div>

                <Field
                  label={t("colorPreview")}
                  htmlFor="fl_color_hex"
                  required
                  hint={t("colorHint")}
                  error={errors.color_hex?.message}
                >
                  <Controller
                    control={control}
                    name="color_hex"
                    render={({ field }) => (
                      <ColorInput
                        id="fl_color_hex"
                        value={field.value}
                        onChange={field.onChange}
                        onBlur={field.onBlur}
                        name={field.name}
                        inputRef={field.ref}
                      />
                    )}
                  />
                </Field>

                <ImagePicker
                  value={imagePath}
                  previewUrl={imageUrl}
                  folder="flowers"
                  label={t("photo")}
                  onChange={(path, url) => {
                    setImagePath(path);
                    setImageUrl(url);
                  }}
                />

                <div className="grid grid-cols-2 gap-3">
                  <Field
                    label={t("minStems")}
                    htmlFor="fl_min"
                    error={errors.min_per_bouquet?.message}
                  >
                    <Input
                      id="fl_min"
                      type="number"
                      min={1}
                      max={201}
                      {...register("min_per_bouquet")}
                    />
                  </Field>

                  <Field
                    label={t("maxStems")}
                    htmlFor="fl_max"
                    error={errors.max_per_bouquet?.message}
                  >
                    <Input
                      id="fl_max"
                      type="number"
                      min={1}
                      max={201}
                      {...register("max_per_bouquet")}
                    />
                  </Field>
                </div>

                <Field
                  label={t("colOrder")}
                  htmlFor="fl_sort"
                  hint={common("sortHint")}
                  error={errors.sort_order?.message}
                >
                  <Input
                    id="fl_sort"
                    type="number"
                    min={0}
                    {...register("sort_order")}
                  />
                </Field>

                <label className="flex cursor-pointer items-center gap-3 text-sm">
                  <input
                    type="checkbox"
                    className="size-4 accent-[var(--color-primary)]"
                    {...register("is_active")}
                  />
                  {t("showOnConstructor")}
                </label>

                <Button type="submit" block disabled={save.isPending}>
                  {save.isPending && (
                    <Loader2 className="animate-spin" aria-hidden="true" />
                  )}
                  {common("save")}
                </Button>
              </form>
            </CardBody>
          </Card>
        )}
      </div>
    </>
  );
}