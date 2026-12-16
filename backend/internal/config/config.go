package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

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

// InstallationMode é o que a plataforma *é*, não onde corre. São dois públicos diferentes com
// regras diferentes, e escolher o modo é escolher o conjunto de regras.
//
// Isto não substitui os booleanos abaixo — define-os. A distinção importa: um modo dá os defaults
// do caso comum numa variável só, e cada booleano continua a poder ser contrariado à mão quando a
// instalação foge ao padrão. Foi essa a objecção que tinha travado um modo único até aqui, e
// continua resolvida: os booleanos continuam a existir, continuam a ganhar, e continuam a ser
// poucos. O que o modo acrescenta é não obrigar a acertar em três de uma vez para montar a
// instalação mais comum.
type InstallationMode string

const (
	// ModeService é a instalação de serviço: qualquer pessoa cria a sua conta, confirma o email, e
	// pode entrar com o Google. É o comportamento por omissão de sempre.
	ModeService InstallationMode = "service"

	// ModeOrganizational é a instalação privada de uma organização: as contas são criadas por um
	// administrador e não há entrada pelo Google, nem para contas existentes.
	//
	// A confirmação de email também sai, e não por arrumação: as contas nascem de um administrador
	// e não de um endereço que alguém escreveu no formulário. Exigi-la faria o acesso depender da
	// entrega de um email que, sem SMTP configurado, nunca sai — trancando toda a gente fora,
	// administrador incluído.
	ModeOrganizational InstallationMode = "organizational"
)

// modeDefaults é o que cada modo impõe quando a variável respectiva não está definida.
type modeDefaults struct {
	allowPublicRegistration  bool
	requireEmailVerification bool
	allowGoogleLogin         bool
}

func (m InstallationMode) defaults() modeDefaults {
	if m == ModeOrganizational {
		return modeDefaults{
			allowPublicRegistration:  false,
			requireEmailVerification: false,
			allowGoogleLogin:         false,
		}
	}
	return modeDefaults{
		allowPublicRegistration:  true,
		requireEmailVerification: true,
		allowGoogleLogin:         true,
	}
}

// ParseInstallationMode traduz o valor do ambiente. Vazio é válido e significa "não escolhido",
// que dá o comportamento de sempre (serviço). Um valor desconhecido também cai em serviço, mas
// fica registado para a validação o denunciar — ver Config.unknownMode.
func ParseInstallationMode(raw string) InstallationMode {
	switch InstallationMode(strings.ToLower(strings.TrimSpace(raw))) {
	case ModeOrganizational:
		return ModeOrganizational
	default:
		return ModeService
	}
}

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

	// InstallationMode é o modo resolvido: INSTALLATION_MODE, ou ModeService quando não definido.
	InstallationMode InstallationMode

	// installationModeRaw é o valor tal como veio do ambiente. Existe só para a validação
	// conseguir distinguir "não definido" (válido) de "definido com um erro de escrita" (não).
	installationModeRaw string

	// AllowPublicRegistration expõe POST /auth/register a quem não está autenticado.
	//
	// Verdadeiro serve o modo de serviço, onde qualquer pessoa cria a sua conta. Numa instalação
	// organizacional é falso: as contas passam a ser criadas por um administrador, e uma porta de
	// registo aberta seria só uma forma de entrar sem convite.
	//
	// Vem do modo, salvo se ALLOW_PUBLIC_REGISTRATION o disser em contrário.
	AllowPublicRegistration bool

	// RequireEmailVerification exige que a conta tenha o email confirmado para entrar no painel.
	//
	// Numa instalação de serviço é o que trava contas criadas com endereços que não são de
	// ninguém. Organizacional, com as contas a serem criadas por um administrador, não protege
	// nada — e faz o acesso depender da entrega de email, o que tranca toda a gente fora se o
	// SMTP não estiver configurado.
	//
	// Vem do modo, salvo se REQUIRE_EMAIL_VERIFICATION o disser em contrário.
	RequireEmailVerification bool

	// AllowGoogleLogin diz se o botão "Continuar com Google" existe nesta instalação.
	//
	// É independente de haver credenciais do Google configuradas. Sem esta separação, desligar o
	// Google numa instalação organizacional obrigava a apagar GOOGLE_CLIENT_ID, SECRET e
	// REDIRECT_URL — e a perder a configuração, que dá trabalho a refazer no Google Cloud
	// Console, para expressar uma decisão que é de produto e não de infraestrutura.
	//
	// Falso desliga o Google por inteiro: contas novas e sessões de contas existentes. Não é o
	// mesmo que desligar o registo público, que fecha só a criação de contas e deixa quem já tem
	// conta entrar pelo Google.
	//
	// Vem do modo, salvo se ALLOW_GOOGLE_LOGIN o disser em contrário.
	AllowGoogleLogin bool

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

	// Recuperação de execuções interrompidas.
	//
	// O agente procura execuções paradas há mais de RecoveryStaleAfter e corre a
	// cada RecoveryInterval. Uma execução com bloqueio activo em Redis nunca é
	// retomada, e esse bloqueio expira no máximo 2 minutos depois da morte do
	// Worker. A detecção demora, no pior caso, max(RecoveryStaleAfter, 2 min)
	// mais RecoveryInterval: 2 minutos e 15 segundos com os predefinidos, que é
	// o que o requisito não funcional RNF-03 (≤ 5 minutos) promete.
	RecoveryStaleAfter time.Duration
	RecoveryInterval   time.Duration

	// QueueStaleAfter é o tempo a partir do qual uma tarefa que ficou na lista de
	// processamento, sem bloqueio de execução ativo, é considerada órfã e
	// recolocada na fila de trabalho.
	QueueStaleAfter time.Duration

	// SPADir é a pasta que contém o cliente web compilado. Quando existe e tem
	// um index.html, o próprio serviço serve a aplicação em /app, na mesma
	// origem da interface de programação.
	//
	// Vazio significa que o cliente não é servido pelo serviço, e o pedido a
	// /app é encaminhado para o servidor de desenvolvimento do cliente. É o
	// comportamento pretendido durante o desenvolvimento, e o motivo pelo qual
	// o valor por omissão é vazio.
	SPADir string

	// ExecuteRateLimit é o número máximo de pedidos por minuto, por espaço de
	// trabalho, aos endpoints que desencadeiam execuções.
	//
	// Existe como parâmetro porque os ensaios de carga precisam de submeter mais
	// execuções por minuto do que o limite pensado para utilizadores reais
	// permite: com o valor predefinido, mil execuções levariam dez minutos só a
	// submeter, e o ensaio mediria o limitador em vez do motor.
	ExecuteRateLimit int

	// DurableSteps obriga a gravar em PostgreSQL o resultado de cada passo
	// concluído, em qualquer caminho de execução.
	//
	// Nas execuções que passam pela fila (API e webhooks), o modo "redis_only"
	// definido pelo handler não segue com a tarefa: WorkerPool.Submit só
	// serializa as opções quando há Mode ou IsTest (pool.go). O worker corre-as,
	// por isso, no modo por omissão, PersistencePostgres, e os passos já são
	// gravados em step_results (em lotes, pelo registo assíncrono, a cada ≤ 1 s)
	// com esta opção desligada. Os ensaios de perda total do Redis
	// (testes/resultados/h1v2/perda_redis_*.json) confirmam-no: o passo
	// concluído não foi repetido em nenhum dos dois modos.
	DurableSteps bool

	// LightExecutions liga o modo leve (ENGINE_LIGHT_EXECUTIONS): as execuções normais correm
	// em memória, sem cache de passos, e o registo deixa de guardar a saída dos nós que correm
	// bem. Troca a retoma sem repetição por débito e memória. Desligado por omissão.
	LightExecutions bool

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

	modeRaw := os.Getenv("INSTALLATION_MODE")
	mode := ParseInstallationMode(modeRaw)
	defaults := mode.defaults()

	return &Config{
		AppEnv:        getEnv("APP_ENV", "production"),
		Port:          getEnv("PORT", "8080"),
		DatabaseURL:   getEnv("DATABASE_URL", "postgres://user:password@localhost:5433/autoyetu?sslmode=disable"),
		RedisURL:      getEnv("REDIS_URL", "localhost:6379"),
		JWTSecret:     getEnv("JWT_SECRET", InsecureDefaultJWTSecret),
		EncryptionKey: getEnv("ENCRYPTION_KEY", InsecureDefaultEncryptionKey),

		CORSAllowedOrigins: getEnvList("CORS_ALLOWED_ORIGINS", devDefaultOrigins),

		AppPublicURL: strings.TrimRight(getEnv("APP_PUBLIC_URL", "http://localhost:3000/app"), "/"),

		InstallationMode:    mode,
		installationModeRaw: modeRaw,

		// Precedência: variável explícita > default do modo. Distinguir "não definida" de
		// "definida a false" é o que faz o modo dar defaults sem impedir que sejam contrariados
		// à mão — que era a objecção contra um modo único, e continua resolvida.
		AllowPublicRegistration:  resolveBool("ALLOW_PUBLIC_REGISTRATION", defaults.allowPublicRegistration),
		RequireEmailVerification: resolveBool("REQUIRE_EMAIL_VERIFICATION", defaults.requireEmailVerification),
		AllowGoogleLogin:         resolveBool("ALLOW_GOOGLE_LOGIN", defaults.allowGoogleLogin),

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

		SPADir:           getEnv("SPA_DIR", ""),
		ExecuteRateLimit: getEnvInt("EXECUTE_RATE_LIMIT", 100),

		RecoveryStaleAfter: getEnvDuration("RECOVERY_STALE_AFTER", 2*time.Minute),
		RecoveryInterval:   getEnvDuration("RECOVERY_INTERVAL", 15*time.Second),
		QueueStaleAfter:    getEnvDuration("QUEUE_STALE_AFTER", 10*time.Minute),
		DurableSteps:       getEnvBool("ENGINE_DURABLE_STEPS", false),
		LightExecutions:    getEnvBool("ENGINE_LIGHT_EXECUTIONS", false),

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

// unknownMode diz se INSTALLATION_MODE foi definido com um valor que não corresponde a nenhum
// modo. Não definido é válido: significa "não escolhido", e dá o comportamento de sempre.
//
// Vale a pena ser explícito sobre isto porque a falha é perigosa e silenciosa: um erro de escrita
// — "organisational" com s, ou "org" — cai em serviço, que é o modo que ABRE o registo público.
// Numa instalação privada, o resultado é o oposto do pretendido e nada o denuncia.
func (c *Config) unknownMode() bool {
	if strings.TrimSpace(c.installationModeRaw) == "" {
		return false
	}
	m := InstallationMode(strings.ToLower(strings.TrimSpace(c.installationModeRaw)))
	return m != ModeService && m != ModeOrganizational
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

	if c.unknownMode() {
		problems = append(problems, fmt.Sprintf(
			"INSTALLATION_MODE=%q não é um modo conhecido — use %q ou %q (assumido %q). "+
				"O modo por omissão é o que ABRE o registo público, por isso o erro de escrita "+
				"faz de uma instalação privada uma instalação aberta a quem chegue",
			c.installationModeRaw, ModeService, ModeOrganizational, ModeService))
	}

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

	// Só chega aqui em desenvolvimento: em produção o Validate já recusou o arranque.
	if c.unknownMode() {
		warnings = append(warnings, fmt.Sprintf(
			"INSTALLATION_MODE=%q não é um modo conhecido — a assumir %q (registo público aberto)",
			c.installationModeRaw, ModeService))
	}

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

// resolveBool devolve o valor explícito da variável, ou o default do modo de instalação quando ela
// não está definida.
//
// É o getEnvBool com o default trocado por um valor que vem do modo. A diferença que importa é a
// mesma que o getEnvBool já fazia: uma variável ausente e uma variável a "false" são coisas
// distintas, e é isso que permite ao modo dar defaults sem tornar impossível contrariá-los.
func resolveBool(key string, modeDefault bool) bool {
	val := os.Getenv(key)
	if val == "" {
		return modeDefault
	}
	return val == "true" || val == "1"
}

func getEnvInt(key string, fallback int) int {
	if val := os.Getenv(key); val != "" {
		if i, err := strconv.Atoi(val); err == nil {
			return i
		}
	}
	return fallback
}

// getEnvDuration aceita a notação do Go ("90s", "5m", "1h30m") e também um
// número simples, que é interpretado como segundos.
//
// A tolerância ao número simples existe porque é o que se escreve por hábito em
// ficheiros de configuração, e um valor inválido aqui não deve derrubar o
// serviço: cai no valor predefinido, como os restantes getEnv.
func getEnvDuration(key string, fallback time.Duration) time.Duration {
	val := strings.TrimSpace(os.Getenv(key))
	if val == "" {
		return fallback
	}
	if d, err := time.ParseDuration(val); err == nil {
		if d <= 0 {
			return fallback
		}
		return d
	}
	if secs, err := strconv.Atoi(val); err == nil && secs > 0 {
		return time.Duration(secs) * time.Second
	}
	return fallback
}
