package app

import (
	"fmt"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"gorm.io/gorm"
)

// ApplySchema cria e actualiza o esquema da base de dados. É idempotente: correr duas vezes não
// faz mal, e correr contra uma base já actualizada não faz nada.
//
// Vive fora do Bootstrap para poder ser chamada sem levantar o servidor — pelo `cmd/migrate` e
// pelo `cmd/seed`. Antes disto a lista de modelos estava copiada em três sítios, e já tinham
// divergido: a do `cmd/seed` tinha 15 modelos contra 20 daqui, e não aplicava o DDL do pgvector.
// Ninguém deu por isso porque a API completava o esquema no arranque a seguir; mas um seed
// corria contra uma base a que faltavam as tabelas de OAuth, agendamentos, chat e vectores.
func ApplySchema(db *gorm.DB) error {
	if err := db.AutoMigrate(
		&model.User{},
		&model.Workspace{},
		&model.WorkspaceMember{},
		&model.Folder{},
		&model.Workflow{},
		&model.WorkflowVersion{},
		&model.Credential{},
		&model.OAuthApp{},
		&model.Execution{},
		&model.ExecutionLog{},
		&model.ScheduledWorkflow{},
		&model.NodeIOData{},
		&model.CustomNode{},
		&model.CustomNodeVersion{},
		&model.ChatMessage{},
		&model.AIConversation{},
		&model.AIMessage{},
		&model.VectorDocument{},
		&orchestrator.StepResult{},
		&model.WebhookDeadLetter{},
	); err != nil {
		return fmt.Errorf("falha ao executar AutoMigrate: %w", err)
	}

	applyPostgresExtensions(db)

	return nil
}

// applyPostgresExtensions aplica o que o AutoMigrate não sabe exprimir: extensões, colunas
// geradas, índices GIN e remoção de constraints antigas.
//
// Só corre em Postgres. Os erros são descartados de propósito — a aplicação tem de arrancar
// mesmo que a extensão `vector` não exista (uma imagem `postgres` sem pgvector, por exemplo), e
// nesse caso a busca semântica degrada em vez de o serviço não subir.
func applyPostgresExtensions(db *gorm.DB) {
	if db.Dialector == nil || db.Dialector.Name() != "postgres" {
		return
	}

	_ = db.Exec("CREATE EXTENSION IF NOT EXISTS vector;").Error
	_ = db.Exec("CREATE EXTENSION IF NOT EXISTS pg_trgm;").Error
	_ = db.Exec("ALTER TABLE vector_documents ADD COLUMN IF NOT EXISTS tsv tsvector GENERATED ALWAYS AS (to_tsvector('portuguese', COALESCE(content, ''))) STORED;").Error
	_ = db.Exec("CREATE INDEX IF NOT EXISTS idx_vector_docs_tsv ON vector_documents USING GIN(tsv);").Error

	// Conversations are no longer workflow-only: the node copilot keeps its threads in the same
	// table under a different scope, and those rows have no workflow. AutoMigrate adds the new
	// columns but leaves the old NOT NULL in place, so an insert with a null workflow is
	// rejected — the constraint has to be dropped explicitly.
	_ = db.Exec("ALTER TABLE ai_conversations ALTER COLUMN workflow_id DROP NOT NULL;").Error
	// Existing rows predate the scope column and are all workflow threads.
	_ = db.Exec("UPDATE ai_conversations SET scope = 'workflow' WHERE scope IS NULL OR scope = '';").Error

	// Verificação de email: as contas que já existiam passam a contar como confirmadas, senão
	// o portão novo trancava fora do painel toda a gente — incluindo o administrador — sem
	// sequer haver como confirmar, porque o servidor de email ainda não está configurado.
	//
	// A ordem é o truque: a coluna nasce com DEFAULT true, o que marca as linhas existentes, e
	// só depois o default passa a false para os registos que vierem a seguir. Corre a cada
	// arranque, por isso tem de ser idempotente — o ADD COLUMN IF NOT EXISTS não faz nada a
	// partir da segunda vez, e o SET DEFAULT é repetível.
	_ = db.Exec("ALTER TABLE users ADD COLUMN IF NOT EXISTS email_verified boolean NOT NULL DEFAULT true;").Error
	_ = db.Exec("ALTER TABLE users ALTER COLUMN email_verified SET DEFAULT false;").Error
}
