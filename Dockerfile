# Etapa 1: compilar la app de React
FROM node:20-alpine AS web
WORKDIR /web
COPY frontend/package*.json ./
RUN npm install
COPY frontend/ ./
RUN npm run build

# Etapa 2: compilar el binario de Go
FROM golang:1.22-alpine AS api
WORKDIR /src
COPY backend/ ./
RUN CGO_ENABLED=0 go build -o /calculator .

# Etapa 3: imagen final mínima (Go sirve la API y el frontend estático)
FROM alpine:3.20
COPY --from=api /calculator /calculator
COPY --from=web /web/dist /static
ENV PORT=8080 STATIC_DIR=/static
EXPOSE 8080
CMD ["/calculator"]
