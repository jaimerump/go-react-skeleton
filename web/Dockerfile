# Frontend image. Multi-stage:
#   deps        -> install node_modules (cached on package manifests)
#   dev         -> Vite dev server with HMR (the docker-compose/Tilt target)
#   build       -> produce the static production bundle
#   production  -> nginx serving the bundle with SPA fallback

ARG NODE_VERSION=24

# --- deps ---------------------------------------------------------------------
FROM node:${NODE_VERSION}-bookworm-slim AS deps
WORKDIR /app
COPY package.json package-lock.json ./
RUN npm ci

# --- dev ----------------------------------------------------------------------
FROM deps AS dev
COPY . .
EXPOSE 5173
CMD ["npm", "run", "dev"]

# --- build --------------------------------------------------------------------
FROM deps AS build
COPY . .
RUN npm run build

# --- production ---------------------------------------------------------------
FROM nginx:1.27-alpine AS production
COPY nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=build /app/dist /usr/share/nginx/html
EXPOSE 80
