package auth

import "strings"

// maxAvatarBytes é o tecto da imagem que aceitamos guardar. O browser já redimensiona antes de
// enviar; este limite existe porque a validação do cliente é conveniência, não é defesa — e uma
// linha da base de dados não é sítio para uma fotografia de telemóvel.
const maxAvatarBytes = 512 * 1024

// allowedAvatarMime são os formatos que os browsers todos mostram e que os decodificadores do
// servidor entendem. SVG fica de fora de propósito: é um documento com scripts lá dentro, e servir
// um SVG carregado por um utilizador é XSS armazenado.
var allowedAvatarMime = map[string]bool{
	"image/jpeg": true,
	"image/png":  true,
	"image/webp": true,
}

func allowedAvatarMimeType(mimeType string) bool {
	return allowedAvatarMime[strings.ToLower(strings.TrimSpace(mimeType))]
}
