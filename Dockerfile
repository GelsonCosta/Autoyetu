# syntax=docker/dockerfile:1
#
# Imagem da plataforma: cliente web compilado, serviço de interface e processo
# de execução, mais os dois utilitários de linha de comando.
#
# O que se pretende com esta imagem é que a instalação numa máquina de PME se
# resuma a dois processos da aplicação e dois serviços de suporte (PostgreSQL e
# Redis), sem orquestrador de contentores e sem proxy inverso obrigatório.
# O serviço serve o próprio cliente web a partir de /app, na mesma origem da
# interface de programação, o que mantém a sessão num cookie inacessível a
# código do cliente e dispensa configuração de origens cruzadas.
#
# Construção:
#     docker build -t autoyetu .
#
# O contexto de construção é a raiz do repositório, porque a imagem precisa das
# duas pastas: frontend/ para compilar o cliente e backend/ para compilar o
# serviço.

# ═══════════════════════════════════════════════════════════════════════════
#  Etapa 1 — cliente web
# ═══════════════════════════════════════════════════════════════════════════
FROM oven/bun:1-alpine AS cliente

WORKDIR /src

# As dependências primeiro, sozinhas: enquanto estes dois ficheiros não mudarem,
# esta camada é reutilizada e não se reinstala nada.
COPY frontend/package.json frontend/bun.lock* ./
RUN bun install

COPY frontend/ ./
RUN bun run build


# ═══════════════════════════════════════════════════════════════════════════
#  Etapa 2 — serviço
# ═══════════════════════════════════════════════════════════════════════════
FROM golang:1.25-alpine AS servico

# O node de código executa JavaScript numa máquina virtual QuickJS que é
# compilada em C, pelo que a compilação exige CGO e um compilador de C. É
# também por isso que a imagem final não pode ser "scratch": o binário fica
# ligado à biblioteca C do sistema onde foi construído, e é por isso que as
# duas etapas usam Alpine, para que a ligação seja a musl em ambas.
RUN apk add --no-cache build-base

WORKDIR /src
COPY backend/go.mod backend/go.sum ./
RUN go mod download

COPY backend/ ./

ENV CGO_ENABLED=1
RUN go build -trimpath -ldflags="-s -w" -o /out/autoyetu-api     ./cmd/api \
 && go build -trimpath -ldflags="-s -w" -o /out/autoyetu-worker  ./cmd/worker \
 && go build -trimpath -ldflags="-s -w" -o /out/autoyetu-migrate ./cmd/migrate \
 && go build -trimpath -ldflags="-s -w" -o /out/autoyetu-seed    ./cmd/seed


# ═══════════════════════════════════════════════════════════════════════════
#  Etapa 3 — imagem final
# ═══════════════════════════════════════════════════════════════════════════
FROM alpine:3.20

# tzdata porque os agendamentos são expressões de calendário e um fuso em falta
# desloca-os; wget para a verificação de saúde; ca-certificates porque o
# processo de execução fala com serviços externos por HTTPS.
RUN apk add --no-cache ca-certificates tzdata wget \
 && adduser -D -u 10001 -h /app autoyetu

WORKDIR /app

COPY --from=servico /out/autoyetu-api /out/autoyetu-worker /out/autoyetu-migrate /out/autoyetu-seed /app/
COPY --from=servico /src/templates ./templates
COPY --from=cliente /src/dist ./web

# SPA_DIR é o que faz o serviço servir o cliente web. Sem esta variável, /app
# encaminha para o servidor de desenvolvimento do cliente, que não existe aqui.
ENV SPA_DIR=/app/web \
    AUTOYETU_BLOB_DIR=/dados/blobs \
    GIN_MODE=release \
    APP_ENV=production

# Os dados binários produzidos pelos workflows ficam num volume, para
# sobreviverem à substituição da imagem.
RUN mkdir -p /dados/blobs && chown -R autoyetu:autoyetu /dados /app

USER autoyetu

EXPOSE 8080

HEALTHCHECK --interval=30s --timeout=5s --start-period=20s --retries=3 \
  CMD wget -q --spider http://127.0.0.1:8080/healthz || exit 1

# O processo predefinido é o da interface. O processo de execução usa o mesmo
# código mas outro binário, /app/autoyetu-worker, e é declarado no
# docker-compose.prod.yml como um segundo serviço sobre esta mesma imagem.
CMD ["/app/autoyetu-api"]
