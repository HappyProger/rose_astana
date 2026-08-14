import { getTranslations } from "next-intl/server";

import { Link } from "@/i18n/navigation";
import { Button } from "@/shared/ui/button";

export default async function NotFound() {
  // No locale param is available here — Next renders not-found outside the
  // route's params — so the request-scoped translator is used, which falls
  // back to the default locale when it cannot resolve one.
  const t = await getTranslations("notFound");

  return (
    <div className="container-page flex min-h-[60vh] flex-col items-center justify-center py-24 text-center">
      <p className="font-display text-8xl text-primary-soft md:text-9xl">404</p>

      <h1 className="mt-4 text-3xl md:text-4xl">{t("title")}</h1>
      <p className="mt-3 max-w-md text-foreground-muted">{t("text")}</p>

      <div className="mt-10 flex flex-wrap justify-center gap-3">
        <Button asChild>
          <Link href="/">{t("home")}</Link>
        </Button>
        <Button asChild variant="outline">
          <Link href="/catalog">{t("catalog")}</Link>
        </Button>
      </div>
    </div>
  );
}
