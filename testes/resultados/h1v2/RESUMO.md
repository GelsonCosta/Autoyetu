# Ensaio H1 / RNF-03, segunda ronda (15/12/2026)

Documento de trabalho com os resultados que substituem a Tabela 9 do Cap. IV. Responde aos comentários C23, C30 e C31 do orientador.

## Configuração

- Pilha: `docker-compose.prod.yml` + `testes/docker-compose.limits.yml` (limites por contentor: api 384 MB, worker 640 MB, PostgreSQL 768 MB, Redis 256 MB, soma 2048 MB; todos em `cpuset 0,1`), anfitrião Intel Core i3-7020U, Windows 10 Home, Docker Desktop/WSL2.
- Worker: `RECOVERY_STALE_AFTER=2m`, `RECOVERY_INTERVAL=15s` (novos valores por omissão), `WORKER_POOL_SIZE=10`, `SANDBOX_POOL_SIZE=4`, `GOMAXPROCS=2`, Redis com `appendonly yes`.
- Commit base: ver `../h1v2_commit.txt` (árvore de trabalho com alterações por commitar; a imagem foi reconstruída a partir dela).
- Script: `testes/h1/ensaio_h1.py`. Um JSON por variante nesta pasta, com a configuração do worker, as contagens do testsink e os registos da recuperação.
- Observador externo: `testsink` em três portas. Conta **chegadas** (pedidos que entram, mesmo que o cliente morra antes da resposta) e **respondidos**.

## Primeira ronda (registada, não apagada)

Com os valores anteriores (5 min + 30 s), a retoma levou 309,0 s (entre nós) e 312,2 s (em curso): acima dos 300 s do RNF-03. O pior caso teórico era 5 min 30 s. O limiar foi reduzido depois de ver esses resultados; o texto do Cap. IV tem de o dizer.

## Porque é seguro baixar o limiar

A recuperação nunca retoma uma execução com bloqueio activo no Redis (`recovery.go:117-121`). O worker vivo renova esse bloqueio a cada minuto com TTL de 2 min (`engine.go:263-275`). Depois da morte do worker, a detecção ocorre no máximo ao fim de `max(limiar, 2 min) + intervalo` = 2 min 15 s. O ensaio de falso positivo confirma que uma execução saudável mais longa do que o limiar não é tocada.

## Resultados (5 repetições por variante, todas SUCCESS)

`Retoma` = tempo desde a interrupção até a execução ficar SUCCESS (inclui reexecutar o nó que estava a meio, 10 s). Contagens = chegadas ao testsink por nó.

| Variante | n | Retoma mín. (s) | Mediana (s) | Máx. (s) | Nó anterior | Nó em curso (chegadas / respondidos) | Nó seguinte |
|---|---|---|---|---|---|---|---|
| Entre nós (kill -9 do worker) | 5 | 126,1 | 126,2 | 126,8 | 1 | n/a | 1 |
| Em curso (kill -9 do worker) | 5 | 131,3 | 131,6 | 132,0 | 1 | 2 / 1 | 1 |
| Em suspensão (aprovação até conclusão) | 5 | 0,5 | 0,6 | 0,6 | 1 | n/a | 1 |
| Corte total (4 contentores, kill -9) | 5 | 128,5 | 128,6 | 143,1 | 1 | 2 / 1 | 1 |
| Corte total + Redis vazio, durável desligado | 5 | 128,5 | 129,6 | 134,0 | 1 | 2 / 1 | 1 |
| Corte total + Redis vazio, durável ligado | 5 | 128,8 | 129,6 | 143,3 | 1 | 2 / 1 | 1 |
| Em curso, durável ligado | 5 | 131,4 | 132,2 | 133,0 | 1 | 2 / 1 | 1 |
| Falso positivo (5 execuções saudáveis de 170 s em simultâneo) | 5 | n/a | 170,5 (duração) | 170,6 | n/a | 1 / 1 por execução | 1 |

Arranque da pilha completa após corte total (kill até à API saudável): 17,1 a 22,0 s, mediana 17,5 s.

## Leitura

1. **RNF-03 cumprido com a configuração por omissão:** máximo observado 143,3 s em 35 interrupções, contra o limite de 300 s. O pior caso teórico (2 min 15 s mais o tempo de terminar a execução) é coerente com os valores.
2. **Nenhum nó concluído foi repetido** em nenhuma das 35 interrupções, incluindo a perda total do Redis.
3. **O nó em curso é sempre reenviado:** chegou 2 vezes ao serviço externo (a primeira interrompida, sem resposta; a segunda respondida). É a semântica «pelo menos uma vez» que o orientador antecipou (C17). Para um nó de pagamento ou SMS sem chave de idempotência no serviço de destino, isto significa um segundo pedido. Tem de ser escrito como limitação, com a excepção dos conectores que enviam `Idempotency-Key` estável (Banzami).
4. **Suspensão:** a execução em PAUSED sobrevive à morte do worker; aprovada depois do reinício, termina em 0,5 a 0,6 s sem repetir o nó anterior.
5. **Falso positivo:** as 5 execuções de 170 s (mais do que o limiar de 2 min) terminaram uma vez cada; os registos mostram a recuperação a encontrá-las e a ignorá-las por terem bloqueio activo.

## Onde ficam os passos concluídos (C23), verificado

Nas execuções que passam pela fila (API e webhooks), o modo `redis_only` definido pelo handler não segue com a tarefa (`WorkerPool.Submit` só serializa opções com `Mode` ou `IsTest`, `pool.go:112`). O worker corre-as no modo por omissão, `PersistencePostgres`: cada passo concluído vai para `step_results` no PostgreSQL pelo registo assíncrono (lotes a cada ≤ 1 s) e para a cache no Redis. Na retoma lê-se primeiro o Redis e depois o PostgreSQL. No fim de uma execução bem-sucedida os passos são apagados (`CleanupStepResults`).

Por isso `ENGINE_DURABLE_STEPS` não muda nada nestes caminhos, e os dois modos deram o mesmo resultado com o Redis vazio. O que fica em aberto: um passo concluído no último segundo antes de um corte total pode não ter chegado ao PostgreSQL e seria repetido (janela não ensaiada).

Efeito secundário observado: a limpeza final corre antes de o registo assíncrono gravar os últimos passos, que ficam órfãos em `step_results` até à limpeza de retenção. Não afecta a correcção.

## Ameaças à validade destes ensaios

- `docker kill` mata todos os processos, mas a cache de disco do sistema (dentro da VM WSL2) sobrevive. Não reproduz por inteiro um corte de energia: dados escritos mas ainda não sincronizados com o disco não se perdem aqui. A variante com o Redis vazio cobre o pior caso do lado do Redis; o equivalente no PostgreSQL (perda de transacções confirmadas) não foi ensaiado, e o PostgreSQL usa `fsync` por omissão.
- Anfitrião portátil com Windows e WSL2, não um VPS Linux.
- Fluxos sintéticos de 3 nós contra um serviço simulado.
