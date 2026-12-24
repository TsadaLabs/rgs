FROM golang:1.27.5-alpine AS builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -mod=readonly -trimpath -o /out/rgs ./cmd/rgs

RUN sh scripts/go-notices.sh

FROM alpine:3.23 AS runtime
LABEL org.opencontainers.image.licenses="AGPL-3.0-only"
COPY LICENSE COPYRIGHT.md THIRD_PARTY_NOTICES.md DISCLAIMER.md CODE_OF_CONDUCT.md /usr/share/doc/open-rgs/
COPY --from=builder /legal/ /usr/share/doc/open-rgs/
COPY --from=builder /out/rgs /usr/local/bin/rgs
RUN mkdir /assets && chown 65532:65532 /assets
USER 65532:65532
ENTRYPOINT ["rgs"]
CMD ["serve"]

FROM node:24-alpine AS ui
WORKDIR /app
ENV NUXT_TELEMETRY_DISABLED=1
COPY apps/admin/package*.json ./
RUN npm ci --no-fund --no-audit
COPY scripts/npm-notices.mjs /tmp/
COPY apps/admin/app app
COPY apps/admin/nuxt.config.ts .
RUN RGS_BUILD_NOTICES=1 npm run build && node /tmp/npm-notices.mjs

FROM runtime AS console
COPY --from=ui /legal/ /usr/share/doc/open-rgs/
COPY --from=ui /app/.output/public /admin
COPY --from=ui /legal/client-notices.txt /admin/legal/client-notices.txt
COPY LICENSE COPYRIGHT.md THIRD_PARTY_NOTICES.md /admin/legal/
COPY examples/orchard/web/*.svg /admin/orchard/
CMD ["admin"]

FROM builder AS buildinfo
RUN go version -m /out/rgs > /out/buildinfo.txt

FROM scratch AS artifacts
COPY --from=buildinfo /out/ /
COPY --from=console /admin /admin
COPY --from=console /usr/share/doc/open-rgs/ /legal/

FROM runtime AS api
