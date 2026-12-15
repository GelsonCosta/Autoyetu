# Instalação

Este documento é o único recurso necessário para instalar a plataforma numa
máquina limpa. O ensaio de instalação do Capítulo IV consiste em segui-lo do
princípio ao fim e cronometrar, pelo que qualquer passo que falte aqui invalida
a medição da simplicidade de operação.

## O que é preciso

**Máquina.** Um servidor com 2 núcleos virtuais e 4 GB de memória é o perfil de
referência. É o perfil de uma máquina virtual de entrada de gama, e corresponde
ao perfil de PME identificado no Capítulo I.

**Software.** Uma das duas vias:

- **Via com contentores:** Docker e o plugin `docker compose`.
- **Via sem contentores:** PostgreSQL 16 com a extensão `pgvector`, Redis 7, e
  os binários da plataforma compilados para o sistema de destino.

Não é necessário orquestrador de contentores, nem proxy inverso, nem
ferramentas de infraestrutura como código.

**Rede.** Acesso à Internet apenas para alcançar os serviços externos que os
workflows usarem. A plataforma funciona sem Internet para tudo o resto.

---

## Via com contentores

### 1. Obter o código e construir a imagem

```bash
git clone <repositório> autoyetu
cd autoyetu
docker build -t autoyetu:local .
```

A construção compila o cliente web, o serviço de interface, o processo de
execução e os utilitários de linha de comando. Demora alguns minutos na primeira
vez e fica em cache nas seguintes.

### 2. Preparar a configuração

```bash
cp .env.example .env.prod
```

Preencher, no mínimo, estas quatro variáveis:

| Variável | O que é | Como gerar |
|---|---|---|
| `POSTGRES_PASSWORD` | Palavra-passe da base de dados | `openssl rand -base64 24` |
| `JWT_SECRET` | Assina as sessões. Mínimo 32 caracteres | `openssl rand -base64 48` |
| `ENCRYPTION_KEY` | Cifra as credenciais guardadas. Exatamente 32 caracteres | `openssl rand -base64 24` |
| `APP_PUBLIC_URL` | Endereço que o utilizador abre, terminado em `/app` | `https://exemplo.co.ao/app` |

Com `APP_ENV=production`, o serviço **recusa arrancar** enquanto os segredos
forem os valores de exemplo do repositório. É deliberado: um segredo público
torna as sessões forjáveis e as credenciais guardadas decifráveis, e falhar no
arranque é preferível a falhar em silêncio.

### 3. Levantar

```bash
docker compose -f docker-compose.prod.yml --env-file .env.prod up -d
```

### 4. Preparar a base de dados

```bash
docker compose -f docker-compose.prod.yml --env-file .env.prod \
  exec api /app/autoyetu-migrate
```

O comando aplica o esquema. É idempotente: correr duas vezes não faz mal.

### 5. Criar a primeira conta

```bash
docker compose -f docker-compose.prod.yml --env-file .env.prod \
  exec -e SEED_ADMIN_EMAIL=admin@exemplo.co.ao \
       -e SEED_ADMIN_PASSWORD=<palavra-passe-forte> \
       api /app/autoyetu-seed
```

### 6. Confirmar que arrancou

```bash
curl http://localhost:8080/healthz
```

Deve responder `{"estado":"ok"}`. Depois, abrir `http://<servidor>/app` no
navegador e entrar com a conta criada no passo anterior.

---

## Via sem contentores

Para instalações onde os contentores não são uma opção.

### 1. Compilar

```bash
cd backend
CGO_ENABLED=1 go build -o ../dist/autoyetu-api     ./cmd/api
CGO_ENABLED=1 go build -o ../dist/autoyetu-worker  ./cmd/worker
CGO_ENABLED=1 go build -o ../dist/autoyetu-migrate ./cmd/migrate
CGO_ENABLED=1 go build -o ../dist/autoyetu-seed    ./cmd/seed
```

A compilação exige `CGO_ENABLED=1` e um compilador de C, porque o node de
execução de código usa uma máquina virtual JavaScript compilada em C.

### 2. Compilar o cliente web

```bash
cd frontend
bun install
bun run build
```

O resultado fica em `frontend/dist`.

### 3. Preparar as dependências

Instalar PostgreSQL 16 com a extensão `pgvector` e Redis 7 pelos mecanismos do
sistema de destino. O Redis deve ter a persistência ligada:

```
redis-server --appendonly yes --appendfsync everysec
```

A cache guarda a fila de trabalho, os bloqueios de execução e o registo de
idempotência de que depende a retoma sem repetição. Sem persistência, um
reinício perde essa informação.

### 4. Configurar e arrancar

```bash
export APP_ENV=production
export DATABASE_URL='postgres://utilizador:palavra-passe@localhost:5432/autoyetu?sslmode=disable'
export REDIS_URL='localhost:6379'
export JWT_SECRET='<32 ou mais caracteres>'
export ENCRYPTION_KEY='<exatamente 32 caracteres>'
export APP_PUBLIC_URL='http://<servidor>/app'
export SPA_DIR='/caminho/para/frontend/dist'
export AUTOYETU_BLOB_DIR='/var/lib/autoyetu/blobs'

mkdir -p "$AUTOYETU_BLOB_DIR"

./autoyetu-migrate
SEED_ADMIN_EMAIL=admin@exemplo.co.ao SEED_ADMIN_PASSWORD='<palavra-passe>' ./autoyetu-seed

./autoyetu-api &      # processo da interface
./autoyetu-worker &   # processo de execução
```

`SPA_DIR` é o que faz o serviço servir o cliente web em `/app`. Sem esta
variável, o pedido a `/app` é encaminhado para o servidor de desenvolvimento do
cliente, que não existe numa instalação.

---

## TLS

O serviço não termina TLS. Numa instalação exposta à Internet, colocar um proxy
inverso à frente, a encaminhar para o porto 8080:

```
exemplo.co.ao {
    encode gzip
    reverse_proxy 127.0.0.1:8080
}
```

O proxy não precisa de distinguir `/app` de `/api`: ambos são servidos pelo
mesmo processo. O `encode gzip` do exemplo é útil porque o cliente web é
constituído por ficheiros grandes e a compressão reduz substancialmente a
transferência numa primeira visita.

Numa rede interna, o TLS pode ser dispensado. Não é recomendável expor o serviço
à Internet sem ele, porque a sessão viaja num cookie.

---

## Cópia de segurança

Duas coisas têm de ser copiadas, e uma delas é fácil de esquecer:

1. **A base de dados**, com `pg_dump`.
2. **A pasta de dados binários** (`AUTOYETU_BLOB_DIR`), ou o volume `blobs` na
   via com contentores. Contém os ficheiros que os workflows produziram e
   consumiram, e não está na base de dados.

**Uma cópia que nunca foi restaurada não é uma cópia.** Antes de confiar nisto,
restaurar para uma máquina diferente e confirmar que a plataforma arranca e
mostra as execuções antigas.

---

## Se algo não funcionar

| Sintoma | Causa provável |
|---|---|
| O serviço não arranca e o log fala de segredos | `JWT_SECRET` ou `ENCRYPTION_KEY` ainda são os valores de exemplo, em ambiente de produção |
| O serviço arranca mas `/app` encaminha para `localhost:3000` | `SPA_DIR` não está definido ou a pasta não tem `index.html` |
| As execuções ficam em `QUEUED` e não avançam | O processo de execução não está a correr, ou não alcança o Redis |
| As execuções falham com erro de ligação à base de dados | A base de dados ainda não está pronta; esperar e tentar de novo |
| O registo público está aberto sem se querer | `INSTALLATION_MODE` não está definido, ou tem um valor não reconhecido. Em produção o serviço recusa arrancar |
| Os agendamentos disparam à hora errada | Falta o `tzdata` na imagem, ou o fuso do contentor não está definido |
