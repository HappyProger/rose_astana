# syntax=docker/dockerfile:1

# A TLS-inspecting proxy (corporate gateway, a national one, or an antivirus
# with HTTPS scanning) re-signs every request with its own root CA. The host
# trusts it; a container does not, so every registry download fails with
# SELF_SIGNED_CERT_IN_CHAIN. Three ways out, in order of preference:
#
#   1. Drop the CA in this directory as corporate-ca.crt. It is picked up
#      automatically, verification stays on, and no build flag is needed:
#        openssl s_client -showcerts -connect registry.npmjs.org:443 \
#          </dev/null | openssl x509 > frontend/corporate-ca.crt
#      (take the last certificate of the chain — the self-signed root — and
#      check its fingerprint against the one your machine already trusts).
#   2. Pass the same PEM as a build argument, which is what CI would do:
#        docker compose build --build-arg NPM_CA_CERT="$(cat corp-ca.pem)"
#   3. Skip verification for the build only, on a network you trust:
#        docker compose build --build-arg NPM_STRICT_SSL=false
#
# All three default to the secure behaviour, so CI and production builds are
# unaffected and still verify certificates normally.

# ---- dependencies -----------------------------------------------------------
FROM node:22-alpine AS deps

WORKDIR /app

ARG NPM_CA_CERT=""
ARG NPM_STRICT_SSL=true

# The trailing glob is optional on purpose: the CA is local setup, and a
# checkout without one still builds. A wildcard that matches nothing is fine
# as long as the other sources match.
COPY package.json pnpm-lock.yaml pnpm-workspace.yaml corporate-ca.crt* ./

# corepack ships with Node and pins pnpm to the version in packageManager, so
# the image resolves exactly the dependency tree the lockfile describes.
#
# --frozen-lockfile fails rather than silently updating the lockfile: an image
# must never contain a dependency tree the repository does not describe.
RUN --mount=type=cache,target=/pnpm/store <<'SHELL'
set -eu

# The CA can arrive two ways: as a file in the build context, which is what a
# developer behind an intercepting gateway drops next to this Dockerfile, or
# as a build argument, which is what CI would pass. Either keeps verification
# on; the argument wins when both are present.
if [ -z "${NPM_CA_CERT}" ] && [ -f corporate-ca.crt ]; then
    NPM_CA_CERT="$(cat corporate-ca.crt)"
fi

if [ -n "${NPM_CA_CERT}" ]; then
    # Written straight into the trust store rather than installed with apk and
    # update-ca-certificates: apk fetches over the very TLS connection this CA
    # is needed to verify, so "apk add ca-certificates" is precisely the thing
    # that cannot work on an intercepted network.
    printf '%s\n' "${NPM_CA_CERT}" > /usr/local/share/corporate-ca.crt

    # Node verifies against its own compiled-in roots; this extends them, and
    # is what corepack and pnpm end up using.
    export NODE_EXTRA_CA_CERTS=/usr/local/share/corporate-ca.crt

    # The system bundle gets a copy for anything that is not Node.
    cat /usr/local/share/corporate-ca.crt >> /etc/ssl/certs/ca-certificates.crt
fi

# Scoped to this build step, so it is never baked into the published image.
if [ "${NPM_STRICT_SSL}" = "false" ]; then
    # Two separate switches are needed: NODE_TLS_REJECT_UNAUTHORIZED covers
    # corepack's own download, while pnpm reads npm's strict-ssl config for
    # every registry request it makes itself.
    export NODE_TLS_REJECT_UNAUTHORIZED=0
    export NPM_CONFIG_STRICT_SSL=false
fi

corepack enable
pnpm install --frozen-lockfile
SHELL

# ---- build ------------------------------------------------------------------
FROM node:22-alpine AS build

WORKDIR /app

COPY --from=deps /app/node_modules ./node_modules
COPY . .

# Next inlines NEXT_PUBLIC_* into the client bundle at build time, so this
# cannot be supplied at runtime and must be passed as a build argument.
ARG NEXT_PUBLIC_API_URL=http://localhost:8080/api/v1
ARG NEXT_PUBLIC_SITE_URL=https://gulder.kz
ENV NEXT_PUBLIC_API_URL=$NEXT_PUBLIC_API_URL
ENV NEXT_PUBLIC_SITE_URL=$NEXT_PUBLIC_SITE_URL
ENV NEXT_TELEMETRY_DISABLED=1

# This stage reaches the network too — corepack fetches pnpm, and
# next/font/google downloads the font files at build time — so it needs the
# same TLS escape hatches as the dependency stage above.
ARG NPM_CA_CERT=""
ARG NPM_STRICT_SSL=true

RUN <<'SHELL'
set -eu

# The CA can arrive two ways: as a file in the build context, which is what a
# developer behind an intercepting gateway drops next to this Dockerfile, or
# as a build argument, which is what CI would pass. Either keeps verification
# on; the argument wins when both are present.
if [ -z "${NPM_CA_CERT}" ] && [ -f corporate-ca.crt ]; then
    NPM_CA_CERT="$(cat corporate-ca.crt)"
fi

if [ -n "${NPM_CA_CERT}" ]; then
    # Written straight into the trust store rather than installed with apk and
    # update-ca-certificates: apk fetches over the very TLS connection this CA
    # is needed to verify, so "apk add ca-certificates" is precisely the thing
    # that cannot work on an intercepted network.
    printf '%s\n' "${NPM_CA_CERT}" > /usr/local/share/corporate-ca.crt

    # Node verifies against its own compiled-in roots; this extends them, and
    # is what corepack and pnpm end up using.
    export NODE_EXTRA_CA_CERTS=/usr/local/share/corporate-ca.crt

    # The system bundle gets a copy for anything that is not Node.
    cat /usr/local/share/corporate-ca.crt >> /etc/ssl/certs/ca-certificates.crt
fi

if [ "${NPM_STRICT_SSL}" = "false" ]; then
    # Two separate switches are needed: NODE_TLS_REJECT_UNAUTHORIZED covers
    # corepack's own download, while pnpm reads npm's strict-ssl config for
    # every registry request it makes itself.
    export NODE_TLS_REJECT_UNAUTHORIZED=0
    export NPM_CONFIG_STRICT_SSL=false
fi

corepack enable
pnpm build
SHELL

# ---- runtime ----------------------------------------------------------------
FROM node:22-alpine AS runtime

WORKDIR /app

ENV NODE_ENV=production
ENV NEXT_TELEMETRY_DISABLED=1
ENV PORT=3000
ENV HOSTNAME=0.0.0.0

# Running as a dedicated non-root user limits what a compromise of the render
# process can reach.
RUN addgroup -g 1001 -S nodejs && adduser -u 1001 -S nextjs -G nodejs

# `output: standalone` produces a server bundle containing only the modules
# actually imported, so node_modules is not copied at all.
COPY --from=build --chown=nextjs:nodejs /app/.next/standalone ./
COPY --from=build --chown=nextjs:nodejs /app/.next/static ./.next/static
COPY --from=build --chown=nextjs:nodejs /app/public ./public

USER nextjs

EXPOSE 3000

HEALTHCHECK --interval=30s --timeout=5s --start-period=15s --retries=3 \
    CMD node -e "fetch('http://127.0.0.1:3000/').then(r=>process.exit(r.ok?0:1)).catch(()=>process.exit(1))"

CMD ["node", "server.js"]
