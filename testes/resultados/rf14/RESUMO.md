# Ensaio RF-14: isolamento entre espaços de trabalho (15/12/2026)

Documento de trabalho. Responde ao comentário C20 do orientador («como é garantido o isolamento entre espaços de trabalho e se foi testado: o Quadro C.4 não testa o RF-14») e ao C34/C35 («o RF-14 não foi testado»).

## Método

- Script: `testes/isolamento/ensaio_rf14.py`. Resultado detalhado (pedido a pedido): `resultado.json` nesta pasta.
- Dois utilizadores comuns (papel de plataforma `user`), A e B, cada um dono apenas do seu espaço pessoal (base local de ensaio; credenciais em `testes/.env.ensaio-rf14`, fora do git).
- B cria: pasta, workflow publicado, uma execução, credencial com valor secreto, agendamento e conversa do assistente de IA.
- A tenta, pela API real (pilha Docker de ensaio, commit base `199319e` com alterações por commitar):
  1. **cabeçalho**: pedir recursos com `X-Workspace-ID` igual ao espaço de B, e gerir membros do espaço de B (`/workspaces/:id/...`);
  2. **acesso directo**: no seu próprio espaço, ler, alterar, executar, agendar, reexecutar e apagar os recursos de B pelo identificador;
  3. **listas**: as suas listas não podem conter nenhum identificador nem o segredo de B.
- Critério: resposta 403 ou 404 em 1 e 2; 200 sem dados de B em 3; nenhum identificador nem o segredo de B em nenhuma resposta. No fim, B confirma que os seus recursos estão intactos, o testsink confirma quantas vezes o workflow de B correu e a base confirma que A não ficou membro do espaço de B.
- Regressão: B continua a conseguir listar os membros do seu espaço, ler e listar as suas conversas, reexecutar a partir de um nó e apagar o seu agendamento.

## Primeira corrida: o ensaio encontrou falhas reais

Na primeira corrida (antes de qualquer correcção), 27 de 37 pedidos foram correctamente negados. As restantes revelaram:

| # | Falha | Gravidade | Evidência |
|---|---|---|---|
| 1 | `POST /workflows/:id/schedule` e `DELETE /schedules/:id` não verificavam o workspace. A agendou o workflow de B (cron de minuto a minuto), substituindo o agendamento de B. | Alta | Resposta 201; o testsink registou uma execução do workflow de B disparada pelo agendamento de A antes de ser apagado |
| 2 | `/workspaces/:id/invite` e `/workspaces/:id/members/:userId` liam o papel de quem pede no workspace resolvido pelo middleware (o espaço pessoal de A, onde A é admin) e não no workspace do URL. A podia convidar-se para o espaço de B e promover-se a admin. | Crítica (escalada de privilégios) | O convite com papel `admin` só falhou pela validação do papel; com `editor` teria sido aceite (confirmado na leitura do código) |
| 3 | `GET /workspaces/:id/members` não verificava a pertença: expunha nomes e emails dos membros de B. | Média | Resposta 200 com os membros de B |
| 4 | Conversas do assistente de IA (`GET .../conversations`, `GET .../conversations/:id`, `POST .../rewind`) sem verificação de workspace; o chat aceitava `workspaceId` no corpo, o que permitia usar as credenciais de IA e de integrações de outro espaço. | Alta | Leitura do código; a lista devolvia 200 |
| 5 | `POST /executions/:id/retry-from-node/:nodeId` lia a chave de contexto errada (`user_id` em vez de `userID`) e respondia 401 a toda a gente; corrigida a chave, não verificava o workspace. | Média (funcionalidade partida, e acesso indevido latente) | Resposta 401 |
| 6 | Códigos errados sem fuga: eliminar pasta alheia respondia «eliminada com sucesso» sem eliminar; credencial alheia respondia 400/500 em vez de 404. | Baixa | Respostas 200/400/500 |

## Correcções (código, 15/12/2026)

Regra aplicada em todas: o recurso tem de pertencer ao workspace resolvido pelo middleware; caso contrário 404, sem distinguir «não existe» de «é de outro workspace».

- `features/schedule/service.go`, `handler.go`, `server/router.go`: criação e eliminação de agendamentos limitadas ao workspace.
- `features/workspace/service.go` (`RoleIn`) e `handler.go`: o papel é lido da pertença ao workspace do URL; não membro recebe 404.
- `features/ai_assistant/service.go` e `handler.go`: workspace do chat sempre o do middleware; workflow e conversa verificados no chat, na lista, na leitura e na rebobinagem.
- `features/execution/handler.go`: `retry-from-node` com a chave correcta e limitado ao workspace.
- `features/folder/service.go`, `handler.go`: 404 para pasta inexistente no workspace.
- `features/credential/handler.go`: 404 para credencial inexistente no workspace.

`go build`, `go vet` e `go test ./internal/features/...` sem falhas.

## Corrida final (depois das correcções)

- **44 de 44 pedidos** negados (403/404) ou, nas listas, sem nenhum dado de B.
- Integridade: nome do workflow de B intacto, credencial e pasta de B presentes, conversa de B com as 2 mensagens originais, A não é membro do espaço de B, o workflow de B correu exactamente 2 vezes (a execução de B e o `retry-from-node` do próprio B na verificação de regressão).
- Regressão: as cinco operações legítimas de B responderam 200.

## Para o texto do TFC

- RF-14: o isolamento é garantido por (i) um middleware que só aceita um workspace de que o utilizador é membro e (ii) filtro por `workspace_id` em cada consulta dos serviços; não há RLS no PostgreSQL. Acrescentar ao Quadro C.4 uma linha «Isolamento multi-inquilino (RF-14): 44 tentativas de acesso cruzado, 44 negadas».
- Ser honesto: o ensaio encontrou e permitiu corrigir seis falhas, uma delas de escalada de privilégios. É um resultado a favor do método (o teste de isolamento é necessário) e deve constar no Cap. IV.
- Limitação: o ensaio cobre as rotas da API listadas no script; não é uma auditoria exaustiva. RLS no PostgreSQL fica como recomendação (defesa em profundidade).
