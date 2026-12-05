# ─── Stage 1: Build ──────────────────────────────────────────────────────────
FROM node:22-alpine AS builder

WORKDIR /app

# Copy package files and install deps (cached unless package.json changes)
COPY package.json package-lock.json ./
RUN npm ci --frozen-lockfile

# Copy source
COPY . .

# Build — VITE_* bisa di-inject via ARG saat build
ARG VITE_API_BASE_URL=/api
ENV VITE_API_BASE_URL=$VITE_API_BASE_URL
ARG VITE_GTAG_ID=
ENV VITE_GTAG_ID=$VITE_GTAG_ID
ARG VITE_GTM_ID=
ENV VITE_GTM_ID=$VITE_GTM_ID
ARG VITE_GOOGLE_ADS_CONVERSION_LABEL=
ENV VITE_GOOGLE_ADS_CONVERSION_LABEL=$VITE_GOOGLE_ADS_CONVERSION_LABEL

RUN npm run build

# ─── Stage 2: Runtime (Nginx) ─────────────────────────────────────────────────
FROM nginx:1.27-alpine

# Hapus default config
RUN rm /etc/nginx/conf.d/default.conf

# Copy custom nginx config
COPY nginx.conf /etc/nginx/conf.d/app.conf

# Copy built assets dari stage builder
COPY --from=builder /app/dist /usr/share/nginx/html

EXPOSE 80

CMD ["nginx", "-g", "daemon off;"]
