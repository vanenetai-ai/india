# =========================
# Stage 1: build
# =========================
FROM golang:1.22-alpine AS builder

RUN apk add --no-cache build-base

WORKDIR /src
COPY go.mod ./
# 如果存在 go.sum 则一起拷贝（容错处理）
COPY go.su[m] ./

COPY . .
# CGO 用于 sqlite，启用
ENV CGO_ENABLED=1
# tidy 会拉取依赖并生成 go.sum；之后构建
RUN go mod tidy && go build -o /out/server ./cmd/server

# =========================
# Stage 2: runtime
# =========================
FROM alpine:3.20

RUN apk add --no-cache ca-certificates tzdata sqlite-libs wget

WORKDIR /app
COPY --from=builder /out/server /app/server
COPY .env.example /app/.env.example

ENV APP_PORT=8080
ENV TZ=Asia/Kolkata

EXPOSE 8080
VOLUME ["/app/data"]

CMD ["/app/server"]
