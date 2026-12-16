# Benchmark Autoyetu x n8n, dados resumidos

Tempo: mediana [IQR] do tempo total de cada lote de 50 pedidos. Débito: mediana dos pedidos
com resposta certa por segundo. OK: pedidos com resposta certa em 250 (5 lotes).

| Configuração | Arranque (s) | Repouso (MiB) | Perfil | Tempo (s) | Débito (/s) | OK | Pico (MiB) |
|---|---|---|---|---|---|---|---|
| Autoyetu, 2 vCPU | 15,1 | 76,1 | IO | 1,08 [1,01–1,44] | 46,40 | 250/250 | 186,6 |
| Autoyetu, 2 vCPU | 15,1 | 76,1 | CPU | 5,17 [5,14–5,50] | 9,67 | 250/250 | 201,2 |
| Autoyetu, 2 vCPU | 15,1 | 76,1 | CSV | 30,56 [30,33–31,73] | 0,38 | 63/250 | 1479,2 |
| Autoyetu, 2 vCPU, modo leve | 13,5 | 75,1 | IO | 0,99 [0,92–1,21] | 50,70 | 250/250 | 143,7 |
| Autoyetu, 2 vCPU, modo leve | 13,5 | 75,1 | CPU | 4,99 [4,95–5,26] | 10,02 | 250/250 | 159,0 |
| Autoyetu, 2 vCPU, modo leve | 13,5 | 75,1 | CSV | 7,07 [6,91–7,09] | 7,07 | 250/250 | 757,3 |
| n8n modo normal, 2 vCPU | 17,9 | 329,8 | IO | 3,47 [3,15–3,52] | 14,40 | 250/250 | 425,9 |
| n8n modo normal, 2 vCPU | 17,9 | 329,8 | CPU | 2,92 [2,84–3,03] | 17,13 | 250/250 | 467,5 |
| n8n modo normal, 2 vCPU | 17,9 | 329,8 | CSV | 16,00 [15,65–20,24] | 3,12 | 248/250 | 839,6 |
| n8n modo normal, 2 vCPU, modo leve | 30,9 | 357,3 | IO | 3,50 [3,37–4,33] | 14,27 | 250/250 | 431,1 |
| n8n modo normal, 2 vCPU, modo leve | 30,9 | 357,3 | CPU | 3,15 [3,12–3,50] | 15,88 | 250/250 | 447,3 |
| n8n modo normal, 2 vCPU, modo leve | 30,9 | 357,3 | CSV | 8,25 [8,04–8,34] | 6,06 | 250/250 | 571,5 |
| n8n modo fila, 2 vCPU | 56,0 | 758,7 | IO | 5,12 [4,52–5,44] | 9,76 | 250/250 | 856,7 |
| n8n modo fila, 2 vCPU | 56,0 | 758,7 | CPU | 3,92 [3,86–4,04] | 12,77 | 250/250 | 909,7 |
| n8n modo fila, 2 vCPU | 56,0 | 758,7 | CSV | 20,78 [20,72–22,05] | 2,41 | 250/250 | 1143,9 |
| n8n modo fila, 2 vCPU, modo leve | 49,8 | 771,5 | IO | 5,51 [5,47–5,76] | 9,07 | 250/250 | 860,3 |
| n8n modo fila, 2 vCPU, modo leve | 49,8 | 771,5 | CPU | 4,59 [4,25–4,66] | 10,90 | 250/250 | 892,3 |
| n8n modo fila, 2 vCPU, modo leve | 49,8 | 771,5 | CSV | 20,19 [19,88–20,43] | 2,48 | 250/250 | 1179,1 |
| Autoyetu, 1 vCPU | 15,2 | 75,1 | IO | 1,88 [1,45–2,47] | 26,67 | 250/250 | 186,5 |
| Autoyetu, 1 vCPU | 15,2 | 75,1 | CPU | 9,25 [8,76–11,15] | 5,41 | 250/250 | 198,7 |
| Autoyetu, 1 vCPU | 15,2 | 75,1 | CSV | 30,74 [30,43–31,38] | 0,57 | 92/250 | 1488,6 |
| Autoyetu, 1 vCPU, modo leve | 13,8 | 71,1 | IO | 1,17 [1,13–1,38] | 42,67 | 250/250 | 140,5 |
| Autoyetu, 1 vCPU, modo leve | 13,8 | 71,1 | CPU | 8,56 [8,23–8,68] | 5,84 | 250/250 | 158,7 |
| Autoyetu, 1 vCPU, modo leve | 13,8 | 71,1 | CSV | 10,83 [10,81–11,28] | 4,62 | 250/250 | 694,4 |
| n8n modo normal, 1 vCPU | 34,0 | 334,6 | IO | 4,42 [4,18–5,52] | 11,32 | 250/250 | 442,4 |
| n8n modo normal, 1 vCPU | 34,0 | 334,6 | CPU | 4,12 [4,09–4,36] | 12,14 | 250/250 | 483,5 |
| n8n modo normal, 1 vCPU | 34,0 | 334,6 | CSV | 14,58 [13,83–15,09] | 3,43 | 250/250 | 886,3 |
| n8n modo normal, 1 vCPU, modo leve | 67,2 | 362,5 | IO | 5,21 [4,74–5,76] | 9,59 | 250/250 | 432,1 |
| n8n modo normal, 1 vCPU, modo leve | 67,2 | 362,5 | CPU | 6,08 [5,32–8,64] | 8,22 | 250/250 | 462,9 |
| n8n modo normal, 1 vCPU, modo leve | 67,2 | 362,5 | CSV | 12,11 [11,66–15,92] | 4,13 | 250/250 | 674,5 |
| n8n modo fila, 1 vCPU | 75,1 | 753,6 | IO | 7,75 [7,68–8,54] | 6,46 | 245/250 | 842,4 |
| n8n modo fila, 1 vCPU | 75,1 | 753,6 | CPU | 6,48 [6,39–6,50] | 7,72 | 250/250 | 880,6 |
| n8n modo fila, 1 vCPU | 75,1 | 753,6 | CSV | 46,43 [38,16–47,35] | 1,08 | 240/250 | 1156,1 |
| n8n modo fila, 1 vCPU, modo leve | 91,5 | 762,2 | IO | 9,26 [7,83–15,05] | 5,40 | 250/250 | 848,7 |
| n8n modo fila, 1 vCPU, modo leve | 91,5 | 762,2 | CPU | 6,69 [6,34–6,90] | 7,48 | 250/250 | 886,6 |
| n8n modo fila, 1 vCPU, modo leve | 91,5 | 762,2 | CSV | 37,86 [33,19–40,15] | 1,32 | 250/250 | 1178,6 |

## Repetições

- **Autoyetu, 2 vCPU** (arranques [15.05, 16.83, 14.6] s)
  - IO: tempos [1.437, 1.078, 1.455, 0.935, 1.006]; OK [50, 50, 50, 50, 50]; espera até a pilha parar [5.6, 12.3, 13.9, 6.3, 12.4]
  - CPU: tempos [5.91, 5.144, 5.041, 5.173, 5.504]; OK [50, 50, 50, 50, 50]; espera até a pilha parar [9.8, 12.3, 11.3, 6.1, 5.8]
  - CSV: tempos [35.858, 30.328, 30.278, 30.558, 31.728]; OK [15, 1, 25, 10, 12]; espera até a pilha parar [15.1, 298.6, 57.1, 168.3, 172.3]
    - erros: ['HTTPError: HTTP Error 504: Gateway Timeout']
- **Autoyetu, 2 vCPU, modo leve** (arranques [16.88, 13.01, 13.51] s)
  - IO: tempos [1.316, 1.214, 0.915, 0.764, 0.986]; OK [50, 50, 50, 50, 50]; espera até a pilha parar [5.7, 12.1, 9.4, 9.5, 6.2]
  - CPU: tempos [4.95, 4.769, 4.992, 5.26, 5.462]; OK [50, 50, 50, 50, 50]; espera até a pilha parar [60.6, 5.5, 76.6, 10.1, 9.9]
  - CSV: tempos [6.912, 7.074, 7.437, 6.476, 7.093]; OK [50, 50, 50, 50, 50]; espera até a pilha parar [5.8, 9.4, 5.9, 12.0, 9.3]
- **n8n modo normal, 2 vCPU** (arranques [17.85, 27.89, 16.7] s)
  - IO: tempos [4.559, 3.522, 3.473, 3.129, 3.155]; OK [50, 50, 50, 50, 50]; espera até a pilha parar [None, None, None, None, None]
  - CPU: tempos [2.839, 3.033, 2.688, 3.093, 2.919]; OK [50, 50, 50, 50, 50]; espera até a pilha parar [None, None, None, None, None]
  - CSV: tempos [15.653, 37.676, 9.357, 20.239, 16.003]; OK [50, 48, 50, 50, 50]; espera até a pilha parar [None, None, None, None, None]
    - erros: ["resultado inesperado: b''"]
- **n8n modo normal, 2 vCPU, modo leve** (arranques [71.33, 28.58, 30.92] s)
  - IO: tempos [4.335, 3.504, 3.365, 4.653, 3.293]; OK [50, 50, 50, 50, 50]; espera até a pilha parar [16.3, 48.3, 58.6, 15.7, 38.3]
  - CPU: tempos [3.12, 3.508, 3.148, 3.496, 2.993]; OK [50, 50, 50, 50, 50]; espera até a pilha parar [48.0, 11.8, 48.6, 21.9, 38.6]
  - CSV: tempos [8.341, 8.247, 8.505, 7.85, 8.041]; OK [50, 50, 50, 50, 50]; espera até a pilha parar [6.2, 12.1, 7.8, 7.5, 17.4]
- **n8n modo fila, 2 vCPU** (arranques [70.94, 56.02, 51.16] s)
  - IO: tempos [5.442, 6.678, 4.516, 4.451, 5.123]; OK [50, 50, 50, 50, 50]; espera até a pilha parar [None, None, None, None, None]
  - CPU: tempos [3.838, 4.554, 3.862, 4.035, 3.915]; OK [50, 50, 50, 50, 50]; espera até a pilha parar [None, None, None, None, None]
  - CSV: tempos [20.721, 22.534, 22.045, 20.777, 20.62]; OK [50, 50, 50, 50, 50]; espera até a pilha parar [None, None, None, None, None]
- **n8n modo fila, 2 vCPU, modo leve** (arranques [58.62, 49.76, 48.5] s)
  - IO: tempos [6.486, 5.765, 5.473, 5.515, 5.468]; OK [50, 50, 50, 50, 50]; espera até a pilha parar [239.9, 5.6, 42.7, 10.0, 16.2]
  - CPU: tempos [4.679, 4.587, 4.662, 3.928, 4.249]; OK [50, 50, 50, 50, 50]; espera até a pilha parar [71.6, 5.8, 5.7, 38.4, 170.0]
  - CSV: tempos [34.951, 20.434, 19.883, 20.193, 19.125]; OK [50, 50, 50, 50, 50]; espera até a pilha parar [170.2, 17.7, 70.0, 13.9, 12.1]
- **Autoyetu, 1 vCPU** (arranques [15.42, 13.95, 15.23] s)
  - IO: tempos [3.116, 2.47, 1.875, 1.454, 1.311]; OK [50, 50, 50, 50, 50]; espera até a pilha parar [12.0, 6.2, 5.4, 5.8, 10.0]
  - CPU: tempos [8.763, 8.34, 9.25, 12.454, 11.151]; OK [50, 50, 50, 50, 50]; espera até a pilha parar [5.8, 6.0, 18.4, 6.1, 5.9]
  - CSV: tempos [31.745, 31.379, 30.743, 30.425, 30.391]; OK [18, 23, 16, 19, 16]; espera até a pilha parar [152.6, 104.9, 178.3, 211.9, 197.7]
    - erros: ['HTTPError: HTTP Error 504: Gateway Timeout']
- **Autoyetu, 1 vCPU, modo leve** (arranques [16.0, 13.77, 13.72] s)
  - IO: tempos [1.377, 1.172, 1.616, 1.079, 1.13]; OK [50, 50, 50, 50, 50]; espera até a pilha parar [5.6, 12.2, 5.6, 12.3, 6.1]
  - CPU: tempos [8.676, 8.821, 8.565, 8.235, 8.163]; OK [50, 50, 50, 50, 50]; espera até a pilha parar [5.9, 5.5, 5.8, 30.6, 6.2]
  - CSV: tempos [11.283, 10.568, 12.154, 10.834, 10.811]; OK [50, 50, 50, 50, 50]; espera até a pilha parar [11.4, 5.9, 9.4, 11.7, 17.9]
- **n8n modo normal, 1 vCPU** (arranques [36.2, 33.43, 33.95] s)
  - IO: tempos [5.524, 7.914, 4.18, 4.13, 4.418]; OK [50, 50, 50, 50, 50]; espera até a pilha parar [None, None, None, None, None]
  - CPU: tempos [4.627, 3.905, 4.086, 4.355, 4.12]; OK [50, 50, 50, 50, 50]; espera até a pilha parar [None, None, None, None, None]
  - CSV: tempos [12.143, 15.086, 13.828, 14.578, 16.162]; OK [50, 50, 50, 50, 50]; espera até a pilha parar [None, None, None, None, None]
- **n8n modo normal, 1 vCPU, modo leve** (arranques [95.28, 39.04, 67.22] s)
  - IO: tempos [5.757, 4.305, 40.338, 5.212, 4.739]; OK [50, 50, 50, 50, 50]; espera até a pilha parar [18.2, 22.3, 7.5, 26.3, 11.6]
  - CPU: tempos [4.141, 5.321, 9.204, 6.083, 8.645]; OK [50, 50, 50, 50, 50]; espera até a pilha parar [19.7, 43.4, 56.1, 20.3, 11.8]
  - CSV: tempos [12.113, 15.924, 11.658, 17.604, 11.466]; OK [50, 50, 50, 50, 50]; espera até a pilha parar [7.6, 16.2, 9.7, 13.9, 5.9]
- **n8n modo fila, 1 vCPU** (arranques [73.06, 75.06, 79.09] s)
  - IO: tempos [8.537, 7.746, 60.122, 7.681, 7.073]; OK [50, 50, 45, 50, 50]; espera até a pilha parar [None, None, None, None, None]
    - erros: ['TimeoutError: timed out']
  - CPU: tempos [6.504, 6.386, 6.479, 6.124, 6.858]; OK [50, 50, 50, 50, 50]; espera até a pilha parar [None, None, None, None, None]
  - CSV: tempos [32.686, 60.125, 47.35, 46.431, 38.159]; OK [50, 40, 50, 50, 50]; espera até a pilha parar [None, None, None, None, None]
    - erros: ['TimeoutError: timed out']
- **n8n modo fila, 1 vCPU, modo leve** (arranques [122.33, 80.33, 91.5] s)
  - IO: tempos [15.047, 7.334, 9.259, 20.663, 7.83]; OK [50, 50, 50, 50, 50]; espera até a pilha parar [21.7, 20.6, 37.1, 6.1, 13.8]
  - CPU: tempos [7.294, 6.345, 6.689, 6.899, 6.277]; OK [50, 50, 50, 50, 50]; espera até a pilha parar [11.4, 6.0, 7.8, 9.6, 10.2]
  - CSV: tempos [37.859, 43.013, 40.153, 32.376, 33.192]; OK [50, 50, 50, 50, 50]; espera até a pilha parar [32.1, 34.5, 13.5, 190.6, 41.0]

## Mann-Whitney exacto bilateral (débito por lote)

- Autoyetu, 2 vCPU x n8n modo normal, 2 vCPU, IO: p = 0,0079 (débitos medianos 46,40 e 14,40)
- Autoyetu, 2 vCPU x n8n modo normal, 2 vCPU, CPU: p = 0,0079 (débitos medianos 9,67 e 17,13)
- Autoyetu, 2 vCPU x n8n modo normal, 2 vCPU, CSV: p = 0,0079 (débitos medianos 0,38 e 3,12)
- Autoyetu, 2 vCPU x n8n modo fila, 2 vCPU, IO: p = 0,0079 (débitos medianos 46,40 e 9,76)
- Autoyetu, 2 vCPU x n8n modo fila, 2 vCPU, CPU: p = 0,0079 (débitos medianos 9,67 e 12,77)
- Autoyetu, 2 vCPU x n8n modo fila, 2 vCPU, CSV: p = 0,0079 (débitos medianos 0,38 e 2,41)
- Autoyetu, 1 vCPU x n8n modo normal, 1 vCPU, IO: p = 0,0079 (débitos medianos 26,67 e 11,32)
- Autoyetu, 1 vCPU x n8n modo normal, 1 vCPU, CPU: p = 0,0079 (débitos medianos 5,41 e 12,14)
- Autoyetu, 1 vCPU x n8n modo normal, 1 vCPU, CSV: p = 0,0079 (débitos medianos 0,57 e 3,43)
- Autoyetu, 1 vCPU x n8n modo fila, 1 vCPU, IO: p = 0,0079 (débitos medianos 26,67 e 6,46)
- Autoyetu, 1 vCPU x n8n modo fila, 1 vCPU, CPU: p = 0,0079 (débitos medianos 5,41 e 7,72)
- Autoyetu, 1 vCPU x n8n modo fila, 1 vCPU, CSV: p = 0,0159 (débitos medianos 0,57 e 1,08)
- Autoyetu, 2 vCPU, modo leve x n8n modo normal, 2 vCPU, modo leve, IO: p = 0,0079 (débitos medianos 50,70 e 14,27)
- Autoyetu, 2 vCPU, modo leve x n8n modo normal, 2 vCPU, modo leve, CPU: p = 0,0079 (débitos medianos 10,02 e 15,88)
- Autoyetu, 2 vCPU, modo leve x n8n modo normal, 2 vCPU, modo leve, CSV: p = 0,0079 (débitos medianos 7,07 e 6,06)
- Autoyetu, 2 vCPU, modo leve x n8n modo fila, 2 vCPU, modo leve, IO: p = 0,0079 (débitos medianos 50,70 e 9,07)
- Autoyetu, 2 vCPU, modo leve x n8n modo fila, 2 vCPU, modo leve, CPU: p = 0,0079 (débitos medianos 10,02 e 10,90)
- Autoyetu, 2 vCPU, modo leve x n8n modo fila, 2 vCPU, modo leve, CSV: p = 0,0079 (débitos medianos 7,07 e 2,48)
- Autoyetu, 1 vCPU, modo leve x n8n modo normal, 1 vCPU, modo leve, IO: p = 0,0079 (débitos medianos 42,67 e 9,59)
- Autoyetu, 1 vCPU, modo leve x n8n modo normal, 1 vCPU, modo leve, CPU: p = 0,4206 (débitos medianos 5,84 e 8,22)
- Autoyetu, 1 vCPU, modo leve x n8n modo normal, 1 vCPU, modo leve, CSV: p = 0,0556 (débitos medianos 4,62 e 4,13)
- Autoyetu, 1 vCPU, modo leve x n8n modo fila, 1 vCPU, modo leve, IO: p = 0,0079 (débitos medianos 42,67 e 5,40)
- Autoyetu, 1 vCPU, modo leve x n8n modo fila, 1 vCPU, modo leve, CPU: p = 0,0079 (débitos medianos 5,84 e 7,48)
- Autoyetu, 1 vCPU, modo leve x n8n modo fila, 1 vCPU, modo leve, CSV: p = 0,0079 (débitos medianos 4,62 e 1,32)
- Autoyetu, 2 vCPU x Autoyetu, 2 vCPU, modo leve, IO: p = 0,3095 (débitos medianos 46,40 e 50,70)
- Autoyetu, 2 vCPU x Autoyetu, 2 vCPU, modo leve, CPU: p = 0,2222 (débitos medianos 9,67 e 10,02)
- Autoyetu, 2 vCPU x Autoyetu, 2 vCPU, modo leve, CSV: p = 0,0079 (débitos medianos 0,38 e 7,07)
- Autoyetu, 1 vCPU x Autoyetu, 1 vCPU, modo leve, IO: p = 0,0556 (débitos medianos 26,67 e 42,67)
- Autoyetu, 1 vCPU x Autoyetu, 1 vCPU, modo leve, CPU: p = 0,0952 (débitos medianos 5,41 e 5,84)
- Autoyetu, 1 vCPU x Autoyetu, 1 vCPU, modo leve, CSV: p = 0,0079 (débitos medianos 0,57 e 4,62)
- n8n modo normal, 2 vCPU x n8n modo normal, 2 vCPU, modo leve, IO: p = 0,5476 (débitos medianos 14,40 e 14,27)
- n8n modo normal, 2 vCPU x n8n modo normal, 2 vCPU, modo leve, CPU: p = 0,0317 (débitos medianos 17,13 e 15,88)
- n8n modo normal, 2 vCPU x n8n modo normal, 2 vCPU, modo leve, CSV: p = 0,0079 (débitos medianos 3,12 e 6,06)
- n8n modo fila, 2 vCPU x n8n modo fila, 2 vCPU, modo leve, IO: p = 0,1270 (débitos medianos 9,76 e 9,07)
- n8n modo fila, 2 vCPU x n8n modo fila, 2 vCPU, modo leve, CPU: p = 0,0556 (débitos medianos 12,77 e 10,90)
- n8n modo fila, 2 vCPU x n8n modo fila, 2 vCPU, modo leve, CSV: p = 0,1349 (débitos medianos 2,41 e 2,48)
- Autoyetu, 1 vCPU x Autoyetu, 2 vCPU, IO: p = 0,0556 (débitos medianos 26,67 e 46,40)
- Autoyetu, 1 vCPU x Autoyetu, 2 vCPU, CPU: p = 0,0079 (débitos medianos 5,41 e 9,67)
- Autoyetu, 1 vCPU x Autoyetu, 2 vCPU, CSV: p = 0,1508 (débitos medianos 0,57 e 0,38)
- Autoyetu, 1 vCPU, modo leve x Autoyetu, 2 vCPU, modo leve, IO: p = 0,2222 (débitos medianos 42,67 e 50,70)
- Autoyetu, 1 vCPU, modo leve x Autoyetu, 2 vCPU, modo leve, CPU: p = 0,0079 (débitos medianos 5,84 e 10,02)
- Autoyetu, 1 vCPU, modo leve x Autoyetu, 2 vCPU, modo leve, CSV: p = 0,0079 (débitos medianos 4,62 e 7,07)
