FROM node:22 AS build
WORKDIR /player

COPY package.json package-lock.json ./
RUN npm ci

COPY src/ ./src/
RUN npm run build

FROM nginx:alpine
COPY index.html debug.html /usr/share/nginx/html/
COPY --from=build /player/player.js /player/debug.js /usr/share/nginx/html/
