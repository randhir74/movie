# syntax=docker/dockerfile:1
# Production image for one portal app, using Next.js standalone output.
#   docker build --build-arg APP=investor_portal -t filmxfund-investor .
#   docker build --build-arg APP=partner_portal  -t filmxfund-partner .
#   docker run -p 3000:3000 -e BACKEND_URL=http://api:8080 filmxfund-investor
# Note: rewrites are resolved at build time, so pass BACKEND_URL as a build arg too.

FROM node:22-alpine AS base
RUN corepack enable
WORKDIR /app

FROM base AS deps
COPY package.json pnpm-lock.yaml pnpm-workspace.yaml ./
COPY shared/package.json shared/
COPY investor_portal/package.json investor_portal/
COPY partner_portal/package.json partner_portal/
RUN pnpm install --frozen-lockfile

FROM base AS build
ARG APP=investor_portal
ARG BACKEND_URL=http://localhost:8080
ARG NEXT_PUBLIC_SITE_URL=http://localhost:3000
ENV BACKEND_URL=$BACKEND_URL NEXT_PUBLIC_SITE_URL=$NEXT_PUBLIC_SITE_URL NEXT_TELEMETRY_DISABLED=1
COPY --from=deps /app ./
COPY . .
RUN pnpm --filter "$APP" build

FROM node:22-alpine AS runner
ARG APP=investor_portal
WORKDIR /app
ENV APP=$APP NODE_ENV=production NEXT_TELEMETRY_DISABLED=1 PORT=3000 HOSTNAME=0.0.0.0
RUN addgroup -S nodejs && adduser -S nextjs -G nodejs
# The standalone output mirrors the workspace layout: the server is at $APP/server.js.
# The app's build script has already copied its static assets in (scripts/prepare-standalone.mjs).
COPY --from=build --chown=nextjs:nodejs /app/$APP/.next/standalone ./
USER nextjs
EXPOSE 3000
CMD ["sh", "-c", "node \"$APP/server.js\""]
