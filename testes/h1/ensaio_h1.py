"""Ensaio da hipótese H1 e do RNF-03: retoma após interrupção.

Corre cada variante N vezes contra a pilha de ensaio (docker-compose.prod.yml +
testes/docker-compose.limits.yml) e grava um JSON por variante em
testes/resultados/h1v2/. Só usa a biblioteca padrão.

Pré-requisitos:
  - pilha de ensaio a correr (contentores autoyetu-api, -worker, -db, -redis);
  - três testsink no anfitrião:
        testsink.exe -addr :9099                 (nós rápidos)
        testsink.exe -addr :9098 -delay 10s      (nó em curso, variante em_curso)
        testsink.exe -addr :9097 -delay 170s     (nó longo, falso positivo)
  - testes/.env.ensaio-h1 com H1_EMAIL e H1_PASSWORD da conta de ensaio.

Variantes:
  entre_nos       kill -9 do worker durante a pausa de 5 s entre dois nós
  em_curso        kill -9 do worker com um pedido HTTP a meio (testsink 9098)
  suspensao       kill -9 do worker com a execução PAUSED à espera de aprovação
  falso_positivo  5 execuções saudáveis de 170 s em simultâneo, sem interrupção
  corte_total     kill -9 simultâneo dos quatro contentores com um nó a meio
  perda_redis     como corte_total, mas o Redis volta vazio (FLUSHALL) antes de
                  a aplicação arrancar: mede o que a retoma vale sem a cache

Uso:
  python ensaio_h1.py entre_nos 5
  python ensaio_h1.py perda_redis 5 --rotulo durable_off
"""

import argparse
import http.cookiejar
import json
import os
import subprocess
import sys
import time
import urllib.error
import urllib.request
from pathlib import Path

AQUI = Path(__file__).resolve().parent
RAIZ_TESTES = AQUI.parent
SAIDA = RAIZ_TESTES / "resultados" / "h1v2"
BASE = os.environ.get("H1_BASE", "http://127.0.0.1:8080")

SINK = "http://127.0.0.1:9099"
SINK_LENTO = "http://127.0.0.1:9098"
SINK_FP = "http://127.0.0.1:9097"
SINK_FP_CONTENTOR = "http://host.docker.internal:9097"
SINK_CONTENTOR = "http://host.docker.internal:9099"

WF_ENTRE_NOS = "0f09f4fb-17a4-4b95-a6b2-54514e1d7b33"
WF_EM_CURSO = "8ecc37c9-6b34-4e54-974e-211c889fa575"
WF_SUSPENSAO = "48170510-9d7d-4c3b-a04f-21ce07cead20"
NOME_WF_FP = "H1 Falso Positivo 170s"

CONTENTORES = ["autoyetu-db", "autoyetu-redis", "autoyetu-api", "autoyetu-worker"]
TERMINAIS = {"SUCCESS", "FAILED", "CANCELLED"}
LIMITE_S = 900


# --- utilitários -------------------------------------------------------------

def ler_env():
    env = {}
    for linha in (RAIZ_TESTES / ".env.ensaio-h1").read_text(encoding="utf-8").splitlines():
        if "=" in linha and not linha.startswith("#"):
            k, v = linha.split("=", 1)
            env[k.strip()] = v.strip()
    return env


def docker(*args, check=True):
    r = subprocess.run(["docker", *args], capture_output=True, text=True, encoding="utf-8", errors="replace")
    if check and r.returncode != 0:
        raise RuntimeError(f"docker {' '.join(args)}: {r.stderr.strip()}")
    return r.stdout


def esperar_saudavel(nome, limite=180):
    fim = time.time() + limite
    while time.time() < fim:
        estado = docker("inspect", nome, "--format", "{{.State.Running}} {{if .State.Health}}{{.State.Health.Status}}{{end}}", check=False).strip()
        if estado.startswith("true") and ("healthy" in estado and "unhealthy" not in estado or nome == "autoyetu-worker"):
            return
        time.sleep(0.5)
    raise RuntimeError(f"{nome} não ficou saudável")


class Api:
    def __init__(self, email, password):
        self.email, self.password = email, password
        self.jar = http.cookiejar.CookieJar()
        self.op = urllib.request.build_opener(urllib.request.HTTPCookieProcessor(self.jar))
        self.entrar()

    def entrar(self):
        self._pedido("POST", "/api/auth/login", {"email": self.email, "password": self.password}, relogin=False)

    def _pedido(self, metodo, caminho, corpo=None, relogin=True):
        dados = json.dumps(corpo).encode() if corpo is not None else None
        req = urllib.request.Request(BASE + caminho, data=dados, method=metodo,
                                     headers={"Content-Type": "application/json"})
        try:
            with self.op.open(req, timeout=30) as r:
                texto = r.read().decode("utf-8", "replace")
                return json.loads(texto) if texto else {}
        except urllib.error.HTTPError as e:
            if e.code == 401 and relogin:
                self.entrar()
                return self._pedido(metodo, caminho, corpo, relogin=False)
            raise RuntimeError(f"{metodo} {caminho}: {e.code} {e.read()[:300]!r}")

    def pedido(self, metodo, caminho, corpo=None):
        return self._pedido(metodo, caminho, corpo)

    def estado(self, exec_id):
        """Devolve o estado da execução, ou None se a API não responder."""
        try:
            return self.pedido("GET", f"/api/executions/{exec_id}").get("status")
        except Exception:
            return None

    def executar(self, wf):
        return self.pedido("POST", f"/api/workflows/{wf}/execute", {})["execution_id"]


def sink_get(base):
    with urllib.request.urlopen(base + "/counters", timeout=5) as r:
        return json.loads(r.read())


def sink_reset(base):
    urllib.request.urlopen(urllib.request.Request(base + "/reset", method="POST"), timeout=5).read()


def contagens(base, caminho):
    c = sink_get(base)
    return {"respondidos": c["por_caminho"].get(caminho, 0), "chegadas": c.get("chegadas", {}).get(caminho, 0)}


def esperar(cond, limite=120, passo=0.1, msg="condição"):
    fim = time.time() + limite
    while time.time() < fim:
        v = cond()
        if v:
            return v
        time.sleep(passo)
    raise RuntimeError(f"tempo esgotado à espera de {msg}")


def esperar_terminal(api, exec_id, limite=LIMITE_S):
    fim = time.time() + limite
    while time.time() < fim:
        s = api.estado(exec_id)
        if s in TERMINAIS:
            return s, time.time()
        time.sleep(0.5)
    return "SEM_CONCLUSAO", time.time()


def logs_worker(desde, exec_id):
    out = subprocess.run(["docker", "logs", "--since", desde, "autoyetu-worker"], capture_output=True,
                         text=True, encoding="utf-8", errors="replace")
    linhas = (out.stdout + out.stderr).splitlines()
    return [l for l in linhas if exec_id in l or "Recovery" in l][:40]


def agora_iso():
    return time.strftime("%Y-%m-%dT%H:%M:%S", time.gmtime())


def matar_worker():
    docker("kill", "-s", "KILL", "autoyetu-worker")
    t0 = time.time()
    docker("start", "autoyetu-worker", check=False)
    return t0


def matar_tudo(limpar_redis=False):
    docker("kill", "-s", "KILL", *CONTENTORES)
    t0 = time.time()
    docker("start", "autoyetu-db", "autoyetu-redis")
    esperar_saudavel("autoyetu-db")
    esperar_saudavel("autoyetu-redis")
    if limpar_redis:
        docker("exec", "autoyetu-redis", "redis-cli", "FLUSHALL")
    docker("start", "autoyetu-api", "autoyetu-worker")
    esperar_saudavel("autoyetu-api")
    return t0


# --- variantes ---------------------------------------------------------------

def v_entre_nos(api):
    sink_reset(SINK)
    desde = agora_iso()
    t_sub = time.time()
    eid = api.executar(WF_ENTRE_NOS)
    esperar(lambda: contagens(SINK, "/call/v1_pre")["respondidos"] >= 1, msg="nó Pre")
    time.sleep(1.5)  # dentro da pausa de 5 s
    pre_antes = contagens(SINK, "/call/v1_pre")
    t0 = matar_worker()
    estado, t1 = esperar_terminal(api, eid)
    return {
        "execucao": eid, "estado": estado, "retoma_s": round(t1 - t0, 1), "total_s": round(t1 - t_sub, 1),
        "pre_antes": pre_antes, "pre_depois": contagens(SINK, "/call/v1_pre"),
        "post_depois": contagens(SINK, "/call/v1_post"), "logs": logs_worker(desde, eid),
    }


def v_em_curso(api):
    sink_reset(SINK)
    sink_reset(SINK_LENTO)
    desde = agora_iso()
    t_sub = time.time()
    eid = api.executar(WF_EM_CURSO)
    esperar(lambda: contagens(SINK_LENTO, "/call/v2_inflight")["chegadas"] >= 1, msg="nó InFlight em curso")
    time.sleep(1.0)  # pedido claramente a meio (o testsink demora 10 s)
    em_curso_antes = contagens(SINK_LENTO, "/call/v2_inflight")
    t0 = matar_worker()
    estado, t1 = esperar_terminal(api, eid)
    return {
        "execucao": eid, "estado": estado, "retoma_s": round(t1 - t0, 1), "total_s": round(t1 - t_sub, 1),
        "pre_depois": contagens(SINK, "/call/v2_pre"),
        "em_curso_antes": em_curso_antes, "em_curso_depois": contagens(SINK_LENTO, "/call/v2_inflight"),
        "post_depois": contagens(SINK, "/call/v2_post"), "logs": logs_worker(desde, eid),
    }


def v_suspensao(api):
    sink_reset(SINK)
    desde = agora_iso()
    eid = api.executar(WF_SUSPENSAO)
    esperar(lambda: api.estado(eid) in ("PAUSED", "WAITING"), limite=60, passo=0.3, msg="PAUSED")
    t0 = matar_worker()
    esperar(lambda: docker("inspect", "autoyetu-worker", "--format", "{{.State.Running}}", check=False).strip() == "true",
            limite=60, msg="worker a correr")
    time.sleep(3)  # o worker reabre as ligações antes de aceitar trabalho
    t_aprov = time.time()
    api.pedido("POST", f"/api/executions/{eid}/resume", {})
    estado, t1 = esperar_terminal(api, eid)
    return {
        "execucao": eid, "estado": estado, "retoma_s": round(t1 - t_aprov, 1), "desde_kill_s": round(t1 - t0, 1),
        "pre_depois": contagens(SINK, "/call/v3_pre"), "post_depois": contagens(SINK, "/call/v3_post"),
        "logs": logs_worker(desde, eid),
    }


def garantir_wf_fp(api):
    lista = api.pedido("GET", "/api/workflows")
    itens = lista if isinstance(lista, list) else lista.get("workflows") or lista.get("data") or []
    for w in itens:
        if w.get("name") == NOME_WF_FP:
            return w["id"]
    wf = api.pedido("POST", "/api/workflows", {"name": NOME_WF_FP})
    wid = wf.get("id") or wf.get("workflow", {}).get("id")
    nos = [
        {"id": "fp-trigger", "name": "Trigger", "type": "MANUAL_TRIGGER", "position_x": 100, "position_y": 200,
         "data": {"name": "Trigger", "variableName": "t1"}},
        {"id": "fp-slow", "name": "Slow", "type": "HTTP_REQUEST", "position_x": 300, "position_y": 200,
         "data": {"name": "Slow", "variableName": "h1", "method": "GET", "timeout": 200000,
                  "url": f"{SINK_FP_CONTENTOR}/call/fp_slow", "allowPrivateNetwork": True}},
        {"id": "fp-post", "name": "Post", "type": "HTTP_REQUEST", "position_x": 500, "position_y": 200,
         "data": {"name": "Post", "variableName": "h2", "method": "GET", "timeout": 10000,
                  "url": f"{SINK_CONTENTOR}/call/fp_post", "allowPrivateNetwork": True}},
    ]
    ligs = [
        {"from_node_id": "fp-trigger", "to_node_id": "fp-slow", "from_output": "main", "to_input": "main"},
        {"from_node_id": "fp-slow", "to_node_id": "fp-post", "from_output": "main", "to_input": "main"},
    ]
    upd = api.pedido("PUT", f"/api/workflows/{wid}", {"nodes": nos, "connections": ligs})
    versao = upd.get("draft_version") or upd.get("workflow", {}).get("draft_version") or 1
    api.pedido("POST", f"/api/workflows/{wid}/publish", {"version": versao})
    return wid


def v_falso_positivo(api, n):
    """n execuções saudáveis de ~170 s em simultâneo, mais longas do que o limiar de 2 min."""
    wid = garantir_wf_fp(api)
    sink_reset(SINK)
    sink_reset(SINK_FP)
    desde = agora_iso()
    t_sub = time.time()
    ids = [api.executar(wid) for _ in range(n)]
    res = []
    for eid in ids:
        estado, t1 = esperar_terminal(api, eid)
        res.append({"execucao": eid, "estado": estado, "total_s": round(t1 - t_sub, 1)})
    lento = contagens(SINK_FP, "/call/fp_slow")
    post = contagens(SINK, "/call/fp_post")
    logs = subprocess.run(["docker", "logs", "--since", desde, "autoyetu-worker"], capture_output=True,
                          text=True, encoding="utf-8", errors="replace")
    linhas = [l for l in (logs.stdout + logs.stderr).splitlines() if "Recovery" in l]
    return {"execucoes": res, "fp_slow": lento, "fp_post": post, "esperado_por_no": n,
            "logs_recovery": linhas[:60]}


def v_corte(api, limpar_redis):
    sink_reset(SINK)
    sink_reset(SINK_LENTO)
    desde = agora_iso()
    t_sub = time.time()
    eid = api.executar(WF_EM_CURSO)
    esperar(lambda: contagens(SINK_LENTO, "/call/v2_inflight")["chegadas"] >= 1, msg="nó InFlight em curso")
    time.sleep(1.0)
    pre_antes = contagens(SINK, "/call/v2_pre")
    t0 = matar_tudo(limpar_redis=limpar_redis)
    t_pilha = time.time()
    estado, t1 = esperar_terminal(api, eid)
    return {
        "execucao": eid, "estado": estado, "retoma_s": round(t1 - t0, 1),
        "arranque_pilha_s": round(t_pilha - t0, 1), "total_s": round(t1 - t_sub, 1),
        "pre_antes": pre_antes, "pre_depois": contagens(SINK, "/call/v2_pre"),
        "em_curso_depois": contagens(SINK_LENTO, "/call/v2_inflight"),
        "post_depois": contagens(SINK, "/call/v2_post"), "logs": logs_worker(desde, eid),
    }


# --- principal ---------------------------------------------------------------

def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("variante", choices=["entre_nos", "em_curso", "suspensao", "falso_positivo", "corte_total", "perda_redis"])
    ap.add_argument("n", type=int, nargs="?", default=5)
    ap.add_argument("--rotulo", default="")
    a = ap.parse_args()

    env = ler_env()
    SAIDA.mkdir(parents=True, exist_ok=True)
    cfg = docker("inspect", "autoyetu-worker", "--format", "{{range .Config.Env}}{{println .}}{{end}}")
    config = {k: v for k, v in (l.split("=", 1) for l in cfg.splitlines() if "=" in l)
              if k in ("RECOVERY_STALE_AFTER", "RECOVERY_INTERVAL", "QUEUE_STALE_AFTER", "ENGINE_DURABLE_STEPS",
                       "WORKER_POOL_SIZE", "SANDBOX_POOL_SIZE", "GOMAXPROCS")}
    commit = subprocess.run(["git", "rev-parse", "HEAD"], capture_output=True, text=True, cwd=RAIZ_TESTES).stdout.strip()

    api = Api(env["H1_EMAIL"], env["H1_PASSWORD"])
    nome = a.variante + (f"_{a.rotulo}" if a.rotulo else "")
    destino = SAIDA / f"{nome}.json"
    resultado = {"variante": a.variante, "rotulo": a.rotulo, "inicio": agora_iso(), "commit": commit,
                 "config_worker": config, "repeticoes": []}

    if a.variante == "falso_positivo":
        resultado["repeticoes"].append(v_falso_positivo(api, a.n))
    else:
        fn = {"entre_nos": v_entre_nos, "em_curso": v_em_curso, "suspensao": v_suspensao,
              "corte_total": lambda x: v_corte(x, False), "perda_redis": lambda x: v_corte(x, True)}[a.variante]
        for i in range(a.n):
            try:
                r = fn(api)
            except Exception as e:  # regista e segue: uma repetição falhada também é um resultado
                r = {"erro": str(e)}
            r["repeticao"] = i + 1
            resultado["repeticoes"].append(r)
            print(json.dumps({k: v for k, v in r.items() if k != "logs"}, ensure_ascii=False), flush=True)
            destino.write_text(json.dumps(resultado, ensure_ascii=False, indent=2), encoding="utf-8")
            time.sleep(5)

    resultado["fim"] = agora_iso()
    destino.write_text(json.dumps(resultado, ensure_ascii=False, indent=2), encoding="utf-8")
    print("gravado em", destino)


if __name__ == "__main__":
    main()
