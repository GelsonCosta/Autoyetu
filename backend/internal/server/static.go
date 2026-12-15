package server

import (
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
)

// registarClienteWeb serve a aplicação de página única a partir de uma pasta.
//
// Porque é que o serviço serve o cliente, e não um proxy inverso:
//
// A instalação alvo é uma máquina de PME, gerida por quem não tem perfil de
// operação. Cada componente a mais é um componente que alguém tem de instalar,
// configurar, vigiar e actualizar. Servir o cliente a partir do próprio serviço
// elimina um desses componentes e mantém a origem única, que é o que permite
// que a sessão viaje num cookie inacessível a código do cliente.
//
// Um proxy inverso continua a fazer sentido quando for preciso terminar TLS
// vindo da Internet, e a documentação de instalação di-lo. Mas deixa de ser
// obrigatório para a plataforma funcionar.
//
// Devolve false quando a pasta não existe ou não tem index.html, e nesse caso o
// chamador mantém o comportamento de desenvolvimento.
func registarClienteWeb(r *gin.Engine, dir string) bool {
	if strings.TrimSpace(dir) == "" {
		return false
	}

	index := filepath.Join(dir, "index.html")
	if _, err := os.Stat(index); err != nil {
		log.Printf("Cliente web: %s não tem index.html (%v). O serviço não o vai servir.", dir, err)
		return false
	}

	fs := http.Dir(dir)
	ficheiros := http.FileServer(fs)

	// Sem a barra final, os caminhos relativos dos recursos resolver-se-iam
	// contra a raiz e não contra /app/.
	r.GET("/app", func(c *gin.Context) {
		c.Redirect(http.StatusMovedPermanently, "/app/")
	})

	r.GET("/app/*caminho", func(c *gin.Context) {
		pedido := c.Param("caminho")

		// Os nomes dos recursos compilados incluem um resumo do conteúdo, pelo
		// que podem ser guardados indefinidamente. O index.html não: é ele que
		// aponta para os recursos novos, e guardá-lo deixaria o utilizador preso
		// numa versão antiga depois de uma actualização.
		if strings.HasPrefix(pedido, "/assets/") {
			c.Header("Cache-Control", "public, max-age=31536000, immutable")
		} else {
			c.Header("Cache-Control", "no-cache")
		}

		if ficheiroExiste(fs, pedido) {
			c.Request.URL.Path = pedido
			ficheiros.ServeHTTP(c.Writer, c.Request)
			return
		}

		// Encaminhamento do lado do cliente: qualquer caminho sob /app que não
		// corresponda a um ficheiro é uma rota da aplicação, e o que o browser
		// tem de receber é o index.html, que depois a resolve.
		c.Header("Content-Type", "text/html; charset=utf-8")
		c.File(index)
	})

	log.Printf("Cliente web servido a partir de %s, em /app", dir)
	return true
}

// encontrarEstiloSPA devolve o caminho público (/app/assets/...) da folha de
// estilos principal compilada em dir, ou string vazia se dir não estiver
// configurado ou não tiver ficheiros CSS compilados.
func encontrarEstiloSPA(dir string) string {
	if strings.TrimSpace(dir) == "" {
		return ""
	}
	matches, err := filepath.Glob(filepath.Join(dir, "assets", "index-*.css"))
	if err == nil && len(matches) > 0 {
		return "/app/assets/" + filepath.Base(matches[0])
	}
	matches, err = filepath.Glob(filepath.Join(dir, "assets", "*.css"))
	if err == nil && len(matches) > 0 {
		return "/app/assets/" + filepath.Base(matches[0])
	}
	return ""
}

// ficheiroExiste diz se o caminho corresponde a um ficheiro regular dentro da
// pasta servida. O http.Dir já recusa caminhos que saiam da raiz, pelo que uma
// tentativa de travessia cai no index.html em vez de servir algo de fora.
func ficheiroExiste(fs http.Dir, caminho string) bool {
	f, err := fs.Open(caminho)
	if err != nil {
		return false
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		return false
	}
	return !info.IsDir()
}
