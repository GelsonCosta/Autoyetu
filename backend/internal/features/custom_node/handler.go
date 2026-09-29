package custom_node

import (
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gin-gonic/gin"
	json "github.com/goccy/go-json"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Handler struct {
	service  *Service
	db       *gorm.DB
	registry *node_definition.NodeRegistry
}

func NewHandler(service *Service, db *gorm.DB, registry *node_definition.NodeRegistry) *Handler {
	return &Handler{
		service:  service,
		db:       db,
		registry: registry,
	}
}

func (h *Handler) Create(c *gin.Context) {
	userID := c.GetUint("userID")
	workspaceID := c.GetString("workspaceID")
	userRole, _ := c.Get("userRole")
	isAdmin := userRole == "admin"

	var input CreateCustomNodeInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Dados inválidos", "details": err.Error()})
		return
	}

	var desc node_definition.NodeDescriptor
	if bDesc, err := json.Marshal(input.Descriptor); err == nil {
		_ = json.Unmarshal(bDesc, &desc)
	}

	targetType := h.service.GenerateNodeType(input.Name, isAdmin, desc.IsTrigger, desc.Type)

	if isAdmin {
		if _, isBuiltin := h.registry.GetDescriptor(targetType); isBuiltin {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Identificador já em uso por outro nó do sistema"})
			return
		}
		desc.Type = targetType
		desc.IsCustom = false
		if desc.RootCategoryID == "" {
			desc.RootCategoryID = "action"
		}
	} else {
		if _, isBuiltin := h.registry.GetDescriptor(strings.TrimPrefix(targetType, "CUSTOM_")); isBuiltin {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Identificador reservado por nós nativos do sistema"})
			return
		}
		desc.Type = targetType
		desc.IsCustom = true
		desc.RootCategoryID = "custom"
	}

	EnsureCustomNodeProperties(&desc, input.Name)

	bDescUpdated, _ := json.Marshal(desc)
	var mapDesc model.JSON
	_ = json.Unmarshal(bDescUpdated, &mapDesc)

	customNode := model.CustomNode{
		ID:              uuid.New().String(),
		UserID:          userID,
		WorkspaceID:     workspaceID,
		FolderID:        input.FolderID,
		Name:            input.Name,
		Type:            input.Type,
		Descriptor:      mapDesc,
		ExecutionConfig: input.ExecutionConfig,
		IntegrationID:   input.IntegrationID,
		GroupID:         input.GroupID,
		DraftVersion:    1,
		ActiveVersion:   0,
		IsNative:        isAdmin,
	}
	h.service.NotifyNodeUpdate("upsert", customNode)
	if err := h.db.Create(&customNode).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao criar custom node"})
		return
	}

	draftVer := model.CustomNodeVersion{
		CustomNodeID:    customNode.ID,
		Version:         1,
		Status:          model.CustomNodeVersionDraft,
		Name:            customNode.Name,
		Descriptor:      customNode.Descriptor,
		ExecutionConfig: customNode.ExecutionConfig,
		AuthorID:        userID,
	}
	_ = h.db.Create(&draftVer)

	h.service.RegisterCustomNode(customNode)
	c.JSON(http.StatusCreated, customNode)
}

func (h *Handler) List(c *gin.Context) {
	workspaceID := c.GetString("workspaceID")
	userRole, _ := c.Get("userRole")
	folderID := c.Query("folder_id")

	var query *gorm.DB
	if userRole == "admin" {
		query = h.db.Model(&model.CustomNode{})
	} else {
		query = h.db.Where("workspace_id = ? AND is_native = ?", workspaceID, false)
	}

	if folderID == "root" || folderID == "null" {
		query = query.Where("folder_id IS NULL")
	} else if folderID != "" && folderID != "all" {
		query = query.Where("folder_id = ?", folderID)
	}

	var customNodes []model.CustomNode
	if err := query.Find(&customNodes).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao listar custom nodes"})
		return
	}

	c.JSON(http.StatusOK, customNodes)
}

func (h *Handler) Get(c *gin.Context) {
	id := c.Param("id")
	workspaceID := c.GetString("workspaceID")

	var customNode model.CustomNode
	if err := h.db.Where("id = ? AND (workspace_id = ? OR is_native = ?)", id, workspaceID, true).First(&customNode).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Custom node não encontrado"})
		return
	}

	c.JSON(http.StatusOK, customNode)
}

func (h *Handler) ListVersions(c *gin.Context) {
	id := c.Param("id")
	workspaceID := c.GetString("workspaceID")

	var customNode model.CustomNode
	if err := h.db.Where("id = ? AND (workspace_id = ? OR is_native = ?)", id, workspaceID, true).First(&customNode).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Custom node não encontrado"})
		return
	}

	var versions []model.CustomNodeVersion
	if err := h.db.Where("custom_node_id = ?", id).Order("version desc").Find(&versions).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao carregar histórico de versões"})
		return
	}

	c.JSON(http.StatusOK, versions)
}

func (h *Handler) PublishVersion(c *gin.Context) {
	id := c.Param("id")
	workspaceID := c.GetString("workspaceID")
	userID := c.GetUint("userID")

	var customNode model.CustomNode
	if err := h.db.Where("id = ? AND (workspace_id = ? OR is_native = ?)", id, workspaceID, true).First(&customNode).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Custom node não encontrado"})
		return
	}

	newVersionNum := customNode.ActiveVersion + 1
	if newVersionNum <= 0 {
		newVersionNum = 1
	}

	tx := h.db.Begin()

	var existingVer model.CustomNodeVersion
	if err := tx.Where("custom_node_id = ? AND version = ?", customNode.ID, newVersionNum).First(&existingVer).Error; err == nil {
		if err := tx.Model(&existingVer).Updates(map[string]interface{}{
			"status":           model.CustomNodeVersionPublished,
			"name":             customNode.Name,
			"descriptor":       customNode.Descriptor,
			"execution_config": customNode.ExecutionConfig,
			"author_id":        userID,
		}).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao atualizar versão publicada"})
			return
		}
	} else {
		pubVersion := model.CustomNodeVersion{
			CustomNodeID:    customNode.ID,
			Version:         newVersionNum,
			Status:          model.CustomNodeVersionPublished,
			Name:            customNode.Name,
			Descriptor:      customNode.Descriptor,
			ExecutionConfig: customNode.ExecutionConfig,
			AuthorID:        userID,
		}
		if err := tx.Create(&pubVersion).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao publicar versão"})
			return
		}
	}

	var descObj map[string]interface{}
	if b, err := json.Marshal(customNode.Descriptor); err == nil {
		_ = json.Unmarshal(b, &descObj)
		descObj["version"] = newVersionNum
		if tStr, ok := descObj["type"].(string); ok && tStr != "" {
			customNode.Type = model.CustomNodeType(tStr)
		}
		bUpdated, _ := json.Marshal(descObj)
		var mapDesc model.JSON
		_ = json.Unmarshal(bUpdated, &mapDesc)
		customNode.Descriptor = mapDesc
	}

	customNode.ActiveVersion = newVersionNum
	customNode.DraftVersion = newVersionNum + 1

	if err := tx.Model(&customNode).Updates(map[string]interface{}{
		"active_version": customNode.ActiveVersion,
		"draft_version":  customNode.DraftVersion,
		"descriptor":     customNode.Descriptor,
		"type":           customNode.Type,
	}).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao atualizar versão ativa do nó"})
		return
	}

	tx.Commit()
	h.service.RegisterCustomNode(customNode)
	h.service.NotifyNodeUpdate("upsert", customNode)
	c.JSON(http.StatusOK, gin.H{
		"message":     fmt.Sprintf("Versão %d publicada com sucesso", newVersionNum),
		"custom_node": customNode,
	})
}

func (h *Handler) RestoreVersion(c *gin.Context) {
	id := c.Param("id")
	versionStr := c.Param("version")
	workspaceID := c.GetString("workspaceID")

	var customNode model.CustomNode
	if err := h.db.Where("id = ? AND (workspace_id = ? OR is_native = ?)", id, workspaceID, true).First(&customNode).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Custom node não encontrado"})
		return
	}

	var targetVer model.CustomNodeVersion
	if err := h.db.Where("custom_node_id = ? AND version = ?", id, versionStr).First(&targetVer).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Versão não encontrada"})
		return
	}

	customNode.Descriptor = targetVer.Descriptor
	customNode.ExecutionConfig = targetVer.ExecutionConfig

	if err := h.db.Model(&customNode).Select("Descriptor", "ExecutionConfig").Updates(map[string]interface{}{
		"descriptor":       targetVer.Descriptor,
		"execution_config": targetVer.ExecutionConfig,
	}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao restaurar versão no rascunho"})
		return
	}

	h.service.RegisterCustomNode(customNode)
	h.service.NotifyNodeUpdate("upsert", customNode)
	c.JSON(http.StatusOK, gin.H{
		"message":     fmt.Sprintf("Versão %s restaurada no rascunho com sucesso", versionStr),
		"custom_node": customNode,
	})
}

func (h *Handler) SetPublishedVersion(c *gin.Context) {
	id := c.Param("id")
	versionStr := c.Param("version")
	workspaceID := c.GetString("workspaceID")

	var customNode model.CustomNode
	if err := h.db.Where("id = ? AND (workspace_id = ? OR is_native = ?)", id, workspaceID, true).First(&customNode).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Custom node não encontrado"})
		return
	}

	var targetVer model.CustomNodeVersion
	if err := h.db.Where("custom_node_id = ? AND version = ?", id, versionStr).First(&targetVer).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Versão não encontrada"})
		return
	}

	verNum := targetVer.Version
	if err := h.db.Model(&customNode).Update("active_version", verNum).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao atualizar versão publicada"})
		return
	}

	customNode.ActiveVersion = verNum
	h.service.RegisterCustomNode(customNode)
	h.service.NotifyNodeUpdate("upsert", customNode)
	c.JSON(http.StatusOK, gin.H{
		"message":     fmt.Sprintf("Versão %d definida como publicada", verNum),
		"custom_node": customNode,
	})
}

func (h *Handler) GetPublishedVersionDescriptors(c *gin.Context) {
	nodeType := c.Param("type")
	workspaceID := c.GetString("workspaceID")

	var customNode model.CustomNode
	query := h.db.Where("(type = ? OR id::text = ? OR descriptor->>'type' = ?) AND (workspace_id = ? OR is_native = ?)", nodeType, nodeType, nodeType, workspaceID, true)
	if err := query.First(&customNode).Error; err != nil {
		c.JSON(http.StatusOK, []interface{}{})
		return
	}

	var versions []model.CustomNodeVersion
	h.db.Where("custom_node_id = ?", customNode.ID).Order("version desc").Find(&versions)

	var result []PublishedVerDesc
	for _, v := range versions {
		var desc node_definition.NodeDescriptor
		b, _ := json.Marshal(v.Descriptor)
		_ = json.Unmarshal(b, &desc)
		desc.Version = v.Version

		result = append(result, PublishedVerDesc{
			Version:    v.Version,
			IsActive:   v.Version == customNode.ActiveVersion,
			Status:     string(v.Status),
			Descriptor: desc,
		})
	}

	if len(result) == 0 {
		maxVer := customNode.DraftVersion
		if customNode.ActiveVersion > maxVer {
			maxVer = customNode.ActiveVersion
		}
		var baseDesc node_definition.NodeDescriptor
		b, _ := json.Marshal(customNode.Descriptor)
		_ = json.Unmarshal(b, &baseDesc)

		if maxVer < 1 {
			maxVer = 1
		}
		for v := maxVer; v >= 1; v-- {
			d := baseDesc
			d.Version = v
			result = append(result, PublishedVerDesc{
				Version:    v,
				IsActive:   v == customNode.ActiveVersion || (customNode.ActiveVersion == 0 && v == 1),
				Status:     "PUBLISHED",
				Descriptor: d,
			})
		}
	}

	c.JSON(http.StatusOK, result)
}

func (h *Handler) Update(c *gin.Context) {
	id := c.Param("id")
	workspaceID := c.GetString("workspaceID")
	userRole, _ := c.Get("userRole")
	isAdmin := userRole == "admin"

	var customNode model.CustomNode
	if err := h.db.Where("id = ? AND (workspace_id = ? OR is_native = ?)", id, workspaceID, true).First(&customNode).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Custom node não encontrado ou sem permissão"})
		return
	}

	if customNode.IsNative && !isAdmin {
		c.JSON(http.StatusForbidden, gin.H{"error": "Apenas administradores podem atualizar nós nativos do sistema"})
		return
	}

	var input UpdateCustomNodeInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Dados inválidos", "details": err.Error()})
		return
	}

	updates := map[string]interface{}{}
	if input.FolderID != nil {
		updates["folder_id"] = input.FolderID
	}
	if input.Name != "" {
		updates["name"] = input.Name
	}
	if input.Type != "" {
		updates["type"] = input.Type
	}
	if input.IntegrationID != "" {
		updates["integration_id"] = input.IntegrationID
	}
	if input.GroupID != "" {
		updates["group_id"] = input.GroupID
	}

	if input.Descriptor != nil {
		var desc node_definition.NodeDescriptor
		if bDesc, err := json.Marshal(input.Descriptor); err == nil {
			_ = json.Unmarshal(bDesc, &desc)
			if desc.Type == "" || desc.Type == "CUSTOM_MY_NODE" || desc.Type == "CUSTOM_NODE" || h.registry.IsBuiltin(desc.Type) {
				if customNode.Type != "" && !h.registry.IsBuiltin(string(customNode.Type)) {
					desc.Type = string(customNode.Type)
				} else {
					slug := strings.ToUpper(regexp.MustCompile(`[^a-zA-Z0-9]+`).ReplaceAllString(customNode.Name, "_"))
					if slug == "" {
						slug = "NODE"
					}
					shortID := customNode.ID
					if len(shortID) >= 8 {
						shortID = shortID[:8]
					}
					if customNode.IsNative {
						desc.Type = fmt.Sprintf("NATIVE_%s_%s", slug, shortID)
					} else {
						desc.Type = fmt.Sprintf("CUSTOM_%s_%s", slug, shortID)
					}
				}
			}
			if desc.IsTrigger && !strings.Contains(desc.Type, "TRIGGER") {
				desc.Type += "_TRIGGER"
			}
			if customNode.IsNative {
				if !strings.HasPrefix(desc.Type, "NATIVE_") && desc.Type != "" {
					desc.Type = "NATIVE_" + desc.Type
				}
				desc.IsCustom = false
				if desc.RootCategoryID == "" {
					desc.RootCategoryID = "action"
				}
			} else {
				if !strings.HasPrefix(desc.Type, "CUSTOM_") && desc.Type != "" {
					desc.Type = "CUSTOM_" + desc.Type
				}
				desc.IsCustom = true
				if desc.RootCategoryID == "" {
					desc.RootCategoryID = "custom"
				}
			}
			if input.IntegrationID != "" {
				desc.IntegrationID = input.IntegrationID
			}
			if input.GroupID != "" {
				desc.GroupID = input.GroupID
			}
			EnsureCustomNodeProperties(&desc, customNode.Name)
			bDescUpdated, _ := json.Marshal(desc)
			var mapDesc model.JSON
			_ = json.Unmarshal(bDescUpdated, &mapDesc)
			updates["descriptor"] = mapDesc
		} else {
			updates["descriptor"] = input.Descriptor
		}
	}
	if input.ExecutionConfig != nil {
		updates["execution_config"] = input.ExecutionConfig
	}

	if err := h.db.Model(&customNode).Updates(updates).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao atualizar custom node"})
		return
	}
	_ = h.db.Where("id = ?", id).First(&customNode).Error
	h.service.RegisterCustomNode(customNode)
	h.service.NotifyNodeUpdate("upsert", customNode)
	c.JSON(http.StatusOK, customNode)
}

func (h *Handler) Export(c *gin.Context) {
	workspaceID := c.GetString("workspaceID")
	folderID := c.Query("folder_id")

	var folders []model.Folder
	var customNodes []model.CustomNode

	if folderID == "" || folderID == "all" {
		h.db.Where("workspace_id = ? AND type = ?", workspaceID, "CUSTOM_NODE").Find(&folders)
		h.db.Where("workspace_id = ?", workspaceID).Find(&customNodes)
	} else {
		targetFolderIDs := h.collectSubfolderIDs(workspaceID, folderID)
		h.db.Where("workspace_id = ? AND type = ? AND id IN ?", workspaceID, "CUSTOM_NODE", targetFolderIDs).Find(&folders)
		h.db.Where("workspace_id = ? AND folder_id IN ?", workspaceID, targetFolderIDs).Find(&customNodes)
	}

	pkg := ExportCustomNodesPackage{
		Version:         "1.0",
		ExportedAt:      time.Now(),
		SourceWorkspace: workspaceID,
		Folders:         folders,
		CustomNodes:     customNodes,
	}

	c.JSON(http.StatusOK, pkg)
}

func (h *Handler) collectSubfolderIDs(workspaceID string, rootFolderID string) []string {
	ids := []string{rootFolderID}
	var children []model.Folder
	h.db.Where("workspace_id = ? AND type = ? AND parent_folder_id = ?", workspaceID, "CUSTOM_NODE", rootFolderID).Find(&children)
	for _, child := range children {
		ids = append(ids, h.collectSubfolderIDs(workspaceID, child.ID)...)
	}
	return ids
}

func (h *Handler) Import(c *gin.Context) {
	userID := c.GetUint("userID")
	workspaceID := c.GetString("workspaceID")
	userRole, _ := c.Get("userRole")
	isAdmin := userRole == "admin"

	var input ImportCustomNodesInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Pacote ou parâmetros de importação inválidos", "details": err.Error()})
		return
	}

	if input.ConflictStrategy == "" {
		input.ConflictStrategy = "KEEP_BOTH"
	}

	folderIDMap := make(map[string]string)
	for _, pkgFolder := range input.Package.Folders {
		newFolderID := uuid.New().String()
		folderIDMap[pkgFolder.ID] = newFolderID
	}

	for _, pkgFolder := range input.Package.Folders {
		newFolderID := folderIDMap[pkgFolder.ID]
		var parentID *string
		if pkgFolder.ParentFolderID != nil && folderIDMap[*pkgFolder.ParentFolderID] != "" {
			pID := folderIDMap[*pkgFolder.ParentFolderID]
			parentID = &pID
		} else {
			parentID = input.TargetFolderID
		}

		newFolder := model.Folder{
			ID:             newFolderID,
			WorkspaceID:    workspaceID,
			ParentFolderID: parentID,
			Name:           pkgFolder.Name,
			Type:           "CUSTOM_NODE",
		}
		var existingFolder model.Folder
		if parentID == nil {
			if err := h.db.Where("workspace_id = ? AND type = ? AND parent_folder_id IS NULL AND name = ?", workspaceID, "CUSTOM_NODE", pkgFolder.Name).First(&existingFolder).Error; err == nil {
				folderIDMap[pkgFolder.ID] = existingFolder.ID
			} else {
				h.db.Create(&newFolder)
			}
		} else {
			if err := h.db.Where("workspace_id = ? AND type = ? AND parent_folder_id = ? AND name = ?", workspaceID, "CUSTOM_NODE", *parentID, pkgFolder.Name).First(&existingFolder).Error; err == nil {
				folderIDMap[pkgFolder.ID] = existingFolder.ID
			} else {
				h.db.Create(&newFolder)
			}
		}
	}

	result := ImportCustomNodesResult{}

	for _, pkgCn := range input.Package.CustomNodes {
		var mappedFolderID *string
		if pkgCn.FolderID != nil && folderIDMap[*pkgCn.FolderID] != "" {
			fID := folderIDMap[*pkgCn.FolderID]
			mappedFolderID = &fID
		} else {
			mappedFolderID = input.TargetFolderID
		}

		var existingCn model.CustomNode
		var desc node_definition.NodeDescriptor
		b, _ := json.Marshal(pkgCn.Descriptor)
		_ = json.Unmarshal(b, &desc)
		nodeType := desc.Type
		if nodeType == "" {
			nodeType = string(pkgCn.Type)
		}

		if isAdmin {
			nodeType = strings.TrimPrefix(nodeType, "CUSTOM_")
			desc.Type = nodeType
			desc.IsCustom = false
			if desc.RootCategoryID == "" {
				desc.RootCategoryID = "action"
			}
		} else {
			if !strings.HasPrefix(nodeType, "CUSTOM_") {
				nodeType = "CUSTOM_" + strings.ToUpper(strings.ReplaceAll(nodeType, " ", "_"))
			}
			desc.Type = nodeType
			desc.IsCustom = true
			if desc.RootCategoryID == "" {
				desc.RootCategoryID = "custom"
			}
		}

		bUpdatedDesc, _ := json.Marshal(desc)
		var mapDesc model.JSON
		_ = json.Unmarshal(bUpdatedDesc, &mapDesc)
		pkgCn.Descriptor = mapDesc
		pkgCn.Type = model.CustomNodeType(nodeType)

		var err error
		if isAdmin {
			err = h.db.Where("(is_native = ? OR workspace_id = ?) AND (name = ? OR type = ?)", true, workspaceID, pkgCn.Name, nodeType).First(&existingCn).Error
		} else {
			err = h.db.Where("workspace_id = ? AND (name = ? OR type = ?)", workspaceID, pkgCn.Name, nodeType).First(&existingCn).Error
		}
		if err == nil {
			switch input.ConflictStrategy {
			case "SKIP":
				result.SkippedCount++
				continue

			case "OVERWRITE":
				existingCn.Descriptor = pkgCn.Descriptor
				existingCn.ExecutionConfig = pkgCn.ExecutionConfig
				existingCn.IntegrationID = pkgCn.IntegrationID
				existingCn.GroupID = pkgCn.GroupID
				if mappedFolderID != nil {
					existingCn.FolderID = mappedFolderID
				}
				h.db.Save(&existingCn)
				h.service.RegisterCustomNode(existingCn)
				result.OverwrittenCount++

			case "KEEP_BOTH":
				fallthrough
			default:
				newName := fmt.Sprintf("%s (Cópia)", pkgCn.Name)
				newSlug := fmt.Sprintf("CUSTOM_%s_%s", strings.ToUpper(regexp.MustCompile(`[^a-zA-Z0-9]+`).ReplaceAllString(pkgCn.Name, "_")), strings.ToUpper(uuid.New().String()[:6]))
				desc.Type = newSlug
				desc.DisplayName = newName
				desc.IsCustom = true
				bUpdated, _ := json.Marshal(desc)
				var mapDescCopy model.JSON
				_ = json.Unmarshal(bUpdated, &mapDescCopy)

				newCn := model.CustomNode{
					ID:              uuid.New().String(),
					UserID:          userID,
					WorkspaceID:     workspaceID,
					FolderID:        mappedFolderID,
					Name:            newName,
					Type:            model.CustomNodeType(desc.Type),
					Descriptor:      mapDescCopy,
					ExecutionConfig: pkgCn.ExecutionConfig,
					IntegrationID:   pkgCn.IntegrationID,
					GroupID:         pkgCn.GroupID,
					ActiveVersion:   1,
					DraftVersion:    1,
					IsNative:        isAdmin,
				}
				h.db.Create(&newCn)
				pubVer := model.CustomNodeVersion{
					CustomNodeID:    newCn.ID,
					Version:         1,
					Status:          model.CustomNodeVersionPublished,
					Name:            newCn.Name,
					Descriptor:      newCn.Descriptor,
					ExecutionConfig: newCn.ExecutionConfig,
					AuthorID:        userID,
				}
				h.db.Create(&pubVer)
				h.service.RegisterCustomNode(newCn)
				result.CopiesCreated++
			}
		} else {
			newCn := model.CustomNode{
				ID:              uuid.New().String(),
				UserID:          userID,
				WorkspaceID:     workspaceID,
				FolderID:        mappedFolderID,
				Name:            pkgCn.Name,
				Type:            pkgCn.Type,
				Descriptor:      pkgCn.Descriptor,
				ExecutionConfig: pkgCn.ExecutionConfig,
				IntegrationID:   pkgCn.IntegrationID,
				GroupID:         pkgCn.GroupID,
				ActiveVersion:   1,
				DraftVersion:    1,
				IsNative:        isAdmin,
			}
			h.db.Create(&newCn)
			pubVer := model.CustomNodeVersion{
				CustomNodeID:    newCn.ID,
				Version:         1,
				Status:          model.CustomNodeVersionPublished,
				Name:            newCn.Name,
				Descriptor:      newCn.Descriptor,
				ExecutionConfig: newCn.ExecutionConfig,
				AuthorID:        userID,
			}
			h.db.Create(&pubVer)
			h.service.RegisterCustomNode(newCn)
			result.ImportedCount++
		}
	}

	c.JSON(http.StatusOK, result)
}

func (h *Handler) Delete(c *gin.Context) {
	id := c.Param("id")
	workspaceID := c.GetString("workspaceID")
	userRole, _ := c.Get("userRole")
	isAdmin := userRole == "admin"

	var customNode model.CustomNode
	if err := h.db.Where("id = ? AND (workspace_id = ? OR is_native = ?)", id, workspaceID, true).First(&customNode).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Custom node não encontrado ou sem permissão"})
		return
	}

	if customNode.IsNative && !isAdmin {
		c.JSON(http.StatusForbidden, gin.H{"error": "Apenas administradores podem eliminar nós nativos do sistema"})
		return
	}

	var desc node_definition.NodeDescriptor
	b, _ := json.Marshal(customNode.Descriptor)
	_ = json.Unmarshal(b, &desc)
	nodeType := desc.Type
	if nodeType == "" {
		nodeType = string(customNode.Type)
	}

	var usageCount int64
	if nodeType != "" {
		h.db.Model(&model.WorkflowVersion{}).
			Joins("JOIN workflows ON workflows.id = workflow_versions.workflow_id").
			Where("workflows.workspace_id = ?", workspaceID).
			Where("workflow_versions.snapshot->'nodes' @> ?", fmt.Sprintf(`[{"type": "%s"}]`, nodeType)).
			Count(&usageCount)
	}

	isSoftDelete := usageCount > 0

	if isSoftDelete {
		if err := h.db.Delete(&customNode).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao desativar custom node"})
			return
		}
		if nodeType != "" {
			h.registry.UnregisterCustom(nodeType)
		}
	} else {
		if err := h.db.Unscoped().Delete(&customNode).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao eliminar custom node"})
			return
		}
		_ = h.db.Unscoped().Where("custom_node_id = ?", customNode.ID).Delete(&model.CustomNodeVersion{})

		if nodeType != "" {
			h.service.InvalidateEngineNode(nodeType)
		}
	}

	h.service.NotifyNodeUpdate("soft_delete", customNode)

	deleteMode := "hard"
	if isSoftDelete {
		deleteMode = "soft"
	}

	c.JSON(http.StatusOK, gin.H{
		"message":     "Custom node eliminado com sucesso",
		"delete_mode": deleteMode,
	})
}
