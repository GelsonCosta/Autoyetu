"""Cria (ou reutiliza) o fluxo «Bench CSV» no Autoyetu, na conta de ensaio H1.

Webhook -> HTTP GET host.docker.internal:9096/vendas.csv (texto) -> CSV_PARSE -> Resposta com o n.º de linhas.
Imprime o URL do webhook.
"""
import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1] / "h1"))
import ensaio_h1 as h  # noqa: E402

NOME = "Bench CSV (nós de origem)"
CSV_URL = "http://host.docker.internal:9096/vendas.csv"


def main():
    env = h.ler_env()
    api = h.Api(env["H1_EMAIL"], env["H1_PASSWORD"])
    lista = api.pedido("GET", "/api/workflows")
    itens = lista if isinstance(lista, list) else lista.get("workflows") or lista.get("data") or []
    wid = next((w["id"] for w in itens if w.get("name") == NOME), None)
    if not wid:
        wf = api.pedido("POST", "/api/workflows", {"name": NOME})
        wid = wf.get("id") or wf.get("workflow", {}).get("id")
    nos = [
        {"id": "csv-hook", "name": "Webhook", "type": "WEBHOOK_TRIGGER", "position_x": 100, "position_y": 200,
         "data": {"name": "Webhook", "variableName": "webhook1", "httpMethod": "POST", "respondMode": "respondNode"}},
        {"id": "csv-get", "name": "Obter CSV", "type": "HTTP_REQUEST", "position_x": 320, "position_y": 200,
         "data": {"name": "Obter CSV", "variableName": "http1", "method": "GET", "timeout": 30000,
                  "url": CSV_URL, "responseFormat": "text", "allowPrivateNetwork": True}},
        {"id": "csv-parse", "name": "Ler CSV", "type": "CSV_PARSE", "position_x": 540, "position_y": 200,
         "data": {"name": "Ler CSV", "variableName": "csv1", "value": "{{ http1.httpResponse.data }}",
                  "delimiter": ",", "hasHeader": True}},
        {"id": "csv-resp", "name": "Resposta", "type": "RESPOND_TO_WEBHOOK", "position_x": 760, "position_y": 200,
         "data": {"name": "Resposta", "variableName": "respond1", "statusCode": 200,
                  "respondWith": "custom", "body": "linhas={{ csv1.csv1.count }}"}},
    ]
    ligs = [{"from_node_id": a, "to_node_id": b, "from_output": "main", "to_input": "main"}
            for a, b in (("csv-hook", "csv-get"), ("csv-get", "csv-parse"), ("csv-parse", "csv-resp"))]
    upd = api.pedido("PUT", f"/api/workflows/{wid}", {"nodes": nos, "connections": ligs})
    versao = upd.get("draft_version") or upd.get("workflow", {}).get("draft_version") or 1
    api.pedido("POST", f"/api/workflows/{wid}/publish", {"version": versao})
    print(f"{h.BASE}/api/webhooks/{wid}")


if __name__ == "__main__":
    main()
