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
        userRole, _ := c.Get("userRole")
        workspaceID := c.GetHeader("X-Workspace-ID")
        if workspaceID == "" {
            workspaceID = c.Query("workspace_id")
        }
        if workspaceID == "" {
            workspaceID = c.Query("workspaceId")
        }
        if workspaceID == "" {
            if cookie, err := c.Cookie("x-workspace-id"); err == nil && cookie != "" {
                workspaceID = cookie
            }
        }

        if userRole == "admin" {
            if workspaceID == "" {
                var ws model.Workspace
                if err := db.Where("owner_id = ? AND type = ?", userID, "personal").First(&ws).Error; err == nil {
                    workspaceID = ws.ID
                } else if err := db.Where("owner_id = ?", userID).First(&ws).Error; err == nil {
                    workspaceID = ws.ID
                } else if err := db.First(&ws).Error; err == nil {
                    workspaceID = ws.ID
                } else {
                    workspaceID = "system"
                }
            }
            c.Set("workspaceID", workspaceID)
            c.Set("workspaceRole", "admin")
            c.Next()
            return
        }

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