# Etapa 1: Build
FROM golang:1.21-alpine AS builder

WORKDIR /app

# Copiar arquivos de dependências
COPY go.mod ./

# Baixar dependências
RUN go mod download

# Copiar código fonte
COPY main.go ./

# Compilar a aplicação
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o stress-test .

# Etapa 2: Imagem final mínima
FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /root/

# Copiar binário da etapa de build
COPY --from=builder /app/stress-test .

# Definir o entrypoint
ENTRYPOINT ["./stress-test"]
