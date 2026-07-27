import sqlite3
import json

conn = sqlite3.connect('c:/Users/GelsonCosta/Documents/IMETRO/TFC/Autoyetu/backend/autoyetu.db')
cursor = conn.cursor()

cursor.execute("SELECT name FROM sqlite_master WHERE type='table'")
tables = cursor.fetchall()
print("Tables:", tables)

cursor.execute("SELECT id, status, created_at FROM executions ORDER BY created_at DESC LIMIT 1")
exec_row = cursor.fetchone()

if not exec_row:
    print("No executions found.")
    exit(0)

exec_id = exec_row[0]
print(f"Latest Execution: {exec_id} (Status: {exec_row[1]})")

cursor.execute("SELECT step_order, run_index, node_type, status, message, error_details FROM execution_logs WHERE execution_id = ? ORDER BY step_order ASC, run_index ASC", (exec_id,))
logs = cursor.fetchall()

for l in logs:
    print(f"Step {l[0]} (Run {l[1]}) - Node: {l[2]} - Status: {l[3]} - Message: {l[4]} - Error: {l[5]}")

conn.close()
