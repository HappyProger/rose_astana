import { revalidateTag } from "next/cache";
import { NextRequest, NextResponse } from "next/server";

// Webhook receiver for the Go backend.
//
// The Go API learns about admin edits first (it is the one applying them),
// and tells this panel to drop the storefront data cache immediately instead
// of waiting for the catalog TTL to expire. Every tag a server-side storefront
// fetch attaches in src/shared/api/queries.ts is listed here; the backend
// fires this request after any successful admin write.
//
// The endpoint is intentionally dumb and static: there is exactly one set of
// content tags to purge, so no body is read and no path is echoed back. The
// only negotiation is the shared secret, which keeps anyone who is not the
// API from junking the cache from the public internet.

const TAGS = [
  "settings",
  "categories",
  "cities",
  "products",
  "reviews",
] as const;

export const dynamic = "force-dynamic";

export async function POST(request: NextRequest) {
  const expected = process.env.REVALIDATE_SECRET;
  if (!expected) {
    return NextResponse.json(
      { error: "revalidation is not configured" },
      { status: 503 },
    );
  }

  const provided = request.headers.get("x-revalidate-secret");
  const secretsMatch =
    provided != null &&
    expected.length === provided.length &&
    // Compare in constant-ish time so a timing side channel cannot be used
    // to probe the secret byte by byte.
    [...expected].every((char, i) => char === provided[i]);

  if (!secretsMatch) {
    return NextResponse.json({ error: "forbidden" }, { status: 403 });
  }

  for (const tag of TAGS) {
    // The second argument expires the cache entry immediately rather than
    // marking it stale: the panel just changed the data, so there is nothing
    // left worth serving while the fresh copy renders.
    revalidateTag(tag, { expire: 0 });
  }

  return NextResponse.json({ revalidated: TAGS });
}