# Memória em repouso: porque a Tabela 6 e a Tabela 8 diferem (C27), 16/12/2026

Pilha de ensaio (limites por contentor: api 384, worker 640, PostgreSQL 768, Redis 256 MiB; cpuset 0,1), etiqueta `tfc-ensaios`. Valores em MiB, tal como o `docker stats` os mostra; amostras de 10 leituras a intervalos de 2 s, 20 s depois de a API responder saudável.

| Situação | Total (mediana) | api | worker | PostgreSQL | Redis |
|---|---|---|---|---|---|
| Arranque a frio, repetição 1 | 75,77 | 12,53 | 12,34 | 45,55 | 5,24 |
| Arranque a frio, repetição 2 | 72,66 | 13,09 | 12,21 | 42,46 | 4,90 |
| Arranque a frio, repetição 3 | 74,79 | 13,21 | 12,65 | 43,78 | 5,17 |
| Pilha já usada (após outros ensaios) | 135,54 | 19,77 | 13,89 | 94,18 | 7,79 |
| 25 s depois de 200 execuções (30 em paralelo, 200/200 SUCCESS) | 204,26 | 24,15 | 34,31 | 135,50 | 10,22 |

Leitura: o «repouso» não é um valor fixo. Logo após um arranque a frio fica em 73 a 76 MiB (Tabela 8: 74,08). Com a pilha já usada sobe, sobretudo no PostgreSQL, que mantém em memória as páginas lidas. A Tabela 6 (87,90) foi medida no início do ensaio RNF-01, com a pilha já arrancada e usada antes, mas sem a carga desse ensaio; a Tabela 8 foi medida no benchmark, logo após os arranques a frio. As duas medições estão certas; medem momentos diferentes.

Ficheiros: `frio_r1..3.txt`, `apos_actividade.txt`, `apos_200_execucoes.txt` (leituras brutas do `docker stats`), `carga_200.csv` (loadtest).
