package config

import (
	"strings"
	"testing"
)

func configWith(env, jwtSecret, encryptionKey string) *Config {
	return &Config{
		AppEnv:        env,
		JWTSecret:     jwtSecret,
		EncryptionKey: encryptionKey,
	}
}

// O ponto do controlo: um segredo que está escrito no repositório não pode servir produção. O
// fallback do código é o caso fácil; o do .env.example tem outra grafia e é o que um deploy novo
// costuma trazer, porque copiar o exemplo é o passo normal de setup.
func TestValidateRejectsPubliclyKnownSecrets(t *testing.T) {
	cases := []struct {
		name          string
		jwt           string
		encryptionKey string
		wantProblem   string
	}{
		{
			name:          "fallback do codigo no JWT_SECRET",
			jwt:           InsecureDefaultJWTSecret,
			encryptionKey: strings.Repeat("a", 48),
			wantProblem:   "JWT_SECRET",
		},
		{
			name:          "valor do .env.example no JWT_SECRET",
			jwt:           "super_secret_key_change_me_in_production",
			encryptionKey: strings.Repeat("a", 48),
			wantProblem:   "JWT_SECRET",
		},
		{
			name:          "JWT_SECRET vazio",
			jwt:           "",
			encryptionKey: strings.Repeat("a", 48),
			wantProblem:   "JWT_SECRET",
		},
		{
			name:          "fallback do codigo no ENCRYPTION_KEY",
			jwt:           strings.Repeat("b", 48),
			encryptionKey: InsecureDefaultEncryptionKey,
			wantProblem:   "ENCRYPTION_KEY",
		},
		{
			name:          "ENCRYPTION_KEY curto demais",
			jwt:           strings.Repeat("b", 48),
			encryptionKey: "curto",
			wantProblem:   "ENCRYPTION_KEY",
		},
		{
			name:          "JWT_SECRET curto demais",
			jwt:           "curto",
			encryptionKey: strings.Repeat("a", 48),
			wantProblem:   "JWT_SECRET",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := configWith("production", tc.jwt, tc.encryptionKey).Validate()
			if err == nil {
				t.Fatalf("esperava recusa para %s", tc.name)
			}
			if !strings.Contains(err.Error(), tc.wantProblem) {
				t.Errorf("a mensagem devia nomear %s, veio: %v", tc.wantProblem, err)
			}
		})
	}
}

func TestValidateAcceptsProperSecretsInProduction(t *testing.T) {
	err := configWith("production", strings.Repeat("k", 48), strings.Repeat("e", 32)).Validate()
	if err != nil {
		t.Fatalf("uma configuração própria não devia ser recusada: %v", err)
	}
}

// Em desenvolvimento os valores de exemplo são o que se espera: recusá-los ali tornaria o setup
// local impossível e empurraria as pessoas para desligar a verificação.
func TestValidateAllowsExampleValuesInDevelopment(t *testing.T) {
	for _, env := range []string{"development", "dev", "test", "local", "DEVELOPMENT", " dev "} {
		if err := configWith(env, InsecureDefaultJWTSecret, InsecureDefaultEncryptionKey).Validate(); err != nil {
			t.Errorf("APP_ENV=%q devia ser tratado como desenvolvimento, veio: %v", env, err)
		}
	}
}

// O modo tem de ser, sozinho, suficiente para montar cada uma das duas instalações. É esse o
// ponto de existir: quem instala escreve uma variável em vez de acertar em três.
//
// O caso "sem modo definido" é o mais importante da tabela: é uma instalação que já existe, com
// os booleanos por omissão, e não pode mudar de comportamento por causa desta variável nova.
func TestInstallationModeSetsTheDefaults(t *testing.T) {
	cases := []struct {
		name             string
		mode             string
		wantRegistration bool
		wantVerification bool
		wantGoogleLogin  bool
	}{
		{"sem modo definido mantem o comportamento de sempre", "", true, true, true},
		{"servico", "service", true, true, true},
		{"organizacional", "organizational", false, false, false},
		{"organizacional com maiusculas e espacos", "  ORGANIZATIONAL  ", false, false, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// Vazio conta como não definido, que é o que se quer testar em todos os casos menos o
			// primeiro — e nesse é o próprio modo que está vazio.
			t.Setenv("INSTALLATION_MODE", tc.mode)
			t.Setenv("ALLOW_PUBLIC_REGISTRATION", "")
			t.Setenv("REQUIRE_EMAIL_VERIFICATION", "")
			t.Setenv("ALLOW_GOOGLE_LOGIN", "")

			cfg := Load()

			if cfg.AllowPublicRegistration != tc.wantRegistration {
				t.Errorf("AllowPublicRegistration: esperava %v, veio %v", tc.wantRegistration, cfg.AllowPublicRegistration)
			}
			if cfg.RequireEmailVerification != tc.wantVerification {
				t.Errorf("RequireEmailVerification: esperava %v, veio %v", tc.wantVerification, cfg.RequireEmailVerification)
			}
			if cfg.AllowGoogleLogin != tc.wantGoogleLogin {
				t.Errorf("AllowGoogleLogin: esperava %v, veio %v", tc.wantGoogleLogin, cfg.AllowGoogleLogin)
			}
		})
	}
}

// A objecção que travou um modo único durante todo este tempo: um modo que ninguém consegue
// contrariar acaba a fazer coisas que ninguém pediu. A variável explícita tem de ganhar ao modo,
// nos dois sentidos — restringir uma instalação de serviço e alargar uma organizacional.
func TestExplicitFlagOverridesTheModeDefault(t *testing.T) {
	t.Run("desligar o google numa instalacao de servico", func(t *testing.T) {
		t.Setenv("INSTALLATION_MODE", "service")
		t.Setenv("ALLOW_GOOGLE_LOGIN", "false")
		t.Setenv("ALLOW_PUBLIC_REGISTRATION", "")
		t.Setenv("REQUIRE_EMAIL_VERIFICATION", "")

		cfg := Load()
		if cfg.AllowGoogleLogin {
			t.Error("ALLOW_GOOGLE_LOGIN=false devia ganhar ao modo de serviço")
		}
		if !cfg.AllowPublicRegistration {
			t.Error("o resto do modo devia ficar intacto")
		}
	})

	t.Run("ligar o google numa instalacao organizacional", func(t *testing.T) {
		t.Setenv("INSTALLATION_MODE", "organizational")
		t.Setenv("ALLOW_GOOGLE_LOGIN", "true")
		t.Setenv("ALLOW_PUBLIC_REGISTRATION", "")
		t.Setenv("REQUIRE_EMAIL_VERIFICATION", "")

		cfg := Load()
		if !cfg.AllowGoogleLogin {
			t.Error("ALLOW_GOOGLE_LOGIN=true devia ganhar ao modo organizacional")
		}
		if cfg.AllowPublicRegistration {
			t.Error("o registo devia continuar fechado — não foi contrariado")
		}
	})
}

// A falha que isto previne é perigosa e silenciosa: um erro de escrita em INSTALLATION_MODE cai no
// modo por omissão, que é o que ABRE o registo público. Numa instalação privada, o resultado é o
// oposto do pretendido, e nada no comportamento diário o denuncia.
func TestUnknownInstallationModeIsReportedNotIgnored(t *testing.T) {
	for _, raw := range []string{"organisational", "org", "privado", "self-hosted"} {
		t.Run(raw, func(t *testing.T) {
			c := configWith("production", strings.Repeat("k", 48), strings.Repeat("e", 32))
			c.installationModeRaw = raw
			c.InstallationMode = ParseInstallationMode(raw)

			err := c.Validate()
			if err == nil {
				t.Fatalf("INSTALLATION_MODE=%q devia impedir o arranque em produção", raw)
			}
			if !strings.Contains(err.Error(), "INSTALLATION_MODE") {
				t.Errorf("a mensagem devia nomear INSTALLATION_MODE, veio: %v", err)
			}

			// Em desenvolvimento não se recusa o arranque, mas também não se fica calado.
			if warns := c.Warnings(); len(warns) == 0 {
				t.Error("em desenvolvimento o modo desconhecido devia ao menos avisar")
			}
		})
	}
}

// Não definido é válido — significa "não escolhido" — e não pode ser confundido com um erro de
// escrita, senão toda a instalação que não use o modo passa a avisar.
func TestEmptyInstallationModeIsNotAnError(t *testing.T) {
	t.Setenv("INSTALLATION_MODE", "")

	c := configWith("production", strings.Repeat("k", 48), strings.Repeat("e", 32))
	c.installationModeRaw = ""
	c.InstallationMode = ParseInstallationMode("")

	if err := c.Validate(); err != nil {
		t.Fatalf("sem INSTALLATION_MODE não devia haver recusa: %v", err)
	}
	for _, w := range c.Warnings() {
		if strings.Contains(w, "INSTALLATION_MODE") {
			t.Errorf("sem INSTALLATION_MODE não devia haver aviso sobre ele, veio: %s", w)
		}
	}
}

// A decisão que torna o controlo seguro: um ambiente desconhecido — ou ausente — é tratado com o
// rigor de produção. Se fosse ao contrário, um deploy que esquecesse o APP_ENV herdava a
// tolerância de desenvolvimento e arrancava com a chave pública.
func TestIsProductionTreatsUnknownEnvironmentAsProduction(t *testing.T) {
	production := []string{"", "production", "prod", "staging", "qualquer-coisa"}
	for _, env := range production {
		if !configWith(env, "", "").IsProduction() {
			t.Errorf("APP_ENV=%q devia contar como produção", env)
		}
	}

	development := []string{"development", "dev", "test", "local", " Development "}
	for _, env := range development {
		if configWith(env, "", "").IsProduction() {
			t.Errorf("APP_ENV=%q devia contar como desenvolvimento", env)
		}
	}
}
