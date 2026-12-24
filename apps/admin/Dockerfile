FROM node:24-alpine AS deps
WORKDIR /app
ENV NUXT_TELEMETRY_DISABLED=1
RUN npm install --no-fund --no-audit --ignore-scripts playwright-core@1.66.1 typescript@5.9.3 stake-engine@0.1.32
FROM deps AS browser
RUN apk add --no-cache chromium
COPY browser.mjs onboarding.mjs publishing.mjs instant.mjs storm.mjs ./
USER node
CMD ["node","browser.mjs"]
