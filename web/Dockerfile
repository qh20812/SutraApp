FROM node:24-alpine@sha256:deb5d6677935319519001805859a80efb24b45a7e9e291f574809f3b938eba6f AS deps

WORKDIR /app

COPY package.json package-lock.json ./
RUN npm ci

FROM node:24-alpine@sha256:deb5d6677935319519001805859a80efb24b45a7e9e291f574809f3b938eba6f AS builder

WORKDIR /app
ENV NEXT_TELEMETRY_DISABLED=1

COPY --from=deps /app/node_modules ./node_modules
COPY . .
RUN npm run build

FROM node:24-alpine@sha256:deb5d6677935319519001805859a80efb24b45a7e9e291f574809f3b938eba6f AS runner

WORKDIR /app
ENV NODE_ENV=production \
    NEXT_TELEMETRY_DISABLED=1 \
    PORT=3000 \
    HOSTNAME=0.0.0.0

RUN addgroup -S sutraapp && adduser -S -G sutraapp sutraapp

COPY --from=builder --chown=sutraapp:sutraapp /app/public ./public
COPY --from=builder --chown=sutraapp:sutraapp /app/.next/standalone ./
COPY --from=builder --chown=sutraapp:sutraapp /app/.next/static ./.next/static

USER sutraapp
EXPOSE 3000

CMD ["node", "server.js"]
