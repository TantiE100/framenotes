FROM node:24-alpine@sha256:c20202e30389495313c0525dea9595a486ff2b09dda6bdf40bf95706e2498a54 AS web
WORKDIR /web
RUN corepack enable
COPY web/package.json web/pnpm-lock.yaml web/pnpm-workspace.yaml ./
RUN pnpm install --frozen-lockfile
COPY web/ ./
RUN pnpm build

FROM node:24-bookworm-slim@sha256:f3690d9da7fcdea20facb2f14f08cbd0f6e442164d8b4bae44f11e850597b48f AS modules
WORKDIR /render
RUN corepack enable
COPY render/package.json render/pnpm-lock.yaml render/pnpm-workspace.yaml ./
RUN pnpm install --frozen-lockfile --prod

FROM node:24-bookworm-slim@sha256:f3690d9da7fcdea20facb2f14f08cbd0f6e442164d8b4bae44f11e850597b48f
ENV PLAYWRIGHT_BROWSERS_PATH=/ms-playwright HOME=/tmp NODE_ENV=production PORT=8080 RENDER_PAGE_DIR=/page
WORKDIR /render
COPY --from=modules /render/node_modules ./node_modules
RUN node node_modules/playwright-core/cli.js install --with-deps --only-shell chromium \
  && rm -rf /var/lib/apt/lists/*
COPY render/package.json ./
COPY render/src ./src
COPY --from=web /web/dist /page
USER node
EXPOSE 8080
HEALTHCHECK --interval=5s --timeout=5s --retries=20 CMD node -e "fetch('http://127.0.0.1:8080/health').then(r=>process.exit(r.ok?0:1),()=>process.exit(1))"
CMD ["node", "src/main.ts"]
