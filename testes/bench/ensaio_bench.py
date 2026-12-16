"""
Benchmark comparativo Autoyetu x n8n (C29, C32), reprodutível.

Para cada configuração: 3 arranques a frio, memória em repouso, 5 repetições
de 50 pedidos concorrentes ao fluxo I/O-bound e 5 ao fluxo CPU-bound, com
amostragem do pico de memória da pilha. Só uma pilha corre de cada vez.

Fluxos (iguais nas duas plataformas, accionados por webhook com resposta no
último nó):
  I/O : Webhook -> HTTP GET testsink:9099/call/step1 -> HTTP step2 -> Resposta
  CPU : Webhook -> Código (crivo de primos até 45.000) -> Resposta

Uso:  python -I -X utf8 testes/bench/ensaio_bench.py [--perfis=io,cpu,csv] [config ...]
Configurações: aut2 n8nq2 n8nr2 aut1 n8nr1 n8nq1 e as mesmas com sufixo L (modo leve).
Resultados: testes/resultados/bench2/<config>.json
"""
import json
import statistics as st
import subprocess
import sys
import threading
import time
import urllib.request
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path

RAIZ = Path(__file__).resolve().parents[2]
SAIDA = RAIZ / "testes" / "resultados" / "bench2"
N = 50
REPS = 5
TIMEOUT = 60.0
AQUEC = 5

AUT_IO = "http://127.0.0.1:8080/api/webhooks/71cc56eb-fdb3-4905-9a95-8e7104181533"
AUT_CPU = "http://127.0.0.1:8080/api/webhooks/7529f0f8-2a9d-4dbf-95aa-ea8cf1ecc634"
N8N_IO = "http://127.0.0.1:5678/webhook/bench-io"
N8N_CPU = "http://127.0.0.1:5678/webhook/bench-cpu"
# Nós de origem: obter um CSV de 5.000 linhas (testes/bench/gerar_csv.py) e convertê-lo em itens.
AUT_CSV = "http://127.0.0.1:8080/api/webhooks/24f26cb3-9bef-476c-b448-ac0969c24feb"
N8N_CSV = "http://127.0.0.1:5678/webhook/bench-csv"

AUT = ["docker", "compose", "-f", "docker-compose.prod.yml",
       "-f", "testes/docker-compose.limits.yml", "--env-file", ".env.prod"]
N8N = ["docker", "compose", "-f", "testes/n8n/docker-compose.n8n.yml"]

CONFIGS = {
    "aut2": dict(nome="Autoyetu, 2 vCPU", base=AUT, extra=[], servicos=[],
                 io=AUT_IO, cpu=AUT_CPU, csv=AUT_CSV,
                 cont=["autoyetu-api", "autoyetu-worker", "autoyetu-db", "autoyetu-redis"]),
    "n8nq2": dict(nome="n8n modo fila, 2 vCPU", base=N8N, extra=[], servicos=[],
                  io=N8N_IO, cpu=N8N_CPU, csv=N8N_CSV,
                  cont=["n8n-main", "n8n-worker-1", "n8n-worker-2", "n8n-db", "n8n-redis"]),
    "n8nr2": dict(nome="n8n modo normal, 2 vCPU", base=N8N,
                  extra=["-f", "testes/n8n/docker-compose.n8n-normal.yml"],
                  servicos=["n8n-db", "n8n-redis", "n8n-main"],
                  io=N8N_IO, cpu=N8N_CPU, csv=N8N_CSV, cont=["n8n-main", "n8n-db", "n8n-redis"]),
    "aut1": dict(nome="Autoyetu, 1 vCPU", base=AUT,
                 extra=["-f", "testes/docker-compose.vps1.yml"], servicos=[],
                 io=AUT_IO, cpu=AUT_CPU, csv=AUT_CSV,
                 cont=["autoyetu-api", "autoyetu-worker", "autoyetu-db", "autoyetu-redis"]),
    "n8nr1": dict(nome="n8n modo normal, 1 vCPU", base=N8N,
                  extra=["-f", "testes/n8n/docker-compose.n8n-normal.yml",
                         "-f", "testes/n8n/docker-compose.n8n-vps1.yml"],
                  servicos=["n8n-db", "n8n-redis", "n8n-main"],
                  io=N8N_IO, cpu=N8N_CPU, csv=N8N_CSV, cont=["n8n-main", "n8n-db", "n8n-redis"]),
    "n8nq1": dict(nome="n8n modo fila, 1 vCPU", base=N8N,
                  extra=["-f", "testes/n8n/docker-compose.n8n-vps1.yml"], servicos=[],
                  io=N8N_IO, cpu=N8N_CPU, csv=N8N_CSV,
                  cont=["n8n-main", "n8n-worker-1", "n8n-worker-2", "n8n-db", "n8n-redis"]),
}

# Modo leve (ENGINE_LIGHT_EXECUTIONS no Autoyetu; EXECUTIONS_DATA_SAVE_ON_SUCCESS=none no n8n).
LEVE_AUT = ["-f", "testes/docker-compose.leve.yml"]
LEVE_N8N = ["-f", "testes/n8n/docker-compose.n8n-leve.yml"]
for _k in ("aut2", "aut1", "n8nr2", "n8nq2", "n8nr1", "n8nq1"):
    _c = dict(CONFIGS[_k])
    _c["extra"] = _c["extra"] + (LEVE_AUT if _k.startswith("aut") else LEVE_N8N)
    _c["nome"] = _c["nome"] + ", modo leve"
    CONFIGS[_k + "L"] = _c


def log(*a):
    print(time.strftime("%H:%M:%S"), *a, flush=True)


def sh(args, check=True):
    r = subprocess.run(args, cwd=RAIZ, capture_output=True, text=True, encoding="utf-8", errors="replace")
    if check and r.returncode != 0:
        raise RuntimeError(f"{' '.join(args)}\n{r.stdout}\n{r.stderr}")
    return r.stdout


def parar_tudo():
    for base in (AUT, N8N):
        sh(base + ["stop"], check=False)
    for c in ("n8n-worker-1", "n8n-worker-2"):
        sh(["docker", "stop", c], check=False)


def mib(txt):
    txt = txt.strip()
    for suf, f in (("GiB", 1024.0), ("MiB", 1.0), ("KiB", 1 / 1024.0), ("kB", 1 / 1024.0), ("MB", 1.0), ("GB", 1024.0), ("B", 1 / 1048576.0)):
        if txt.endswith(suf):
            return float(txt[: -len(suf)]) * f
    return float(txt)


def memoria(cont):
    out = sh(["docker", "stats", "--no-stream", "--format", "{{.Name}}|{{.MemUsage}}"] + cont, check=False)
    tot = 0.0
    por = {}
    for l in out.splitlines():
        if "|" not in l:
            continue
        n, u = l.split("|", 1)
        v = mib(u.split("/")[0])
        por[n] = round(v, 2)
        tot += v
    return round(tot, 2), por


# O corpo da resposta tem de trazer o resultado do fluxo. Sem esta verificação, uma resposta
# enviada antes do fim do fluxo contava como sucesso (foi assim no Autoyetu até 16/12/2026: o
# nó de resposta era tratado como gatilho e respondia logo no primeiro passo, com o pedido).
ESPERADO = {"cpu": b"4675", "csv": b"5000", "io": None}
ECO = b'"webhook":{"body"'


def pedido(url, timeout=TIMEOUT, esperado=None):
    t0 = time.perf_counter()
    try:
        req = urllib.request.Request(url, data=b'{"bench":true}', method="POST",
                                     headers={"Content-Type": "application/json"})
        with urllib.request.urlopen(req, timeout=timeout) as r:
            corpo = r.read()
            ok = 200 <= r.status < 300
            err = "" if ok else f"HTTP {r.status}"
            if ok and ECO in corpo.replace(b" ", b""):
                ok, err = False, "resposta prematura (eco do pedido)"
            elif ok and esperado and esperado not in corpo:
                ok, err = False, f"resultado inesperado: {corpo[:80]!r}"
    except Exception as e:  # noqa: BLE001
        ok, err = False, f"{type(e).__name__}: {e}"[:160]
    return ok, time.perf_counter() - t0, err


def lote(url, n=N, esperado=None):
    t0 = time.perf_counter()
    with ThreadPoolExecutor(max_workers=n) as ex:
        res = list(ex.map(lambda _: pedido(url, esperado=esperado), range(n)))
    total = time.perf_counter() - t0
    oks = [r for r in res if r[0]]
    lat = sorted(r[1] for r in oks)
    return dict(ok=len(oks), falhas=n - len(oks), total_s=round(total, 3),
                debito=round(len(oks) / total, 2),
                lat_med_s=round(st.median(lat), 3) if lat else None,
                lat_max_s=round(max(lat), 3) if lat else None,
                erros=sorted({r[2] for r in res if not r[0]})[:5])


class Pico:
    def __init__(self, cont):
        self.cont, self.pico, self.amostras, self._fim = cont, 0.0, 0, threading.Event()

    def __enter__(self):
        def corre():
            while not self._fim.is_set():
                t, _ = memoria(self.cont)
                self.pico = max(self.pico, t)
                self.amostras += 1
        self._t = threading.Thread(target=corre, daemon=True)
        self._t.start()
        return self

    def __exit__(self, *a):
        self._fim.set()
        self._t.join(timeout=30)


def cpu_total(cont):
    out = sh(["docker", "stats", "--no-stream", "--format", "{{.CPUPerc}}"] + cont, check=False)
    tot = 0.0
    for l in out.split():
        try:
            tot += float(l.strip().rstrip("%"))
        except ValueError:
            pass
    return tot


def esperar_ocioso(cont, limite=900):
    """Espera que a pilha acabe o trabalho em atraso (CPU somada < 10 % em 3 amostras seguidas).

    Um perfil que deixa execuções por acabar (por exemplo, pedidos que o cliente já desistiu de
    esperar) contaminaria a medição seguinte. Devolve os segundos esperados.
    """
    t0 = time.perf_counter()
    seguidas = 0
    while time.perf_counter() - t0 < limite:
        seguidas = seguidas + 1 if cpu_total(cont) < 10 else 0
        if seguidas >= 3:
            break
    return round(time.perf_counter() - t0, 1)


def subir(cfg):
    args = cfg["base"] + cfg["extra"] + ["up", "-d"] + cfg["servicos"]
    t0 = time.perf_counter()
    sh(args)
    # pronto = primeiro pedido ao fluxo I/O respondido com sucesso
    while time.perf_counter() - t0 < 300:
        ok, _, _ = pedido(cfg["io"], timeout=10)
        if ok:
            return round(time.perf_counter() - t0, 2)
        time.sleep(0.25)
    raise RuntimeError("a pilha não ficou pronta em 300 s")


def ensaiar(chave, perfis=("io", "cpu", "csv")):
    cfg = CONFIGS[chave]
    log("==", chave, cfg["nome"])
    parar_tudo()
    frios = []
    for i in range(3):
        parar_tudo()
        time.sleep(3)
        t = subir(cfg)
        frios.append(t)
        log(f"arranque a frio {i + 1}: {t} s")
    # memória em repouso: 60 s após o último arranque, mediana de 5 amostras
    time.sleep(60)
    rep = [memoria(cfg["cont"]) for _ in range(5)]
    repouso = round(st.median(r[0] for r in rep), 2)
    log(f"repouso {repouso} MiB {rep[-1][1]}")
    out = dict(config=chave, nome=cfg["nome"], data=time.strftime("%Y-%m-%d %H:%M"),
               n=N, timeout_s=TIMEOUT, aquecimento=AQUEC, arranques_s=frios,
               repouso_mib=repouso, repouso_por_contentor=rep[-1][1])
    for perfil in perfis:
        for _ in range(AQUEC):
            pedido(cfg[perfil], esperado=ESPERADO[perfil])
        reps = []
        with Pico(cfg["cont"]) as p:
            for r in range(REPS):
                x = lote(cfg[perfil], esperado=ESPERADO[perfil])
                time.sleep(5)
                # cada lote começa com a pilha parada: o que sobrou do lote anterior não conta
                x["espera_ocioso_s"] = esperar_ocioso(cfg["cont"], limite=300)
                reps.append(x)
                log(perfil, r + 1, x)
        out[perfil] = reps
        out[f"espera_ocioso_{perfil}_s"] = esperar_ocioso(cfg["cont"])
        log(f"pilha ociosa após {perfil}: {out[f'espera_ocioso_{perfil}_s']} s")
        out[f"pico_{perfil}_mib"] = round(p.pico, 2)
        out[f"amostras_{perfil}"] = p.amostras
        log(f"pico {perfil}: {p.pico:.1f} MiB ({p.amostras} amostras)")
    SAIDA.mkdir(parents=True, exist_ok=True)
    (SAIDA / (f"{chave}.json" if len(perfis) == 3 else f"{chave}_{'-'.join(perfis)}.json")).write_text(json.dumps(out, ensure_ascii=False, indent=1), encoding="utf-8")
    parar_tudo()


if __name__ == "__main__":
    perfis = ("io", "cpu", "csv")
    args = []
    for a in sys.argv[1:]:
        if a.startswith("--perfis="):
            perfis = tuple(a.split("=", 1)[1].split(","))
        else:
            args.append(a)
    escolhidas = args or list(CONFIGS)
    for c in escolhidas:
        try:
            ensaiar(c, perfis)
        except Exception as e:  # noqa: BLE001
            log("FALHOU", c, e)
            parar_tudo()
    log("fim")
