# Etapa de construcción (Builder)
FROM golang:1.22-bookworm AS builder

# Habilitar CGO para go-sqlite3
ENV CGO_ENABLED=1
ENV GOOS=linux
ENV GOARCH=amd64

WORKDIR /app

# Descargar dependencias primero (aprovecha la caché de Docker)
COPY go.mod go.sum* ./
RUN go mod download || true

# Copiar el código fuente
COPY . .

# Compilar el binario
RUN go build -mod=vendor -ldflags="-s -w" -o sentinel ./cmd/sentinel/

# Etapa de ejecución (Runtime)
FROM debian:bookworm-slim

# Instalar certificados CA, tzdata y wget (usado por el healthcheck)
RUN apt-get update && apt-get install -y ca-certificates tzdata wget && rm -rf /var/lib/apt/lists/*

WORKDIR /app

# Crear directorios necesarios (para logs, base de datos y data de GeoIP)
RUN mkdir -p /app/data /app/logs /var/log/remote

# Copiar el binario compilado desde la etapa anterior
COPY --from=builder /app/sentinel .

# Definir variables de entorno por defecto
ENV SENTINEL_LOG_DIR="/var/log/remote"
ENV SENTINEL_DB_PATH="/app/data/sentinel.db"
ENV SENTINEL_GEOIP_PATH="/app/data/GeoLite2-City.mmdb"
ENV SENTINEL_API_ADDR=":8080"
ENV SENTINEL_WORKERS="4"
ENV SENTINEL_ALLOWED_ORIGINS="https://localhost:8443"

# Exponer el puerto de la API
EXPOSE 8080

# Ejecutar la aplicación
CMD ["./sentinel"]
