# Benchmark Autoyetu x n8n, ronda final (C29, C32), 16/12/2026

Scripts: `testes/bench/ensaio_bench.py` (série), `testes/bench/analisar.py`
(resumo, IQR e Mann-Whitney), `testes/bench/gerar_csv.py` e
`testes/bench/preparar_csv_autoyetu.py` (perfil CSV).
Dados: `<config>.json` (por exemplo `aut2.json`, `aut2L.json`, `n8nr2L.json`)
e `n8n*_csv.json` (CSV do n8n em modo por omissão). Registos:
`execucao-final.log`, `execucao-aut1-limpo.log`, `execucao-csv.log`.
Tabela completa, repetições e todos os testes em `RESUMO-dados.md`.

Ficheiros guardados só para histórico, fora da análise:
`*_antes-correccao.json` (Autoyetu com o defeito da resposta antecipada),
`*_redis-cheio.json` (Redis cheio) e `aut1_contaminado.json` (ver Método).

## Método

- **Fluxos iguais nas duas plataformas,** accionados por webhook, com a
  resposta no último nó. O script confirma o conteúdo de cada resposta, por
  isso uma resposta antecipada conta como falha.
  - **I/O:** Webhook, 2 pedidos HTTP GET ao testsink, resposta.
  - **CPU:** Webhook, nó de código JavaScript (primos até 45.000 por
    divisões sucessivas; resposta esperada 4675), resposta.
  - **CSV:** Webhook, HTTP GET de um CSV de 5.000 linhas (280 KB, gerado com
    semente fixa), leitura pelo nó de origem (Autoyetu `CSV_PARSE`, n8n
    «Extract from File»), resposta com o número de linhas (5000).
- **Cada repetição:** 50 pedidos em simultâneo. Antes de cada perfil há 5
  pedidos de aquecimento, e são 5 repetições por perfil. Entre repetições,
  o script espera que a CPU da pilha fique abaixo de 10 %, para o trabalho
  que sobra de um lote não contaminar o seguinte.
- **Tempo limite:** o cliente espera 60 s por pedido. O webhook do Autoyetu
  espera no máximo 30 s pelo fim do fluxo e responde 504 se ele não
  terminar; a execução continua no worker.
- **Métrica comparada:** débito (pedidos com resposta certa por segundo).
  Quando todos os pedidos têm resposta, ordena igual ao tempo do lote; no
  CSV em modo completo do Autoyetu, o tempo fica preso no limite de 30 s e
  só o débito distingue.
- **Arranque a frio:** pilha parada até ao primeiro pedido I/O respondido; 3
  arranques por configuração.
- **Memória:** soma do `docker stats` de todos os contentores. Repouso:
  mediana de 5 amostras 60 s após o arranque. Pico: máximo durante o perfil.
- **Orçamento igual:** 2048 MiB por pilha.
  - Autoyetu: api 384, worker 640 (10 trabalhadores, 4 *sandboxes*
    QuickJS), postgres 768, redis 256.
  - n8n fila: main 768, 2 workers de 480 com `--concurrency=5`, postgres
    256, redis 64.
  - n8n normal (`EXECUTIONS_MODE=regular`): main 1728, postgres 256, redis
    64 (inactivo).
- **CPU:** 2 vCPU = `cpuset 0,1`; 1 vCPU (VPS1) = `cpuset 0` em todos os
  contentores e `GOMAXPROCS=1` no Autoyetu.
- **Modo completo** (por omissão nas duas plataformas):
  - Autoyetu grava o resultado de cada passo (cache de passos no Redis e
    registo com a saída de cada nó). É o que permite retomar sem repetir
    passos (H1).
  - n8n grava os dados de todas as execuções no fim de cada uma.
- **Modo leve:**
  - Autoyetu com `ENGINE_LIGHT_EXECUTIONS=true` (opção nova): execução em
    memória, sem cache de passos, e registo detalhado só nos nós com erro.
  - n8n com `EXECUTIONS_DATA_SAVE_ON_SUCCESS=none` e
    `EXECUTIONS_DATA_SAVE_ON_PROGRESS=false`.
- **Imagem do n8n fixada:** `n8nio/n8n:2.31.6@sha256:3c07c723…`.
- **Repetição do Autoyetu em modo completo com 1 vCPU:** na série principal,
  essa pilha começou com execuções CSV da configuração anterior ainda por
  terminar (repouso de 321 MiB). O I/O, o CPU, os arranques e o repouso
  foram repetidos numa pilha limpa (Redis vazio, sem execuções pendentes). O
  CSV dessa configuração vem da série principal. A conclusão não muda: nas
  duas medições, o Autoyetu é mais rápido no I/O e mais lento no CPU do que
  o n8n (p = 0,0079).

## Defeitos encontrados pelos ensaios e corrigidos antes da ronda final

1. **Resposta antes do fim do fluxo.** O motor tratava qualquer tipo de nó
   terminado em `_WEBHOOK` como gatilho, incluindo `RESPOND_TO_WEBHOOK`. O
   nó de resposta corria no primeiro passo e devolvia o pedido recebido. Os
   tempos de I/O e CPU do Autoyetu medidos em Agosto e na primeira noite
   desta ronda eram inválidos.
2. **Webhook com 404 logo após publicar.** A publicação gravava em cache uma
   configuração do webhook sem os nós. Passou a apagar a entrada, que é
   reconstruída completa no primeiro pedido.
3. **Nós que devolviam o contexto inteiro.** Nove nós (CSV, XLSX, XML, PDF,
   agregação, criptografia, data e hora, RSS e transferência) devolviam o
   contexto completo do fluxo como resultado. No CSV, o registo do último nó
   chegava a 14 MB por execução. Passaram a devolver só o seu resultado
   (650 KB no mesmo caso).
4. **Redis a encher sem limite.** A cache de passos ficava 7 dias no Redis
   também depois de a execução terminar com sucesso. Ao fim de algumas
   centenas de execuções CSV, o Redis passou os 256 MiB e deixou de
   arrancar. Passou a ser limpa quando a execução termina com sucesso; nas
   execuções com falha fica, para permitir a retoma.

## Resultados (mediana do tempo do lote [IQR]; pedidos com resposta certa em 250)

| Configuração | Arranque | Repouso | I/O | CPU | CSV |
|---|---|---|---|---|---|
| Autoyetu, 2 vCPU | 15,1 s | 76 MiB | 1,08 s [1,01–1,44] | 5,17 s [5,14–5,50] | 63/250 (limite 30 s) |
| Autoyetu leve, 2 vCPU | 13,5 s | 75 MiB | 0,99 s [0,92–1,21] | 4,99 s [4,95–5,26] | 7,07 s [6,91–7,09] |
| n8n normal, 2 vCPU | 17,9 s | 330 MiB | 3,47 s [3,15–3,52] | 2,92 s [2,84–3,03] | 16,00 s [15,65–20,24], 248/250 |
| n8n normal leve, 2 vCPU | 30,9 s | 357 MiB | 3,50 s [3,37–4,33] | 3,15 s [3,12–3,50] | 8,25 s [8,04–8,34] |
| n8n fila, 2 vCPU | 56,0 s | 759 MiB | 5,12 s [4,52–5,44] | 3,92 s [3,86–4,04] | 20,78 s [20,72–22,05] |
| n8n fila leve, 2 vCPU | 49,8 s | 772 MiB | 5,51 s [5,47–5,76] | 4,59 s [4,25–4,66] | 20,19 s [19,88–20,43] |
| Autoyetu, 1 vCPU | 15,2 s | 75 MiB | 1,88 s [1,45–2,47] | 9,25 s [8,76–11,15] | 92/250 (limite 30 s) |
| Autoyetu leve, 1 vCPU | 13,8 s | 71 MiB | 1,17 s [1,13–1,38] | 8,56 s [8,23–8,68] | 10,83 s [10,81–11,28] |
| n8n normal, 1 vCPU | 34,0 s | 335 MiB | 4,42 s [4,18–5,52] | 4,12 s [4,09–4,36] | 14,58 s [13,83–15,09] |
| n8n normal leve, 1 vCPU | 67,2 s | 363 MiB | 5,21 s [4,74–5,76] | 6,08 s [5,32–8,64] | 12,11 s [11,66–15,92] |
| n8n fila, 1 vCPU | 75,1 s | 754 MiB | 7,75 s [7,68–8,54], 245/250 | 6,48 s [6,39–6,50] | 46,43 s [38,16–47,35], 240/250 |
| n8n fila leve, 1 vCPU | 91,5 s | 762 MiB | 9,26 s [7,83–15,05] | 6,69 s [6,34–6,90] | 37,86 s [33,19–40,15] |

Salvo indicação, todas as configurações responderam certo a 250/250. Picos de
memória: Autoyetu 140 a 200 MiB em I/O e CPU, 690 a 760 MiB no CSV leve e
cerca de 1480 MiB no CSV completo; n8n 430 a 910 MiB em I/O e CPU e 570 a
1180 MiB no CSV. Todas cabem nos 2048 MiB.

Mann-Whitney exacto bilateral sobre o débito (n = 5 contra 5; 0,0079 é o
mínimo possível):

- **I/O:** o Autoyetu é mais rápido do que todas as configurações do n8n,
  nos dois modos e com 1 e 2 vCPU (p = 0,0079 em todas).
- **CPU:** o n8n é mais rápido do que o Autoyetu em quase todas as
  comparações (p = 0,0079). Excepção: Autoyetu leve contra n8n normal leve
  com 1 vCPU, sem diferença significativa (p = 0,42), porque o n8n leve com
  1 vCPU teve muita variação (5,32 a 8,64 s).
- **CSV, modo completo:** o n8n é mais rápido (p = 0,0079 com 2 vCPU; com
  1 vCPU p = 0,0079 contra o modo normal e 0,0159 contra o modo fila).
- **CSV, modo leve:** o Autoyetu é mais rápido do que o n8n leve com 2 vCPU
  (normal e fila, p = 0,0079) e do que o n8n fila leve com 1 vCPU
  (p = 0,0079). Contra o n8n normal leve com 1 vCPU, a vantagem (4,62 contra
  4,13 pedidos/s) não é significativa (p = 0,056).
- **Efeito do modo leve no Autoyetu:** decisivo no CSV (p = 0,0079 com 1 e 2
  vCPU); sem efeito significativo no I/O; no CPU, nulo com 2 vCPU e pequeno
  com 1 vCPU (p = 0,0317).

## Medição complementar: o cálculo do ensaio CPU isolado

Mesmo cálculo (primos até 45.000 por divisões sucessivas), uma execução, o
melhor de 5, no portátil do ensaio:

| Motor | Tempo |
|---|---|
| V8 (Node.js, o motor do n8n) | 4,4 ms |
| Go compilado (referência, não disponível ao utilizador) | 14,0 ms |
| QuickJS (nó de código do Autoyetu) | 85,4 ms |
| expr (nó personalizado EXPR do Autoyetu) | ~200 ms; com o limite de memória por omissão nem termina |

## Leitura

1. **Memória:** o Autoyetu usa 4 a 10 vezes menos memória em repouso (71 a
   76 MiB contra 330 a 772 MiB). Todas as configurações cabem no VPS1.
2. **I/O:** o Autoyetu responde aos 50 pedidos cerca de 3 vezes mais depressa
   do que o n8n em modo normal e cerca de 5 vezes mais do que em modo fila.
   É o caso mais próximo dos fluxos de uma PME (chamadas a APIs, SMS,
   pagamentos).
3. **CPU:** o n8n é mais rápido. A diferença está no motor JavaScript e não
   no Go: o V8 compila o ciclo durante a execução (JIT), o QuickJS
   interpreta-o, e o mesmo cálculo demora 4,4 ms no V8 e 85 ms no QuickJS.
   Nas 50 execuções, isso dá cerca de 4,3 s de CPU em 2 vCPU; somado à
   orquestração (cerca de 1 s, o tempo do lote I/O), aproxima os 5,2 s
   medidos. Nem o Go compilado bateria o V8 neste cálculo (14 ms), e o nó
   EXPR é ainda mais lento, por isso nenhuma das duas alternativas resolve.
   O QuickJS foi escolhido por caber no binário, isolar cada script e gastar
   pouca memória; a velocidade de cálculo é o preço.
4. **CSV, modo completo:** o Autoyetu não aguenta 50 ficheiros de 5.000
   linhas em simultâneo dentro dos 30 s (25 % a 37 % de respostas; as
   execuções acabam, mas a cerca de 0,3 a 0,6 por segundo). A causa é
   gravar o progresso de cada passo, que é o que garante a retoma sem
   repetição (H1). O n8n só grava no fim e completa os lotes.
5. **CSV, modo leve:** sem gravar cada passo, o Autoyetu passa a ser o mais
   rápido com 2 vCPU (7,07 s contra 8,25 s no n8n normal leve) e fica
   empatado com o n8n normal leve com 1 vCPU. O custo está na durabilidade,
   não no motor. O preço do modo leve é que uma execução interrompida a meio
   recomeça do início e pode repetir passos já feitos.
6. **Modo leve no n8n:** só ajuda o modo normal no CSV (16,0 para 8,25 s).
   No I/O e no CPU não muda nada, ou piora ligeiramente.
7. **Arranque:** o Autoyetu fica pronto em 13,5 a 15,2 s, com 1 ou 2 vCPU. O
   n8n demora 18 a 67 s em modo normal e 50 a 92 s em modo fila.
8. **VPS1 (1 vCPU):** as duas plataformas cabem e completam I/O e CPU. Com
   1 vCPU, o I/O do Autoyetu não muda significativamente (p = 0,10 a 0,22)
   e o CPU fica cerca de 1,8 vezes mais lento. O n8n em modo normal também
   corre no VPS1, por isso a frase «o n8n requer o VPS2» não se sustenta.
9. **Timeouts do n8n em modo fila com 1 vCPU** (5 pedidos numa repetição de
   I/O e 10 no CSV, no modo completo): o pedido demorou cerca de 68 s a
   chegar ao testsink, que respondeu em 3 ms ou menos. O atraso esteve na
   ligação entre o contentor e o anfitrião Windows, compatível com as
   retransmissões de SYN do TCP (1+2+4+8+16+32 = 63 s). É um artefacto do
   Docker Desktop sob rajadas de ligações novas, não do motor do n8n.
10. **Porque o I/O dá cerca de 1,1 s aqui e 5,17 s na Tabela 7.** O fluxo e
    o testsink são os mesmos. Aqui, cada cliente recebe a resposta por
    *push* (Redis pub/sub) assim que o último nó termina. No ensaio H2, as
    execuções eram lançadas pela API de gestão e o cliente consultava o
    estado de cada uma a cada 250 ms; o lote só fechava quando a última
    consulta via o estado final. Esta explicação vem do código e do método;
    não foi medida em separado.

## Ameaças à validade

- Portátil Windows com Docker sobre WSL2: rede entre contentor e anfitrião
  menos estável sob rajadas (ponto 9) e variação de frequência do
  processador.
- 5 pedidos de aquecimento por perfil favorecem o n8n no CPU (o JIT já
  compilou).
- O CSV usa um único ficheiro sintético de 5.000 linhas; volumes diferentes
  podem mudar a ordem.
- O limite de 30 s do webhook do Autoyetu é uma escolha de configuração; com
  um limite maior, o modo completo responderia a mais pedidos, mas com o
  mesmo débito.
- Com 1 vCPU, o n8n normal leve variou muito no CPU (IQR 5,32 a 8,64 s), o
  que tira significância à comparação com o Autoyetu leve.
