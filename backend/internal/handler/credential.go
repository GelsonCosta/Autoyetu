package handler

import (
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
    if err := h.db.Where("id = ? AND workspace_id = ?", id, workspaceID).First(&cred).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "credencial não encontrada"})
        return
    }

    // Apenas o criador ou um admin do workspace pode ver o valor desencriptado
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

    var creds []model.Credential
    h.db.Where("workspace_id = ?", workspaceID).Order("created_at DESC").Find(&creds)

    for i := range creds {
        creds[i].Value = "***"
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

    // Apenas o criador ou admin pode atualizar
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
    userID := c.GetUint("userID")
    workspaceID := c.GetString("workspaceID")
    id := c.Param("id")

    var cred model.Credential
    if err := h.db.Where("id = ? AND workspace_id = ?", id, workspaceID).First(&cred).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "credencial não encontrada"})
        return
    }

    // Apenas o criador ou admin pode apagar
    if cred.CreatedByUserID != userID && c.GetString("workspaceRole") != "admin" {
        c.JSON(http.StatusForbidden, gin.H{"error": "Sem permissão para eliminar esta credencial"})
        return
    }

    h.db.Delete(&cred)
    c.JSON(http.StatusOK, gin.H{"message": "credencial eliminada"})
}