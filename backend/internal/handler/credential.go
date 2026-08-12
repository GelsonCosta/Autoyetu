package handler

import (
	"fmt"
	"net/http"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/pkg/encryption"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type CredentialHandler struct {
    db *gorm.DB
}

func NewCredentialHandler(db *gorm.DB) *CredentialHandler {
    return &CredentialHandler{db: db}
}

func (h *CredentialHandler) Create(c *gin.Context) {
    userID := c.GetUint("userID")
    workspaceID := c.GetString("workspaceID")

    var req model.CreateCredentialRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    encryptedValue, err := encryption.Encrypt(req.Value)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao encriptar credencial"})
        return
    }

    cred := model.Credential{
        ID:              uuid.New().String(),
        Name:            req.Name,
        Value:           encryptedValue,
        Type:            req.Type,
        WorkspaceID:     workspaceID,
        CreatedByUserID: userID,
    }

    if err := h.db.Create(&cred).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao criar credencial"})
        return
    }

    cred.Value = "***"
    c.JSON(http.StatusCreated, cred)
}

func (h *CredentialHandler) Get(c *gin.Context) {
    userID := c.GetUint("userID")
    role, _ := c.Get("userRole")
    workspaceID := c.GetString("workspaceID")
    id := c.Param("id")

    var cred model.Credential
    // Usamos Unscoped caso queiramos ver detalhes de uma credencial arquivada (soft-deleted)
    if err := h.db.Unscoped().Where("id = ? AND workspace_id = ?", id, workspaceID).First(&cred).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "credencial não encontrada"})
        return
    }

    if cred.CreatedByUserID != userID && role != "admin" {
        c.JSON(http.StatusForbidden, gin.H{"error": "Apenas o criador ou admins podem ver o valor da credencial."})
        return
    }

    decryptedValue, err := encryption.Decrypt(cred.Value)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao desencriptar credencial"})
        return
    }
    cred.Value = decryptedValue

    c.JSON(http.StatusOK, cred)
}

func (h *CredentialHandler) List(c *gin.Context) {
    workspaceID := c.GetString("workspaceID")
    userRole, _ := c.Get("userRole")
    showArchived := c.Query("archived") == "true"

    var creds []model.Credential
    var query *gorm.DB
    if userRole == "admin" && (workspaceID == "system" || workspaceID == "") {
        query = h.db.Model(&model.Credential{})
    } else {
        query = h.db.Where("workspace_id = ?", workspaceID)
    }

    if showArchived {
        // Mostra apenas os arquivados
        query = query.Unscoped().Where("deleted_at IS NOT NULL")
    } else {
        // Mostra apenas os ativos (GORM faz isto por defeito, mas garantimos)
        query = query.Where("deleted_at IS NULL")
    }

    query.Order("created_at DESC").Find(&creds)

    for i := range creds {
        creds[i].Value = "***"
        searchPattern := fmt.Sprintf(`%%%s%%`, creds[i].ID)
        var count int64
        h.db.Model(&model.WorkflowVersion{}).
            Joins("JOIN workflows ON workflows.id = workflow_versions.workflow_id").
            Where("workflow_versions.snapshot::text ILIKE ?", searchPattern).
            Count(&count)
        creds[i].UsageCount = count
    }

    c.JSON(http.StatusOK, gin.H{"credentials": creds})
}

func (h *CredentialHandler) Update(c *gin.Context) {
    userID := c.GetUint("userID")
    workspaceID := c.GetString("workspaceID")
    id := c.Param("id")

    var cred model.Credential
    if err := h.db.Where("id = ? AND workspace_id = ?", id, workspaceID).First(&cred).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "credencial não encontrada"})
        return
    }

    if cred.CreatedByUserID != userID && c.GetString("workspaceRole") != "admin" {
        c.JSON(http.StatusForbidden, gin.H{"error": "Sem permissão para alterar esta credencial"})
        return
    }

    var req struct {
        Name  *string `json:"name"`
        Value *string `json:"value"`
        Type  *string `json:"type"`
    }
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    if req.Name != nil {
        cred.Name = *req.Name
    }
    if req.Value != nil {
        encryptedValue, err := encryption.Encrypt(*req.Value)
        if err != nil {
            c.JSON(http.StatusInternalServerError, gin.H{"error": "falha ao encriptar"})
            return
        }
        cred.Value = encryptedValue
    }
    if req.Type != nil {
        cred.Type = *req.Type
    }

    h.db.Save(&cred)
    cred.Value = "***"
    c.JSON(http.StatusOK, cred)
}

func (h *CredentialHandler) Delete(c *gin.Context) {
    workspaceID := c.GetString("workspaceID")
    id := c.Param("id")

    var cred model.Credential
    // Usamos Unscoped() para conseguir encontrar a credencial MESMO QUE ela já esteja arquivada (soft-deleted)
    if err := h.db.Unscoped().Where("id = ? AND workspace_id = ?", id, workspaceID).First(&cred).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "credencial não encontrada"})
        return
    }

    // 1. Verificar se a credencial está a ser usada em algum Snapshot de Workflow
    searchPattern := fmt.Sprintf(`%%%s%%`, id)
    
    var usageCount int64
    if err := h.db.Model(&model.WorkflowVersion{}).
        Joins("JOIN workflows ON workflows.id = workflow_versions.workflow_id").
        Where("workflows.workspace_id = ? AND workflow_versions.snapshot::text ILIKE ?", workspaceID, searchPattern).
        Count(&usageCount).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao verificar utilização da credencial"})
        return
    }

    if usageCount > 0 {
        // 2. Se estiver em uso:
        // Se ainda NÃO estiver arquivada -> Arquiva agora (Soft Delete)
        if cred.DeletedAt.Time.IsZero() {
            if err := h.db.Delete(&cred).Error; err != nil {
                c.JSON(http.StatusInternalServerError, gin.H{"error": "Falha ao arquivar credencial"})
                return
            }
            c.JSON(http.StatusOK, gin.H{
                "message": fmt.Sprintf("Credencial arquivada com sucesso. Está a ser utilizada em %d versão(ões) de workflows.", usageCount),
            })
            return
        }
        
        // Se JÁ estiver arquivada e ainda estiver em uso -> Bloqueia o Hard Delete
        c.JSON(http.StatusForbidden, gin.H{
            "error": fmt.Sprintf("Não é possível eliminar permanentemente. A credencial ainda está a ser usada em %d versão(ões) de workflows.", usageCount),
        })
        return
    }

    // 3. Se NÃO estiver em uso (usageCount == 0):
    // Elimina permanentemente (Hard Delete), não importa se estava ativa ou arquivada
    if err := h.db.Unscoped().Delete(&cred).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Falha ao eliminar credencial permanentemente"})
        return
    }

    c.JSON(http.StatusOK, gin.H{"message": "credencial eliminada permanentemente"})
}

// RestoreCredential - Permite restaurar uma credencial arquivada
func (h *CredentialHandler) Restore(c *gin.Context) {
    workspaceID := c.GetString("workspaceID")
    id := c.Param("id")

    var cred model.Credential
    if err := h.db.Unscoped().Where("id = ? AND workspace_id = ?", id, workspaceID).First(&cred).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "credencial não encontrada"})
        return
    }

    cred.DeletedAt = gorm.DeletedAt{} // Limpa o deleted_at
    h.db.Unscoped().Save(&cred)

    c.JSON(http.StatusOK, gin.H{"message": "credencial restaurada com sucesso"})
}