# Autoyetu

Plataforma web de orquestração de *workflows*, de código aberto e auto-hospedada, pensada para pequenas e médias empresas angolanas: corre em hardware modesto (2 vCPU e 2 GB de RAM), retoma automaticamente execuções interrompidas por falhas e integra serviços locais como AppyPay, Banzami, Angola API, eSMS e Kamba SMS.

Desenvolvida no âmbito do Trabalho de Fim de Curso de Gelson da Costa (IMETRO, 2026).

## Funcionalidades

- Editor visual de *workflows* em grafo, com execução em tempo real por WebSocket.
- Gatilhos por *webhook*, agendamento (*cron*), *polling* e aprovação humana.
- Cerca de 30 integrações, incluindo conectores angolanos, Google Workspace, WhatsApp, Telegram, Slack e bases de dados.
- Nó de código JavaScript isolado numa *sandbox* QuickJS, com tempo limite.
- Retoma automática após falha do *worker*, sem repetir os passos já concluídos.
- Espaços de trabalho isolados, com papéis por membro, e credenciais cifradas em AES-GCM.
- Assistente opcional de construção de *workflows* por IA (DeepSeek por omissão; OpenAI e Gemini como alternativas).

## Tecnologias

Go (API, *worker* e motor de execução), React com TypeScript (cliente web, servido pelo próprio binário Go em `/app`), PostgreSQL 16 com `pgvector` e Redis 7.

## Instalação

O guia completo, com e sem contentores, está em [docs/INSTALACAO.md](docs/INSTALACAO.md). Resumo da via com Docker:

```bash
cp .env.example .env.prod   # definir JWT_SECRET, ENCRYPTION_KEY e as senhas
docker compose -f docker-compose.prod.yml --env-file .env.prod up -d
```

A `ENCRYPTION_KEY` cifra as credenciais guardadas: sem ela não é possível decifrá-las, por isso deve ter cópia de segurança fora do servidor.

## Testes

- Testes automatizados do *backend*: `cd backend && go test ./...`
- Ensaios experimentais do TFC (resiliência, isolamento, desempenho e comparação com o n8n): pasta [testes/](testes/LEIA-ME.md).

A versão usada nos ensaios está marcada com a etiqueta `tfc-ensaios`.

## Licença

Distribuído sob a Apache License 2.0. Ver o ficheiro [LICENSE](LICENSE).
