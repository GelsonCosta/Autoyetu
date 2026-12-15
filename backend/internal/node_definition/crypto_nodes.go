package node_definition

// ─── CRYPTO / SIGNATURE NODES ─────────────────────────────────────────────────
//
// Primitivas criptográficas nativas. Existem sobretudo por dois casos de uso que
// antes obrigavam a sair para o nó Code:
//
//  1. Verificação de assinatura de webhooks — a e-Kwanza assina com HMAC-SHA256
//     no header x-signature e a Banzami no header banza-signature.
//  2. Assinatura JWS RS256 de documentos fiscais, exigida pela AGT na faturação
//     eletrónica (Decreto Executivo n.º 683/25).
//
// Os algoritmos fracos (SHA-1, MD5) estão expostos de propósito: a PayPay assina
// com SHA1withRSA e vários gateways legados ainda usam MD5 em checksums. As
// descrições avisam, para que a escolha seja consciente e não acidental.

const (
	cryptoRootCategoryID = "data_transformation"
	cryptoIntegrationID  = "crypto_ops"
	cryptoGroupID        = "crypto_actions"
)

// variableNameProperty is the shared "Variable Name" field for crypto nodes.
func variableNameProperty(def, example string) NodeProperty {
	return NodeProperty{
		DisplayName: "Variable Name",
		Name:        "variableName",
		Type:        "string",
		Default:     def,
		Placeholder: "e.g. " + def,
		Description: "Name to store the result in the context (e.g. use {{" + def + "." + example + "}} in the next node).",
	}
}

// cryptoEncodingProperty is the shared hex/base64 output encoding field.
func cryptoEncodingProperty() NodeProperty {
	return NodeProperty{
		DisplayName: "Output Encoding",
		Name:        "encoding",
		Type:        "options",
		Default:     "hex",
		Description: "Hexadecimal is the usual choice for checksums; Base64 is what most webhook signatures use.",
		Options: []OptionValue{
			{Name: "Hexadecimal", Value: "hex"},
			{Name: "Base64", Value: "base64"},
		},
	}
}

// cryptoAlgorithmOptions returns the hashing/HMAC algorithm choices.
func cryptoAlgorithmOptions() []OptionValue {
	return []OptionValue{
		{Name: "SHA-256", Value: "sha256"},
		{Name: "SHA-512", Value: "sha512"},
		{Name: "SHA-1 (legacy — only for compatibility with providers that still require it)", Value: "sha1"},
		{Name: "MD5 (legacy — insecure, do not use for new signatures)", Value: "md5"},
	}
}

// ─── CRYPTO_HASH ──────────────────────────────────────────────────────────────

var CryptoHashDescriptor = NodeDescriptor{
	Type:           "CRYPTO_HASH",
	DisplayName:    "Hash",
	Description:    "Calcula o hash criptográfico de um valor (SHA-256, SHA-512, SHA-1 ou MD5), em hexadecimal ou Base64.",
	Icon:           "hash",
	Category:       "transform",
	RootCategoryID: cryptoRootCategoryID,
	IntegrationID:  cryptoIntegrationID,
	GroupID:        cryptoGroupID,
	Tags:           []string{"crypto", "hash", "sha256", "checksum", "integridade", "assinatura"},
	Version:        1,
	Inputs:         []PortDef{{Name: "main", Type: "main"}},
	Outputs:        []PortDef{{Name: "main", Type: "main"}},
	Properties: []NodeProperty{
		{
			DisplayName: "Algorithm",
			Name:        "algorithm",
			Type:        "options",
			Default:     "sha256",
			Options:     cryptoAlgorithmOptions(),
		},
		{
			DisplayName: "Value",
			Name:        "value",
			Type:        "string",
			TypeOptions: map[string]any{"rows": 3},
			Required:    true,
			Placeholder: "e.g. {{ $json.documentNumber }}",
			Description: "Valor a transformar em hash. Aceita expressões e templates.",
		},
		cryptoEncodingProperty(),
		variableNameProperty("hash", "hash"),
	},
}

// ─── CRYPTO_HMAC ──────────────────────────────────────────────────────────────

var CryptoHMACDescriptor = NodeDescriptor{
	Type:           "CRYPTO_HMAC",
	DisplayName:    "HMAC Signature",
	Description:    "Assina um valor com HMAC, ou verifica uma assinatura recebida. A comparação com a assinatura esperada é feita em tempo constante.",
	Icon:           "shield-check",
	Category:       "transform",
	RootCategoryID: cryptoRootCategoryID,
	IntegrationID:  cryptoIntegrationID,
	GroupID:        cryptoGroupID,
	Tags:           []string{"crypto", "hmac", "assinatura", "webhook", "verificação", "signature"},
	Version:        1,
	Inputs:         []PortDef{{Name: "main", Type: "main"}},
	Outputs:        []PortDef{{Name: "main", Type: "main"}},
	Properties: []NodeProperty{
		{
			DisplayName: "Algorithm",
			Name:        "algorithm",
			Type:        "options",
			Default:     "sha256",
			Options:     cryptoAlgorithmOptions(),
		},
		{
			DisplayName: "Secret",
			Name:        "secret",
			Type:        "string",
			Required:    true,
			Placeholder: "e.g. {{ $json.webhookSecret }}",
			Description: "Chave partilhada usada para assinar. Guarde-a numa credencial, não no próprio nó.",
		},
		{
			DisplayName: "Value",
			Name:        "value",
			Type:        "string",
			TypeOptions: map[string]any{"rows": 3},
			Required:    true,
			Placeholder: "e.g. {{ $json.rawBody }}",
			Description: "Conteúdo a assinar. Normalmente o corpo cru (raw body) do pedido, não o JSON reserializado.",
		},
		cryptoEncodingProperty(),
		{
			DisplayName: "Expected Signature (optional)",
			Name:        "expectedSignature",
			Type:        "string",
			Placeholder: "e.g. {{ $json.headers[\"x-signature\"] }}",
			Description: "Se preenchido, compara a assinatura calculada com este valor e devolve 'valid'. A comparação é feita em tempo constante, para não vazar informação por temporização.",
		},
		variableNameProperty("hmac", "signature"),
	},
}

// ─── CRYPTO_JWT_SIGN ──────────────────────────────────────────────────────────

var CryptoJWTSignDescriptor = NodeDescriptor{
	Type:           "CRYPTO_JWT_SIGN",
	DisplayName:    "Sign JWT (JWS)",
	Description:    "Assina um conjunto de claims e devolve um JWT/JWS. Suporta HS256/384/512 e RS256/384/512.",
	Icon:           "file-signature",
	Category:       "transform",
	RootCategoryID: cryptoRootCategoryID,
	IntegrationID:  cryptoIntegrationID,
	GroupID:        cryptoGroupID,
	Tags:           []string{"crypto", "jwt", "jws", "rs256", "token", "agt", "faturação"},
	Version:        1,
	Inputs:         []PortDef{{Name: "main", Type: "main"}},
	Outputs:        []PortDef{{Name: "main", Type: "main"}},
	Properties: []NodeProperty{
		{
			DisplayName: "Algorithm",
			Name:        "algorithm",
			Type:        "options",
			Default:     "HS256",
			Options: []OptionValue{
				{Name: "HS256 (shared secret)", Value: "HS256"},
				{Name: "HS384 (shared secret)", Value: "HS384"},
				{Name: "HS512 (shared secret)", Value: "HS512"},
				{Name: "RS256 (RSA private key)", Value: "RS256"},
				{Name: "RS384 (RSA private key)", Value: "RS384"},
				{Name: "RS512 (RSA private key)", Value: "RS512"},
			},
		},
		{
			DisplayName:    "Secret",
			Name:           "secret",
			Type:           "string",
			Required:       true,
			Placeholder:    "e.g. {{ $json.jwtSecret }}",
			Description:    "Chave partilhada, para algoritmos HS*.",
			DisplayOptions: &DisplayRule{Show: map[string][]any{"algorithm": {"HS256", "HS384", "HS512"}}},
		},
		{
			DisplayName:    "RSA Private Key (PEM)",
			Name:           "privateKey",
			Type:           "string",
			TypeOptions:    map[string]any{"rows": 6},
			Required:       true,
			Placeholder:    "-----BEGIN PRIVATE KEY-----",
			Description:    "Chave privada RSA em PEM (PKCS#1 ou PKCS#8), para algoritmos RS*. É o formato exigido pela AGT para a assinatura das faturas.",
			DisplayOptions: &DisplayRule{Show: map[string][]any{"algorithm": {"RS256", "RS384", "RS512"}}},
		},
		{
			DisplayName: "Claims (JSON)",
			Name:        "claims",
			Type:        "json",
			TypeOptions: map[string]any{"rows": 6},
			Placeholder: "{\n  \"iss\": \"minha-empresa\",\n  \"sub\": \"{{ $json.nif }}\"\n}",
			Description: "Objeto JSON com os claims. Aceita expressões dentro dos valores. 'iat' e 'exp' são preenchidos automaticamente quando aplicável.",
		},
		{
			DisplayName: "Expires In (seconds)",
			Name:        "expiresIn",
			Type:        "number",
			Description: "Se maior que zero, adiciona automaticamente o claim 'exp' com esta validade.",
		},
		variableNameProperty("jwt", "token"),
	},
}

// ─── CRYPTO_JWT_VERIFY ────────────────────────────────────────────────────────

var CryptoJWTVerifyDescriptor = NodeDescriptor{
	Type:           "CRYPTO_JWT_VERIFY",
	DisplayName:    "Verify JWT (JWS)",
	Description:    "Verifica a assinatura de um JWT/JWS e devolve os claims. Uma assinatura inválida devolve valid: false, não um erro.",
	Icon:           "key-round",
	Category:       "transform",
	RootCategoryID: cryptoRootCategoryID,
	IntegrationID:  cryptoIntegrationID,
	GroupID:        cryptoGroupID,
	Tags:           []string{"crypto", "jwt", "jws", "verificação", "token", "validação"},
	Version:        1,
	Inputs:         []PortDef{{Name: "main", Type: "main"}},
	Outputs:        []PortDef{{Name: "main", Type: "main"}},
	Properties: []NodeProperty{
		{
			DisplayName: "Algorithm",
			Name:        "algorithm",
			Type:        "options",
			Default:     "HS256",
			Description: "O algoritmo é fixado na configuração e imposto na verificação, para impedir ataques de confusão de algoritmo.",
			Options: []OptionValue{
				{Name: "HS256 (shared secret)", Value: "HS256"},
				{Name: "HS384 (shared secret)", Value: "HS384"},
				{Name: "HS512 (shared secret)", Value: "HS512"},
				{Name: "RS256 (RSA public key)", Value: "RS256"},
				{Name: "RS384 (RSA public key)", Value: "RS384"},
				{Name: "RS512 (RSA public key)", Value: "RS512"},
			},
		},
		{
			DisplayName:    "Secret",
			Name:           "secret",
			Type:           "string",
			Required:       true,
			Placeholder:    "e.g. {{ $json.jwtSecret }}",
			Description:    "Chave partilhada, para algoritmos HS*.",
			DisplayOptions: &DisplayRule{Show: map[string][]any{"algorithm": {"HS256", "HS384", "HS512"}}},
		},
		{
			DisplayName:    "RSA Public Key (PEM)",
			Name:           "publicKey",
			Type:           "string",
			TypeOptions:    map[string]any{"rows": 6},
			Required:       true,
			Placeholder:    "-----BEGIN PUBLIC KEY-----",
			Description:    "Chave pública RSA em PEM (PKIX ou PKCS#1), para algoritmos RS*.",
			DisplayOptions: &DisplayRule{Show: map[string][]any{"algorithm": {"RS256", "RS384", "RS512"}}},
		},
		{
			DisplayName: "Token",
			Name:        "token",
			Type:        "string",
			TypeOptions: map[string]any{"rows": 3},
			Required:    true,
			Placeholder: "e.g. {{ $json.headers[\"authorization\"] }}",
			Description: "O JWT a verificar. O prefixo 'Bearer ' é removido automaticamente.",
		},
		variableNameProperty("jwt", "claims"),
	},
}
