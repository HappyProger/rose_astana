"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Loader2, Pencil, Plus, X } from "lucide-react";
import Image from "next/image";
import { useTranslations } from "next-intl";
import { useMemo, useState } from "react";
import { useForm } from "react-hook-form";
import { toast } from "sonner";
import { z } from "zod";

import { ImagePicker } from "@/features/admin-upload/image-picker";
import { adminApi } from "@/shared/api/admin-client";
import { ApiError } from "@/shared/api/client";
import type { AdminWrapping } from "@/shared/api/types";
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
import { Field, Input, Textarea } from "@/shared/ui/input";
import { Badge, Card, CardBody } from "@/shared/ui/primitives";

import { useAdminLocale } from "@/features/admin-locale/admin-locale-provider";

function buildSchema(v: (key: string) => string) {
  return z.object({
    slug: z
      .string()
      .trim()
      .min(1, v("required"))
      .max(120)
      .regex(/^[a-z0-9]+(?:-[a-z0-9]+)*$/, v("slugLast")),
    name_ru: z.string().trim().min(1, v("required")).max(160),
    name_kk: z.string().trim().min(1, v("required")).max(160),
    description_ru: z.string().trim().max(1000),
    description_kk: z.string().trim().max(1000),
    price: z.coerce.number().int().min(0, v("notNegative")),
    is_active: z.boolean(),
    sort_order: z.coerce.number().int().min(0).max(10000),
  });
}

type FormValues = z.input<ReturnType<typeof buildSchema>>;

const EMPTY: FormValues = {
  slug: "",
  name_ru: "",
  name_kk: "",
  description_ru: "",
  description_kk: "",
  price: 0,
  is_active: true,
  sort_order: 0,
};

export default function WrappingsPage() {
  const queryClient = useQueryClient();
  const t = useTranslations("admin.wrappings");
  const common = useTranslations("admin.common");
  const validation = useTranslations("admin.validation");
  const { locale } = useAdminLocale();
  const [editing, setEditing] = useState<AdminWrapping | null>(null);
  const [creating, setCreating] = useState(false);
  const [imagePath, setImagePath] = useState<string | null>(null);
  const [imageUrl, setImageUrl] = useState<string | null>(null);

  const schema = useMemo(
    () => buildSchema(validation as (key: string) => string),
    [validation],
  );

  const wrappings = useQuery({
    queryKey: ["admin", "wrappings"],
    queryFn: () => adminApi.get<AdminWrapping[]>("/admin/wrappings"),
  });

  const {
    register,
    handleSubmit,
    reset,
    setError,
    formState: { errors },
  } = useForm<FormValues>({ resolver: zodResolver(schema), defaultValues: EMPTY });

  // The form is seeded from the click that opens it rather than from an effect
  // watching the selection — the state change happens where it is caused.
  function openEdit(wrapping: AdminWrapping) {
    setCreating(false);
    setEditing(wrapping);
    reset({
      slug: wrapping.slug,
      name_ru: wrapping.name_ru,
      name_kk: wrapping.name_kk,
      description_ru: wrapping.description_ru,
      description_kk: wrapping.description_kk,
      price: wrapping.price,
      is_active: wrapping.is_active,
      sort_order: wrapping.sort_order,
    });
    setImagePath(wrapping.image_path ?? null);
    setImageUrl(wrapping.image_url ?? null);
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
        ? adminApi.put<AdminWrapping>(`/admin/wrappings/${editing.id}`, { body })
        : adminApi.post<AdminWrapping>("/admin/wrappings", { body });
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ["admin", "wrappings"] });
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
    mutationFn: (id: string) => adminApi.delete(`/admin/wrappings/${id}`),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ["admin", "wrappings"] });
      toast.success(t("deleted"));
    },
    onError: (error) =>
      // The API refuses to delete a wrapping that holds assembled bouquets
      // and says how many; that message is more useful than a generic one.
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

      {wrappings.isError && <ErrorNotice error={wrappings.error} />}

      <div className={formOpen ? "grid gap-6 xl:grid-cols-[1fr_24rem]" : ""}>
        <TableShell>
          <thead>
            <tr>
              <Th className="w-16" />
              <Th>{t("colName")}</Th>
              <Th>{t("colDesc")}</Th>
              <Th className="text-right">{t("colPrice")}</Th>
              <Th className="text-right">{t("colOrder")}</Th>
              <Th>{common("Status")}</Th>
              <Th className="w-28" />
            </tr>
          </thead>

          {wrappings.isPending ? (
            <TableSkeleton rows={5} cols={7} />
          ) : (
            <tbody>
              {wrappings.data?.map((wrapping) => (
                <tr
                  key={wrapping.id}
                  className="transition-colors hover:bg-surface-muted/50"
                >
                  <Td>
                    <div className="relative size-12 overflow-hidden rounded-lg bg-surface-muted">
                      {wrapping.image_url && (
                        <Image
                          src={wrapping.image_url}
                          alt=""
                          fill
                          sizes="48px"
                          className="object-cover"
                        />
                      )}
                    </div>
                  </Td>

                  <Td>
                    <p className="font-medium">{wrapping.name_ru}</p>
                    <p className="text-xs text-foreground-subtle">
                      {wrapping.name_kk}
                    </p>
                  </Td>

                  <Td className="max-w-56">
                    <p className="truncate text-foreground-muted">
                      {wrapping.description_ru || "—"}
                    </p>
                  </Td>

                  <Td className="text-right tabular-nums">
                    {wrapping.price === 0
                      ? common("included")
                      : money(wrapping.price, locale)}
                  </Td>

                  <Td className="text-right tabular-nums text-foreground-subtle">
                    {wrapping.sort_order}
                  </Td>

                  <Td>
                    <Badge tone={wrapping.is_active ? "success" : "neutral"}>
                      {wrapping.is_active ? common("activeF") : common("hiddenF")}
                    </Badge>
                  </Td>

                  <Td>
                    <div className="flex justify-end gap-1">
                      <Button
                        variant="ghost"
                        size="sm"
                        aria-label={common("edit")}
                        onClick={() => openEdit(wrapping)}
                      >
                        <Pencil aria-hidden="true" />
                      </Button>
                      <ConfirmDelete
                        onConfirm={() => remove.mutate(wrapping.id)}
                        pending={
                          remove.isPending && remove.variables === wrapping.id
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
                  htmlFor="wr_name_ru"
                  required
                  error={errors.name_ru?.message}
                >
                  <Input id="wr_name_ru" {...register("name_ru")} />
                </Field>

                <Field
                  label={common("nameKk")}
                  htmlFor="wr_name_kk"
                  required
                  error={errors.name_kk?.message}
                >
                  <Input id="wr_name_kk" {...register("name_kk")} />
                </Field>

                <Field
                  label={common("slug")}
                  htmlFor="wr_slug"
                  required
                  error={errors.slug?.message}
                >
                  <Input id="wr_slug" {...register("slug")} />
                </Field>

                <Field
                  label={common("descRu")}
                  htmlFor="wr_desc_ru"
                  error={errors.description_ru?.message}
                >
                  <Textarea
                    id="wr_desc_ru"
                    className="min-h-20"
                    {...register("description_ru")}
                  />
                </Field>

                <Field
                  label={common("descKk")}
                  htmlFor="wr_desc_kk"
                  error={errors.description_kk?.message}
                >
                  <Textarea
                    id="wr_desc_kk"
                    className="min-h-20"
                    {...register("description_kk")}
                  />
                </Field>

                <ImagePicker
                  value={imagePath}
                  previewUrl={imageUrl}
                  folder="wrappings"
                  label={t("photo")}
                  onChange={(path, url) => {
                    setImagePath(path);
                    setImageUrl(url);
                  }}
                />

                <Field
                  label={t("price")}
                  htmlFor="wr_price"
                  hint={t("priceHint")}
                  error={errors.price?.message}
                >
                  <Input
                    id="wr_price"
                    type="number"
                    min={0}
                    {...register("price")}
                  />
                </Field>

                <Field
                  label={t("colOrder")}
                  htmlFor="wr_sort"
                  hint={common("sortHint")}
                  error={errors.sort_order?.message}
                >
                  <Input
                    id="wr_sort"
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