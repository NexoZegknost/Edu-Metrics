# Build: docker build -t edumetrics .
# Run:   docker run -p 8080:8080 edumetrics
# Một ảnh duy nhất: server Go phục vụ API và bản build giao diện React.

FROM node:22-alpine AS web
WORKDIR /src/frontend
COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci
COPY frontend/ ./
COPY backend/api/openapi.yaml /src/backend/api/openapi.yaml
RUN npm run build

# Phiên bản Go phải trùng dòng `go` trong backend/go.mod (CI kiểm tra).
FROM golang:1.27.5-alpine AS api
WORKDIR /src/backend
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
ARG VERSION=dev
RUN CGO_ENABLED=0 go build -trimpath \
    -ldflags "-s -w -X github.com/NexoZegknost/Edu-Metrics/backend/internal/version.Version=${VERSION}" \
    -o /out/api ./cmd/api

# Ảnh chạy tối giản, không shell, chạy bằng user không phải root
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=api /out/api /app/api
COPY --from=web /src/frontend/dist /app/web
COPY data/indicators/catalog.yaml /app/data/indicators/catalog.yaml
ENV EDUMETRICS_CATALOG=/app/data/indicators/catalog.yaml EDUMETRICS_WEB_DIR=/app/web PORT=8080
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/app/api"]
