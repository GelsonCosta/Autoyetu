package folder

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// List - Retorna as pastas. Pode filtrar por parent_folder_id, raiz, ou todas (all=true) e tipo (WORKFLOW | CUSTOM_NODE)
func (h *Handler) List(c *gin.Context) {
	workspaceID := c.GetString("workspaceID")
	parentID := c.Query("parent_id")
	all := c.Query("all") == "true"
	folderType := c.Query("type")
	userRole, _ := c.Get("userRole")
	roleStr, _ := userRole.(string)

	result, err := h.service.List(workspaceID, roleStr, parentID, folderType, all)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao buscar pastas"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"folders":   result.Folders,
		"ancestors": result.Ancestors,
	})
}

// Create - Cria uma nova pasta
func (h *Handler) Create(c *gin.Context) {
	workspaceID := c.GetString("workspaceID")

	var req CreateFolderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	folder, err := h.service.Create(workspaceID, req)
	if err != nil {
		if err.Error() == "pasta pai inválida" || err.Error() == "já existe uma pasta com esse nome neste diretório" {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Falha ao criar pasta"})
		}
		return
	}

	c.JSON(http.StatusCreated, folder)
}

// Update - Atualiza o nome ou move a pasta
func (h *Handler) Update(c *gin.Context) {
	workspaceID := c.GetString("workspaceID")
	id := c.Param("id")

	var req UpdateFolderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	folder, err := h.service.Update(id, workspaceID, req)
	if err != nil {
		if err.Error() == "pasta não encontrada" {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		} else if err.Error() == "uma pasta não pode ser movida para dentro dela mesma" || err.Error() == "já existe uma pasta com esse nome no diretório de destino" {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao atualizar pasta"})
		}
		return
	}

	c.JSON(http.StatusOK, folder)
}

// Delete - Elimina a pasta (Workflows e Custom Nodes dentro voltam à raiz)
func (h *Handler) Delete(c *gin.Context) {
	workspaceID := c.GetString("workspaceID")
	id := c.Param("id")

	if err := h.service.Delete(id, workspaceID); err != nil {
		if errors.Is(err, ErrFolderNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Pasta não encontrada"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Falha ao eliminar pasta"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Pasta eliminada com sucesso"})
}
