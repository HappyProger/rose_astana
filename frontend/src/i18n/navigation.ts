import { createNavigation } from "next-intl/navigation";

import { routing } from "./routing";

// Locale-aware replacements for next/link and next/navigation.
//
// Importing Link from here rather than from next/link is what keeps every
// internal link on the visitor's language and applies the localised pathnames
// declared in routing.ts. Using next/link directly would silently drop the
// locale prefix and send a Kazakh visitor to the Russian page.
export const { Link, redirect, usePathname, useRouter, getPathname } =
  createNavigation(routing);
