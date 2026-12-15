# Ensaios do Capítulo IV

Documento de trabalho. Não faz parte do TFC.

O que o capítulo tem de conter está em `../CHECKLIST-CAPITULO-IV.md`. O que foi
preciso mudar no código para o tornar possível está em
`../PLANO-ARTEFACTO-E-TESTES.md`. Este ficheiro é a parte operacional: que
ferramentas existem, como se arrancam, e que comandos correm cada ensaio.

---

## Ferramentas

Duas, ambas em `backend/cmd/`, ambas compiladas com
`task test:build` ou `go build ./cmd/...`.

### `testsink` — serviço externo instrumentado

É um serviço HTTP que conta invocações. Existe por uma razão única: **nenhuma
métrica do próprio serviço prova que uma execução retomada não repetiu
trabalho**, porque quem repete é o motor e o motor não sabe que repetiu. Só um
observador externo o mostra.

```bash
task test:sink            # porta 9099, responde sempre 200
task test:sink:fail       # porta 9099, responde sempre 503
```

Endpoints:

| Endpoint | O que faz |
|---|---|
| `ANY /call/<nome>` | Conta uma invocação no caminho indicado e responde |
| `GET /counters` | Devolve os totais por caminho e a lista de invocações com instante e código de resposta |
| `POST /reset` | Reinicia os contadores. Usar entre repetições |
| `GET /health` | Verificação de saúde |

Opções: `-delay 250ms` para atraso artificial, `-fail-rate 0.3` para falha
parcial, `-fail-status 503` para escolher o código.

Os cenários apontam os seus nodes HTTP para `http://127.0.0.1:9099/call/<node>`.
O caminho é a identidade do node, pelo que contar por caminho é contar execuções
do node. Se o cenário enviar o cabeçalho `X-Execution-Id`, a invocação fica
também associada à execução, o que permite distinguir execuções diferentes.

### `loadtest` — gerador de carga

Submete execuções pela API, espera pela conclusão de cada uma e escreve um CSV
com os tempos observados.

```bash
task test:load -- -workflow <id> -n 200 -conc 20 -label pool10
```

| Opção | Para que serve |
|---|---|
| `-base` | Endereço da API. Predefinido `http://localhost:8080` |
| `-email`, `-password` | Credenciais da conta de ensaio. Também lidas de `LOADTEST_EMAIL` e `LOADTEST_PASSWORD` |
| `-workflow` | Identificador do workflow a executar. Obrigatório |
| `-n` | Número de execuções |
| `-conc` | Pedidos em paralelo, na submissão e na consulta |
| `-rate` | Submissões por segundo. `0` submete o mais rápido possível |
| `-poll` | Intervalo entre consultas de estado |
| `-timeout` | Tempo máximo de espera por execução |
| `-label` | Rótulo do ensaio, usado no nome do ficheiro |
| `-out` | Caminho do CSV |

O CSV tem uma linha por execução, com o instante de submissão, o de conclusão,
o tempo de parede, a duração reportada pelo motor e a diferença entre os dois,
que é o tempo passado em fila.

**Antes de correr**, subir `EXECUTE_RATE_LIMIT` no serviço. Com o valor
predefinido de 100 por minuto, mil execuções levariam dez minutos só a submeter,
e o ensaio mediria o limitador em vez do motor.

---

## Configuração de referência

`config-referencia.env` fixa os valores com que os ensaios correm. Todos os
resultados têm de declarar que usaram este ficheiro: um ensaio corrido com outro
`WORKER_POOL_SIZE` não é comparável com os restantes, e a comparação entre
dimensões do pool é precisamente o ensaio da hipótese H2.

---

## Os ensaios

### E2 — paralelismo entre execuções (hipótese H2)

O ensaio mais importante do capítulo. A mesma carga, três configurações.

```bash
# serviço com WORKER_POOL_SIZE=1
task test:load -- -workflow <id> -n 200 -conc 50 -label pool1

# serviço com WORKER_POOL_SIZE=4
task test:load -- -workflow <id> -n 200 -conc 50 -label pool4

# serviço com WORKER_POOL_SIZE=10
task test:load -- -workflow <id> -n 200 -conc 50 -label pool10
```

Repetir cada configuração pelo menos cinco vezes, com `-label` a distinguir as
repetições, e guardar todos os CSV.

**Critério de refutação, a escrever antes de ver os números:** a H2 é refutada se
o tempo total com o pool saturado não for inferior ao tempo total com um único
trabalhador.

Correr com **dois cenários diferentes**: um de espera de rede (C1) e um de
processamento (C3). O primeiro esconde latência e o ganho é grande; o segundo
está limitado aos núcleos disponíveis e o ganho é modesto. Apresentar os dois.

### E3 — recuperação após interrupção (hipótese H1)

```bash
# 1. contadores a zero
curl -X POST http://127.0.0.1:9099/reset

# 2. submeter uma execução do cenário C1, que passa por vários nodes
task test:load -- -workflow <id> -n 1 -conc 1 -label recuperacao

# 3. a meio da execução, matar o processo de execução
#    (no Docker: docker compose -f docker-compose.prod.yml kill worker)
#    (local: taskkill /F /IM autoyetu-worker.exe)

# 4. cronometrar desde a morte até a execução terminar

# 5. ler os contadores e comparar com o número de nodes do cenário
curl http://127.0.0.1:9099/counters
```

**O passo 5 é o que demonstra a hipótese.** Se o cenário tem cinco nodes e os
contadores mostram cinco invocações, nenhum node foi repetido. Se mostrarem
mais, houve repetição, e a hipótese cai nessa parte.

Com `RECOVERY_STALE_AFTER=1m` e `RECOVERY_INTERVAL=15s`, a deteção ocorre entre
um minuto e um minuto e um quarto. Declarar estes valores no capítulo: a
garantia do RNF-03 é referida à configuração predefinida, de cinco minutos mais
trinta segundos.

**Variante obrigatória, o falso positivo:** com uma execução longa e saudável a
correr, confirmar que o agente de recuperação não lhe toca. O mecanismo que o
garante é o bloqueio de execução, que a recuperação consulta antes de agir.

### E4 — isolamento do código do utilizador

Sobre o cenário C6, submeter no node de código, um de cada vez:

- um ciclo infinito;
- uma tentativa de leitura de um ficheiro do anfitrião;
- uma tentativa de escrita;
- uma alocação de memória desmedida.

Registar, para cada um: se o serviço sobreviveu, quanto tempo até o node ser
interrompido, e se o ficheiro ficou acessível. Depois, saturar o pool da sandbox
com mais execuções de código do que instâncias existem, e medir o que acontece
às restantes: o limite de espera é de 30 segundos, findo o qual a aquisição
falha.

### E1 — consumo de recursos

Com a carga de E2 a correr, recolher ao longo do tempo a memória residente de
**cada** processo, incluindo PostgreSQL e Redis. Um resultado que mostre apenas
o consumo do serviço Go não prova nada sobre caber numa máquina de PME.

### E5 — custo

Não é um ensaio, é um levantamento. Ver a secção 3 do
`../CHECKLIST-CAPITULO-IV.md`, que tem a lista do que não pode faltar, incluindo
a ressalva de que a plataforma só substitui as plataformas comerciais nas
tarefas que consegue executar.

### E6 — segurança

Inspeção: consultar a tabela de credenciais e mostrar o valor cifrado, mostrar
os atributos do cookie de sessão, e confirmar o certificado e a política de
segurança de conteúdos em produção.

---

## Os cenários de carga

Ainda por construir, no editor, e depois exportados pelo botão de exportação
para `testes/cenarios/`. O formato de exportação é `{version, name, nodes,
edges}`, com os nodes a levar `id`, `type`, `position` e `data`.

| Cenário | Como se constrói | Serve para |
|---|---|---|
| **C1** Sequencial com chamada externa | Gatilho manual → três nodes HTTP em cadeia, apontados a `/call/c1-a`, `/call/c1-b`, `/call/c1-c` do serviço de ensaio | Carga de espera de rede. É também o cenário do ensaio de recuperação |
| **C2** Condicional com aprovação | Gatilho manual → `IF` → ramo verdadeiro com `WAIT_APPROVAL`, ramo falso direto ao fim | Estado `PAUSED` e retoma por aprovação |
| **C3** Iteração sobre lista | Gatilho manual → node de código que produz uma lista de 100 itens → `LOOP_OVER_ITEMS` com um node de código no corpo | Carga de processamento, o caso desfavorável do E2 |
| **C4** Agregação | Gatilho manual → dois ramos em paralelo lógico a partir do gatilho → `MERGE` com as duas entradas | O encontro por contagem |
| **C5** Sub-workflow | Gatilho manual → `CALL_WORKFLOW` a apontar para C1 publicado | A linhagem entre execução parental e filha |
| **C6** Código do utilizador | Gatilho manual → `CODE` | Isolamento da sandbox |

Notas de construção:

- Nos nodes HTTP, apontar o `url` para o serviço de ensaio e deixar o método em
  `GET`, que é o que faz o node repetir automaticamente em caso de falha.
- No node de código do C3, produzir a lista. No corpo do `LOOP_OVER_ITEMS`,
  usar um segundo node de código para consumir o item, sem chamadas externas,
  para que a carga seja mesmo de processamento.
- **Evitar esperas superiores a cinco minutos em qualquer cenário de E1 e E2.**
  Uma espera longa suspende a execução e provoca ciclos de recuperação que
  contaminam as medições.

---

## Ordem de trabalho

1. `task test:build` e arrancar o `testsink`.
2. Construir os cenários no editor e exportá-los para `testes/cenarios/`.
3. Correr E2 com C1 e com C3. São os primeiros números da H2.
4. Correr E3 com C1. É o ensaio da H1.
5. Correr E4 e E6, que são curtos.
6. Recolher as métricas de E1 durante uma passagem de E2.
7. Fazer o levantamento de custo E5.
8. Só então escrever o capítulo.
