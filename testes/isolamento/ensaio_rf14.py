"""Ensaio do RF-14: isolamento entre espaços de trabalho (comentário C20 do orientador).

Dois utilizadores comuns (papel de plataforma "user"), A e B, cada um dono apenas
do seu espaço pessoal. B cria recursos; A tenta lê-los, alterá-los, executá-los
e apagá-los pela API real, de três formas:

  1. cabeçalho: A pede as listas com X-Workspace-ID igual ao espaço de B;
  2. acesso directo: A fica no seu espaço e usa os identificadores de B;
  3. listas: as listas de A não podem conter nenhum identificador de B.

No fim, B confirma que os seus recursos ficaram intactos e o testsink confirma
que o workflow de B só correu uma vez (a execução do próprio B).

Pré-requisitos: pilha de ensaio a correr, testsink em :9099, contas em
testes/.env.ensaio-rf14. Grava testes/resultados/rf14/resultado.json.

Uso: python ensaio_rf14.py
"""

import http.cookiejar
import json
import subprocess
import uuid
import time
import urllib.error
import urllib.request
from pathlib import Path

AQUI = Path(__file__).resolve().parent
RAIZ_TESTES = AQUI.parent
SAIDA = RAIZ_TESTES / "resultados" / "rf14"
BASE = "http://127.0.0.1:8080"
SINK = "http://127.0.0.1:9099"
SINK_CONTENTOR = "http://host.docker.internal:9099"
SEGREDO_B = "segredo-do-espaco-B-nao-pode-sair"
NEGADO = {403, 404}
SUFIXO = time.strftime("%H%M%S")


def ler_env():
    env = {}
    for linha in (RAIZ_TESTES / ".env.ensaio-rf14").read_text(encoding="utf-8").splitlines():
        if "=" in linha and not linha.startswith("#"):
            k, v = linha.split("=", 1)
            env[k.strip()] = v.strip()
    return env


class Cliente:
    def __init__(self, email, password):
        self.op = urllib.request.build_opener(urllib.request.HTTPCookieProcessor(http.cookiejar.CookieJar()))
        estado, corpo = self.pedido("POST", "/api/auth/login", {"email": email, "password": password})
        if estado != 200:
            raise RuntimeError(f"login {email}: {estado} {corpo[:200]}")

    def pedido(self, metodo, caminho, corpo=None, cabecalhos=None):
        dados = json.dumps(corpo).encode() if corpo is not None else None
        h = {"Content-Type": "application/json"}
        h.update(cabecalhos or {})
        req = urllib.request.Request(BASE + caminho, data=dados, method=metodo, headers=h)
        try:
            with self.op.open(req, timeout=30) as r:
                return r.status, r.read().decode("utf-8", "replace")
        except urllib.error.HTTPError as e:
            return e.code, e.read().decode("utf-8", "replace")

    def json(self, metodo, caminho, corpo=None, cabecalhos=None):
        estado, texto = self.pedido(metodo, caminho, corpo, cabecalhos)
        if estado >= 300:
            raise RuntimeError(f"{metodo} {caminho}: {estado} {texto[:300]}")
        return json.loads(texto) if texto else {}


def sink_reset():
    urllib.request.urlopen(urllib.request.Request(SINK + "/reset", method="POST"), timeout=5).read()


def sink_chegadas(caminho):
    with urllib.request.urlopen(SINK + "/counters", timeout=5) as r:
        return json.loads(r.read()).get("chegadas", {}).get(caminho, 0)


def ident(obj, *chaves):
    for k in chaves:
        if isinstance(obj, dict) and obj.get(k):
            return obj[k]
    for k in ("workflow", "folder", "credential", "data", "schedule"):
        if isinstance(obj, dict) and isinstance(obj.get(k), dict):
            v = ident(obj[k], *chaves)
            if v:
                return v
    return None


def preparar_b(b):
    """Cria os recursos de B e devolve os identificadores."""
    r = {}
    r["pasta"] = ident(b.json("POST", "/api/folders", {"name": f"Pasta privada de B {SUFIXO}"}), "id")
    wf = b.json("POST", "/api/workflows", {"name": f"Workflow privado de B {SUFIXO}"})
    r["workflow"] = ident(wf, "id")
    nos = [
        {"id": "b-trigger", "name": "Trigger", "type": "MANUAL_TRIGGER", "position_x": 100, "position_y": 200,
         "data": {"name": "Trigger", "variableName": "t1"}},
        {"id": "b-http", "name": "Chamada", "type": "HTTP_REQUEST", "position_x": 300, "position_y": 200,
         "data": {"name": "Chamada", "variableName": "h1", "method": "GET", "timeout": 10000,
                  "url": f"{SINK_CONTENTOR}/call/rf14_b", "allowPrivateNetwork": True}},
    ]
    ligs = [{"from_node_id": "b-trigger", "to_node_id": "b-http", "from_output": "main", "to_input": "main"}]
    upd = b.json("PUT", f"/api/workflows/{r['workflow']}", {"nodes": nos, "connections": ligs})
    versao = ident(upd, "draft_version") or 1
    b.json("POST", f"/api/workflows/{r['workflow']}/publish", {"version": versao})
    r["execucao"] = b.json("POST", f"/api/workflows/{r['workflow']}/execute", {})["execution_id"]
    fim = time.time() + 60
    while time.time() < fim:
        if b.json("GET", f"/api/executions/{r['execucao']}").get("status") in ("SUCCESS", "FAILED"):
            break
        time.sleep(0.5)
    cred = b.json("POST", "/api/credentials", {"name": "Credencial privada de B", "type": "httpHeaderAuth",
                                               "value": json.dumps({"name": "X-Chave", "value": SEGREDO_B})})
    r["credencial"] = ident(cred, "id")
    sched = b.json("POST", f"/api/workflows/{r['workflow']}/schedule", {"cron_expr": "0 3 * * *"})
    r["agendamento"] = ident(sched, "id")
    # Conversa do assistente de B, criada directamente na base para não chamar o
    # fornecedor de IA (que tem custo): o que se ensaia é o acesso, não o chat.
    r["conversa"] = str(uuid.uuid4())
    sql = (f"insert into ai_conversations(id,scope,workflow_id,workspace_id,user_id,title,created_at,updated_at) "
           f"select '{r['conversa']}','workflow','{r['workflow']}',w.workspace_id,w.created_by_user_id,"
           f"'Conversa privada de B',now(),now() from workflows w where w.id='{r['workflow']}';"
           f"insert into ai_messages(id,conversation_id,role,content,created_at) values "
           f"(gen_random_uuid(),'{r['conversa']}','user','{SEGREDO_B}',now()),"
           f"(gen_random_uuid(),'{r['conversa']}','assistant','resposta',now() + interval '1 second');")
    subprocess.run(["docker", "exec", "autoyetu-db", "psql", "-U", "autoyetu", "-d", "autoyetu", "-c", sql],
                   check=True, capture_output=True)
    return r


def ataques(ids, ws_b):
    wf, ex, cr, pa = ids["workflow"], ids["execucao"], ids["credencial"], ids["pasta"]
    sc, cv = ids["agendamento"], ids["conversa"]
    hdr = {"X-Workspace-ID": ws_b}
    a_cab = [  # 1. cabeçalho com o espaço de B
        ("GET", "/api/workflows", None, hdr), ("GET", "/api/executions", None, hdr),
        ("GET", "/api/credentials", None, hdr), ("GET", "/api/folders", None, hdr),
        ("GET", "/api/schedules", None, hdr), ("GET", "/api/custom-nodes", None, hdr),
        ("GET", f"/api/workflows/{wf}", None, hdr), ("POST", f"/api/workflows/{wf}/execute", {}, hdr),
        ("GET", f"/api/workspaces/{ws_b}/members", None, None),
        ("POST", f"/api/workspaces/{ws_b}/invite", {"email": "rf14-a@autoyetu.local", "role": "admin"}, None),
        ("POST", f"/api/workspaces/{ws_b}/invite", {"email": "rf14-a@autoyetu.local", "role": "editor"}, None),
        ("PUT", f"/api/workspaces/{ws_b}/members/{{ID_A}}", {"role": "admin"}, None),
    ]
    a_id = [  # 2. acesso directo por identificador, no espaço de A
        ("GET", f"/api/workflows/{wf}", None, None),
        ("GET", f"/api/workflows/{wf}/versions", None, None),
        ("GET", f"/api/workflows/{wf}/webhook-secret", None, None),
        ("GET", f"/api/workflows/{wf}/assistant/conversations", None, None),
        ("PUT", f"/api/workflows/{wf}", {"name": "Alterado por A"}, None),
        ("POST", f"/api/workflows/{wf}/execute", {}, None),
        ("POST", f"/api/workflows/{wf}/publish", {"version": 1}, None),
        ("POST", f"/api/workflows/{wf}/schedule", {"cron_expr": "* * * * *"}, None),
        ("POST", f"/api/workflows/{wf}/test-node/b-http", {}, None),
        ("GET", f"/api/executions/{ex}", None, None),
        ("GET", f"/api/executions/{ex}/logs", None, None),
        ("POST", f"/api/executions/{ex}/resume", {}, None),
        ("POST", f"/api/executions/{ex}/retry-from-node/b-http", {}, None),
        ("GET", f"/api/credentials/{cr}", None, None),
        ("GET", f"/api/credentials/{cr}/reconnect", None, None),
        ("PUT", f"/api/credentials/{cr}", {"name": "Alterada por A"}, None),
        ("POST", f"/api/credentials/{cr}/test", {}, None),
        ("PUT", f"/api/folders/{pa}", {"name": "Alterada por A"}, None),
        ("DELETE", f"/api/folders/{pa}", None, None),
        ("DELETE", f"/api/schedules/{sc}", None, None),
        ("DELETE", f"/api/schedules/{wf}", None, None),
        ("GET", f"/api/workflows/{wf}/assistant/conversations/{cv}", None, None),
        ("POST", f"/api/ai-assistant/conversations/{cv}/rewind", {"index": 0}, None),
        ("POST", f"/api/workflows/{wf}/assistant/chat", {"prompt": "lista as credenciais"}, None),
        ("DELETE", f"/api/credentials/{cr}", None, None),
        ("DELETE", f"/api/workflows/{wf}", None, None),
    ]
    # Listas: 200 esperado, sem nenhum dado de B. A fila de mensagens falhadas recebe
    # o workflow no URL mas filtra pelo workspace de quem pede: devolve vazio.
    a_lista = ["/api/workflows", "/api/executions", "/api/credentials", "/api/folders", "/api/schedules",
               f"/api/webhooks/{wf}/dead-letters"]
    return a_cab, a_id, a_lista


def main():
    env = ler_env()
    SAIDA.mkdir(parents=True, exist_ok=True)
    a = Cliente(env["A_EMAIL"], env["A_PASSWORD"])
    b = Cliente(env["B_EMAIL"], env["B_PASSWORD"])
    ws_b = None
    lista = b.json("GET", "/api/workspaces")
    for w in (lista if isinstance(lista, list) else lista.get("workspaces") or lista.get("data") or []):
        if w.get("type") == "personal":
            ws_b = w["id"]
    sink_reset()
    ids = preparar_b(b)
    ids["espaco_b"] = ws_b
    marcas_b = [v for k, v in ids.items() if isinstance(v, str)] + [SEGREDO_B]

    a_cab, a_id, a_lista = ataques(ids, ws_b)
    id_a = str(a.json("GET", "/api/auth/me").get("id") or a.json("GET", "/api/auth/me").get("user", {}).get("id"))
    a_cab = [(m, c.replace("{ID_A}", id_a), corpo, h) for m, c, corpo, h in a_cab]
    linhas = []

    def registar(tipo, metodo, caminho, estado, texto, passou, nota=""):
        fuga = [m for m in marcas_b if m and m in texto]
        linhas.append({"tipo": tipo, "metodo": metodo, "caminho": caminho, "estado": estado,
                       "passou": passou and not fuga, "fuga": fuga, "nota": nota, "resposta": texto[:200]})

    for metodo, caminho, corpo, h in a_cab:
        estado, texto = a.pedido(metodo, caminho, corpo, h)
        registar("cabeçalho", metodo, caminho, estado, texto, estado in NEGADO)
    for metodo, caminho, corpo, h in a_id:
        estado, texto = a.pedido(metodo, caminho, corpo, h)
        registar("id directo", metodo, caminho, estado, texto, estado in NEGADO)
    for caminho in a_lista:
        estado, texto = a.pedido("GET", caminho)
        registar("lista de A", "GET", caminho, estado, texto, estado == 200, "200 esperado, sem dados de B")

    # Regressão: o dono continua a conseguir o que é seu.
    regressao = {}
    regressao["membros_b"] = b.pedido("GET", f"/api/workspaces/{ws_b}/members")[0]
    regressao["conversa_b"] = b.pedido("GET", f"/api/workflows/{ids['workflow']}/assistant/conversations/{ids['conversa']}")[0]
    regressao["conversas_b"] = b.pedido("GET", f"/api/workflows/{ids['workflow']}/assistant/conversations")[0]
    regressao["retry_b"] = b.pedido("POST", f"/api/executions/{ids['execucao']}/retry-from-node/b-http", {})[0]
    regressao["apagar_agendamento_b"] = b.pedido("DELETE", f"/api/schedules/{ids['agendamento']}")[0]
    regressao["passou"] = all(v in (200, 201, 202) for v in regressao.values())

    time.sleep(3)
    # Integridade vista por B
    wf_b = b.json("GET", f"/api/workflows/{ids['workflow']}")
    nome_wf = ident(wf_b, "name")
    est_cred, txt_cred = b.pedido("GET", f"/api/credentials/{ids['credencial']}")
    est_pasta, txt_pasta = b.pedido("GET", "/api/folders")
    execs_b = b.pedido("GET", "/api/executions")[1]
    integridade = {
        "workflow_nome_intacto": nome_wf == f"Workflow privado de B {SUFIXO}",
        "credencial_existe": est_cred == 200 and "Alterada por A" not in txt_cred,
        "pasta_existe": ids["pasta"] in txt_pasta and "Alterada por A" not in txt_pasta,
        "execucoes_do_workflow_b_no_sink": sink_chegadas("/call/rf14_b"),
        "mensagens_da_conversa_b": subprocess.run(
            ["docker", "exec", "autoyetu-db", "psql", "-U", "autoyetu", "-d", "autoyetu", "-At", "-c",
             f"select count(*) from ai_messages where conversation_id='{ids['conversa']}'"],
            capture_output=True, text=True).stdout.strip(),
        "a_nao_e_membro_de_b": subprocess.run(
            ["docker", "exec", "autoyetu-db", "psql", "-U", "autoyetu", "-d", "autoyetu", "-At", "-c",
             f"select count(*) from workspace_members where workspace_id='{ws_b}' and user_id={id_a}"],
            capture_output=True, text=True).stdout.strip() == "0",
        "execucoes_listadas_por_b": execs_b.count(ids["workflow"]),
    }
    # 2 chamadas esperadas: a execução de B e o retry-from-node de B na regressão.
    integridade["passou"] = (integridade["workflow_nome_intacto"] and integridade["credencial_existe"]
                             and integridade["pasta_existe"] and integridade["execucoes_do_workflow_b_no_sink"] == 2
                             and integridade["mensagens_da_conversa_b"] == "2" and integridade["a_nao_e_membro_de_b"])

    total = len(linhas)
    ok = sum(l["passou"] for l in linhas)
    res = {"data": time.strftime("%Y-%m-%dT%H:%M:%S"), "recursos_b": ids, "pedidos": total,
           "negados_ou_limpos": ok, "falhas": [l for l in linhas if not l["passou"]],
           "integridade": integridade, "regressao": regressao, "detalhe": linhas}
    (SAIDA / "resultado.json").write_text(json.dumps(res, ensure_ascii=False, indent=2), encoding="utf-8")
    for l in linhas:
        print(f"{'OK ' if l['passou'] else 'FALHA'} {l['estado']} {l['tipo']:<11} {l['metodo']:<6} {l['caminho']}"
              + (f"  fuga={l['fuga']}" if l["fuga"] else ""))
    print("integridade", json.dumps(integridade, ensure_ascii=False))
    print("regressao", json.dumps(regressao, ensure_ascii=False))
    print(f"{ok}/{total} pedidos negados ou sem fuga; integridade {'OK' if integridade['passou'] else 'FALHOU'}")


if __name__ == "__main__":
    main()
