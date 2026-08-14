"use client";

import { ArrowLeft } from "lucide-react";
import Link from "next/link";
import { useTranslations } from "next-intl";

import { ProductForm } from "@/features/admin-product-form";
import { PageHeader } from "@/shared/ui/admin";

export default function NewProductPage() {
  const t = useTranslations("admin.products");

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
        title={t("new")}
        description={t("afterCreate")}
      />

      <ProductForm />
    </>
  );
}
