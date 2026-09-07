# AutoYetu: Master Technical Roadmap & Engineering Blueprint

Este documento estabelece o **plano diretor de engenharia e contexto técnico exaustivo** para a evolução da plataforma **AutoYetu**. Ele consolida as **Fases A à D** e o **Capítulo 5 (Experiência de Depuração e Testes de Alta Fidelidade)**, estruturando as entregas em **5 Rodadas de Desenvolvimento (Sprints)** incrementais, autossuficientes e com especificações de nível de produção para o backend (Go) e frontend (React/TypeScript).

---

## Índice do Blueprint

1. [Visão Geral da Arquitetura Alvo](#1-visão-geral-da-arquitetura-alvo)
2. [Convenções Técnicas, Invariantes e Armadilhas Conhecidas (Gotchas)](#2-convenções-técnicas-invariantes-e-armadilhas-conhecidas)
3. [Rodada 1: Suíte de Depuração Unitária e Inspetor de Webhooks](#rodada-1-suíte-de-depuração-unitária-e-inspetor-de-webhooks)
4. [Rodada 2: Engenharia de IA, Streaming de Traces e RAG Híbrido](#rodada-2-engenharia-de-ia-streaming-de-traces-e-rag-híbrido)
5. [Rodada 3: Paralelismo no Motor, Replay de Falhas e Chunks](#rodada-3-paralelismo-no-motor-replay-de-falhas-e-chunks)
6. [Rodada 4: Gestão Proativa de Credenciais e Ecossistema Local](#rodada-4-gestão-proativa-de-credenciais-e-ecossistema-local)
7. [Rodada 5: IDE Visual de Automação, Breakpoints e CI/CD](#rodada-5-ide-visual-de-automação-breakpoints-e-cicd)
8. [Especificação de Banco de Dados e Migrações (DDL)](#8-especificação-de-banco-de-dados-e-migrações-ddl)
9. [Matriz de Rastreabilidade e Guia de Execução](#9-matriz-de-rastreabilidade-e-guia-de-execução)

---

## 1. Visão Geral da Arquitetura Alvo

```mermaid
graph TB
    subgraph Client_Layer [Frontend: React 18 + Vite + TanStack + Jotai]
        Canvas[Canvas Interativo / React Flow]
        DebugConsole[Debug Console & Live Traces]
        ExprPlayground[Expression Playground]
        WebhookInspector[Live Webhook Recorder]
    end

    subgraph API_Gateway [Backend HTTP & WebSockets / Gin Engine]
        Router[API Router & Auth Middleware]
        WSHub[Realtime WebSocket Hub]
        TestRunner[Isolated Step Runner]
    end

    subgraph Core_Engine [Orchestrator & Execution Engine]
        DAGScheduler[Parallel DAG Scheduler / TopoSort]
        SandboxPool[QuickJS Isolation Sandbox Pool]
        AgentEngine[Schema Reflection AI Agent]
        ReplayEngine[Snapshot Replay Engine]
    end

    subgraph Data_Storage [Persistência & Cache]
        Postgres[(PostgreSQL: DB + pgvector + tsvector)]
        Redis[(Redis: Circular Buffers, Cache, DLQ)]
        BlobStorage[(Storage Adapter: S3 / Local Disk)]
    end

    Canvas --> Router
    DebugConsole --> WSHub
    ExprPlayground --> TestRunner
    Router --> Core_Engine
    WSHub --> Core_Engine
    Core_Engine --> Data_Storage
```

---

## 2. Convenções Técnicas, Invariantes e Armadilhas Conhecidas

Para assegurar que nenhum desenvolvimento quebre fluxos existentes ou introduza regressões silenciosas, todo desenvolvedor ou agente deve seguir rigorosamente as regras abaixo:

### 2.1. Backend Go & Engine Invariants

1. **Segurança Concorrente em Mapas (Map Mutation Danger):**
   - O Go dispara `fatal error: concurrent map read and map write` caso goroutines paralelas acessem o mesmo `WorkflowContext` ou `params.Context`.
   - **Regra:** Em execuções paralelas de ramos DAG, cada goroutine DEVE receber um clone raso/profundo do contexto (`cloneContext(params.Context)`). Apenas o merge final de saídas deve ser sincronizado com `sync.Mutex`.
2. **Biblioteca JSON Obrigatória:**
   - O projeto utiliza `"github.com/goccy/go-json"` em todo o backend para ganhos de performance. Nunca utilize o `encoding/json` padrão da biblioteca Go.
3. **Pipeline Binário (`$binary`):**
   - Arquivos manipulados entre nós (imagens, PDFs, áudios) NUNCA são salvos como bytes no PostgreSQL nem trafegam inteiros em texto base64 dentro do `$json`.
   - O objeto é registrado no storage via `storage.GetDefaultAdapter()` (`pkg/storage`) e apenas seus metadados (`StoragePath`, `FileName`, `MimeType`, `SizeBytes`) são colocados em `$binary[propName]`.
4. **Resolução de Templates e Expressões:**
   - Para interpolar variáveis de usuário, utilize sempre a função padrão:
     `rendered, err := template.Render(rawTemplateString, params.Context)`.
   - Suporta expressões como `{{ $json.campo }}`, `{{ $json.array[0].id }}` e funções lógicas.
5. **Assinatura Padronizada de Nós (`orchestrator.Executor`):**
   - Todos os executores de nós seguem a assinatura:
     `func(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error)`
   - Se o nó falhar, o erro retornado ativa a esteira de `retry.go` e `circuit_breaker.go`.

### 2.2. Frontend React/TypeScript Invariants

1. **Gerenciamento de Estado Dividido:**
   - Dados de telemetria em tempo real e nós selecionados no canvas: **Jotai Atoms** (`src/features/editor/store/atoms.ts`).
   - Sincronização e cache com o servidor HTTP: **TanStack Query** (`useQuery`, `useMutation`).
   - Movimentação gráfica e nós/arestas: **React Flow hooks** (`useReactFlow`, `setNodes`, `setEdges`).
2. **Nomes de Variáveis dos Nós (`variableName`):**
   - Se o usuário renomeia a propriedade `variableName` de um nó de `httpRequest` para `consultaCliente`, o frontend possui a rotina de renomeação em cascata que atualiza todas as expressões dependentes `{{ consultaCliente.data }}` em outros nós. Qualquer novo componente de teste deve respeitar esse mapeamento.

---

## Rodada 1: Suíte de Depuração Unitária e Inspetor de Webhooks
> **Foco Primário:** Capítulo 5 (Pilares 1, 3 e 4) + Fase D (Quick Wins de UX)  
> **Estimativa / Escopo:** 1 Sprint  
> **Objetivo:** Permitir testar nós de forma isolada em milissegundos e capturar webhooks reais com preview imediato.

### 1.1. Execução Unitária de Nó ("Test Step" / Executar Apenas Este Passo)

* **Contexto e Problema:**
  O backend já suporta parcialmente `mode=single` em [execution/handler.go](file:///c:/Users/GelsonCosta/Documents/IMETRO/TFC/Autoyetu/backend/internal/features/execution/handler.go), mas não resolve dinamicamente os dados dos nós pais para teste isolado, exigindo que o usuário rode o fluxo completo.
* **Backend (`internal/features/execution/`):**
  - **Novo Endpoint Dedicado:** `POST /api/workflows/:workflowId/test-node/:nodeId`
  - **Payload de Entrada (Opcional):**
    ```json
    {
      "mockInput": { "customField": "valor" },
      "usePinnedData": true
    }
    ```
  - **Lógica de Execução no Handler:**
    1. Localiza a versão de rascunho do workflow (`draft_version`).
    2. Encontra o nó `:nodeId` e obtém os nós pais que possuem arestas apontando para ele via `connections`.
    3. Constrói o contexto de entrada prioritário:
       - Se `mockInput` foi fornecido na requisição $\rightarrow$ usa diretamente.
       - Senão, se os nós pais tiverem `pinnedData` configurado $\rightarrow$ usa o dado fixado dos pais.
       - Senão, busca o registro mais recente em `node_io_data` referente aos nós pais.
       - Se não houver execuções prévias $\rightarrow$ injeta `$json: {}`.
    4. Executa o executor oficial do nó (`node_definition.GetGlobalExecutor(node.Type)`).
    5. Grava o resultado em `node_io_data` com `is_test: true` e emite via WebSocket para a UI.
    6. Retorna `{ success: true, durationMs: 42, input: {...}, output: {...} }`.
* **Frontend (`src/features/editor/components/node-settings-panel.tsx`):**
  - Adicionar o botão de ação rápida:
    ```tsx
    <Button 
      variant="outline" 
      size="sm" 
      className="gap-2 bg-primary/10 hover:bg-primary/20 text-primary border-primary/30"
      onClick={handleTestStep} 
      disabled={isTesting}
    >
      {isTesting ? <Loader2Icon className="w-4 h-4 animate-spin" /> : <PlayIcon className="w-4 h-4" />}
      Testar Este Passo
    </Button>
    ```
  - Ao concluir, alterna a aba de visualização diretamente para `"Output"`, exibindo a árvore JSON renderizada e badge com tempo em milissegundos.

### 1.2. Gravador e Inspetor de Webhooks (Live Webhook Event Recorder)

* **Contexto e Problema:**
  Parceiros como Meta (WhatsApp) e AppyPay enviam payloads com cabeçalhos e assinaturas difíceis de reproduzir manualmente.
* **Backend (`internal/features/webhook/` e `internal/redis/`):**
  - No handler do webhook (`internal/features/webhook/handler.go`), antes de disparar a fila assíncrona, intercepta e salva a requisição no Redis:
    ```go
    // Chave com TTL de 24h: webhook:recent:{workflowId}:{nodeId}
    key := fmt.Sprintf("webhook:recent:%s:%s", workflowID, nodeID)
    eventJSON, _ := json.Marshal(CapturedWebhookEvent{
        ID:        uuid.New().String(),
        Timestamp: time.Now(),
        Method:    c.Request.Method,
        Headers:   extractHeaders(c.Request.Header),
        Query:     extractQuery(c.Request.URL.Query()),
        Body:      parsedBody,
        ClientIP:  c.ClientIP(),
    })
    redisClient.LPush(ctx, key, eventJSON)
    redisClient.LTrim(ctx, key, 0, 9) // Mantém apenas os últimos 10
    redisClient.Expire(ctx, key, 24*time.Hour)
    ```
  - **Endpoints:**
    - `GET /api/webhooks/:workflowId/inspections/:nodeId` $\rightarrow$ retorna os 10 eventos ordenados do mais recente para o mais antigo.
    - `DELETE /api/webhooks/:workflowId/inspections/:nodeId` $\rightarrow$ limpa o buffer.
* **Frontend (`src/features/editor/components/webhook-node-header.tsx`):**
  - Painel de escuta com animação de radar: lista requisições com código de status HTTP, timestamp e endereço IP.
  - Botão **"Usar como Mock de Teste"**: injeta o `Body` recebido diretamente no `draftValues.pinnedData`, permitindo testar o restante do fluxo imediatamente com dados de produção.

### 1.3. Sandbox de Expressões com Live Preview (Expression Playground)

* **Backend (`internal/features/workflow/handler.go`):**
  - Endpoint de avaliação instantânea: `POST /api/workflows/eval-expression`
  - Recebe `{ expression: "{{ $json.total * 1.14 }}", context: { "total": 100 } }`.
  - Executa via `sandbox.QuickJSEval(code, context)` com timeout estrito de 200ms.
  - Retorna `{ success: true, result: 114, type: "number" }` ou `{ success: false, error: "SyntaxError: ..." }`.
* **Frontend (`src/components/ui/expression-modal.tsx`):**
  - Modal com 3 colunas:
    1. *Árvore de Variáveis:* exibe nós antecessores com valores reais (clique no campo insere o código no editor).
    2. *Editor Central:* Monaco Editor para sintaxe JS/template.
    3. *Live Output Preview:* calcula o resultado enquanto o usuário digita (debounced em 150ms).

---

## Rodada 2: Engenharia de IA, Streaming de Traces e RAG Híbrido
> **Foco Primário:** Fase B (Módulos de IA) + Capítulo 5 (Pilar 2)  
> **Estimativa / Escopo:** 1 Sprint  
> **Objetivo:** Tornar os AI Agents autônomos compreensíveis visualmente, previsíveis financeiramente e dotados de busca híbrida de alta precisão.

### 2.1. Live Reasoning & Tool Execution Traces no Chat

* **Contexto e Problema:**
  O AI Agent invoca ferramentas (Google Drive, WhatsApp, Código), mas o usuário só vê a resposta final após o término do loop, parecendo que o sistema congelou.
* **Backend (`internal/orchestrator/core/ai/ai_agent/`):**
  - No arquivo [loop_openai.go](file:///c:/Users/GelsonCosta/Documents/IMETRO/TFC/Autoyetu/backend/internal/orchestrator/core/ai/ai_agent/loop_openai.go), na função `runOpenAILoop`:
    - Ao receber uma chamada de ferramenta do modelo (`tool_calls`), emite via `params.StreamEmitter`:
      ```go
      params.StreamEmitter.Emit(orchestrator.StreamEvent{
          Type: "tool_start",
          NodeID: params.NodeID,
          Data: map[string]any{
              "iteration": iter,
              "tool": targetTool.Name,
              "args": parsedArgs,
          },
      })
      ```
    - Ao concluir a ferramenta:
      ```go
      params.StreamEmitter.Emit(orchestrator.StreamEvent{
          Type: "tool_end",
          NodeID: params.NodeID,
          Data: map[string]any{
              "iteration": iter,
              "tool": targetTool.Name,
              "durationMs": duration,
              "success": err == nil,
          },
      })
      ```
* **Frontend (`src/features/editor/components/ai-chat-preview.tsx`):**
  - Implementar cards expansíveis de ferramenta (*Collapsible Tool Cards*):
    - Estado em execução: `[ ⚙ Executando tool "google_drive_download"... ]` com spinner sutil.
    - Estado concluído: `[ ✔ google_drive_download concluído (240ms) ]` com ícone verde.
    - Clique para expandir: exibe entrada e saída JSON da ferramenta.

### 2.2. Orçamento de Tokens e Guardrails de Custo

* **Backend (`internal/orchestrator/core/ai/ai_agent/runtime.go`):**
  - Adicionar ao descritor de `AI_AGENT` as propriedades:
    - `maxBudgetTokens` (tipo `number`, padrão `50000`): teto total de tokens somando todas as iterações.
    - `maxCostUSD` (tipo `number`, padrão `0.50`): teto financeiro estimado.
  - No loop de raciocínio, após cada chamada à API (OpenAI/Gemini/DeepSeek), acumula `usageStats.TotalTokens`. Se exceder o orçamento, interrompe o loop e gera:
    `FinalAnswer: "A execução atingiu o teto orçamentário configurado antes de concluir."` com status concluído e aviso.

### 2.3. RAG Híbrido de Alta Precisão (pgvector + tsvector com RRF)

* **Backend (`internal/orchestrator/core/ai/ai_agent/tools_executor.go`):**
  - No caso `case "retriever":`, substituir o `ILIKE` simples por busca híbrida:
    ```sql
    WITH semantic_search AS (
        SELECT id, ROW_NUMBER() OVER (ORDER BY embedding <=> ?::vector) as rank
        FROM vector_documents WHERE collection = ?
        ORDER BY embedding <=> ?::vector LIMIT 20
    ),
    keyword_search AS (
        SELECT id, ROW_NUMBER() OVER (ORDER BY ts_rank_cd(tsv, websearch_to_tsquery('portuguese', ?)) DESC) as rank
        FROM vector_documents WHERE collection = ? AND tsv @@ websearch_to_tsquery('portuguese', ?)
        LIMIT 20
    )
    SELECT vd.content, vd.collection,
           COALESCE(1.0 / (60 + s.rank), 0.0) + COALESCE(1.0 / (60 + k.rank), 0.0) as rrf_score
    FROM vector_documents vd
    LEFT JOIN semantic_search s ON vd.id = s.id
    LEFT JOIN keyword_search k ON vd.id = k.id
    WHERE s.id IS NOT NULL OR k.id IS NOT NULL
    ORDER BY rrf_score DESC LIMIT 5;
    ```
  - Garante que documentos com códigos específicos (ex: NIFs, números de contrato) sejam encontrados tanto por semântica quanto por exatidão de caracteres.

---

## Rodada 3: Paralelismo no Motor, Replay de Falhas e Chunks
> **Foco Primário:** Fase A (Motor e Orquestrador) + Capítulo 5 (Pilar 2)  
> **Estimativa / Escopo:** 2 Sprints  
> **Objetivo:** Desbloquear paralelismo nativo no DAG, retomada a partir do nó quebrado sem reexecutar antecessores e fatiamento em lotes.

### 3.1. Execução Concorrente de Ramos Independentes no DAG

* **Backend (`internal/orchestrator/engine_execution.go`):**
  - Substituir o laço estritamente serial por **Camadas de Dependência Topológica**:
    1. O `topo_sort.go` organiza o grafo em níveis (*levels / layers*).
    2. Todos os nós no mesmo nível que possuam dependências já satisfeitas são disparados em paralelo:
       ```go
       var g errgroup.Group
       var mu sync.Mutex
       
       for _, node := range layerNodes {
           node := node
           // Clone defensivo do contexto de leitura
           localCtx := cloneContext(accumulatedContext)
           
           g.Go(func() error {
               out, err := e.executeNode(ctx, node, localCtx)
               if err != nil {
                   return err
               }
               mu.Lock()
               mergeOutput(accumulatedContext, out)
               mu.Unlock()
               return nil
           })
       }
       if err := g.Wait(); err != nil {
           return handleLayerFailure(err)
       }
       ```

### 3.2. Retomada a partir do Ponto de Falha (Replay / Retry from Node)

* **Backend (`internal/features/execution/`):**
  - **Novo Endpoint:** `POST /api/executions/:executionId/retry-from-node/:nodeId`
  - **Mecanismo:**
    1. Carrega a execução original com status `FAILED`.
    2. Busca em `node_io_data` o estado cumulativo gerado exatamente até o nó antecessor ao `:nodeId`.
    3. Cria uma nova execução com campo `parent_execution_id` apontando para a execução original.
    4. Seta `TestMode = "from"` e `TargetNodeID = nodeId`.
    5. O motor pula a execução dos nós antecessores e retoma a partir do nó selecionado.
* **Frontend (`src/features/executions/components/execution-logs-viewer.tsx`):**
  - Adiciona o botão de ação no cabeçalho de nós com erro:
    `[ ↺ Reexecutar a partir desta falha ]`.

### 3.3. Chunking e Lotes para Dados Massivos (`LOOP_OVER_ITEMS`)

* **Backend (`internal/integrations/core/loop_items.go`):**
  - **Novo Nó Nativo:** `LOOP_OVER_ITEMS`
  - **Propriedades:**
    - `chunkSize` (inteiro, padrão: `50`): número de itens por iteração.
    - `delayBetweenBatchesMs` (inteiro, padrão: `500`): respiro para não atingir rate limits.
  - Permite processar arrays de milhares de contatos fatiando-os em blocos para envio sem sobrecarregar a memória RAM do servidor.

### 3.4. Dead Letter Queue (DLQ) para Webhooks Críticos

* **Backend (`internal/features/webhook/dlq.go`):**
  - Se um webhook de pagamento (AppyPay) ou mensagem falhar e esgotar os retries do engine, o payload completo e o erro são gravados na tabela `webhook_dead_letters`.
  - **Endpoint:** `POST /api/webhooks/dead-letters/:id/reprocess` reenvia o evento para a esteira normal de execução.

---

## Rodada 4: Gestão Proativa de Credenciais e Ecossistema Local
> **Foco Primário:** Fase C (Integrações e Credenciais)  
> **Estimativa / Escopo:** 1 Sprint  
> **Objetivo:** Eliminar falhas silenciosas de credenciais expiradas e consolidar as integrações financeiras angolanas.

### 4.1. Validador Universal de Conexão ("Test Connection")

* **Backend (`internal/features/credential/handler.go`):**
  - **Novo Endpoint:** `POST /api/credentials/:id/test`
  - **Interface Go Obrigatória:**
    ```go
    type ConnectionTester interface {
        TestConnection(ctx context.Context, credData map[string]any) (bool, string, error)
    }
    ```
  - Implementações nativas:
    - **Telegram:** Executa `getMe` e verifica se o bot retorna ID e nome válidos.
    - **WhatsApp:** Executa `GET /{phone_number_id}` na Meta Graph API e valida o token.
    - **AppyPay:** Dispara um ping autenticado contra a API sandbox/produção.
    - **Google Workspace:** Valida o access token com a API Google UserInfo.
* **Frontend (`src/features/credentials/components/credential-dialog.tsx`):**
  - Botão **[ Testar Conexão ]** exibindo badge verde *"Conectado com sucesso"* ou vermelho com a mensagem de erro exata retornada pela API antes de salvar.

### 4.2. Renovação Proativa de Tokens OAuth2 em Background

* **Backend (`internal/features/credential/oauth_refresher.go`):**
  - Agendador rodando a cada 10 minutos:
    ```go
    func (s *OAuthRefresher) Run(ctx context.Context) {
        var expiringCreds []model.Credential
        deadline := time.Now().Add(15 * time.Minute)
        s.db.Where("type = 'oauth2' AND expires_at <= ?", deadline).Find(&expiringCreds)
        for _, cred := range expiringCreds {
            s.refreshCredential(ctx, cred)
        }
    }
    ```
  - Atualiza o banco com o novo token criptografado e renova o prazo de validade.

### 4.3. Fortalecimento de APIs Nacionais de Angola

* **AppyPay:**
  - Validador de Webhook Multicaixa Express (MCX) com checagem de assinatura HMAC no cabeçalho `X-AppyPay-Signature`.
* **Kamba SMS:**
  - Adição do nó de consulta de saldo (`KAMBA_GET_BALANCE`) e webhook de confirmação de entrega (DLR).
* **Angola API:**
  - Cache no Redis com TTL de 7 dias para consultas de NIF empresarial e validação de BI de cidadãos.

---

## Rodada 5: IDE Visual de Automação, Breakpoints e CI/CD
> **Foco Primário:** Fase D (Frontend & Canvas) + Capítulo 5 (Pilares 5 e 6)  
> **Estimativa / Escopo:** 2 Sprints  
> **Objetivo:** Oferecer a melhor experiência visual de automação do mercado, com autocomplete em linha, breakpoints e testes automatizados.

### 5.1. Expression Evaluator Inline com Autocomplete Inteligente

* **Frontend (`src/features/editor/components/dynamic-input.tsx`):**
  - Provedor de autocomplete nos campos de entrada: ao digitar `{{`, abre menu flutuante inteligente:
    - `$json.` $\rightarrow$ campos disponíveis no nó anterior.
    - `$env.` $\rightarrow$ variáveis de ambiente do workspace.
    - `$binary.` $\rightarrow$ metadados de arquivos disponíveis.
  - Ao selecionar, insere o caminho e exibe um tooltip com o valor que o campo possui no último teste executado.

### 5.2. Breakpoints Visuais e Pausa de Depuração no Canvas

* **Backend (`internal/orchestrator/state_machine.go`):**
  - Flag de execução: `Breakpoints: []string{"node-id-1", "node-id-2"}`.
  - Quando o orquestrador chega ao nó marcado, salva o estado atual e emite via WebSocket:
    ```json
    {
      "event": "execution:paused",
      "executionId": "exec-123",
      "pausedNodeId": "node-id-1",
      "availableContext": { ... }
    }
    ```
* **Frontend (`src/features/editor/`):**
  - Botão direito na borda de qualquer nó: *"Marcar Breakpoint"*. O nó ganha um indicador vermelho pulsante.
  - Barra de depuração no rodapé do canvas durante a pausa:
    `[ ▶ Continuar (F5) ]` | `[ ↷ Executar Próximo Nó (F10) ]` | `[ 🔍 Inspecionar Variáveis ]`.

### 5.3. Nó de Asserções e CI/CD de Workflows (`ASSERTION`)

* **Backend (`internal/integrations/core/assertion.go`):**
  - **Novo Nó Nativo:** `ASSERTION`
  - **Configurações:**
    - `rules`: Lista de regras lógicas (`field`, `operator`: `equals`, `greater_than`, `matches_regex`, `is_not_empty`, `expectedValue`).
  - Em modo de teste, se a asserção falhar, marca a execução como `TEST_FAILED` com relatório detalhado:
    `"Esperado total > 0, mas recebido 0 no nó CálculoFatura"`.
  - **Endpoint para CI/CD:**
    `POST /api/workflows/:workflowId/run-suite` (disparável via GitHub Actions/GitLab CI antes de promover para produção).

### 5.4. Histórico de Versões do Workflow com Visual Diff e Undo/Redo

* **Frontend (`src/features/editor/store/history.ts`):**
  - Pilha de histórico em memória sincronizada com atalhos de teclado:
    - `Ctrl+Z` (Desfazer) e `Ctrl+Shift+Z` / `Ctrl+Y` (Refazer).
  - Modal de comparação de versões: renderiza o canvas com destaque em verde nos nós adicionados e vermelho nos nós removidos.

---

## 8. Especificação de Banco de Dados e Migrações (DDL)

As seguintes alterações devem ser adicionadas ao AutoMigrate do GORM em [app.go](file:///c:/Users/GelsonCosta/Documents/IMETRO/TFC/Autoyetu/backend/internal/app/app.go):

```go
// 1. Tabela para Webhooks com Falha (Dead Letter Queue)
type WebhookDeadLetter struct {
    ID          string    `json:"id" gorm:"type:uuid;primaryKey"`
    WorkflowID  string    `json:"workflow_id" gorm:"type:uuid;not null;index"`
    NodeID      string    `json:"node_id" gorm:"size:255;not null"`
    Payload     JSON      `json:"payload" gorm:"type:jsonb"`
    Headers     JSON      `json:"headers" gorm:"type:jsonb"`
    ErrorReason string    `json:"error_reason" gorm:"type:text"`
    Attempts    int       `json:"attempts" gorm:"default:1"`
    Resolved    bool      `json:"resolved" gorm:"default:false;index"`
    CreatedAt   time.Time `json:"created_at" gorm:"index"`
    UpdatedAt   time.Time `json:"updated_at"`
}

// 2. Tabela de Suítes de Testes Automatizados de Workflow
type WorkflowTestSuite struct {
    ID          string    `json:"id" gorm:"type:uuid;primaryKey"`
    WorkflowID  string    `json:"workflow_id" gorm:"type:uuid;not null;index"`
    Name        string    `json:"name" gorm:"size:255;not null"`
    MockInputs  JSON      `json:"mock_inputs" gorm:"type:jsonb"`
    Assertions  JSON      `json:"assertions" gorm:"type:jsonb"`
    LastStatus  string    `json:"last_status" gorm:"size:20;default:PENDING"`
    LastRunAt   *time.Time `json:"last_run_at"`
    CreatedAt   time.Time `json:"created_at"`
}
```

Script SQL para busca híbrida no PostgreSQL:
```sql
-- Ativação das extensões necessárias
CREATE EXTENSION IF NOT EXISTS vector;
CREATE EXTENSION IF NOT EXISTS pg_trgm;

-- Adição de tsvector gerado na tabela vector_documents
ALTER TABLE vector_documents 
ADD COLUMN IF NOT EXISTS tsv tsvector 
GENERATED ALWAYS AS (to_tsvector('portuguese', COALESCE(content, ''))) STORED;

-- Índice GIN para busca textual ultra-rápida
CREATE INDEX IF NOT EXISTS idx_vector_docs_tsv ON vector_documents USING GIN(tsv);
```

---

## 9. Matriz de Rastreabilidade e Guia de Execução

| Rodada | Entregável Principal | Arquivos Chave no Backend | Arquivos Chave no Frontend |
| :---: | :--- | :--- | :--- |
| **R1** | **Test Step & Webhook Recorder** | `internal/features/execution/handler.go`<br>`internal/features/webhook/handler.go` | `src/features/editor/components/node-settings-panel.tsx`<br>`src/components/ui/expression-modal.tsx` |
| **R2** | **AI Tool Traces & RAG Híbrido** | `internal/orchestrator/core/ai/ai_agent/loop_openai.go`<br>`internal/orchestrator/core/ai/ai_agent/tools_executor.go` | `src/features/editor/components/ai-chat-preview.tsx` |
| **R3** | **Paralelismo DAG & Replay from Node** | `internal/orchestrator/engine_execution.go`<br>`internal/features/execution/handler.go` | `src/features/executions/components/execution-logs-viewer.tsx` |
| **R4** | **Test Connection & Proactive OAuth** | `internal/features/credential/handler.go`<br>`internal/features/credential/oauth_refresher.go` | `src/features/credentials/components/credential-dialog.tsx` |
| **R5** | **IDE Breakpoints & Workflow Tests** | `internal/orchestrator/state_machine.go`<br>`internal/integrations/core/assertion.go` | `src/features/editor/components/dynamic-input.tsx`<br>`src/features/editor/store/history.ts` |

---

### Comandos de Validação Contínua

Durante o desenvolvimento de cada rodada, execute:
```powershell
# 1. Testes unitários do orquestrador e IA
cd backend; go test -v ./internal/orchestrator/...

# 2. Testes de integrações e credenciais
cd backend; go test -v ./internal/integrations/...

# 3. Build do executável da API
cd backend; go build -o api.exe ./cmd/api

# 4. Checagem de tipos e build do Frontend
cd frontend; npm run build
```
