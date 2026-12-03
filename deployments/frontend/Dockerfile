FROM node:22-alpine AS build
WORKDIR /app

COPY frontend/package*.json ./

RUN --mount=type=secret,id=build_ca,target=/etc/ssl/certs/ca-certificates.crt NODE_EXTRA_CA_CERTS=/etc/ssl/certs/ca-certificates.crt npm ci

COPY frontend/ .
COPY api/openapi.yaml public/api/openapi.yaml

RUN npm run build && chmod -R a+rX /app/dist

FROM nginx:1.28-alpine

COPY deployments/frontend/nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=build /app/dist /usr/share/nginx/html

