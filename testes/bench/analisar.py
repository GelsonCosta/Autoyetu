"""
Resume testes/resultados/bench2/*.json: por configuração e perfil (I/O, CPU, CSV), mediana e
IQR do tempo total de cada lote, débito (pedidos com resposta certa por segundo), falhas, e
teste exacto bilateral de Mann-Whitney sobre o débito entre pares de configurações.

O débito é a métrica comparada porque, no CSV, há lotes com pedidos sem resposta dentro do
limite: o tempo total desses lotes fica preso ao limite e deixaria de distinguir as pilhas.
Quando todos os pedidos têm resposta, o débito é 50 / tempo total e ordena igual ao tempo.

Escreve testes/resultados/bench2/RESUMO-dados.md.
"""
import itertools
import json
import statistics as st
from pathlib import Path

DIR = Path(__file__).resolve().parents[2] / "testes" / "resultados" / "bench2"
ORDEM = ["aut2", "aut2L", "n8nr2", "n8nr2L", "n8nq2", "n8nq2L",
         "aut1", "aut1L", "n8nr1", "n8nr1L", "n8nq1", "n8nq1L"]
PERFIS = ("io", "cpu", "csv")
PARES = [
    # modo completo (por omissão) contra n8n por omissão
    ("aut2", "n8nr2"), ("aut2", "n8nq2"), ("aut1", "n8nr1"), ("aut1", "n8nq1"),
    # modo leve contra modo leve
    ("aut2L", "n8nr2L"), ("aut2L", "n8nq2L"), ("aut1L", "n8nr1L"), ("aut1L", "n8nq1L"),
    # efeito do modo leve em cada plataforma
    ("aut2", "aut2L"), ("aut1", "aut1L"), ("n8nr2", "n8nr2L"), ("n8nq2", "n8nq2L"),
    # efeito de 1 vCPU
    ("aut1", "aut2"), ("aut1L", "aut2L"),
]


def carregar():
    R = {}
    for c in ORDEM:
        p = DIR / f"{c}.json"
        if not p.exists():
            continue
        d = json.loads(p.read_text(encoding="utf-8"))
        # o CSV do n8n em modo completo foi medido à parte (n8n*_csv.json)
        extra = DIR / f"{c}_csv.json"
        if "csv" not in d and extra.exists():
            e = json.loads(extra.read_text(encoding="utf-8"))
            d["csv"] = e["csv"]
            d["pico_csv_mib"] = e.get("pico_csv_mib")
        R[c] = d
    return R


def q(v):
    v = sorted(v)
    qs = st.quantiles(v, n=4, method="inclusive")
    return st.median(v), qs[0], qs[2]


def mw(a, b):
    def u(x, y):
        return sum((xi > yi) + 0.5 * (xi == yi) for xi in x for yi in y)
    todos, n, m = a + b, len(a), len(b)
    obs = abs(u(a, b) - n * m / 2)
    cont = tot = 0
    for c in itertools.combinations(range(n + m), n):
        s = set(c)
        x = [todos[i] for i in s]
        y = [todos[i] for i in range(n + m) if i not in s]
        tot += 1
        cont += abs(u(x, y) - n * m / 2) >= obs - 1e-9
    return cont / tot


def f(x, d=2):
    return "–" if x is None else f"{x:.{d}f}".replace(".", ",")


def main():
    R = carregar()
    L = ["# Benchmark Autoyetu x n8n, dados resumidos", "",
         "Tempo: mediana [IQR] do tempo total de cada lote de 50 pedidos. Débito: mediana dos pedidos",
         "com resposta certa por segundo. OK: pedidos com resposta certa em 250 (5 lotes).", ""]
    L.append("| Configuração | Arranque (s) | Repouso (MiB) | Perfil | Tempo (s) | Débito (/s) | OK | Pico (MiB) |")
    L.append("|---|---|---|---|---|---|---|---|")
    for c, d in R.items():
        for p in PERFIS:
            if p not in d:
                continue
            t = [r["total_s"] for r in d[p]]
            m, a, b = q(t)
            ok = sum(r["ok"] for r in d[p])
            L.append(f"| {d['nome']} | {f(st.median(d['arranques_s']), 1)} | {f(d['repouso_mib'], 1)} | {p.upper()} | "
                     f"{f(m)} [{f(a)}–{f(b)}] | {f(st.median(r['debito'] for r in d[p]))} | {ok}/{len(d[p]) * d['n']} | "
                     f"{f(d.get(f'pico_{p}_mib'), 1)} |")
    L += ["", "## Repetições", ""]
    for c, d in R.items():
        L.append(f"- **{d['nome']}** (arranques {d['arranques_s']} s)")
        for p in PERFIS:
            if p in d:
                L.append(f"  - {p.upper()}: tempos {[r['total_s'] for r in d[p]]}; OK {[r['ok'] for r in d[p]]}; "
                         f"espera até a pilha parar {[r.get('espera_ocioso_s') for r in d[p]]}")
                erros = sorted({e for r in d[p] for e in r["erros"]})
                if erros:
                    L.append(f"    - erros: {erros[:3]}")
    L += ["", "## Mann-Whitney exacto bilateral (débito por lote)", ""]
    for a, b in PARES:
        if a not in R or b not in R:
            continue
        for p in PERFIS:
            if p in R[a] and p in R[b]:
                x = [r["debito"] for r in R[a][p]]
                y = [r["debito"] for r in R[b][p]]
                L.append(f"- {R[a]['nome']} x {R[b]['nome']}, {p.upper()}: p = {f(mw(x, y), 4)} "
                         f"(débitos medianos {f(st.median(x))} e {f(st.median(y))})")
    (DIR / "RESUMO-dados.md").write_text("\n".join(L) + "\n", encoding="utf-8")
    print("\n".join(L))


if __name__ == "__main__":
    main()
