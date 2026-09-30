package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

// Valores de exemplo que vivem no repositório: o fallback no código e os que o .env.example traz.
//
// São públicos: qualquer pessoa que leia o repositório conhece-os. Servem para desenvolvimento,
// onde não há nada a proteger. Em produção tornam os tokens de sessão forjáveis e as credenciais
// guardadas decifráveis — e, por serem só o *fallback*, a falha é silenciosa: o serviço arranca na
// mesma e nada denuncia o problema até alguém explorar.
const (
	InsecureDefaultJWTSecret     = "minha_chave_secreta_muda_em_producao"
	InsecureDefaultEncryptionKey = "12345678901234567890123456789012"
)

// publiclyKnownSecrets inclui os valores do .env.example, que não coincidem com os do código.
// Copiar o .env.example para .env é o passo normal de setup, por isso o resultado dessa cópia
// também não pode passar por segredo a sério — seria a mesma chave pública com outra grafia.
var publiclyKnownSecrets = map[string]struct{}{
	InsecureDefaultJWTSecret:                   {},
	InsecureDefaultEncryptionKey:               {},
	"super_secret_key_change_me_in_production": {}, // JWT_SECRET do .env.example
	"change_me_in_production":                  {},
}

// isPubliclyKnownSecret diz se o valor é um dos que estão escritos no repositório.
func isPubliclyKnownSecret(value string) bool {
	if value == "" {
		return true
	}
	_, known := publiclyKnownSecrets[value]
	return known
}

// minSecretLength é o mínimo exigido a um segredo próprio. Abaixo disto a entropia é baixa demais
// para resistir a um ataque offline sobre um JWT capturado.
const minSecretLength = 32

type Config struct {
	// AppEnv identifica o ambiente: "development" para desenvolvimento local, qualquer outra
	// coisa é tratada como produção (ver IsProduction).
	AppEnv string

	Port          string
	DatabaseURL   string
	RedisURL      string
	JWTSecret     string
	EncryptionKey string

	// CORSAllowedOrigins são as origens autorizadas a chamar a API a partir de um browser. Sem
	// isto, qualquer site pode fazer pedidos autenticados em nome de quem esteja ligado.
	CORSAllowedOrigins []string

	// AppPublicURL é a base dos links que saem por email (verificação de conta). Tem de ser o
	// endereço que o destinatário consegue abrir — não o interno.
	AppPublicURL string

	// AllowPublicRegistration expõe POST /auth/register a quem não está autenticado.
	//
	// Verdadeiro serve o modo público, onde qualquer pessoa cria a sua conta. Numa instalação
	// autohospedada por uma organização põe-se a falso: as contas passam a ser criadas por um
	// administrador, e uma porta de registo aberta seria só uma forma de entrar sem convite.
	AllowPublicRegistration bool

	// RequireEmailVerification exige que a conta tenha o email confirmado para entrar no painel.
	//
	// Numa instalação pública é o que trava contas criadas com endereços que não são de ninguém.
	// Autohospedada, com as contas a serem criadas por um administrador, não protege nada — e faz
	// o acesso depender da entrega de email, o que tranca toda a gente fora se o SMTP não estiver
	// configurado.
	RequireEmailVerification bool

	// SMTP — envio dos emails da plataforma. O serviço arranca sem isto configurado; é o registo
	// que falha, com uma mensagem que diz o que falta, em vez de um 500 opaco.
	SMTPHost     string
	SMTPPort     int
	SMTPUser     string
	SMTPPassword string
	SMTPFrom     string
	SMTPFromName string
	SMTPTLS      bool

	// Google OAuth — para o "Entrar com Google". Sem client id nem secret o botão não é oferecido.
	GoogleClientID     string
	GoogleClientSecret string
	GoogleRedirectURL  string

	// Configurações do Banco de Dados
	DBMaxOpenConns       int
	DBMaxIdleConns       int
	DBConnMaxLifetimeHrs int

	// Configurações de Concorrência
	WorkerPoolSize  int // Workers externos consumindo a fila Redis
	SandboxPoolSize int // VMs QuickJS para o Node CODE

	MaxNodeRunsLogged      int
	MaxNodeOutputsRetained int

	RedisPoolSize int
	DBPrepareStmt bool
}

// devDefaultOrigins são os endereços do SPA em desenvolvimento local (Vite e o redirect do /app).
// Têm de ser listados um a um: "localhost" e "127.0.0.1" são origens diferentes para o browser.
var devDefaultOrigins = []string{
	"http://localhost:3000",
	"http://127.0.0.1:3000",
	"http://localhost:5173",
	"http://127.0.0.1:5173",
}

func Load() *Config {
	_ = godotenv.Load(".env")
	_ = godotenv.Load("../.env")

	return &Config{
		AppEnv:        getEnv("APP_ENV", "production"),
		Port:          getEnv("PORT", "8080"),
		DatabaseURL:   getEnv("DATABASE_URL", "postgres://user:password@localhost:5433/autoyetu?sslmode=disable"),
		RedisURL:      getEnv("REDIS_URL", "localhost:6379"),
		JWTSecret:     getEnv("JWT_SECRET", InsecureDefaultJWTSecret),
		EncryptionKey: getEnv("ENCRYPTION_KEY", InsecureDefaultEncryptionKey),

		CORSAllowedOrigins: getEnvList("CORS_ALLOWED_ORIGINS", devDefaultOrigins),

		AppPublicURL: strings.TrimRight(getEnv("APP_PUBLIC_URL", "http://localhost:3000/app"), "/"),

		// Interruptores do modo de instalação. Um "modo autohospedado" seria mais cómodo de
		// escrever e pior de manter: acumularia comportamentos e acabaria a fazer coisas que
		// ninguém pediu. Dois booleanos dizem exactamente o que fazem.
		AllowPublicRegistration:  getEnvBool("ALLOW_PUBLIC_REGISTRATION", true),
		RequireEmailVerification: getEnvBool("REQUIRE_EMAIL_VERIFICATION", true),

		SMTPHost:     getEnv("SMTP_HOST", ""),
		SMTPPort:     getEnvInt("SMTP_PORT", 587),
		SMTPUser:     getEnv("SMTP_USER", ""),
		SMTPPassword: getEnv("SMTP_PASSWORD", ""),
		SMTPFrom:     getEnv("SMTP_FROM", ""),
		SMTPFromName: getEnv("SMTP_FROM_NAME", "Autoyetu"),
		// 465 é TLS desde o primeiro byte; 587 e 25 começam em claro e sobem com STARTTLS. São
		// coisas diferentes e o cliente decide por este campo, não pela porta.
		SMTPTLS: getEnvBool("SMTP_TLS", false),

		GoogleClientID:     getEnv("GOOGLE_CLIENT_ID", ""),
		GoogleClientSecret: getEnv("GOOGLE_CLIENT_SECRET", ""),
		GoogleRedirectURL:  getEnv("GOOGLE_REDIRECT_URL", ""),

		DBMaxOpenConns:       getEnvInt("DB_MAX_OPEN_CONNS", 50),
		DBMaxIdleConns:       getEnvInt("DB_MAX_IDLE_CONNS", 25),
		DBConnMaxLifetimeHrs: getEnvInt("DB_CONN_MAX_LIFETIME_HRS", 1),

		WorkerPoolSize:  getEnvInt("WORKER_POOL_SIZE", 10),
		SandboxPoolSize: getEnvInt("SANDBOX_POOL_SIZE", 8),

		MaxNodeRunsLogged:      getEnvInt("MAX_NODE_RUNS_LOGGED", 500),
		MaxNodeOutputsRetained: getEnvInt("ENGINE_MAX_NODE_OUTPUTS_RETAINED", 50),

		RedisPoolSize: getEnvInt("REDIS_POOL_SIZE", 25),
		DBPrepareStmt: getEnvBool("DB_PREPARE_STMT", false),
	}
}

// IsProduction diz se a configuração vai servir tráfego real.
//
// Um APP_ENV ausente ou desconhecido conta como produção: na dúvida, o serviço é tratado com o
// rigor de produção em vez de herdar a tolerância de desenvolvimento. O erro possível é arrancar
// exigente demais num ambiente de teste — o contrário é servir produção com segredos públicos.
func (c *Config) IsProduction() bool {
	switch strings.ToLower(strings.TrimSpace(c.AppEnv)) {
	case "development", "dev", "test", "local":
		return false
	default:
		return true
	}
}

// Validate recusa configurações que deixariam o serviço inseguro.
//
// Corre no arranque, de propósito: o problema tem de aparecer na hora do deploy, e não meses
// depois, quando alguém forjar um token. Um serviço que não arranca é incomodativo; um serviço que
// arranca com a chave de assinatura pública é uma porta aberta que ninguém vê.
func (c *Config) Validate() error {
	if !c.IsProduction() {
		return nil
	}
	var problems []string

	switch {
	case c.JWTSecret == "":
		problems = append(problems, "JWT_SECRET não está definido")
	case isPubliclyKnownSecret(c.JWTSecret):
		problems = append(problems, "JWT_SECRET é um valor de exemplo do repositório — qualquer pessoa forja um token de administrador e entra na API toda")
	case len(c.JWTSecret) < minSecretLength:
		problems = append(problems, fmt.Sprintf("JWT_SECRET tem %d caracteres — o mínimo é %d", len(c.JWTSecret), minSecretLength))
	}

	switch {
	case c.EncryptionKey == "":
		problems = append(problems, "ENCRYPTION_KEY não está definido")
	case isPubliclyKnownSecret(c.EncryptionKey):
		problems = append(problems, "ENCRYPTION_KEY é um valor de exemplo do repositório — todas as credenciais guardadas são decifráveis por quem leia o código")
	case len(c.EncryptionKey) < minSecretLength:
		problems = append(problems, fmt.Sprintf("ENCRYPTION_KEY tem %d caracteres — o mínimo é %d", len(c.EncryptionKey), minSecretLength))
	}

	if len(problems) == 0 {
		return nil
	}

	return fmt.Errorf(
		"configuração insegura para APP_ENV=%q, o serviço recusa arrancar:\n  - %s\n\n"+
			"Defina valores próprios no ambiente (o .env.example lista as chaves). Para gerar um:\n"+
			"  openssl rand -base64 48\n\n"+
			"Nota: sem APP_ENV definido o serviço assume produção. Para desenvolvimento local,\n"+
			"defina APP_ENV=development (é o que o .env.example traz).",
		c.AppEnv, strings.Join(problems, "\n  - "),
	)
}

// Warnings devolve combinações que são provavelmente um erro, mas que não justificam recusar o
// arranque: o serviço funciona, só vai dar um resultado que ninguém quer. Recusar por estas
// travaria quem as corre de propósito em desenvolvimento.
func (c *Config) Warnings() []string {
	var warnings []string
	mailReady := c.MailConfigured()

	if !mailReady && c.AllowPublicRegistration {
		warnings = append(warnings,
			"ALLOW_PUBLIC_REGISTRATION está ligado e não há SMTP configurado: quem se registar fica com uma conta que não consegue confirmar, e presa no ecrã de espera")
	}
	if !mailReady && c.RequireEmailVerification {
		warnings = append(warnings,
			"REQUIRE_EMAIL_VERIFICATION está ligado e não há SMTP configurado: ninguém consegue confirmar o email, e o painel fica fechado a toda a gente — incluindo administradores")
	}
	if !c.AllowPublicRegistration && c.RequireEmailVerification {
		warnings = append(warnings,
			"o registo público está desligado mas a confirmação de email continua exigida: as contas criadas por um administrador continuam a depender de um email que pode não sair. Se é uma instalação autohospedada, ponha REQUIRE_EMAIL_VERIFICATION=false")
	}

	return warnings
}

// MailConfigured diz se há servidor e remetente suficientes para tentar enviar.
//
// Exige os dois: um servidor sem remetente é meia configuração, e é melhor tratá-la como ausente
// do que falhar só na altura do envio.
func (c *Config) MailConfigured() bool {
	return strings.TrimSpace(c.SMTPHost) != "" && strings.TrimSpace(c.SMTPFrom) != ""
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}

// getEnvList lê uma lista separada por vírgulas. Uma variável definida mas vazia é tratada como
// "sem origens" e não como "usar o default": quem a define vazia quer fechar o CORS, e cair para
// os endereços de desenvolvimento seria o oposto disso.
func getEnvList(key string, fallback []string) []string {
	raw, present := os.LookupEnv(key)
	if !present {
		return fallback
	}

	items := make([]string, 0, 4)
	for _, part := range strings.Split(raw, ",") {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			items = append(items, trimmed)
		}
	}
	return items
}

func getEnvBool(key string, fallback bool) bool {
	if val := os.Getenv(key); val != "" {
		return val == "true" || val == "1"
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if val := os.Getenv(key); val != "" {
		if i, err := strconv.Atoi(val); err == nil {
			return i
		}
	}
	return fallback
}
