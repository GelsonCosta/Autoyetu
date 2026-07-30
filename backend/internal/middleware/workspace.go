package middleware

import (
	"net/http"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// WorkspaceResolver garante que o utilizador tem acesso ao Workspace solicitado
// e injeta o ID no contexto. Se não for enviado, usa o Personal Space.
func WorkspaceResolver(db *gorm.DB) gin.HandlerFunc {
    return func(c *gin.Context) {
        userID := c.GetUint("userID")
        workspaceID := c.GetHeader("X-Workspace-ID")

        var member model.WorkspaceMember

        // Se não veio no header, busca o Personal Space do utilizador
        if workspaceID == "" {
            var ws model.Workspace
            if err := db.Where("owner_id = ? AND type = ?", userID, "personal").First(&ws).Error; err != nil {
                c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "Nenhum workspace pessoal encontrado"})
                return
            }
            workspaceID = ws.ID
        }

        // Verifica se o utilizador tem acesso ao workspace solicitado
        if err := db.Where("workspace_id = ? AND user_id = ?", workspaceID, userID).First(&member).Error; err != nil {
            c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "Sem acesso a este workspace"})
            return
        }

        // Injeta no contexto para os handlers usarem
        c.Set("workspaceID", workspaceID)
        c.Set("workspaceRole", member.Role)
        c.Next()
    }
}