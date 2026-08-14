"use client";

import { useQuery } from "@tanstack/react-query";
import { ArrowLeft, ExternalLink } from "lucide-react";
import Link from "next/link";
import { useParams } from "next/navigation";
import { useTranslations } from "next-intl";

import { ProductForm } from "@/features/admin-product-form";
import { adminApi } from "@/shared/api/admin-client";
import type { AdminProductDetail } from "@/shared/api/types";
import { ErrorNotice, PageHeader } from "@/shared/ui/admin";
import { Skeleton } from "@/shared/ui/primitives";

export default function EditProductPage() {
  const params = useParams<{ id: string }>();
  const t = useTranslations("admin.products");

  const product = useQuery({
    queryKey: ["admin", "product", params.id],
    queryFn: () =>
      adminApi.get<AdminProductDetail>(`/admin/products/${params.id}`),
  });

  if (product.isPending) {
    return (
      <>
        <Skeleton className="h-9 w-72" />
        <Skeleton className="mt-8 h-[32rem] w-full" />
      </>
    );
  }

  if (product.isError) return <ErrorNotice error={product.error} />;

  return (
    <>
      <Link
        href="/admin/products"
        className="mb-4 inline-flex items-center gap-1.5 text-sm text-foreground-muted transition-colors hover:text-primary"
      >
        <ArrowLeft className="size-4" aria-hidden="true" />
        {t("backToList")}
      </Link>

      <PageHeader
        title={product.data.name_ru}
        action={
          product.data.is_active ? (
            <a
              href={`/product/${product.data.slug}`}
              target="_blank"
              rel="noopener noreferrer"
              className="inline-flex items-center gap-1.5 text-sm text-primary hover:underline"
            >
              {t("openOnSite")}
              <ExternalLink className="size-3.5" aria-hidden="true" />
            </a>
          ) : undefined
        }
      />

      {/* Keyed by id so navigating between two products remounts the form
          instead of leaving the previous product's values in the inputs. */}
      <ProductForm key={product.data.id} product={product.data} />
    </>
  );
}
