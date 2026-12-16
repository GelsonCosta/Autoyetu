"""Gera o CSV do ensaio de nós de origem (determinístico): 5.000 linhas, 6 colunas."""
import random
import sys
from pathlib import Path

LINHAS = int(sys.argv[1]) if len(sys.argv) > 1 else 5000
SAIDA = Path(__file__).resolve().parent / "dados" / "vendas.csv"
CIDADES = ["Luanda", "Benguela", "Huambo", "Lubango", "Cabinda", "Malanje", "Namibe", "Uíge"]
rnd = random.Random(20261216)
SAIDA.parent.mkdir(parents=True, exist_ok=True)
with SAIDA.open("w", encoding="utf-8", newline="") as f:
    f.write("id,cliente,nif,cidade,valor_aoa,data\n")
    for i in range(1, LINHAS + 1):
        f.write(f"{i},Cliente {rnd.randint(1, 900)},{rnd.randint(5000000000, 5999999999)},"
                f"{rnd.choice(CIDADES)},{rnd.randint(500, 950000)}.{rnd.randint(0, 99):02d},"
                f"2026-{rnd.randint(1, 12):02d}-{rnd.randint(1, 28):02d}\n")
print(SAIDA, SAIDA.stat().st_size, "bytes")
