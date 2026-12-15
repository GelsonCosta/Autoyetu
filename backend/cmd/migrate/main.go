// Comando de migração do esquema.
//
// Existia no Taskfile (`task db:migrate`) a apontar para um `./cmd/migrate` que nunca foi
// escrito — o comando falhava, e a única forma de preparar uma base era arrancar a API e deixá-la
// aplicar o esquema no Bootstrap. Isso obrigava a ter o serviço a aceitar ligações antes de a base
// estar pronta, o que num deploy é a ordem errada.
package main

import (
	"log"

	"github.com/gelsoncosta/autoyetu/internal/app"
	"github.com/gelsoncosta/autoyetu/internal/config"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormLogger "gorm.io/gorm/logger"
)

func main() {
	cfg := config.Load()

	// Não se chama cfg.Validate() aqui, ao contrário do `cmd/seed`.
	//
	// O seed cria um administrador com acesso total, e por isso não deve correr com um segredo de
	// sessão público. Uma migração só cria tabelas: não precisa do JWT_SECRET nem da
	// ENCRYPTION_KEY, e exigi-los impediria o caso legítimo de preparar a base antes de os
	// segredos estarem definidos — que é exactamente a ordem de um primeiro deploy.
	db, err := gorm.Open(postgres.Open(cfg.DatabaseURL), &gorm.Config{
		Logger: gormLogger.Default.LogMode(gormLogger.Silent),
	})
	if err != nil {
		log.Fatalf("Erro ao conectar à base de dados: %v", err)
	}

	// Só o nome da base. A DATABASE_URL traz a password, e imprimi-la punha-a nos logs do deploy.
	var dbName string
	if err := db.Raw("SELECT current_database()").Scan(&dbName).Error; err == nil {
		log.Printf("A aplicar o esquema em: %s", dbName)
	}

	if err := app.ApplySchema(db); err != nil {
		log.Fatalf("%v", err)
	}

	log.Println("Esquema aplicado. A base está pronta a receber o serviço.")
}
