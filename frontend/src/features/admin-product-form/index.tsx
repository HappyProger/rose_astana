"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Loader2, Plus, Trash2 } from "lucide-react";
import { useRouter } from "next/navigation";
import { useTranslations } from "next-intl";
import { useMemo } from "react";
import { useFieldArray, useForm } from "react-hook-form";
import { toast } from "sonner";
import { z } from "zod";

import { adminApi } from "@/shared/api/admin-client";
import { ApiError } from "@/shared/api/client";
import type { AdminCategory, AdminProductDetail } from "@/shared/api/types";
import { Button } from "@/shared/ui/button";
import { Field, Input, Textarea } from "@/shared/ui/input";
import { Card, CardBody } from "@/shared/ui/primitives";

import { ProductGalleryManager } from "./gallery-manager";

function buildSchema(v: (key: string) => string) {
  const required = () => v("required");
  const requiredShort = () => v("requiredShort");

  return z.object({
    slug: z
      .string()
      .trim()
      .min(1, required())
      .max(140)
      .regex(/^[a-z0-9]+(?:-[a-z0-9]+)*$/, v("slugLast")),
    category_id: z.string().min(1, v("selectCategory")),
    sku: z.string().trim().max(60).optional(),

    name_ru: z.string().trim().min(1, required()).max(200),
    name_kk: z.string().trim().min(1, required()).max(200),
    description_ru: z.string().trim().max(5000),
    description_kk: z.string().trim().max(5000),

    price: z.coerce.number().int().positive(v("pricePositive")),
    // An empty numeric input yields "", which coerces to 0 — mapped back to
    // undefined so "no discount" is not stored as a zero old price.
    old_price: z.coerce.number().int().nonnegative().optional(),
    stock_quantity: z.coerce.number().int().min(0, v("notNegative")),

    is_active: z.boolean(),
    is_featured: z.boolean(),

    attributes: z.array(
      z.object({
        key: z.string().trim().min(1, v("keyRequired")).max(60),
        label_ru: z.string().trim().min(1, requiredShort()).max(120),
        label_kk: z.string().trim().min(1, requiredShort()).max(120),
        value_ru: z.string().trim().min(1, requiredShort()).max(300),
        value_kk: z.string().trim().min(1, requiredShort()).max(300),
      }),
    ),
  });
}

type FormValues = z.input<ReturnType<typeof buildSchema>>;

export function ProductForm({ product }: { product?: AdminProductDetail }) {
  const router = useRouter();
  const queryClient = useQueryClient();
  const t = useTranslations("admin.products");
  const common = useTranslations("admin.common");
  const validation = useTranslations("admin.validation");
  const isEdit = !!product;

  // Built so validation messages follow the panel language; the typed hook is
  // widened to plain string keys because the schema is keyed by handlers.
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
    control,
    handleSubmit,
    setError,
    formState: { errors },
  } = useForm<FormValues>({
    resolver: zodResolver(schema),
    defaultValues: product
      ? {
          slug: product.slug,
          category_id: product.category_id,
          sku: product.sku ?? "",
          name_ru: product.name_ru,
          name_kk: product.name_kk,
          description_ru: product.description_ru,
          description_kk: product.description_kk,
          price: product.price,
          old_price: product.old_price ?? undefined,
          stock_quantity: product.stock_quantity,
          is_active: product.is_active,
          is_featured: product.is_featured,
          attributes: product.attributes,
        }
      : {
          slug: "",
          category_id: "",
          sku: "",
          name_ru: "",
          name_kk: "",
          description_ru: "",
          description_kk: "",
          price: 0,
          stock_quantity: 0,
          // A new product starts hidden: it has no photos yet, and publishing
          // it the moment it is named would put an empty card on the site.
          is_active: false,
          is_featured: false,
          attributes: [],
        },
  });

  const attributes = useFieldArray({ control, name: "attributes" });

  const save = useMutation({
    mutationFn: (values: FormValues) => {
      const payload = {
        ...values,
        sku: values.sku?.trim() ? values.sku.trim() : undefined,
        old_price:
          values.old_price && Number(values.old_price) > 0
            ? Number(values.old_price)
            : undefined,
      };

      return isEdit
        ? adminApi.put<AdminProductDetail>(`/admin/products/${product.id}`, {
            body: payload,
          })
        : adminApi.post<AdminProductDetail>("/admin/products", { body: payload });
    },

    onSuccess: (saved) => {
      void queryClient.invalidateQueries({ queryKey: ["admin", "products"] });
      toast.success(isEdit ? t("savedToast") : t("createdToast"));

      // Images belong to a product that exists, so a new product goes to its
      // edit page where the gallery can be filled in.
      if (!isEdit) router.push(`/admin/products/${saved.id}`);
    },

    onError: (error) => {
      if (error instanceof ApiError && error.fields) {
        for (const [field, message] of Object.entries(error.fields)) {
          setError(field as keyof FormValues, { message });
        }
        toast.error(t("checkFields"));
        return;
      }
      toast.error(
        error instanceof ApiError ? error.message : t("saveFailed"),
      );
    },
  });

  return (
    <form
      onSubmit={handleSubmit((values) => save.mutate(values))}
      className="grid gap-6 lg:grid-cols-[1fr_20rem]"
      noValidate
    >
      <div className="space-y-6">
        <Card>
          <CardBody className="space-y-5">
            <h2 className="font-display text-xl">{t("main")}</h2>

            <div className="grid gap-5 sm:grid-cols-2">
              <Field
                label={common("nameRu")}
                htmlFor="name_ru"
                required
                error={errors.name_ru?.message}
              >
                <Input id="name_ru" invalid={!!errors.name_ru} {...register("name_ru")} />
              </Field>

              <Field
                label={common("nameKk")}
                htmlFor="name_kk"
                required
                error={errors.name_kk?.message}
              >
                <Input id="name_kk" invalid={!!errors.name_kk} {...register("name_kk")} />
              </Field>
            </div>

            <Field
              label={common("slug")}
              htmlFor="slug"
              required
              hint={common("slugHint")}
              error={errors.slug?.message}
            >
              <Input id="slug" invalid={!!errors.slug} {...register("slug")} />
            </Field>

            <Field
              label={common("descRu")}
              htmlFor="description_ru"
              error={errors.description_ru?.message}
            >
              <Textarea id="description_ru" {...register("description_ru")} />
            </Field>

            <Field
              label={common("descKk")}
              htmlFor="description_kk"
              error={errors.description_kk?.message}
            >
              <Textarea id="description_kk" {...register("description_kk")} />
            </Field>
          </CardBody>
        </Card>

        <Card>
          <CardBody className="space-y-4">
            <div className="flex items-center justify-between">
              <h2 className="font-display text-xl">{t("attributes")}</h2>
              <Button
                variant="subtle"
                size="sm"
                onClick={() =>
                  attributes.append({
                    key: "",
                    label_ru: "",
                    label_kk: "",
                    value_ru: "",
                    value_kk: "",
                  })
                }
              >
                <Plus aria-hidden="true" />
                {t("add")}
              </Button>
            </div>

            {attributes.fields.length === 0 && (
              <p className="text-sm text-foreground-subtle">
                {t("noAttributes")}
              </p>
            )}

            {attributes.fields.map((field, index) => (
              <div
                key={field.id}
                className="grid gap-3 rounded-xl border border-border p-4 sm:grid-cols-2"
              >
                <div className="sm:col-span-2 flex items-center justify-between">
                  <span className="text-xs uppercase tracking-[0.1em] text-foreground-subtle">
                    {t("attribute", { index: index + 1 })}
                  </span>
                  <button
                    type="button"
                    onClick={() => attributes.remove(index)}
                    aria-label={t("removeAttribute")}
                    className="rounded-full p-1.5 text-foreground-subtle hover:bg-danger-soft hover:text-danger"
                  >
                    <Trash2 className="size-4" aria-hidden="true" />
                  </button>
                </div>

                <Field
                  label={t("key")}
                  htmlFor={`attr-key-${index}`}
                  error={errors.attributes?.[index]?.key?.message}
                >
                  <Input
                    id={`attr-key-${index}`}
                    placeholder="height"
                    {...register(`attributes.${index}.key`)}
                  />
                </Field>
                <div />

                <Field
                  label={common("nameRu")}
                  htmlFor={`attr-lru-${index}`}
                  error={errors.attributes?.[index]?.label_ru?.message}
                >
                  <Input
                    id={`attr-lru-${index}`}
                    placeholder="Высота"
                    {...register(`attributes.${index}.label_ru`)}
                  />
                </Field>

                <Field
                  label={common("nameKk")}
                  htmlFor={`attr-lkk-${index}`}
                  error={errors.attributes?.[index]?.label_kk?.message}
                >
                  <Input
                    id={`attr-lkk-${index}`}
                    placeholder="Биіктігі"
                    {...register(`attributes.${index}.label_kk`)}
                  />
                </Field>

                <Field
                  label={t("valueRu")}
                  htmlFor={`attr-vru-${index}`}
                  error={errors.attributes?.[index]?.value_ru?.message}
                >
                  <Input
                    id={`attr-vru-${index}`}
                    placeholder="50 см"
                    {...register(`attributes.${index}.value_ru`)}
                  />
                </Field>

                <Field
                  label={t("valueKk")}
                  htmlFor={`attr-vkk-${index}`}
                  error={errors.attributes?.[index]?.value_kk?.message}
                >
                  <Input
                    id={`attr-vkk-${index}`}
                    placeholder="50 см"
                    {...register(`attributes.${index}.value_kk`)}
                  />
                </Field>
              </div>
            ))}
          </CardBody>
        </Card>

        {isEdit && <ProductGalleryManager product={product} />}
      </div>

      <div className="space-y-6">
        <Card>
          <CardBody className="space-y-4">
            <h2 className="font-display text-xl">{t("publish")}</h2>

            <label className="flex cursor-pointer items-center gap-3 text-sm">
              <input
                type="checkbox"
                className="size-4 accent-[var(--color-primary)]"
                {...register("is_active")}
              />
              {common("showOnSite")}
            </label>

            <label className="flex cursor-pointer items-center gap-3 text-sm">
              <input
                type="checkbox"
                className="size-4 accent-[var(--color-primary)]"
                {...register("is_featured")}
              />
              {t("featured")}
            </label>

            <Button type="submit" block size="lg" disabled={save.isPending}>
              {save.isPending && <Loader2 className="animate-spin" aria-hidden="true" />}
              {isEdit ? t("save") : t("create")}
            </Button>
          </CardBody>
        </Card>

        <Card>
          <CardBody className="space-y-5">
            <h2 className="font-display text-xl">{t("priceStock")}</h2>

            <Field
              label={t("price")}
              htmlFor="price"
              required
              error={errors.price?.message}
            >
              <Input
                id="price"
                type="number"
                inputMode="numeric"
                min={1}
                invalid={!!errors.price}
                {...register("price")}
              />
            </Field>

            <Field
              label={t("oldPrice")}
              htmlFor="old_price"
              hint={t("oldPriceHint")}
              error={errors.old_price?.message}
            >
              <Input
                id="old_price"
                type="number"
                inputMode="numeric"
                min={0}
                {...register("old_price")}
              />
            </Field>

            <Field
              label={t("stock")}
              htmlFor="stock_quantity"
              required
              error={errors.stock_quantity?.message}
            >
              <Input
                id="stock_quantity"
                type="number"
                inputMode="numeric"
                min={0}
                invalid={!!errors.stock_quantity}
                {...register("stock_quantity")}
              />
            </Field>
          </CardBody>
        </Card>

        <Card>
          <CardBody className="space-y-5">
            <h2 className="font-display text-xl">{t("category")}</h2>

            <Field
              label={t("category")}
              htmlFor="category_id"
              required
              error={errors.category_id?.message}
            >
              <select
                id="category_id"
                aria-invalid={!!errors.category_id || undefined}
                className="h-11 w-full rounded-xl border border-border bg-surface px-4 text-sm focus-visible:border-primary aria-invalid:border-danger"
                {...register("category_id")}
              >
                <option value="">{t("chooseCategory")}</option>
                {categories.data?.map((category) => (
                  <option key={category.id} value={category.id}>
                    {category.name_ru}
                  </option>
                ))}
              </select>
            </Field>

            <Field
              label={t("sku")}
              htmlFor="sku"
              hint={t("skuHint")}
              error={errors.sku?.message}
            >
              <Input id="sku" {...register("sku")} />
            </Field>
          </CardBody>
        </Card>
      </div>
    </form>
  );
}