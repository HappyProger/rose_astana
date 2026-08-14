"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Loader2, Pencil, Plus, X } from "lucide-react";
import { useTranslations } from "next-intl";
import { useMemo, useState } from "react";
import { useForm } from "react-hook-form";
import { toast } from "sonner";
import { z } from "zod";

import { ImagePicker } from "@/features/admin-upload/image-picker";
import { adminApi } from "@/shared/api/admin-client";
import { ApiError } from "@/shared/api/client";
import type { AdminCategory } from "@/shared/api/types";
import {
  ConfirmDelete,
  ErrorNotice,
  PageHeader,
  TableShell,
  TableSkeleton,
  Td,
  Th,
} from "@/shared/ui/admin";
import { Button } from "@/shared/ui/button";
import { Field, Input, Textarea } from "@/shared/ui/input";
import { Badge, Card, CardBody } from "@/shared/ui/primitives";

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
    description_ru: z.string().trim().max(2000),
    description_kk: z.string().trim().max(2000),
    sort_order: z.coerce.number().int().min(0).max(10000),
    is_active: z.boolean(),
  });
}

type FormValues = z.input<ReturnType<typeof buildSchema>>;

const EMPTY: FormValues = {
  slug: "",
  name_ru: "",
  name_kk: "",
  description_ru: "",
  description_kk: "",
  sort_order: 0,
  is_active: true,
};

export default function CategoriesPage() {
  const queryClient = useQueryClient();
  const t = useTranslations("admin.categories");
  const common = useTranslations("admin.common");
  const validation = useTranslations("admin.validation");
  const [editing, setEditing] = useState<AdminCategory | null>(null);
  const [creating, setCreating] = useState(false);
  const [imagePath, setImagePath] = useState<string | null>(null);
  const [imageUrl, setImageUrl] = useState<string | null>(null);

  const schema = useMemo(
    () => buildSchema(validation as (key: string) => string),
    [validation],
  );

  const categories = useQuery({
    queryKey: ["admin", "categories"],
    queryFn: () => adminApi.get<AdminCategory[]>("/admin/categories"),
  });

  const {
    register,
    handleSubmit,
    reset,
    setError,
    formState: { errors },
  } = useForm<FormValues>({ resolver: zodResolver(schema), defaultValues: EMPTY });

  // The form is seeded from the click that opens it rather than from an effect
  // watching the selection. Same result, but the state change happens where it
  // is caused, so there is no render pass showing the previous category's
  // values before the effect corrects them.
  function openEdit(category: AdminCategory) {
    setCreating(false);
    setEditing(category);
    reset({
      slug: category.slug,
      name_ru: category.name_ru,
      name_kk: category.name_kk,
      description_ru: category.description_ru,
      description_kk: category.description_kk,
      sort_order: category.sort_order,
      is_active: category.is_active,
    });
    setImagePath(category.image_path ?? null);
    setImageUrl(category.image_url ?? null);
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
        ? adminApi.put<AdminCategory>(`/admin/categories/${editing.id}`, { body })
        : adminApi.post<AdminCategory>("/admin/categories", { body });
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ["admin", "categories"] });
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
    mutationFn: (id: string) => adminApi.delete(`/admin/categories/${id}`),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ["admin", "categories"] });
      toast.success(t("deleted"));
    },
    onError: (error) =>
      // The API refuses to delete a category that still holds products and
      // says how many; that message is far more useful than a generic one.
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

      {categories.isError && <ErrorNotice error={categories.error} />}

      <div className={formOpen ? "grid gap-6 xl:grid-cols-[1fr_24rem]" : ""}>
        <TableShell>
          <thead>
            <tr>
              <Th className="w-16">{t("colOrder")}</Th>
              <Th>{common("nameRu")}</Th>
              <Th>{common("slug")}</Th>
              <Th className="text-right">{t("colProducts")}</Th>
              <Th>{common("Status")}</Th>
              <Th className="w-28" />
            </tr>
          </thead>

          {categories.isPending ? (
            <TableSkeleton rows={5} cols={6} />
          ) : (
            <tbody>
              {categories.data?.map((category) => (
                <tr
                  key={category.id}
                  className="transition-colors hover:bg-surface-muted/50"
                >
                  <Td className="tabular-nums text-foreground-subtle">
                    {category.sort_order}
                  </Td>
                  <Td>
                    <p className="font-medium">{category.name_ru}</p>
                    <p className="text-xs text-foreground-subtle">
                      {category.name_kk}
                    </p>
                  </Td>
                  <Td className="font-mono text-xs text-foreground-muted">
                    {category.slug}
                  </Td>
                  <Td className="text-right tabular-nums">
                    {category.product_count}
                  </Td>
                  <Td>
                    <Badge tone={category.is_active ? "success" : "neutral"}>
                      {category.is_active ? common("activeF") : common("hiddenF")}
                    </Badge>
                  </Td>
                  <Td>
                    <div className="flex justify-end gap-1">
                      <Button
                        variant="ghost"
                        size="sm"
                        aria-label={common("edit")}
                        onClick={() => openEdit(category)}
                      >
                        <Pencil aria-hidden="true" />
                      </Button>
                      <ConfirmDelete
                        onConfirm={() => remove.mutate(category.id)}
                        pending={
                          remove.isPending && remove.variables === category.id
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
                  htmlFor="cat_name_ru"
                  required
                  error={errors.name_ru?.message}
                >
                  <Input id="cat_name_ru" {...register("name_ru")} />
                </Field>

                <Field
                  label={common("nameKk")}
                  htmlFor="cat_name_kk"
                  required
                  error={errors.name_kk?.message}
                >
                  <Input id="cat_name_kk" {...register("name_kk")} />
                </Field>

                <Field
                  label={common("slug")}
                  htmlFor="cat_slug"
                  required
                  error={errors.slug?.message}
                >
                  <Input id="cat_slug" {...register("slug")} />
                </Field>

                <Field
                  label={common("descRu")}
                  htmlFor="cat_desc_ru"
                  error={errors.description_ru?.message}
                >
                  <Textarea
                    id="cat_desc_ru"
                    className="min-h-20"
                    {...register("description_ru")}
                  />
                </Field>

                <Field
                  label={common("descKk")}
                  htmlFor="cat_desc_kk"
                  error={errors.description_kk?.message}
                >
                  <Textarea
                    id="cat_desc_kk"
                    className="min-h-20"
                    {...register("description_kk")}
                  />
                </Field>

                <ImagePicker
                  value={imagePath}
                  previewUrl={imageUrl}
                  folder="categories"
                  label={t("image")}
                  onChange={(path, url) => {
                    setImagePath(path);
                    setImageUrl(url);
                  }}
                />

                <Field
                  label={t("colOrder")}
                  htmlFor="cat_sort"
                  hint={common("sortHint")}
                  error={errors.sort_order?.message}
                >
                  <Input
                    id="cat_sort"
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
                  {common("showOnSite")}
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
