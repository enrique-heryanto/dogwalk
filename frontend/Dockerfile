# Build stage: Vite reads frontend/.env (VITE_*) at build time.
FROM node:24.18.0-alpine AS builder

WORKDIR /src

COPY package.json package-lock.json ./
RUN npm ci

COPY . .
RUN npm run build

# Runtime stage: static files behind nginx, which also proxies the API.
FROM nginx:1.30.3-alpine

COPY nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=builder /src/dist /usr/share/nginx/html

EXPOSE 80
