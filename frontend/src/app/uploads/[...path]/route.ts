import type { NextRequest } from "next/server";

/**
 * Serves uploaded files from the site's own origin, proxying to the API.
 *
 * The API returns root-relative paths ("/uploads/…") rather than absolute
 * URLs, because next/image optimises on the server: the Next process fetches
 * the source image itself. An absolute URL naming the API's public host
 * resolves, inside the web container, to that container rather than the API —
 * which is precisely the ECONNREFUSED that left every product photo broken.
 * Serving from this origin means both the browser and the optimiser resolve
 * the path against a host that actually answers.
 *
 * This is a route handler rather than a next.config rewrite because
 * `output: "standalone"` resolves the rewrite table at build time and bakes it
 * into the image. The internal API address is only known at run time, so the
 * baked value would always be wrong.
 *
 * In production this path is normally unused: point STORAGE_PUBLIC_BASE_URL at
 * a CDN and the API hands out absolute URLs that never touch this server.
 */

function apiOrigin(): string {
  return new URL(
    process.env.API_INTERNAL_URL ||
      process.env.NEXT_PUBLIC_API_URL ||
      "http://localhost:8080/api/v1",
  ).origin;
}

export async function GET(
  request: NextRequest,
  // Spelled out rather than using the generated RouteContext helper, so
  // `pnpm typecheck` passes on a clean checkout where `next typegen` has not
  // run yet.
  { params }: { params: Promise<{ path: string[] }> },
) {
  const { path } = await params;

  // Each segment is encoded separately so a path cannot smuggle in a slash or
  // a traversal sequence and reach something outside /uploads on the API.
  const target = `${apiOrigin()}/uploads/${path.map(encodeURIComponent).join("/")}`;

  let upstream: Response;
  try {
    upstream = await fetch(target, {
      // Conditional requests are forwarded so a cached image still 304s
      // instead of being re-downloaded on every page view.
      headers: forwardHeaders(request),
      cache: "no-store",
    });
  } catch {
    // The API being unreachable is an infrastructure problem, not a missing
    // file, and 502 says so.
    return new Response("Upstream unavailable", { status: 502 });
  }

  if (!upstream.ok && upstream.status !== 304) {
    return new Response(null, { status: upstream.status });
  }

  const headers = new Headers();
  for (const header of ["content-type", "content-length", "etag", "last-modified"]) {
    const value = upstream.headers.get(header);
    if (value) headers.set(header, value);
  }

  // Stored filenames are UUIDs and never rewritten, so the bytes behind a URL
  // can never change and the response is safe to cache indefinitely.
  headers.set("Cache-Control", "public, max-age=31536000, immutable");
  headers.set("X-Content-Type-Options", "nosniff");

  return new Response(upstream.body, {
    status: upstream.status,
    headers,
  });
}

function forwardHeaders(request: NextRequest): HeadersInit {
  const headers: Record<string, string> = {};

  for (const header of ["if-none-match", "if-modified-since", "range", "accept"]) {
    const value = request.headers.get(header);
    if (value) headers[header] = value;
  }
  return headers;
}
