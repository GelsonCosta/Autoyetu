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
