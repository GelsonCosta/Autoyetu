package workflow

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/redis"
	"github.com/gelsoncosta/autoyetu/internal/scheduler"
	"github.com/gelsoncosta/autoyetu/pkg/encryption"
	json "github.com/goccy/go-json"
	"github.com/google/uuid"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

var ReservedVariableNames = map[string]bool{
	"self": true, "items": true, "webhook": true, "index": true, "item": true,
	"merged": true, "ifResult": true, "switchValue": true, "matchedCase": true,
	"approved": true, "logs": true, "count": true, "response": true, "model": true,
	"prompt": true, "rawResponse": true, "timestamp": true, "execution_type": true,
	"httpResponse": true, "polling_empty": true, "aggregatedList": true, "value": true,
	"sum": true, "min": true, "max": true, "average": true, "formattedDate": true,
	"iso": true, "unix": true, "passed": true, "error": true, "errorMessage": true,
	"__isTest": true, "__credential": true, "__paginationToken": true,
	"__callStack": true, "__loopState": true, "__byNode": true, "__activePorts": true,
	"__parallel": true, "__pause": true, "__waitSuspended": true,
	"runIndex": true, "executionID": true, "resumeApproved": true, "childExecutionID": true,
	"$prev": true, "$inputItems": true, "$json": true, "$node": true, "$context": true,
	"$input": true, "$workflow": true, "$execution": true, "$http": true, "$now": true, "$uuid": true,
}

type Service struct {
	db        *gorm.DB
	scheduler *scheduler.Scheduler
	registry  *node_definition.NodeRegistry
}

func NewService(db *gorm.DB, sched *scheduler.Scheduler, registry *node_definition.NodeRegistry) *Service {
	return &Service{
		db:        db,
		scheduler: sched,
		registry:  registry,
	}
}

func (s *Service) Create(input CreateWorkflowInput) (*model.Workflow, error) {
	workflow := model.Workflow{
		ID:              uuid.New().String(),
		Name:            input.Name,
		WorkspaceID:     input.WorkspaceID,
		CreatedByUserID: input.UserID,
		FolderID:        input.FolderID,
		WebhookSecret:   uuid.New().String(),
		ActiveVersion:   0,
		DraftVersion:    1,
	}

	tx := s.db.Begin()
	if err := tx.Create(&workflow).Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("falha ao criar workflow: %w", err)
	}

	snapshot := model.WorkflowSnapshot{
		Nodes:       []model.Node{},
		Connections: []model.Connection{},
	}
	snapshotBytes, _ := json.Marshal(snapshot)

	wv := model.WorkflowVersion{
		WorkflowID: workflow.ID,
		Version:    1,
		AuthorID:   input.UserID,
		Message:    "Workflow criado",
		Snapshot:   datatypes.JSON(snapshotBytes),
	}
	if err := tx.Create(&wv).Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("falha ao criar versão inicial: %w", err)
	}

	tx.Commit()
	s.CacheWorkflowSnapshot(workflow.ID, 1, snapshotBytes)
	return &workflow, nil
}

func (s *Service) List(workspaceID string, userRole string, page, limit int, search, folderID string, all bool, triggerType string) ([]model.Workflow, int64, map[string]string, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}
	offset := (page - 1) * limit

	var query *gorm.DB
	if userRole == "admin" && (workspaceID == "system" || workspaceID == "" || all) {
		query = s.db.Model(&model.Workflow{})
	} else {
		query = s.db.Model(&model.Workflow{}).Where("workspace_id = ?", workspaceID)
	}

	// Restrict the list to workflows that can actually be invoked in a given role. The workflow
	// picker of the AI Workflow Tool uses it to show only workflows started by
	// CALLED_BY_AGENT_TRIGGER.
	if triggerType != "" {
		query = query.Where(
			"id IN (SELECT workflow_id FROM nodes WHERE type = ?)",
			triggerType,
		)
	}

	if search != "" {
		searchTerm := "%" + strings.ToLower(search) + "%"
		query = query.Where("LOWER(name) LIKE ?", searchTerm)

		if folderID != "" && folderID != "all" && folderID != "*" && !all {
			var allFolders []model.Folder
			s.db.Where("workspace_id = ?", workspaceID).Find(&allFolders)

			childrenMap := make(map[string][]string)
			for _, f := range allFolders {
				if f.ParentFolderID != nil {
					childrenMap[*f.ParentFolderID] = append(childrenMap[*f.ParentFolderID], f.ID)
				}
			}

			descendantIDs := []string{folderID}
			queue := []string{folderID}
			for len(queue) > 0 {
				curr := queue[0]
				queue = queue[1:]
				for _, childID := range childrenMap[curr] {
					descendantIDs = append(descendantIDs, childID)
					queue = append(queue, childID)
				}
			}

			query = query.Where("folder_id IN ?", descendantIDs)
		}
	} else {
		if all {
			// Sem filtro por folder
		} else if folderID != "" {
			if folderID == "root" || folderID == "null" {
				query = query.Where("folder_id IS NULL")
			} else {
				query = query.Where("folder_id = ?", folderID)
			}
		} else {
			query = query.Where("folder_id IS NULL")
		}
	}

	var total int64
	query.Count(&total)

	var workflows []model.Workflow
	if err := query.Order("created_at DESC").Limit(limit).Offset(offset).Find(&workflows).Error; err != nil {
		return nil, 0, nil, err
	}

	folderPaths := make(map[string]string)
	if search != "" || all {
		var allFolders []model.Folder
		s.db.Where("workspace_id = ?", workspaceID).Find(&allFolders)

		folderMap := make(map[string]model.Folder)
		for _, f := range allFolders {
			folderMap[f.ID] = f
		}

		for _, wf := range workflows {
			if wf.FolderID != nil && folderPaths[*wf.FolderID] == "" {
				path := ""
				currID := *wf.FolderID
				for depth := 0; depth < 20 && currID != ""; depth++ {
					if f, ok := folderMap[currID]; ok {
						if path == "" {
							path = f.Name
						} else {
							path = f.Name + " / " + path
						}
						if f.ParentFolderID != nil {
							currID = *f.ParentFolderID
						} else {
							currID = ""
						}
					} else {
						break
					}
				}
				folderPaths[*wf.FolderID] = path
			}
		}
	}

	return workflows, total, folderPaths, nil
}

func (s *Service) Get(id string, workspaceID string, userRole string, versionParam string) (*model.Workflow, error) {
	var workflow model.Workflow
	var err error
	if userRole == "admin" {
		err = s.db.Where("id = ?", id).First(&workflow).Error
	} else {
		err = s.db.Where("id = ? AND workspace_id = ?", id, workspaceID).First(&workflow).Error
	}
	if err != nil {
		return nil, errors.New("workflow não encontrado")
	}

	version := workflow.DraftVersion
	if versionParam == "active" && workflow.ActiveVersion > 0 {
		version = workflow.ActiveVersion
	} else if versionParam != "" && versionParam != "draft" {
		if vInt, errConv := strconv.Atoi(versionParam); errConv == nil && vInt > 0 {
			version = vInt
		}
	}

	var wv model.WorkflowVersion
	err = s.db.Where("workflow_id = ? AND version = ?", id, version).Order("created_at DESC").First(&wv).Error
	if err != nil {
		if workflow.ActiveVersion > 0 {
			err = s.db.Where("workflow_id = ? AND version = ?", id, workflow.ActiveVersion).Order("created_at DESC").First(&wv).Error
		}
		if err != nil {
			err = s.db.Where("workflow_id = ?", id).Order("version DESC").First(&wv).Error
		}
		if err != nil {
			return nil, errors.New("versão do workflow não encontrada")
		}
	}

	var snapshot model.WorkflowSnapshot
	_ = json.Unmarshal(wv.Snapshot, &snapshot)

	workflow.Nodes = snapshot.Nodes
	workflow.Connections = snapshot.Connections

	return &workflow, nil
}

// GetWebhookSecret devolve o segredo HMAC do webhook de um workflow.
//
// Vive num método próprio, e não no payload do workflow, porque é a chave que valida as chamadas
// que chegam de fora: só deve sair quando alguém abre o painel que a mostra para a copiar. Devolvê-la
// em cada leitura de workflow espalhava-a por listagens e respostas intermédias onde ninguém a usa.
func (s *Service) GetWebhookSecret(id, workspaceID string) (string, error) {
	var workflow model.Workflow
	if err := s.db.Where("id = ? AND workspace_id = ?", id, workspaceID).First(&workflow).Error; err != nil {
		return "", errors.New("workflow não encontrado")
	}
	return workflow.WebhookSecret, nil
}

func (s *Service) Update(id, workspaceID string, userID uint, name, webhookSecret, folderID *string, nodes *[]model.Node, connections *[]model.Connection) (*model.Workflow, []string, error) {
	var workflow model.Workflow
	if err := s.db.Where("id = ? AND workspace_id = ?", id, workspaceID).First(&workflow).Error; err != nil {
		return nil, nil, errors.New("workflow não encontrado")
	}

	existingNodes, existingConnections := s.loadDraftContent(workflow.ID, workflow.DraftVersion)
	resolvedNodes, resolvedConnections, snapshotTouched := resolveUpdateContent(existingNodes, existingConnections, nodes, connections)

	for _, node := range resolvedNodes {
		if varName, ok := node.Data["variableName"].(string); ok && varName != "" {
			if strings.HasPrefix(varName, "__") {
				return nil, nil, fmt.Errorf("o nome da variável '%s' no node '%s' não pode começar com '__' (prefixo reservado)", varName, node.Name)
			}
			if ReservedVariableNames[varName] {
				return nil, nil, fmt.Errorf("o nome da variável '%s' no node '%s' é uma palavra reservada", varName, node.Name)
			}
		}
	}

	tx := s.db.Begin()

	if name != nil {
		workflow.Name = *name
	}
	if webhookSecret != nil && *webhookSecret != "" {
		workflow.WebhookSecret = *webhookSecret
	}
	if folderID != nil {
		workflow.FolderID = folderID
	}

	if workflow.ActiveVersion > 0 && workflow.ActiveVersion == workflow.DraftVersion {
		workflow.DraftVersion = workflow.DraftVersion + 1
	}

	// Só se escreve um rascunho novo quando o pedido traz mesmo conteúdo de grafo.
	// Um rename não gera versão, não invalida cache e não poda histórico.
	var snapshotBytes []byte
	if snapshotTouched {
		snapshot := model.WorkflowSnapshot{
			Nodes:       resolvedNodes,
			Connections: resolvedConnections,
		}
		snapshotBytes, _ = json.Marshal(snapshot)
	}

	if snapshotTouched {
		var existingWv model.WorkflowVersion
		if err := tx.Where("workflow_id = ? AND version = ?", workflow.ID, workflow.DraftVersion).Order("created_at DESC").First(&existingWv).Error; err == nil {
			existingWv.Snapshot = datatypes.JSON(snapshotBytes)
			existingWv.Message = "Rascunho atualizado"
			if err := tx.Save(&existingWv).Error; err != nil {
				tx.Rollback()
				return nil, nil, fmt.Errorf("falha ao atualizar rascunho: %w", err)
			}
		} else {
			wv := model.WorkflowVersion{
				WorkflowID: workflow.ID,
				Version:    workflow.DraftVersion,
				AuthorID:   userID,
				Message:    "Rascunho atualizado",
				Snapshot:   datatypes.JSON(snapshotBytes),
			}
			if err := tx.Create(&wv).Error; err != nil {
				tx.Rollback()
				return nil, nil, fmt.Errorf("falha ao salvar nova versão do rascunho: %w", err)
			}
		}

		var versionsToDelete []string
		tx.Model(&model.WorkflowVersion{}).
			Where("workflow_id = ?", workflow.ID).
			Order("version DESC").
			Offset(50).
			Pluck("id", &versionsToDelete)
		if len(versionsToDelete) > 0 {
			tx.Where("id IN ?", versionsToDelete).Delete(&model.WorkflowVersion{})
		}
	}

	if err := tx.Save(&workflow).Error; err != nil {
		tx.Rollback()
		return nil, nil, fmt.Errorf("falha ao atualizar workflow: %w", err)
	}

	tx.Commit()

	if snapshotTouched {
		if redis.Client != nil {
			ctx := context.Background()
			redis.Client.Del(ctx, fmt.Sprintf("wf:snapshot:%s:%d", workflow.ID, workflow.DraftVersion))
			redis.Client.Del(ctx, "wf:webhookcfg:v2:"+workflow.ID)
		}
		s.CacheWorkflowSnapshot(workflow.ID, workflow.DraftVersion, snapshotBytes)
	}

	// A resposta leva sempre o grafo que ficou guardado, mesmo quando o pedido não
	// o trouxe. Devolver nós vazios num rename fazia o cliente gravar no cache um
	// workflow sem nós — o editor abria vazio e o trabalho parecia perdido duas
	// vezes: uma no servidor e outra no cliente.
	warnings := detectNamingConflicts(resolvedNodes, resolvedConnections)
	workflow.Nodes = resolvedNodes
	workflow.Connections = resolvedConnections

	return &workflow, warnings, nil
}

// resolveUpdateContent decide o conteúdo do grafo num update parcial, cruzando o
// que já está guardado com o que o pedido trouxe.
//
// A regra existe por causa de um bug de perda de dados: um pedido que só muda o
// nome não envia nós, e reconstruir o snapshot a partir desse vazio substituía o
// rascunho por nada. Aqui, ausente significa "mantém" e uma lista vazia significa
// "limpa" — porque é isso que o editor envia quando o utilizador apaga todos os nós.
//
// O terceiro valor diz se o pedido trouxe conteúdo de grafo. Quando é falso, quem
// chama não deve escrever versão nem invalidar cache.
func resolveUpdateContent(
	existingNodes []model.Node,
	existingConnections []model.Connection,
	nodes *[]model.Node,
	connections *[]model.Connection,
) ([]model.Node, []model.Connection, bool) {
	resolvedNodes := existingNodes
	resolvedConnections := existingConnections
	if nodes != nil {
		resolvedNodes = *nodes
	}
	if connections != nil {
		resolvedConnections = *connections
	}
	return resolvedNodes, resolvedConnections, nodes != nil || connections != nil
}

// loadDraftContent devolve os nós e as ligações guardados no rascunho atual.
// Falhas devolvem nil: quem chama trata nil como "não há nada de onde preservar",
// que é o caso de um workflow ainda sem versões.
func (s *Service) loadDraftContent(workflowID string, draftVersion int) ([]model.Node, []model.Connection) {
	var wv model.WorkflowVersion
	if err := s.db.Where("workflow_id = ? AND version = ?", workflowID, draftVersion).
		Order("created_at DESC").First(&wv).Error; err != nil {
		return nil, nil
	}

	var snapshot model.WorkflowSnapshot
	if err := json.Unmarshal(wv.Snapshot, &snapshot); err != nil {
		return nil, nil
	}
	return snapshot.Nodes, snapshot.Connections
}

func (s *Service) Publish(id, workspaceID string, targetVersion int) (*model.Workflow, error) {
	var workflow model.Workflow
	if err := s.db.Where("id = ? AND workspace_id = ?", id, workspaceID).First(&workflow).Error; err != nil {
		return nil, errors.New("workflow não encontrado")
	}

	var publishedSnapshotBytes []byte
	if targetVersion > 0 {
		var wv model.WorkflowVersion
		if err := s.db.Where("workflow_id = ? AND version = ?", id, targetVersion).Order("created_at DESC").First(&wv).Error; err != nil {
			return nil, errors.New("versão especificada não encontrada")
		}
		workflow.ActiveVersion = targetVersion
		publishedSnapshotBytes = wv.Snapshot
	} else {
		var draftWv model.WorkflowVersion
		if err := s.db.Where("workflow_id = ? AND version = ?", id, workflow.DraftVersion).Order("created_at DESC").First(&draftWv).Error; err != nil {
			return nil, errors.New("nenhum rascunho encontrado para publicar")
		}
		workflow.ActiveVersion = workflow.DraftVersion
		workflow.DraftVersion = workflow.DraftVersion + 1
		publishedSnapshotBytes = draftWv.Snapshot

		newDraftWv := model.WorkflowVersion{
			WorkflowID: workflow.ID,
			Version:    workflow.DraftVersion,
			AuthorID:   draftWv.AuthorID,
			Message:    fmt.Sprintf("Rascunho (Baseado na Versão Publicada %d)", workflow.ActiveVersion),
			Snapshot:   draftWv.Snapshot,
		}
		_ = s.db.Create(&newDraftWv).Error
	}

	if err := s.db.Save(&workflow).Error; err != nil {
		return nil, fmt.Errorf("falha ao publicar workflow: %w", err)
	}

	if redis.Client != nil {
		ctx := context.Background()
		redis.Client.Del(ctx, "wf:webhookcfg:v2:"+workflow.ID)
		keys, err := redis.Client.Keys(ctx, fmt.Sprintf("wf:snapshot:%s:*", workflow.ID)).Result()
		if err == nil && len(keys) > 0 {
			redis.Client.Del(ctx, keys...)
		}
	}

	s.CacheWorkflowSnapshot(workflow.ID, workflow.ActiveVersion, publishedSnapshotBytes)
	s.CacheWorkflowSnapshot(workflow.ID, workflow.DraftVersion, publishedSnapshotBytes)
	s.CacheWebhookConfig(workflow.ID, workflow, publishedSnapshotBytes)
	s.SyncWorkflowScheduler(workflow, publishedSnapshotBytes)
	go s.SyncTelegramWebhooks(workflow.ID, publishedSnapshotBytes, true)

	var snapshot model.WorkflowSnapshot
	_ = json.Unmarshal(publishedSnapshotBytes, &snapshot)
	workflow.Nodes = snapshot.Nodes
	workflow.Connections = snapshot.Connections

	return &workflow, nil
}

func (s *Service) Delete(id, workspaceID string) error {
	var workflow model.Workflow
	if err := s.db.Where("id = ? AND workspace_id = ?", id, workspaceID).First(&workflow).Error; err != nil {
		return errors.New("workflow não encontrado")
	}

	// Deregister Telegram webhooks before deleting
	if workflow.ActiveVersion > 0 {
		var wv model.WorkflowVersion
		if err := s.db.Where("workflow_id = ? AND version = ?", id, workflow.ActiveVersion).First(&wv).Error; err == nil {
			go s.SyncTelegramWebhooks(id, wv.Snapshot, false)
		}
	}

	s.InvalidateWorkflowCache(id)
	if s.scheduler != nil {
		_ = s.scheduler.SyncWorkflowSchedule(id, "", false)
	}

	if err := s.db.Delete(&workflow).Error; err != nil {
		return fmt.Errorf("falha ao eliminar workflow: %w", err)
	}

	return nil
}

func (s *Service) ListVersions(workflowID, workspaceID string) ([]model.WorkflowVersion, error) {
	var workflow model.Workflow
	if err := s.db.Where("id = ? AND workspace_id = ?", workflowID, workspaceID).First(&workflow).Error; err != nil {
		return nil, errors.New("workflow não encontrado")
	}

	var versions []model.WorkflowVersion
	if err := s.db.Select("id, workflow_id, version, author_id, message, created_at").
		Where("workflow_id = ?", workflowID).Order("version DESC").Find(&versions).Error; err != nil {
		return nil, err
	}
	return versions, nil
}

func (s *Service) RestoreVersion(workflowID, workspaceID, versionID string, userID uint) (*model.Workflow, error) {
	var workflow model.Workflow
	if err := s.db.Where("id = ? AND workspace_id = ?", workflowID, workspaceID).First(&workflow).Error; err != nil {
		return nil, errors.New("workflow não encontrado")
	}

	var targetVersion model.WorkflowVersion
	var err error
	if vInt, errConv := strconv.Atoi(versionID); errConv == nil {
		err = s.db.Where("workflow_id = ? AND (id = ? OR version = ?)", workflowID, versionID, vInt).Order("created_at DESC").First(&targetVersion).Error
	} else {
		err = s.db.Where("workflow_id = ? AND id = ?", workflowID, versionID).First(&targetVersion).Error
	}
	if err != nil {
		return nil, errors.New("versão alvo não encontrada")
	}

	newDraftVersion := workflow.DraftVersion
	if workflow.ActiveVersion > 0 && workflow.ActiveVersion == workflow.DraftVersion {
		newDraftVersion = workflow.DraftVersion + 1
	}

	tx := s.db.Begin()

	newWv := model.WorkflowVersion{
		WorkflowID: workflow.ID,
		Version:    newDraftVersion,
		AuthorID:   userID,
		Message:    fmt.Sprintf("Restaurado a partir da Versão %d", targetVersion.Version),
		Snapshot:   targetVersion.Snapshot,
	}
	if err := tx.Create(&newWv).Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("falha ao criar nova versão restaurada: %w", err)
	}

	workflow.DraftVersion = newDraftVersion
	if err := tx.Save(&workflow).Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("falha ao atualizar workflow: %w", err)
	}

	tx.Commit()

	s.CacheWorkflowSnapshot(workflow.ID, newDraftVersion, targetVersion.Snapshot)

	var snapshot model.WorkflowSnapshot
	_ = json.Unmarshal(targetVersion.Snapshot, &snapshot)
	workflow.Nodes = snapshot.Nodes
	workflow.Connections = snapshot.Connections

	return &workflow, nil
}

func (s *Service) CacheWorkflowSnapshot(workflowID string, version int, snapshotBytes []byte) {
	if redis.Client == nil {
		return
	}
	key := fmt.Sprintf("wf:snapshot:%s:%d", workflowID, version)
	redis.Client.Set(context.Background(), key, snapshotBytes, 1*time.Hour)
}

func (s *Service) CacheWebhookConfig(workflowID string, wf model.Workflow, snapshotBytes []byte) {
	if redis.Client == nil {
		return
	}
	var snapshot model.WorkflowSnapshot
	_ = json.Unmarshal(snapshotBytes, &snapshot)

	requireSig := false
	hasRespondNode := false
	for _, n := range snapshot.Nodes {
		if n.Type == "WEBHOOK_TRIGGER" {
			if val, ok := n.Data["requireSignature"].(bool); ok {
				requireSig = val
			}
		}
		if n.Type == "RESPOND_TO_WEBHOOK" {
			hasRespondNode = true
		}
	}

	cfg := map[string]any{
		"active_version":     wf.ActiveVersion,
		"webhook_secret":     wf.WebhookSecret,
		"require_signature":  requireSig,
		"has_respond_node":   hasRespondNode,
		"created_by_user_id": wf.CreatedByUserID,
		"workspace_id":       wf.WorkspaceID,
	}
	b, _ := json.Marshal(cfg)
	redis.Client.Set(context.Background(), "wf:webhookcfg:v2:"+workflowID, b, 0)
}

func (s *Service) SyncWorkflowScheduler(workflow model.Workflow, snapshotBytes []byte) {
	if s.scheduler == nil {
		return
	}

	var snapshot model.WorkflowSnapshot
	_ = json.Unmarshal(snapshotBytes, &snapshot)

	var cronExpr string
	for _, node := range snapshot.Nodes {
		isPolling := node.Type == "POLLING_TRIGGER" || node.Type == "CRON_TRIGGER"

		if !isPolling && s.registry != nil {
			if desc, ok := s.registry.GetDescriptor(node.Type); ok {
				if desc.IsTrigger && (desc.TriggerType == "polling" || desc.TriggerType == "cron") {
					isPolling = true
				}
			}
		}

		if isPolling {
			nodeData := map[string]any(node.Data)
			if nodeData == nil {
				continue
			}

			interval := ""
			if v, ok := nodeData["pollInterval"].(string); ok && v != "" {
				interval = v
			} else if v, ok := nodeData["interval"].(string); ok && v != "" {
				interval = v
			}

			customCron := ""
			if v, ok := nodeData["cronExpression"].(string); ok {
				customCron = v
			}

			switch interval {
			case "1m":
				cronExpr = "*/1 * * * *"
			case "5m":
				cronExpr = "*/5 * * * *"
			case "15m":
				cronExpr = "*/15 * * * *"
			case "30m":
				cronExpr = "*/30 * * * *"
			case "1h":
				cronExpr = "0 * * * *"
			case "6h":
				cronExpr = "0 */6 * * *"
			case "12h":
				cronExpr = "0 */12 * * *"
			case "24h", "1d":
				cronExpr = "0 0 * * *"
			case "custom":
				if customCron != "" {
					cronExpr = customCron
				}
			default:
				if customCron != "" {
					cronExpr = customCron
				}
			}
			if cronExpr != "" {
				break
			}
		}
	}

	if cronExpr != "" && workflow.ActiveVersion > 0 {
		_ = s.scheduler.SyncWorkflowSchedule(workflow.ID, cronExpr, true)
	} else {
		_ = s.scheduler.SyncWorkflowSchedule(workflow.ID, "", false)
	}
}

func (s *Service) InvalidateWorkflowCache(workflowID string) {
	if redis.Client == nil {
		return
	}
	ctx := context.Background()
	redis.Client.Del(ctx, "wf:webhookcfg:v2:"+workflowID)
	keys, err := redis.Client.Keys(ctx, fmt.Sprintf("wf:snapshot:%s:*", workflowID)).Result()
	if err == nil && len(keys) > 0 {
		redis.Client.Del(ctx, keys...)
	}
}

func detectNamingConflicts(nodes []model.Node, connections []model.Connection) []string {
	var warnings []string
	incomingCounts := make(map[string]int)
	for _, conn := range connections {
		incomingCounts[conn.ToNodeID]++
	}
	varNameMap := make(map[string]string)
	for _, node := range nodes {
		varName, ok := node.Data["variableName"].(string)
		if !ok || varName == "" {
			continue
		}
		if origNodeName, exists := varNameMap[varName]; exists {
			if incomingCounts[node.ID] > 1 {
				warnings = append(warnings, fmt.Sprintf(
					"Aviso: O node '%s' usa a mesma variável '%s' que o node '%s'. Em nós de junção/merge, isso pode sobrescrever dados.",
					node.Name, varName, origNodeName,
				))
			}
		} else {
			varNameMap[varName] = node.Name
		}
	}
	return warnings
}

// SyncTelegramWebhooks registers or deregisters Telegram webhooks for all
// TELEGRAM_ON_MESSAGE_WEBHOOK nodes present in the given snapshot.
// It is called as a goroutine (fire-and-forget) on Publish / Delete,
// so errors are only logged and never block the user action.
func (s *Service) SyncTelegramWebhooks(workflowID string, snapshotBytes []byte, activate bool) {
	var snapshot model.WorkflowSnapshot
	if err := json.Unmarshal(snapshotBytes, &snapshot); err != nil {
		log.Printf("[Telegram Webhook Sync] falha a ler snapshot do workflow %s: %v", workflowID, err)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	for _, node := range snapshot.Nodes {
		if node.Type != "TELEGRAM_ON_MESSAGE_WEBHOOK" {
			continue
		}

		// 1. Resolve bot token from credential
		botToken := ""
		credID, _ := node.Data["credentialId"].(string)
		if credID == "" {
			credID, _ = node.Data["telegramCredentialId"].(string)
		}
		if credID != "" && s.db != nil {
			var cred model.Credential
			if err := s.db.First(&cred, "id = ?", credID).Error; err == nil {
				raw := ""
				if cred.AccessToken != nil && *cred.AccessToken != "" {
					raw = *cred.AccessToken
				} else {
					raw = cred.Value
				}
				if dec, err := encryption.Decrypt(raw); err == nil && dec != "" {
					// Credential value may be JSON {"token":"..."} or a plain token
					var m map[string]any
					if json.Unmarshal([]byte(dec), &m) == nil {
						for _, k := range []string{"token", "botToken", "accessToken", "apiKey"} {
							if v, ok := m[k].(string); ok && v != "" {
								botToken = strings.TrimSpace(v)
								break
							}
						}
					}
					if botToken == "" {
						botToken = strings.TrimSpace(dec)
					}
				}
			}
		}

		if botToken == "" {
			log.Printf("[Telegram Webhook Sync] workflow %s / node %s: bot token não encontrado, a saltar", workflowID, node.ID)
			continue
		}

		// 2. Build the unique URL for this trigger node: {publicUrl}/api/webhooks/{workflowId}/tg-{nodeId}
		publicUrl, _ := node.Data["publicUrl"].(string)
		publicUrl = strings.TrimRight(strings.TrimSpace(publicUrl), "/")

		apiBase := fmt.Sprintf("https://api.telegram.org/bot%s", botToken)

		if activate {
			if publicUrl == "" {
				log.Printf("[Telegram Webhook Sync] workflow %s / node %s: publicUrl não definida, a saltar setWebhook", workflowID, node.ID)
				continue
			}
			webhookURL := fmt.Sprintf("%s/api/webhooks/%s/tg-%s", publicUrl, workflowID, node.ID)
			payload := map[string]any{
				"url":                  webhookURL,
				"drop_pending_updates": true,
			}
			if secret, _ := node.Data["secretToken"].(string); secret != "" {
				payload["secret_token"] = secret
			}
			body, _ := json.Marshal(payload)
			req, _ := http.NewRequestWithContext(ctx, "POST", apiBase+"/setWebhook", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				log.Printf("[Telegram Webhook Sync] setWebhook falhou para node %s: %v", node.ID, err)
				continue
			}
			resp.Body.Close()
			log.Printf("[Telegram Webhook Sync] setWebhook OK — node %s → %s (HTTP %d)", node.ID, webhookURL, resp.StatusCode)
		} else {
			body, _ := json.Marshal(map[string]any{"drop_pending_updates": false})
			req, _ := http.NewRequestWithContext(ctx, "POST", apiBase+"/deleteWebhook", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				log.Printf("[Telegram Webhook Sync] deleteWebhook falhou para node %s: %v", node.ID, err)
				continue
			}
			resp.Body.Close()
			log.Printf("[Telegram Webhook Sync] deleteWebhook OK — node %s (HTTP %d)", node.ID, resp.StatusCode)
		}
	}
}
