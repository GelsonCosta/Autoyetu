package executors

import (
	"context"
	"crypto/hmac"
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"hash"
	"strings"
	"time"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/maputil"
	"github.com/gelsoncosta/autoyetu/pkg/template"
	json "github.com/goccy/go-json"
	"github.com/golang-jwt/jwt/v5"
)

// cryptoHashFactory devolve a função de hash correspondente ao algoritmo.
// SHA-1 e MD5 ficam disponíveis por compatibilidade com gateways legados; a
// interface avisa que não devem ser usados em assinaturas novas.
func cryptoHashFactory(algorithm string) (func() hash.Hash, error) {
	switch strings.ToLower(strings.TrimSpace(algorithm)) {
	case "sha256", "":
		return sha256.New, nil
	case "sha512":
		return sha512.New, nil
	case "sha1":
		return sha1.New, nil
	case "md5":
		return md5.New, nil
	default:
		return nil, fmt.Errorf("algoritmo de hash não suportado: %q", algorithm)
	}
}

// encodeDigest codifica o resultado em hexadecimal ou Base64.
func encodeDigest(raw []byte, encoding string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(encoding)) {
	case "", "hex":
		return hex.EncodeToString(raw), nil
	case "base64":
		return base64.StdEncoding.EncodeToString(raw), nil
	default:
		return "", fmt.Errorf("codificação de saída não suportada: %q", encoding)
	}
}

// renderNodeString renderiza um campo do nó contra o contexto do workflow.
// Falhas de renderização não abortam: o valor original é usado tal como está,
// para que um template mal formado não derrube a execução.
func renderNodeString(data map[string]any, key string, ctx map[string]any) string {
	raw := maputil.GetString(data, key, "")
	if raw == "" {
		return ""
	}
	if rendered, err := template.Render(raw, ctx); err == nil {
		return rendered
	}
	return raw
}

// ─── CRYPTO_HASH ──────────────────────────────────────────────────────────────

func CryptoHashExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	algorithm := maputil.GetString(params.Data, "algorithm", "sha256")
	encoding := maputil.GetString(params.Data, "encoding", "hex")
	value := renderNodeString(params.Data, "value", params.Context)

	if value == "" {
		return nil, fmt.Errorf("o valor a transformar em hash é obrigatório")
	}

	factory, err := cryptoHashFactory(algorithm)
	if err != nil {
		return nil, err
	}

	h := factory()
	h.Write([]byte(value))

	digest, err := encodeDigest(h.Sum(nil), encoding)
	if err != nil {
		return nil, err
	}

	varName := maputil.GetString(params.Data, "variableName", "hash")
	if varName == "" {
		varName = "hash"
	}

	return setPathInContext(map[string]any{}, varName, map[string]any{
		"hash":      digest,
		"algorithm": strings.ToLower(algorithm),
		"encoding":  strings.ToLower(encoding),
	}), nil
}

// ─── CRYPTO_HMAC ──────────────────────────────────────────────────────────────

func CryptoHMACExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	algorithm := maputil.GetString(params.Data, "algorithm", "sha256")
	encoding := maputil.GetString(params.Data, "encoding", "hex")
	secret := renderNodeString(params.Data, "secret", params.Context)
	value := renderNodeString(params.Data, "value", params.Context)
	expected := strings.TrimSpace(renderNodeString(params.Data, "expectedSignature", params.Context))

	if secret == "" {
		return nil, fmt.Errorf("o secret do HMAC é obrigatório")
	}
	if value == "" {
		return nil, fmt.Errorf("o valor a assinar é obrigatório")
	}

	factory, err := cryptoHashFactory(algorithm)
	if err != nil {
		return nil, err
	}

	mac := hmac.New(factory, []byte(secret))
	mac.Write([]byte(value))
	rawMAC := mac.Sum(nil)

	signature, err := encodeDigest(rawMAC, encoding)
	if err != nil {
		return nil, err
	}

	result := map[string]any{
		"signature": signature,
		"algorithm": strings.ToLower(algorithm),
		"encoding":  strings.ToLower(encoding),
	}

	// A verificação só acontece quando o utilizador fornece a assinatura esperada.
	// hmac.Equal é tempo-constante: comparar com == vazaria informação sobre o
	// prefixo correto através do tempo de resposta.
	if expected != "" {
		expectedRaw, decodeErr := decodeSignature(expected, encoding)
		if decodeErr != nil {
			// A assinatura recebida não está na codificação esperada — é inválida,
			// não é um erro de configuração.
			result["valid"] = false
			result["reason"] = decodeErr.Error()
		} else {
			result["valid"] = hmac.Equal(rawMAC, expectedRaw)
		}
	}

	varName := maputil.GetString(params.Data, "variableName", "hmac")
	if varName == "" {
		varName = "hmac"
	}

	return setPathInContext(map[string]any{}, varName, result), nil
}

// decodeSignature converte a assinatura recebida de volta para bytes, para que
// a comparação seja feita sobre o mesmo material que foi assinado.
func decodeSignature(signature, encoding string) ([]byte, error) {
	switch strings.ToLower(strings.TrimSpace(encoding)) {
	case "", "hex":
		raw, err := hex.DecodeString(signature)
		if err != nil {
			return nil, fmt.Errorf("assinatura recebida não é hexadecimal válido")
		}
		return raw, nil
	case "base64":
		raw, err := base64.StdEncoding.DecodeString(signature)
		if err != nil {
			return nil, fmt.Errorf("assinatura recebida não é Base64 válido")
		}
		return raw, nil
	default:
		return nil, fmt.Errorf("codificação de saída não suportada: %q", encoding)
	}
}

// ─── CRYPTO_JWT_SIGN ──────────────────────────────────────────────────────────

func CryptoJWTSignExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	algorithm := strings.ToUpper(strings.TrimSpace(maputil.GetString(params.Data, "algorithm", "HS256")))
	claimsJSON := renderNodeString(params.Data, "claims", params.Context)

	method := jwt.GetSigningMethod(algorithm)
	if method == nil {
		return nil, fmt.Errorf("algoritmo de assinatura não suportado: %q", algorithm)
	}

	claims := jwt.MapClaims{}
	if strings.TrimSpace(claimsJSON) != "" {
		if err := json.Unmarshal([]byte(claimsJSON), &claims); err != nil {
			return nil, fmt.Errorf("os claims não são um JSON válido: %w", err)
		}
	}

	now := time.Now()
	if _, exists := claims["iat"]; !exists {
		claims["iat"] = now.Unix()
	}

	expiresIn := int(maputil.GetInt(params.Data, "expiresIn", 0))
	var expiresAt int64
	if expiresIn > 0 {
		expiresAt = now.Add(time.Duration(expiresIn) * time.Second).Unix()
		claims["exp"] = expiresAt
	}

	key, err := resolveSigningKey(algorithm, params)
	if err != nil {
		return nil, err
	}

	signed, err := jwt.NewWithClaims(method, claims).SignedString(key)
	if err != nil {
		return nil, fmt.Errorf("falha ao assinar o JWT: %w", err)
	}

	result := map[string]any{
		"token":     signed,
		"algorithm": algorithm,
	}
	if expiresAt > 0 {
		result["expiresAt"] = expiresAt
	}

	varName := maputil.GetString(params.Data, "variableName", "jwt")
	if varName == "" {
		varName = "jwt"
	}

	return setPathInContext(map[string]any{}, varName, result), nil
}

// resolveSigningKey devolve a chave de assinatura: []byte para HS*, *rsa.PrivateKey para RS*.
func resolveSigningKey(algorithm string, params orchestrator.ExecutorParams) (any, error) {
	if strings.HasPrefix(algorithm, "HS") {
		secret := renderNodeString(params.Data, "secret", params.Context)
		if secret == "" {
			return nil, fmt.Errorf("o secret é obrigatório para o algoritmo %s", algorithm)
		}
		return []byte(secret), nil
	}

	pem := renderNodeString(params.Data, "privateKey", params.Context)
	if strings.TrimSpace(pem) == "" {
		return nil, fmt.Errorf("a chave privada RSA é obrigatória para o algoritmo %s", algorithm)
	}

	key, err := jwt.ParseRSAPrivateKeyFromPEM([]byte(pem))
	if err != nil {
		return nil, fmt.Errorf("chave privada RSA inválida: %w", err)
	}
	return key, nil
}

// ─── CRYPTO_JWT_VERIFY ────────────────────────────────────────────────────────

func CryptoJWTVerifyExecutor(ctx context.Context, params orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error) {
	algorithm := strings.ToUpper(strings.TrimSpace(maputil.GetString(params.Data, "algorithm", "HS256")))
	tokenStr := strings.TrimSpace(renderNodeString(params.Data, "token", params.Context))
	tokenStr = strings.TrimSpace(strings.TrimPrefix(tokenStr, "Bearer "))

	if tokenStr == "" {
		return nil, fmt.Errorf("o token a verificar é obrigatório")
	}

	key, err := resolveVerificationKey(algorithm, params)
	if err != nil {
		return nil, err
	}

	varName := maputil.GetString(params.Data, "variableName", "jwt")
	if varName == "" {
		varName = "jwt"
	}

	result := map[string]any{
		"valid":     false,
		"algorithm": algorithm,
	}

	// WithValidMethods fixa o algoritmo esperado. Sem isto, um token com alg=none
	// ou assinado com outro algoritmo passaria a verificação.
	parsed, err := jwt.Parse(tokenStr, func(t *jwt.Token) (any, error) {
		return key, nil
	}, jwt.WithValidMethods([]string{algorithm}))

	switch {
	case err != nil:
		// Uma assinatura inválida é um resultado de negócio, não uma falha do nó:
		// o workflow decide o que fazer com valid=false.
		result["reason"] = err.Error()
	case parsed != nil && parsed.Valid:
		result["valid"] = true
		if claims, ok := parsed.Claims.(jwt.MapClaims); ok {
			result["claims"] = map[string]any(claims)
		}
	}

	return setPathInContext(map[string]any{}, varName, result), nil
}

// resolveVerificationKey devolve a chave de verificação: []byte para HS*, *rsa.PublicKey para RS*.
func resolveVerificationKey(algorithm string, params orchestrator.ExecutorParams) (any, error) {
	if strings.HasPrefix(algorithm, "HS") {
		secret := renderNodeString(params.Data, "secret", params.Context)
		if secret == "" {
			return nil, fmt.Errorf("o secret é obrigatório para o algoritmo %s", algorithm)
		}
		return []byte(secret), nil
	}

	pem := renderNodeString(params.Data, "publicKey", params.Context)
	if strings.TrimSpace(pem) == "" {
		return nil, fmt.Errorf("a chave pública RSA é obrigatória para o algoritmo %s", algorithm)
	}

	key, err := jwt.ParseRSAPublicKeyFromPEM([]byte(pem))
	if err != nil {
		return nil, fmt.Errorf("chave pública RSA inválida: %w", err)
	}
	return key, nil
}
