# Build: docker build -t edumetrics-api .
# Run:   docker run -p 8080:8080 edumetrics-api
FROM golang:1.24-alpine AS build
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
COPY --from=build /out/api /app/api
COPY data/indicators/catalog.yaml /app/data/indicators/catalog.yaml
ENV EDUMETRICS_CATALOG=/app/data/indicators/catalog.yaml PORT=8080
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/app/api"]
