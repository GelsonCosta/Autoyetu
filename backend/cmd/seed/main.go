package main

import (
	"fmt"
	"log"

	"github.com/gelsoncosta/autoyetu/internal/config"
	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/pkg/password"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	cfg := config.Load()
	log.Printf("Conectando ao banco de dados para execução do seed em: %s", cfg.DatabaseURL)

	db, err := gorm.Open(postgres.Open(cfg.DatabaseURL), &gorm.Config{})
	if err != nil {
		log.Fatalf("Erro ao conectar ao banco de dados: %v", err)
	}

	if err := db.AutoMigrate(&model.User{}); err != nil {
		log.Fatalf("Erro ao executar AutoMigrate de Utilizadores: %v", err)
	}

	// 1. Criar Utilizador Administrador
	adminEmail := "admin@autoyetu.com"
	adminPass := "admin123"
	adminHash, err := password.Hash(adminPass)
	if err != nil {
		log.Fatalf("Erro ao gerar hash de senha do admin: %v", err)
	}

	adminUser := model.User{
		Name:         "Administrador do Sistema",
		Email:        adminEmail,
		PasswordHash: adminHash,
		Role:         "admin",
	}

	var existingAdmin model.User
	if err := db.Where("email = ?", adminEmail).First(&existingAdmin).Error; err == gorm.ErrRecordNotFound {
		if err := db.Create(&adminUser).Error; err != nil {
			log.Fatalf("Erro ao criar utilizador Admin: %v", err)
		}
		log.Printf(" [1/21] Admin criado com sucesso: %s (Role: admin)", adminEmail)
	} else {
		existingAdmin.Name = adminUser.Name
		existingAdmin.Role = "admin"
		existingAdmin.PasswordHash = adminHash
		db.Save(&existingAdmin)
		log.Printf(" [1/21] Admin atualizado com sucesso: %s (Role: admin)", adminEmail)
	}

	// 2. Criar 20 Utilizadores Normais
	log.Println("Semeando 20 utilizadores normais...")
	for i := 1; i <= 20; i++ {
		email := fmt.Sprintf("user%d@autoyetu.com", i)
		pass := "password123"
		userHash, err := password.Hash(pass)
		if err != nil {
			log.Fatalf("Erro ao gerar hash para utilizador %d: %v", i, err)
		}

		user := model.User{
			Name:         fmt.Sprintf("Utilizador Teste %d", i),
			Email:        email,
			PasswordHash: userHash,
			Role:         "user",
		}

		var existingUser model.User
		if err := db.Where("email = ?", email).First(&existingUser).Error; err == gorm.ErrRecordNotFound {
			if err := db.Create(&user).Error; err != nil {
				log.Fatalf("Erro ao criar utilizador %s: %v", email, err)
			}
			log.Printf(" [%d/21] Utilizador criado com sucesso: %s (Role: user)", i+1, email)
		} else {
			existingUser.Name = user.Name
			existingUser.Role = "user"
			existingUser.PasswordHash = userHash
			db.Save(&existingUser)
			log.Printf(" [%d/21] Utilizador atualizado com sucesso: %s (Role: user)", i+1, email)
		}
	}

	log.Println("Seeding concluído com sucesso! 21 utilizadores (1 Admin + 20 Normais) disponíveis na base de dados.")
}
