package executors

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"testing"

	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
)

// runNode executa um executor de crypto e devolve o mapa guardado sob varName.
func runNode(t *testing.T, exec func(context.Context, orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error), varName string, data map[string]any, ctx orchestrator.WorkflowContext) map[string]any {
	t.Helper()
	if ctx == nil {
		ctx = orchestrator.WorkflowContext{}
	}
	out, err := exec(context.Background(), orchestrator.ExecutorParams{
		NodeID:  "crypto-1",
		Context: ctx,
		Data:    data,
	})
	if err != nil {
		t.Fatalf("executor devolveu erro: %v", err)
	}
	raw, ok := out[varName]
	if !ok {
		t.Fatalf("chave %q ausente do output; chaves: %v", varName, keysOf(out))
	}
	result, ok := raw.(map[string]any)
	if !ok {
		t.Fatalf("%q devia ser um mapa, veio %T", varName, raw)
	}
	return result
}

// runNodeErr executa um executor que deve falhar sem contexto de entrada.
func runNodeErr(t *testing.T, exec func(context.Context, orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error), data map[string]any) {
	t.Helper()
	runNodeErrCtx(t, exec, data, nil)
}

// runNodeErrCtx executa um executor que deve falhar contra um contexto.
func runNodeErrCtx(t *testing.T, exec func(context.Context, orchestrator.ExecutorParams) (orchestrator.WorkflowContext, error), data map[string]any, ctx orchestrator.WorkflowContext) {
	t.Helper()
	if ctx == nil {
		ctx = orchestrator.WorkflowContext{}
	}
	_, err := exec(context.Background(), orchestrator.ExecutorParams{
		NodeID:  "node-1",
		Context: ctx,
		Data:    data,
	})
	if err == nil {
		t.Fatal("esperava um erro, não veio nenhum")
	}
}

// gerarParRSA produz uma chave RSA em PEM, no formato que a AGT exige para a
// assinatura das faturas (RS256 sobre chave privada PKCS#1).
func gerarParRSA(t *testing.T) (privPEM, pubPEM string) {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("falha ao gerar a chave RSA: %v", err)
	}

	privPEM = string(pem.EncodeToMemory(&pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: x509.MarshalPKCS1PrivateKey(key),
	}))

	pubDER, err := x509.MarshalPKIXPublicKey(&key.PublicKey)
	if err != nil {
		t.Fatalf("falha ao serializar a chave pública: %v", err)
	}
	pubPEM = string(pem.EncodeToMemory(&pem.Block{
		Type:  "PUBLIC KEY",
		Bytes: pubDER,
	}))
	return privPEM, pubPEM
}

// ─── CRYPTO_HASH ──────────────────────────────────────────────────────────────

// Vetor conhecido: garante que não trocámos hex por base64 nem o algoritmo por engano.
func TestCryptoHashKnownVectors(t *testing.T) {
	const sha256ABC = "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"

	hexOut := runNode(t, CryptoHashExecutor, "hash", map[string]any{
		"algorithm": "sha256",
		"value":     "abc",
		"encoding":  "hex",
	}, nil)
	if hexOut["hash"] != sha256ABC {
		t.Errorf("SHA-256 hex errado:\n  esperado %s\n  obtido   %v", sha256ABC, hexOut["hash"])
	}

	b64Out := runNode(t, CryptoHashExecutor, "hash", map[string]any{
		"algorithm": "sha256",
		"value":     "abc",
		"encoding":  "base64",
	}, nil)
	if b64Out["hash"] != "ungWv48Bz+pBQUDeXa4iI7ADYaOWF3qctBD/YfIAFa0=" {
		t.Errorf("SHA-256 base64 errado: %v", b64Out["hash"])
	}
}

func TestCryptoHashRendersTemplate(t *testing.T) {
	ctx := orchestrator.WorkflowContext{"json": map[string]any{"documentNumber": "abc"}}
	out := runNode(t, CryptoHashExecutor, "hash", map[string]any{
		"algorithm": "sha256",
		"value":     "{{ $json.documentNumber }}",
	}, ctx)

	if out["hash"] != "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad" {
		t.Errorf("o template não foi resolvido antes do hash: %v", out["hash"])
	}
}

func TestCryptoHashRejectsUnknownAlgorithm(t *testing.T) {
	runNodeErr(t, CryptoHashExecutor, map[string]any{
		"algorithm": "crc32",
		"value":     "abc",
	})
}

func TestCryptoHashRequiresValue(t *testing.T) {
	runNodeErr(t, CryptoHashExecutor, map[string]any{"algorithm": "sha256"})
}

// ─── CRYPTO_HMAC ──────────────────────────────────────────────────────────────

// Caso de uso real: a e-Kwanza assina o corpo do webhook com HMAC-SHA256 e envia
// o resultado no header x-signature. Este é o caminho que valida esse pedido.
func TestCryptoHMACVerifiesMatchingSignature(t *testing.T) {
	signed := runNode(t, CryptoHMACExecutor, "hmac", map[string]any{
		"algorithm": "sha256",
		"secret":    "segredo-partilhado",
		"value":     `{"id":"tx-1","status":"PAID"}`,
		"encoding":  "hex",
	}, nil)

	verified := runNode(t, CryptoHMACExecutor, "hmac", map[string]any{
		"algorithm":         "sha256",
		"secret":            "segredo-partilhado",
		"value":             `{"id":"tx-1","status":"PAID"}`,
		"encoding":          "hex",
		"expectedSignature": signed["signature"],
	}, nil)

	if verified["valid"] != true {
		t.Errorf("assinatura correta rejeitada: %v (motivo: %v)", verified["valid"], verified["reason"])
	}
}

func TestCryptoHMACRejectsTamperedPayloadAndSignature(t *testing.T) {
	original := runNode(t, CryptoHMACExecutor, "hmac", map[string]any{
		"secret":   "segredo-partilhado",
		"value":    `{"amount":100}`,
		"encoding": "hex",
	}, nil)

	// Corpo alterado, assinatura original: o ataque que a verificação existe para travar.
	payloadTampered := runNode(t, CryptoHMACExecutor, "hmac", map[string]any{
		"secret":            "segredo-partilhado",
		"value":             `{"amount":999}`,
		"encoding":          "hex",
		"expectedSignature": original["signature"],
	}, nil)
	if payloadTampered["valid"] != false {
		t.Error("um corpo alterado foi aceite como válido")
	}

	// Assinatura com o mesmo comprimento mas um bit trocado.
	badSig := original["signature"].(string)
	badSig = badSig[:len(badSig)-1] + "0"
	if badSig == original["signature"] {
		badSig = original["signature"].(string)[:len(badSig)-1] + "1"
	}
	forged := runNode(t, CryptoHMACExecutor, "hmac", map[string]any{
		"secret":            "segredo-partilhado",
		"value":             `{"amount":100}`,
		"encoding":          "hex",
		"expectedSignature": badSig,
	}, nil)
	if forged["valid"] != false {
		t.Error("uma assinatura forjada foi aceite como válida")
	}
}

func TestCryptoHMACRejectsSecretMismatch(t *testing.T) {
	signed := runNode(t, CryptoHMACExecutor, "hmac", map[string]any{
		"secret":   "segredo-certo",
		"value":    "corpo",
		"encoding": "hex",
	}, nil)

	verified := runNode(t, CryptoHMACExecutor, "hmac", map[string]any{
		"secret":            "segredo-errado",
		"value":             "corpo",
		"encoding":          "hex",
		"expectedSignature": signed["signature"],
	}, nil)
	if verified["valid"] != false {
		t.Error("um secret diferente foi aceite como válido")
	}
}

// A assinatura recebida pode não estar na codificação configurada. Isso é uma
// assinatura inválida, não um erro de configuração — o workflow tem de continuar
// e ramificar em valid=false.
func TestCryptoHMACMalformedSignatureIsInvalidNotError(t *testing.T) {
	out := runNode(t, CryptoHMACExecutor, "hmac", map[string]any{
		"secret":            "segredo",
		"value":             "corpo",
		"encoding":          "hex",
		"expectedSignature": "isto-não-é-hexadecimal",
	}, nil)

	if out["valid"] != false {
		t.Error("uma assinatura malformada devia ser inválida")
	}
	if out["reason"] == nil {
		t.Error("esperava um motivo a explicar porque a assinatura foi rejeitada")
	}
}

// Sem assinatura esperada o nó só assina; não deve inventar um veredicto.
func TestCryptoHMACWithoutExpectedSignatureOmitsVerdict(t *testing.T) {
	out := runNode(t, CryptoHMACExecutor, "hmac", map[string]any{
		"secret": "segredo",
		"value":  "corpo",
	}, nil)

	if _, exists := out["valid"]; exists {
		t.Error("'valid' não devia existir quando não há assinatura a comparar")
	}
	if out["signature"] == "" {
		t.Error("esperava uma assinatura calculada")
	}
}

// ─── CRYPTO_JWT ───────────────────────────────────────────────────────────────

func TestCryptoJWTHS256RoundTrip(t *testing.T) {
	signed := runNode(t, CryptoJWTSignExecutor, "jwt", map[string]any{
		"algorithm": "HS256",
		"secret":    "segredo-de-assinatura",
		"claims":    `{"iss":"autoyetu","sub":"123456789LA041"}`,
	}, nil)

	verified := runNode(t, CryptoJWTVerifyExecutor, "jwt", map[string]any{
		"algorithm": "HS256",
		"secret":    "segredo-de-assinatura",
		"token":     signed["token"],
	}, nil)

	if verified["valid"] != true {
		t.Fatalf("token válido rejeitado: %v", verified["reason"])
	}
	claims, ok := verified["claims"].(map[string]any)
	if !ok {
		t.Fatalf("esperava claims no resultado, veio %T", verified["claims"])
	}
	if claims["sub"] != "123456789LA041" {
		t.Errorf("claim 'sub' perdido: %v", claims["sub"])
	}
	if _, exists := claims["iat"]; !exists {
		t.Error("esperava o claim 'iat' preenchido automaticamente")
	}
}

func TestCryptoJWTExpiresInSetsExp(t *testing.T) {
	signed := runNode(t, CryptoJWTSignExecutor, "jwt", map[string]any{
		"algorithm": "HS256",
		"secret":    "segredo",
		"claims":    `{"sub":"a"}`,
		"expiresIn": float64(3600),
	}, nil)

	if signed["expiresAt"] == nil {
		t.Fatal("esperava 'expiresAt' no resultado")
	}

	verified := runNode(t, CryptoJWTVerifyExecutor, "jwt", map[string]any{
		"algorithm": "HS256",
		"secret":    "segredo",
		"token":     signed["token"],
	}, nil)
	if verified["valid"] != true {
		t.Fatalf("token com expiração devia ser válido: %v", verified["reason"])
	}
	claims := verified["claims"].(map[string]any)
	if claims["exp"] == nil {
		t.Error("esperava o claim 'exp' no token")
	}
}

func TestCryptoJWTVerifyWrongSecretIsInvalidNotError(t *testing.T) {
	signed := runNode(t, CryptoJWTSignExecutor, "jwt", map[string]any{
		"algorithm": "HS256",
		"secret":    "segredo-certo",
		"claims":    `{"sub":"a"}`,
	}, nil)

	verified := runNode(t, CryptoJWTVerifyExecutor, "jwt", map[string]any{
		"algorithm": "HS256",
		"secret":    "segredo-errado",
		"token":     signed["token"],
	}, nil)

	if verified["valid"] != false {
		t.Error("um token assinado com outro secret foi aceite")
	}
	if verified["reason"] == nil {
		t.Error("esperava um motivo para a rejeição")
	}
}

// Ataque de confusão de algoritmo: um token HS256 apresentado a um verificador
// configurado para RS256 tem de ser rejeitado, mesmo que a chave pública fosse
// aceitável como secret HMAC — foi assim que a vulnerabilidade clássica do JWT
// explorava bibliotecas que confiavam no 'alg' do próprio token.
func TestCryptoJWTVerifyRejectsAlgorithmConfusion(t *testing.T) {
	_, pubPEM := gerarParRSA(t)

	hsToken := runNode(t, CryptoJWTSignExecutor, "jwt", map[string]any{
		"algorithm": "HS256",
		"secret":    "chave-forjada",
		"claims":    `{"sub":"atacante"}`,
	}, nil)

	verified := runNode(t, CryptoJWTVerifyExecutor, "jwt", map[string]any{
		"algorithm": "RS256",
		"publicKey": pubPEM,
		"token":     hsToken["token"],
	}, nil)

	if verified["valid"] != false {
		t.Error("token HS256 foi aceite por um verificador RS256")
	}
}

// O caminho da AGT: assinatura RS256 com chave privada e verificação com a pública.
func TestCryptoJWTRS256RoundTrip(t *testing.T) {
	privPEM, pubPEM := gerarParRSA(t)

	signed := runNode(t, CryptoJWTSignExecutor, "jwt", map[string]any{
		"algorithm":  "RS256",
		"privateKey": privPEM,
		"claims":     `{"iss":"software-certificado","nif":"5000000000"}`,
	}, nil)

	verified := runNode(t, CryptoJWTVerifyExecutor, "jwt", map[string]any{
		"algorithm": "RS256",
		"publicKey": pubPEM,
		"token":     signed["token"],
	}, nil)

	if verified["valid"] != true {
		t.Fatalf("token RS256 válido rejeitado: %v", verified["reason"])
	}
	claims := verified["claims"].(map[string]any)
	if claims["iss"] != "software-certificado" {
		t.Errorf("claim 'iss' perdido: %v", claims["iss"])
	}
}

func TestCryptoJWTSignRejectsInvalidClaimsJSON(t *testing.T) {
	runNodeErr(t, CryptoJWTSignExecutor, map[string]any{
		"algorithm": "HS256",
		"secret":    "segredo",
		"claims":    `{isto não é json}`,
	})
}

func TestCryptoJWTVerifyStripsBearerPrefix(t *testing.T) {
	signed := runNode(t, CryptoJWTSignExecutor, "jwt", map[string]any{
		"algorithm": "HS256",
		"secret":    "segredo",
		"claims":    `{"sub":"a"}`,
	}, nil)

	verified := runNode(t, CryptoJWTVerifyExecutor, "jwt", map[string]any{
		"algorithm": "HS256",
		"secret":    "segredo",
		"token":     "Bearer " + signed["token"].(string),
	}, nil)

	if verified["valid"] != true {
		t.Errorf("o prefixo 'Bearer ' devia ser removido: %v", verified["reason"])
	}
}

// A chave é configurada pelo utilizador, mas o secret vem de uma credencial — o
// valor chega como template. Este teste garante que é resolvido antes de assinar.
func TestCryptoJWTResolvesCredentialTemplate(t *testing.T) {
	ctx := orchestrator.WorkflowContext{"json": map[string]any{"jwtSecret": "segredo-da-credencial"}}

	signed := runNode(t, CryptoJWTSignExecutor, "jwt", map[string]any{
		"algorithm": "HS256",
		"secret":    "{{ $json.jwtSecret }}",
		"claims":    `{"sub":"a"}`,
	}, ctx)

	verified := runNode(t, CryptoJWTVerifyExecutor, "jwt", map[string]any{
		"algorithm": "HS256",
		"secret":    "segredo-da-credencial",
		"token":     signed["token"],
	}, nil)

	if verified["valid"] != true {
		t.Errorf("o secret não foi resolvido a partir do contexto: %v", verified["reason"])
	}
}
