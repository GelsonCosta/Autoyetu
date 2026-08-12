package handler

import (
	"net/http"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type FolderHandler struct {
    db *gorm.DB
}

func NewFolderHandler(db *gorm.DB) *FolderHandler {
    return &FolderHandler{db: db}
}

// List - Retorna as pastas. Pode filtrar por parent_folder_id, raiz, ou todas (all=true) e tipo (WORKFLOW | CUSTOM_NODE)
func (h *FolderHandler) List(c *gin.Context) {
    workspaceID := c.GetString("workspaceID")
    parentID := c.Query("parent_id")
    all := c.Query("all") == "true"
    folderType := c.Query("type")
    if folderType == "" {
        folderType = "WORKFLOW"
    }

    userRole, _ := c.Get("userRole")
    var folders []model.Folder
    var query *gorm.DB
    if userRole == "admin" && folderType == "CUSTOM_NODE" {
        query = h.db.Model(&model.Folder{})
    } else {
        query = h.db.Where("workspace_id = ?", workspaceID)
    }

    if folderType != "all" {
        query = query.Where("type = ?", folderType)
    }

    if !all {
        if parentID != "" {
            query = query.Where("parent_folder_id = ?", parentID)
        } else {
            query = query.Where("parent_folder_id IS NULL")
        }
    }

    if err := query.Order("name ASC").Find(&folders).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao buscar pastas"})
        return
    }

    // Calcula breadcrumbs (ancestors)
    var ancestors []model.Folder
    if parentID != "" {
        currentID := parentID
        // Limite de profundidade para evitar loops infinitos acidentais
        for i := 0; i < 20; i++ {
            if currentID == "" {
                break
            }
            var folder model.Folder
            if err := h.db.Where("id = ? AND workspace_id = ?", currentID, workspaceID).First(&folder).Error; err != nil {
                break // Pasta não encontrada ou pertence a outro workspace
            }
            // Prepend
            ancestors = append([]model.Folder{folder}, ancestors...)
            if folder.ParentFolderID != nil {
                currentID = *folder.ParentFolderID
            } else {
                currentID = ""
            }
        }
    } else {
        ancestors = []model.Folder{}
    }

    c.JSON(http.StatusOK, gin.H{
        "folders": folders,
        "ancestors": ancestors,
    })
}

// Create - Cria uma nova pasta
func (h *FolderHandler) Create(c *gin.Context) {
    workspaceID := c.GetString("workspaceID")

    var req struct {
        Name           string  `json:"name" binding:"required,min=1,max=255"`
        ParentFolderID *string `json:"parent_folder_id"`
        Type           string  `json:"type"`
    }
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    folderType := req.Type
    if folderType == "" {
        folderType = "WORKFLOW"
    }

    // Se veio parent_id, garantir que pertence ao mesmo workspace
    if req.ParentFolderID != nil {
        var parent model.Folder
        if err := h.db.Where("id = ? AND workspace_id = ?", *req.ParentFolderID, workspaceID).First(&parent).Error; err != nil {
            c.JSON(http.StatusBadRequest, gin.H{"error": "Pasta pai inválida"})
            return
        }
    }

    // Verificar duplicação de nome no mesmo nível e tipo
    var count int64
    if req.ParentFolderID != nil {
        h.db.Model(&model.Folder{}).Where("workspace_id = ? AND type = ? AND parent_folder_id = ? AND LOWER(name) = LOWER(?)", workspaceID, folderType, *req.ParentFolderID, req.Name).Count(&count)
    } else {
        h.db.Model(&model.Folder{}).Where("workspace_id = ? AND type = ? AND parent_folder_id IS NULL AND LOWER(name) = LOWER(?)", workspaceID, folderType, req.Name).Count(&count)
    }
    if count > 0 {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Já existe uma pasta com esse nome neste diretório"})
        return
    }

    folder := model.Folder{
        ID:             uuid.New().String(),
        WorkspaceID:    workspaceID,
        ParentFolderID: req.ParentFolderID,
        Name:           req.Name,
        Type:           folderType,
    }

    if err := h.db.Create(&folder).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Falha ao criar pasta"})
        return
    }

    c.JSON(http.StatusCreated, folder)
}

// Update - Atualiza o nome ou move a pasta
func (h *FolderHandler) Update(c *gin.Context) {
    workspaceID := c.GetString("workspaceID")
    id := c.Param("id")

    var folder model.Folder
    if err := h.db.Where("id = ? AND workspace_id = ?", id, workspaceID).First(&folder).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "Pasta não encontrada"})
        return
    }

    var req struct {
        Name           *string `json:"name"`
        ParentFolderID *string `json:"parent_folder_id"`
    }
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    if req.Name != nil {
        folder.Name = *req.Name
    }
    if req.ParentFolderID != nil {
        // Impedir que a pasta seja pai dela mesma
        if *req.ParentFolderID == id {
            c.JSON(http.StatusBadRequest, gin.H{"error": "Uma pasta não pode ser movida para dentro dela mesma"})
            return
        }
        folder.ParentFolderID = req.ParentFolderID
    }

    // Verificar duplicação no mesmo nível
    var count int64
    if folder.ParentFolderID != nil {
        h.db.Model(&model.Folder{}).Where("workspace_id = ? AND parent_folder_id = ? AND LOWER(name) = LOWER(?) AND id != ?", workspaceID, *folder.ParentFolderID, folder.Name, id).Count(&count)
    } else {
        h.db.Model(&model.Folder{}).Where("workspace_id = ? AND parent_folder_id IS NULL AND LOWER(name) = LOWER(?) AND id != ?", workspaceID, folder.Name, id).Count(&count)
    }
    if count > 0 {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Já existe uma pasta com esse nome no diretório de destino"})
        return
    }

    h.db.Save(&folder)
    c.JSON(http.StatusOK, folder)
}

// Delete - Elimina a pasta (Workflows e Custom Nodes dentro voltam à raiz)
func (h *FolderHandler) Delete(c *gin.Context) {
    workspaceID := c.GetString("workspaceID")
    id := c.Param("id")

    // Desvincular workflows da pasta antes de apagar
    h.db.Model(&model.Workflow{}).Where("folder_id = ? AND workspace_id = ?", id, workspaceID).Update("folder_id", nil)

    // Desvincular custom nodes da pasta antes de apagar
    h.db.Model(&model.CustomNode{}).Where("folder_id = ? AND workspace_id = ?", id, workspaceID).Update("folder_id", nil)

    // Desvincular subpastas da pasta antes de apagar
    h.db.Model(&model.Folder{}).Where("parent_folder_id = ? AND workspace_id = ?", id, workspaceID).Update("parent_folder_id", nil)

    if err := h.db.Where("id = ? AND workspace_id = ?", id, workspaceID).Delete(&model.Folder{}).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Falha ao eliminar pasta"})
        return
    }

    c.JSON(http.StatusOK, gin.H{"message": "Pasta eliminada com sucesso"})
}