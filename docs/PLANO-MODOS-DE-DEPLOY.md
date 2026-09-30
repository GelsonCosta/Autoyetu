# Plano — Modos de Deploy e Arquitetura Modular

> Objectivo: o Autoyetu tem de instalar-se numa máquina fraca de uma organização **e** escalar como
> serviço multi-inquilino, sem duas bases de código. Este documento diagnostica o que trava isso
> hoje, decide as quatro questões em aberto e ordena o trabalho.

---

## 1. Diagnóstico — o que existe hoje

### O que já está bem

| Peça | Estado |
|---|---|
| Separação api/worker | `app.Bootstrap(cfg, isWorker bool)` já isola os dois papéis |
| Fila com recuperação | `BRPOPLPUSH` + lista `workflow:processing` + `RequeueStaleProcessingJobs` |
| Lock de execução | `redis.AcquireLock(ctx, execID, 2*time.Minute)` em `engine.go:231` |
| Lock de cron | `scheduler.go:171`, TTL 1 minuto por disparo |
| Três adaptadores de blob | `pkg/storage`: `filesystem`, `memory`, `s3` |
| Modo auto-hospedado (auth) | `ALLOW_PUBLIC_REGISTRATION` + `REQUIRE_EMAIL_VERIFICATION` já implementados |
| Validação de segredos no arranque | `config.Validate()` recusa segredos públicos |
| WS sem eco | `Broadcast` publica no Redis **e retorna**; quem entrega é o `subscribeRedis`. Sem duplicados |

O trabalho de modo auto-hospedado já feito (auth) é exactamente o precedente certo: em vez de um
`SELF_HOSTED=true` monolítico, dois booleanos independentes que dizem o que fazem. O deploy deve
seguir o mesmo princípio.

### O que trava

**B1 — O schema é aplicado no arranque, por cada processo.**
`app.go:64-115` corre `AutoMigrate` de 19 modelos mais DDL crua (`CREATE EXTENSION vector`,
`ALTER TABLE ... ADD COLUMN IF NOT EXISTS`, `DROP NOT NULL`) em cada boot, de cada processo.
Consequências: dois contentores a arrancar em simultâneo correm DDL concorrente sobre as mesmas
tabelas; o arranque fica lento e imprevisível à medida que a base cresce; e não há forma de
preparar a base *antes* de subir o código novo — o que torna qualquer actualização num salto.

Agrava: `Taskfile.yml:181-191` chama `go run ./cmd/migrate`, e **`cmd/migrate` não existe** (só há
`api`, `seed`, `seed_gmail`, `worker`, `migrate_workspaces`). Os comandos `task db:migrate` e
`task db:migrate:down` estão quebrados.

**B2 — Não existe modo de processo único.**
`cmd/api/main.go` cria o pool com `NewWorkerPool(0, nil, nil, wsHub)` e **nunca chama `Start()`**.
O Recovery, Retention e Integrity vivem em `cmd/worker/main.go`, não no `Bootstrap`. Logo, hoje a
instalação mínima é **quatro processos**: `api` + `worker` + Postgres + Redis. Para uma máquina
fraca de uma organização, isso é o dobro do necessário.

**B3 — O Redis é obrigatório na prática, mas o código finge que é opcional.**
`app.go:122` faz `log.Printf("Aviso: Redis indisponível...")` e continua. Mas `pool.Submit`
(`pool.go:106-111`) falha sem Redis, e `engine.go:231` devolve `"já está a ser processada"` quando
`AcquireLock` devolve token vazio. O resultado é um serviço que **arranca e não executa nada** —
que é a pior das duas falhas possíveis. Ou é obrigatório (recusar arrancar), ou é mesmo opcional
(implementar o caminho alternativo). Hoje é nenhum dos dois.

**B4 — Os blobs vão para disco local por omissão.**
`pkg/storage/manager.go:17-18` cai em `./data/blobs`. Com uma réplica só, é a escolha certa. Com
duas, um ficheiro escrito pelo worker na máquina A é invisível para a API na máquina B. Não há
variável de configuração que escolha o adaptador — só `AUTOYETU_BLOB_DIR`.

**B5 — O scheduler duplica com mais de uma réplica da API.**
`scheduler.addJob` toma o lock certo (`scheduler.go:171`), mas `checkWaitingExecutions`
(`scheduler.go:101-132`) faz `SELECT` das execuções `WAITING` vencidas e re-enfileira **sem lock
nenhum**. Duas réplicas da API retomam a mesma execução; o lock do engine apanha a duplicação, mas
depois de trabalho desperdiçado e de um `UPDATE` em corrida.

**B6 — Não há artefacto de deploy.**
Nenhum `Dockerfile` no repositório. `docker-compose.yml` sobe só infraestrutura e diz no cabeçalho
que é para desenvolvimento. `pgbouncer.ini` usa `auth_type = trust`. Não há reverse proxy, nem
unidade systemd, nem serviço Windows, nem política de backup. O SPA é compilado para `/app/`, a API
serve `/api` e o WebSocket é `/api/ws` (`router.go:106-134`) — ou seja, **a topologia de origem
única já está assumida**, só falta a peça que a serve.

---

## 2. As quatro decisões

### 2.1 PostgreSQL ou SQL Server? → **PostgreSQL 16 + pgvector**

Não é uma decisão renhida, e o código já a tomou. Trocar para SQL Server obrigaria a reescrever:

| Onde | O quê | Equivalente em SQL Server |
|---|---|---|
| `app.go:92-95` | `CREATE EXTENSION vector` + `tsvector` gerado + índice GIN | **Não existe.** Sem pgvector, a busca semântica (`pgvector_store.go`) teria de sair para outro serviço |
| `ai_agent/tools_executor.go:715` | `websearch_to_tsquery` + fusão RRF com rank semântico | Full-text próprio, sintaxe diferente, sem fusão nativa |
| `credential/service.go:92,162` | `snapshot::text ILIKE ?` | `CAST(... AS NVARCHAR(MAX))`, over `JSON_VALUE` |
| `custom_node/handler.go:329`, `engine_state.go:104` | `descriptor->>'type'`, `id::text` | `JSON_VALUE(descriptor,'$.type')`, `CAST(id AS ...)` |
| `app.go:22`, `cmd/seed/main.go:18` | `gorm.io/driver/postgres` | Driver diferente em dois pontos de entrada |

São 10 chamadas de SQL cru específico de Postgres mais o pgvector. E o custo não é só de escrita:
SQL Server implica licença (o Postgres não), exige tipicamente 2 GB de RAM só para arrancar (contra
~200 MB de um Postgres afinado), e é mais pesado de operar em Linux. Para o alvo declarado —
máquina fraca de uma organização — é a escolha errada em todos os eixos.

**Corolário:** não construir uma abstracção de motor de base de dados. O GORM dá a ilusão de que
sair do Postgres é barato; as 10 consultas acima mostram que não é. `DB_PROVIDER` seria código morto
a manter para sempre, a pagar por uma porta que ninguém vai atravessar.

**O que fazer em vez disso:** assumir Postgres como dependência dura e tirar partido disso — o resto
deste plano apoia-se exactamente nessa garantia.

---

### 2.2 Redis ou cache no servidor? → **Depende do modo. É a decisão central.**

Inventário do que o Redis faz hoje, nas 135 chamadas de 24 ficheiros:

| Uso | Crítico? | Equivalente nativo do Postgres |
|---|---|---|
| Fila `workflow:jobs` | **Sim** — sem ela não há execuções | `SELECT ... FOR UPDATE SKIP LOCKED` |
| Lock de execução `lock:<id>` | **Sim** | `pg_try_advisory_lock` |
| Snapshot `wf:snapshot:*` | Não — já cai para a BD (`pool.go:247`) | cache já existente |
| Idempotência `idem:*` | Não — `GetStepResult` já aceita `checkPostgres bool` | tabela `step_results` (já é um model) |
| Métricas e contadores | Não | tabela, ou zero |
| Pub/Sub WS `ws:events` | Só multiprocesso | já cai para `localBroadcast` quando `Client == nil` |
| Pub/Sub `custom_nodes:updates` | Só multiprocesso | polling, ou reinício |
| Lock do cron | Só com várias APIs | `pg_try_advisory_lock` |

**Todos os usos têm equivalente nativo no Postgres — que já é dependência dura.** O Redis não
acrescenta nenhuma capacidade que o Modo A precise; acrescenta uma segunda dependência dura, um
segundo processo para vigiar e um segundo sítio onde o estado pode dessincronizar.

**Decisão:**

- **Modo A (Instalação Única): sem Redis.** Fila, locks e pub/sub em Postgres.
- **Modo B (Serviço): com Redis**, exactamente como hoje — porque aí a latência da fila e o *fan-out*
  de WebSocket entre N réplicas passam a valer o processo extra.

**A armadilha a evitar:** `LISTEN`/`NOTIFY` **não funciona através do PgBouncer em modo
transaction.** O `LISTEN` é de sessão; o pooler encaminha cada transacção para um backend diferente.
Como o Modo A não usa PgBouncer (ver 2.3) o problema não se põe — mas tem de ficar escrito, porque
é o erro que alguém comete ao acrescentar PgBouncer ao Modo A mais tarde.

**E o realismo da implementação:** não é preciso abstrair as 135 chamadas. A maioria já tem guarda
`if redis.Client == nil { return }` — `IncrMetric`, `GetMetric`, `PublishEvent` no-opam sozinhos, e
o hub de WebSocket já cai para local. O trabalho real são **quatro pontos**:

1. fila — canal em processo (Modo A, processo único) ou tabela com `SKIP LOCKED` (Modo A, partido)
2. locks — `pg_try_advisory_lock`
3. pub/sub — já resolvido pelo fallback existente no hub
4. idempotência — ligar o `checkPostgres` que já existe

**A durabilidade do Modo A não precisa de fila persistente:** os jobs já nascem como linha
`Execution` com estado `QUEUED` *antes* de entrarem na fila (`app.go:181-188`), e o
`RecoveryAgent.RecoverStuckExecutions` já re-enfileira execuções `QUEUED` presas há mais de 5
minutos. Uma fila em memória que se perde num reinício é **integralmente recuperada pelo agente que
já existe**. Basta baixar o limiar de 5 minutos no Modo A.

---

### 2.3 PgBouncer? → **Só no Modo B, e só acima de um limiar**

Hoje `DB_MAX_OPEN_CONNS` tem default 50 (`config.go:156`). `postgres:16-alpine` traz
`max_connections = 100`.

```
1 API  × 50  =  50
1 worker × 50 = 100    →  já no limite
2 workers     = 150    →  recusa ligações
```

**Modo A: não.** Um processo só, com `DB_MAX_OPEN_CONNS` a 15-20, cabe folgado em 100. O PgBouncer
seria um terceiro processo a consumir RAM e a ser vigiado, para resolver um problema que não existe.

**Modo B: sim, quando** `(réplicas_api + réplicas_worker) × DB_MAX_OPEN_CONNS > max_connections`
do Postgres. Com PgBouncer em modo transaction, `default_pool_size` passa a ser o número que conta.

**Requisitos que já estão cumpridos e ficam documentados como obrigatórios:**
- `DB_PREPARE_STMT=false` — já é o default, e é obrigatório: prepared statements são de sessão e o
  modo transaction reencaminha cada transacção.
- `ignore_startup_parameters = extra_float_digits, search_path, application_name, prefer_simple_protocol`
  — já presente em `pgbouncer.ini:36`.
- `auth_type = trust` **tem de sair** antes de qualquer uso a sério — `scram-sha-256` com userlist
  montado do ambiente, como o próprio ficheiro avisa nas linhas 1-9.

**Requisito novo que depende de B1:** com PgBouncer em modo transaction e N réplicas, o
`AutoMigrate` do arranque passa a ser DDL concorrente através de um pooler. Isto não é um risco
teórico — é a razão pela qual **B1 tem de ser resolvido antes de o Modo B existir.**

---

### 2.4 Vários workers + API, ou API + worker único? → **Os dois, por modo**

| | Modo A — Instalação Única | Modo B — Serviço |
|---|---|---|
| Processos | **1** (API faz tudo) | **N API + M worker** |
| Pool de workers | N goroutines no processo da API | M processos dedicados |
| Scheduler | no processo | **numa réplica eleita** (lock) |
| Recovery / Retention / Integrity | no processo | em cada worker (lock por execução) |
| Postgres | 1 | 1 (+ réplica de leitura, opcional) |
| Redis | não | sim |
| PgBouncer | não | sim |
| Blobs | filesystem | S3 / MinIO |
| Proxy | Caddy: `/app` estático + `/api` → Go | idem, + balanceamento |

Hoje o código não suporta a coluna da esquerda. O que falta, concretamente:

1. `Bootstrap(cfg, isWorker bool)` → `Bootstrap(cfg, mode)`, com `allinone | api | worker`.
2. Mover a construção do `RecoveryAgent`, `RetentionService` e `IntegrityChecker` de
   `cmd/worker/main.go:81-91` para dentro do `Bootstrap`, ligados por modo. São 11 linhas em cada
   sítio — o trabalho é de arrumação, não de engenharia.
3. No Modo A, o pool arranca com `WORKER_POOL_SIZE > 0` dentro da API, e o scheduler arranca no
   mesmo processo (o que já acontece).

Nota: `SANDBOX_POOL_SIZE` (QuickJS, default 8) e `WORKER_POOL_SIZE` competem pela mesma CPU. Numa
máquina de 2 vCPU, a soma dos dois acima de ~6 degrada os dois. Vira orientação de configuração, não
código.

---

## 3. Bloqueadores, por ordem de dependência

A ordem não é arbitrária: cada um desbloqueia o seguinte.

| # | Bloqueador | Porque tem de vir antes |
|---|---|---|
| **B1** | Migrações versionadas; tirar o DDL do arranque | Multiprocesso, PgBouncer e actualizações sem paragem dependem todos disto |
| **B2** | `DEPLOY_MODE` e fusão api+worker | É o Modo A inteiro; sem isto não há "máquina fraca" |
| **B3** | Broker Postgres (ou Redis declarado obrigatório) | Elimina o serviço que arranca e não executa nada |
| **B4** | Adaptador de blobs explícito por configuração | Um deploy multi-réplica que perde ficheiros é pior que um que não arranca |
| **B5** | Lock distribuído no scheduler | Sem isto, escalar a API parte execuções agendadas |
| **B6** | Empacotamento: Dockerfile, compose de produção, Caddy, backup | É o que transforma "corre na minha máquina" em "instala-se" |

---

## 4. Fases

### F0 — Migrações e arranque limpo *(desbloqueia tudo)*
- Introduzir `cmd/migrate` a sério (goose ou golang-migrate) e corrigir o `Taskfile`.
- Converter as 19 entradas de `AutoMigrate` + a DDL crua de `app.go:90-115` em migrações numeradas.
- `DB_AUTO_MIGRATE` (default `false` em produção, `true` em desenvolvimento) — o Modo A pode
  mantê-lo ligado pela comodidade, o Modo B desliga-o e corre `migrate up` como passo próprio.
- **Aceitação:** dois processos a arrancar em simultâneo contra uma base vazia; um aplica, o outro
  não faz nada. Sem erro.

### F1 — Modo A: processo único *(maior ganho, menor custo)*
- `DEPLOY_MODE=allinone|api|worker`; `Bootstrap` passa a receber o modo.
- Mover Recovery/Retention/Integrity para o `Bootstrap`.
- `DB_MAX_OPEN_CONNS` default derivado do modo (20 no Modo A, 50 no Modo B).
- **Aceitação:** `./autoyetu` com `DATABASE_URL` apontado a um Postgres 16 + pgvector; painel abre,
  workflow executa, cron dispara. **Sem Redis e sem segundo processo.**

### F2 — Broker com dois backends
- Interface única (enfileirar, retirar, confirmar, lock, publicar) com `redis` e `postgres`.
- Backend Postgres: tabela de fila com `FOR UPDATE SKIP LOCKED`, `pg_try_advisory_lock`, e
  `NOTIFY` **só** na ligação directa (nunca através do PgBouncer).
- Ligar `checkPostgres` na idempotência; contadores de métricas passam a ler do Postgres.
- Baixar o limiar do `RecoveryAgent` no Modo A (5 min → 1 min).
- **Aceitação:** os mesmos testes de execução passam com `broker=postgres` e com `broker=redis`.

### F3 — Empacotamento
- `Dockerfile` multi-stage para os dois binários + imagem do SPA; `docker-compose.prod.yml` com
  healthchecks, limites de memória e segredos por ficheiro.
- Caddy à frente: `/app` estático, `/api` → Go, `/api/ws` com upgrade, TLS automático.
- Instalação sem contentores: unidade systemd (Linux) e serviço Windows, com `Restart=on-failure`.
- `pg_dump` diário + blobs; **ensaio de restauro obrigatório** — um backup que nunca foi restaurado
  não é um backup.
- **Aceitação:** instalação limpa numa VM de 2 vCPU / 4 GB, do zero ao primeiro workflow executado,
  seguindo só o README.

### F4 — Modo Serviço
- Réplicas da API atrás do proxy; `PgBouncer` com `scram-sha-256` e userlist do ambiente.
- Blobs em S3/MinIO; `STORAGE_ADAPTER` obrigatório e explícito em produção.
- Locks distribuídos em tudo o que hoje é memória local: scheduler (B5), rate limiters de IA
  (`ai_assistant` 30/min e `node_assistant` 20/min, ambos por instância — com 3 réplicas o limite
  real é 90/min), e o circuit breaker (que o README já admite poder ficar em memória até lá).
- **Aceitação:** derrubar uma réplica da API a meio de uma execução; a execução termina e o painel
  reconecta sem intervenção.

---

## 5. Matriz de configuração

| Variável | Modo A | Modo B |
|---|---|---|
| `DEPLOY_MODE` | `allinone` | `api` / `worker` |
| `DATABASE_URL` | Postgres directo | via PgBouncer |
| `DATABASE_DIRECT_URL` | *(não usado)* | ligação directa, para `NOTIFY` e migrações |
| `REDIS_URL` | *(vazio)* | obrigatório |
| `BROKER` | `postgres` | `redis` |
| `DB_AUTO_MIGRATE` | `true` | `false` |
| `DB_MAX_OPEN_CONNS` | 20 | 50 |
| `DB_PREPARE_STMT` | `false` | `false` (obrigatório com PgBouncer) |
| `WORKER_POOL_SIZE` | 4 | 10–20 |
| `SANDBOX_POOL_SIZE` | 4 | 8 |
| `STORAGE_ADAPTER` | `filesystem` | `s3` |
| `ALLOW_PUBLIC_REGISTRATION` | `false` | conforme |
| `REQUIRE_EMAIL_VERIFICATION` | `false` | conforme |

---

## 6. O que não fazer

- **Abstracção de motor SQL** (`DB_PROVIDER`). Ver 2.1: 10 pontos de SQL específico, pgvector sem
  equivalente, e a licença do SQL Server. Custo permanente, benefício nulo.
- **Kubernetes.** O Modo B é "N réplicas atrás de um proxy" — dois ficheiros de compose e um Caddy
  fazem isso numa organização. O K8s acrescenta superfície operacional sem resolver nada que esteja
  na lista de bloqueadores.
- **Micro-serviços.** A API e o worker partilham `Engine`, `NodeRegistry` e todos os executores. A
  fronteira entre os dois é um `bool` no `Bootstrap`, e deve continuar a ser isso.
- **Duas bases de código ou dois binários por modo.** Um binário, um `DEPLOY_MODE`. É a diferença
  entre dois modos e duas aplicações.
- **Guardas `if redis.Client == nil` espalhadas a mais sítios.** Já existem em quantidade suficiente
  para esconder falhas (ver B3). Depois de F2, o Redis é uma escolha explícita, não uma ausência.

---

## 7. Resumo

| Questão | Resposta |
|---|---|
| Pg ou SQL Server? | **PostgreSQL.** pgvector, tsvector, 10 pontos de SQL cru e a licença decidem sozinhos |
| Redis ou cache no servidor? | **Redis no Modo B; Postgres no Modo A.** Todos os usos do Redis têm equivalente nativo, e o Postgres já é dependência dura |
| PgBouncer? | **Só no Modo B**, acima do limiar `processos × pool > max_connections`. Nunca com `auth_type = trust`, sempre com `DB_PREPARE_STMT=false` |
| Vários workers ou worker único? | **Worker único no Modo A** (1 processo faz tudo); **N API + M workers no Modo B** |

O maior ganho pelo menor custo é **F1**: o Modo A colapsa quatro processos em dois. O maior risco
ignorado é **B1**: enquanto o schema for aplicado no arranque por cada processo, nenhum dos modos
escala nem se actualiza em segurança.
