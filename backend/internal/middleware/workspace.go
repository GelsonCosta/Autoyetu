package middleware

import (
	"net/http"

	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// workspaceExists diz se o identificador corresponde a um workspace real.
func workspaceExists(db *gorm.DB, workspaceID string) bool {
	if workspaceID == "system" {
		// Valor reservado que a aplicação usa sem existir na tabela.
		return true
	}
	var count int64
	return db.Model(&model.Workspace{}).Where("id = ?", workspaceID).Count(&count).Error == nil && count > 0
}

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
			// Um admin de plataforma pode escolher qualquer workspace — é esse o papel dele. O que
			// não pode é o servidor escolher por ele: havia aqui um `db.First(&ws)` que, sem
			// workspace indicado, pegava no primeiro que aparecesse na tabela. Isso não é um
			// workspace, é um sorteio: respondia com dados de um espaço que ninguém pediu, e quem
			// lesse a resposta não tinha como saber que era o espaço errado.
			if workspaceID == "" {
				var ws model.Workspace
				if err := db.Where("owner_id = ? AND type = ?", userID, "personal").First(&ws).Error; err == nil {
					workspaceID = ws.ID
				} else if err := db.Where("owner_id = ?", userID).First(&ws).Error; err == nil {
					workspaceID = ws.ID
				} else {
					c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
						"error": "Indique o workspace: este administrador não tem nenhum próprio para assumir por omissão",
					})
					return
				}
			} else if !workspaceExists(db, workspaceID) {
				// Um identificador escrito mal passava a direito e o pedido seguia para um espaço
				// inexistente, com resultados vazios ou estranhos em vez de um erro claro.
				c.AbortWithStatusJSON(http.StatusNotFound, gin.H{"error": "Workspace não encontrado"})
				return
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
