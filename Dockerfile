# syntax=docker/dockerfile:1
# Imagen de producción de Autto: binario estático sobre distroless (~25 MB).

# RUNTIME_IMAGE permite cambiar la base final. Railway no logra ejecutar
# imágenes distroless (falla con «exec container process … No such file or
# directory»); ahí se usa RUNTIME_IMAGE=alpine:3.22.
ARG RUNTIME_IMAGE=gcr.io/distroless/static-debian12:nonroot

FROM node:24-alpine AS web
WORKDIR /src
COPY themes/vitrina/package*.json themes/vitrina/
COPY admin/package*.json admin/
RUN cd themes/vitrina && npm ci && cd ../../admin && npm ci
COPY themes/vitrina themes/vitrina
COPY admin admin
RUN mkdir -p internal/web/admin_dist \
 && cd themes/vitrina && npm run build \
 && cd ../../admin && npm run build

FROM golang:1.27-alpine AS go
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=web /src/themes/vitrina/assets themes/vitrina/assets
COPY --from=web /src/internal/web/admin_dist internal/web/admin_dist
ARG VERSION=docker
RUN CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.version=${VERSION}" -o /autto ./cmd/autto \
 && mkdir /data

FROM ${RUNTIME_IMAGE}
COPY --from=go /autto /autto
# El volumen debe pertenecer al usuario nonroot (65532) para poder escribir.
# Docker ≥ 20.10 permite a usuarios sin privilegios abrir los puertos 80/443 dentro del contenedor.
# /data es el volumen de datos: móntalo con -v (sin VOLUME aquí, porque
# plataformas como Railway rechazan esa instrucción).
COPY --from=go --chown=65532:65532 /data /data
ENV AUTTO_DATA_DIR=/data AUTTO_ADDR=:8080
EXPOSE 8080 80 443
HEALTHCHECK NONE
ENTRYPOINT ["/autto"]
CMD ["serve"]
