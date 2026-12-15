FROM node:24-bookworm-slim AS build
WORKDIR /player

COPY package.json package-lock.json ./
RUN --mount=type=cache,target=/root/.npm npm ci --no-audit --no-fund

COPY src/ ./src/
RUN npm run build

FROM nginx:alpine
COPY index.html debug.html /usr/share/nginx/html/
COPY --from=build /player/player.js /player/debug.js /usr/share/nginx/html/
