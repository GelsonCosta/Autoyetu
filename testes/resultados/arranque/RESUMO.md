# Arranque do processo Go e dos contentores (C15), 16/12/2026

Etiqueta `tfc-ensaios`, pilha de ensaio com limites. PostgreSQL e Redis já em execução.

- Contentor `autoyetu-api`, de parado até `/healthz` responder 200 (5 repetições): 2834, 2540, 2714, 2431, 1976 ms (mediana 2540 ms). Inclui o arranque do contentor pelo Docker Desktop.
- Contentor `autoyetu-worker`, de parado até registar o início do *worker pool* (5 repetições): 1607, 1761, 1920, 1617, 1753 ms (mediana 1753 ms).
- Processo da API, da primeira linha de registo («API iniciando») até «Cliente web servido» (registos de 4 arranques): 1,05 a 1,52 s. Inclui ligar ao PostgreSQL e ao Redis, verificar o esquema e carregar o agendador.
- Pilha completa (referência): 14,85 s a frio (Tabela 8) e mediana de 17,5 s após corte total (ensaio H1).

Leitura: o processo Go fica pronto em cerca de 1 a 1,5 s; o tempo que o utilizador sente após um corte é o da pilha completa, dominado pelo PostgreSQL.
