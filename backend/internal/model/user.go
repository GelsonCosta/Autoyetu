package model

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	ID           uint           `json:"id" gorm:"primaryKey"`
	Name         string         `json:"name" gorm:"size:100;not null"`
	Email        string         `json:"email" gorm:"size:255;uniqueIndex;not null"`
	PasswordHash string         `json:"-" gorm:"size:255;not null"`
	Role         string         `json:"role" gorm:"size:20;default:user"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `json:"-" gorm:"index"`

	// EmailVerified é a condição de acesso ao painel. Contas criadas por login Google nascem
	// verificadas (o Google já confirmou o endereço); as de registo normal só depois do link.
	EmailVerified bool `json:"email_verified" gorm:"not null;default:false"`

	// GoogleID liga a conta ao Google. Vazio significa que a conta se autentica só por password.
	GoogleID *string `json:"-" gorm:"size:64;index"`

	// AvatarURL é o que o Google devolve no login. AvatarData é a foto que o utilizador carregou, e
	// ganha à outra quando existe — guarda-se na linha porque uma imagem redimensionada são dezenas
	// de KB, e evita depender de disco local (que se parte numa segunda instância) ou de object
	// storage (que o projecto só tem por-workspace, para nós de workflow).
	AvatarURL  string `json:"avatar_url" gorm:"size:512"`
	AvatarData []byte `json:"-" gorm:"type:bytea"`
	AvatarMime string `json:"-" gorm:"size:64"`

	// TokenValidAfter é a revogação. Um JWT emitido antes deste instante é recusado, mesmo que
	// ainda não tenha expirado. Nulo significa "nada revogado". É o que faz uma troca de senha
	// expulsar as outras sessões, e o logout global passar a funcionar de facto.
	TokenValidAfter *time.Time `json:"-"`

	// Estado do link de verificação. Guarda-se o SHA-256 do token, não o token: uma fuga da base de
	// dados não deve entregar links prontos a usar.
	VerifyTokenHash *string    `json:"-"`
	VerifyExpiresAt *time.Time `json:"-"`

	// O mesmo para a recuperação de senha, em campos próprios. Separados de propósito: emitir um
	// link de recuperação não pode invalidar o link de confirmação que a pessoa ainda tem no email
	// por abrir, nem o contrário.
	ResetTokenHash *string    `json:"-"`
	ResetExpiresAt *time.Time `json:"-"`
}

// HasUploadedAvatar diz se há uma foto carregada pelo utilizador (que ganha à do Google).
func (u *User) HasUploadedAvatar() bool {
	return len(u.AvatarData) > 0
}

// AfterCreate hook: Cria automaticamente o "Personal Space" para o utilizador
func (u *User) AfterCreate(tx *gorm.DB) (err error) {
	workspace := Workspace{
		Name:    "Personal Space",
		Type:    "personal",
		OwnerID: u.ID,
	}
	if err = tx.Create(&workspace).Error; err != nil {
		return err
	}

	member := WorkspaceMember{
		WorkspaceID: workspace.ID,
		UserID:      u.ID,
		Role:        "admin",
	}
	if err = tx.Create(&member).Error; err != nil {
		return err
	}
	return nil
}
