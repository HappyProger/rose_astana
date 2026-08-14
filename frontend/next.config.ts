import type { NextConfig } from "next";
import createNextIntlPlugin from "next-intl/plugin";

const withNextIntl = createNextIntlPlugin("./src/i18n/request.ts");

// The API origin is needed at build time to whitelist the host that serves
// uploaded images. It falls back to the local API so a bare `pnpm build`
// works without a configured environment.
const apiUrl = new URL(
  process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080/api/v1",
);

const nextConfig: NextConfig = {
  // Emits a self-contained server bundle with only the files actually
  // imported, which is what keeps the runtime Docker image small.
  output: "standalone",

  images: {
    remotePatterns: [
      {
        protocol: apiUrl.protocol.replace(":", "") as "http" | "https",
        hostname: apiUrl.hostname,
        port: apiUrl.port,
        // Uploads are the only remote images; narrowing the path stops this
        // site being used as an open image-resizing proxy.
        pathname: "/uploads/**",
      },
    ],
    // AVIF first, WebP as the fallback: both are markedly smaller than JPEG
    // and photography is most of this site's payload.
    formats: ["image/avif", "image/webp"],
  },

  // Strips the header that advertises the framework and version.
  poweredByHeader: false,

  // A trailing-slash difference would split the same page across two URLs
  // for crawlers.
  trailingSlash: false,

  // Uploaded files are proxied by the route handler at app/uploads, not by a
  // rewrite here. With output: "standalone" the rewrite table is resolved at
  // build time and baked into the image, so it would capture whatever
  // API_INTERNAL_URL happened to be during the build — which is nothing, and
  // the proxy would then point every image request at the web container
  // itself. The route handler reads the variable per request instead.

  async headers() {
    return [
      {
        source: "/:path*",
        headers: [
          { key: "X-Content-Type-Options", value: "nosniff" },
          { key: "Referrer-Policy", value: "strict-origin-when-cross-origin" },
          {
            key: "Permissions-Policy",
            value: "camera=(), microphone=(), geolocation=()",
          },
        ],
      },
    ];
  },
};

export default withNextIntl(nextConfig);
