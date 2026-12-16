"""
Lote CPU-bound logo após o arranque, sem aquecimento (explica a diferença para
o benchmark de Agosto, C29). 3 repetições por configuração, cada uma com
arranque novo. Resultados: testes/resultados/bench2/frio_cpu.json
"""
import json, sys, time
sys.path.insert(0, __file__.rsplit("\\", 1)[0].rsplit("/", 1)[0])
import ensaio_bench as b

out = {}
for c in ("aut2", "n8nq2", "n8nr2"):
    cfg = b.CONFIGS[c]
    reps = []
    for i in range(3):
        b.parar_tudo(); time.sleep(3)
        b.subir(cfg)
        x = b.lote(cfg["cpu"])
        reps.append(x)
        b.log(c, i + 1, x)
    out[c] = reps
b.parar_tudo()
(b.SAIDA / "frio_cpu.json").write_text(json.dumps(out, ensure_ascii=False, indent=1), encoding="utf-8")
b.log("fim")
