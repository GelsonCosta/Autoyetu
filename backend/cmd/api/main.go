package main

import (
	"log"

	"github.com/gelsoncosta/autoyetu/internal/app"
	"github.com/gelsoncosta/autoyetu/internal/config"
	"github.com/gelsoncosta/autoyetu/internal/logger"
	"github.com/gelsoncosta/autoyetu/internal/server"
	"github.com/gelsoncosta/autoyetu/pkg/tracing"
)

func main() {
	cfg := config.Load()
	// Antes de tudo: uma configuração insegura tem de impedir o arranque, não passar despercebida.
	if err := cfg.Validate(); err != nil {
		log.Fatalf("%v", err)
	}
	// Combinações que não impedem o arranque mas dão um serviço que ninguém consegue usar. Ficam no
	// log porque o sintoma — "registei-me e não recebi nada" — aparece longe da causa.
	for _, warning := range cfg.Warnings() {
		log.Printf("AVISO DE CONFIGURAÇÃO: %s", warning)
	}

	tp := tracing.Init()
	defer func() {
		if tp != nil {
			tracing.Shutdown(tp)
		}
	}()

	logger.Setup(logger.LogLevelInfo)
	log.Printf("Autoyetu API iniciando na porta %s...", cfg.Port)

	components, cleanup, err := app.Bootstrap(cfg, false)
	if err != nil {
		log.Fatalf("Erro fatal ao inicializar aplicação: %v", err)
	}
	defer cleanup()

	r := server.SetupRouter(components)

	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatalf("Erro ao executar servidor HTTP: %v", err)
	}
}
