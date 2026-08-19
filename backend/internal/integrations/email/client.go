package email

import (
	"crypto/tls"
	"fmt"
	"net"
	"net/smtp"
	"strconv"
	"strings"
	"time"

	"github.com/emersion/go-imap/client"
	"github.com/gelsoncosta/autoyetu/internal/model"
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
	"github.com/gelsoncosta/autoyetu/internal/orchestrator"
	"github.com/gelsoncosta/autoyetu/pkg/encryption"
	"github.com/gelsoncosta/autoyetu/pkg/template"
	json "github.com/goccy/go-json"
)

const (
	emailIconDefault = "https://cdn.jsdelivr.net/gh/glincker/thesvg@main/public/icons/mail/default.svg"
)

// CredentialProperty is the standard SMTP / IMAP credential selector
var CredentialProperty = node_definition.NodeProperty{
	DisplayName: "Email (SMTP/IMAP) Credential",
	Name:        "credentialId",
	Type:        "credential",
	Required:    true,
	Description: "Select your connected SMTP/IMAP email account credential.",
}

// VariableNameProperty creates a standard Variable Name property
func VariableNameProperty(defaultName string) node_definition.NodeProperty {
	return node_definition.NodeProperty{
		DisplayName: "Variable Name",
		Name:        "variableName",
		Type:        "string",
		Default:     defaultName,
		Placeholder: fmt.Sprintf("e.g. %s", defaultName),
		Description: fmt.Sprintf("Reference this node's output in subsequent nodes: {{%s.data}}", defaultName),
	}
}

type EmailConfig struct {
	SmtpHost     string `json:"smtpHost"`
	SmtpPort     int    `json:"smtpPort"`
	SmtpSecure   bool   `json:"smtpSecure"`
	ImapHost     string `json:"imapHost"`
	ImapPort     int    `json:"imapPort"`
	ImapSecure   bool   `json:"imapSecure"`
	User         string `json:"user"`
	Password     string `json:"password"`
	FromName     string `json:"fromName"`
	FromEmail    string `json:"fromEmail"`
	AllowInvalid bool   `json:"allowUnauthorizedCerts"`
}

// resolveEmailConfig extracts connection parameters from credential or node properties
func resolveEmailConfig(params orchestrator.ExecutorParams) (*EmailConfig, error) {
	cfg := &EmailConfig{
		SmtpHost:   "smtp.example.com",
		SmtpPort:   587,
		SmtpSecure: false,
		ImapHost:   "imap.example.com",
		ImapPort:   993,
		ImapSecure: true,
	}

	credID, _ := params.Data["credentialId"].(string)
	if credID != "" && params.DB != nil {
		var cred model.Credential
		if err := params.DB.First(&cred, "id = ?", credID).Error; err == nil {
			if cred.Value != "" {
				decrypted, err := encryption.Decrypt(cred.Value)
				if err == nil && decrypted != "" {
					_ = json.Unmarshal([]byte(decrypted), cfg)
				}
			}
		}
	}

	// Override with explicit node fields if provided
	if h := getString(params.Data, "smtpHost", ""); h != "" {
		rendered, _ := template.Render(h, params.Context)
		cfg.SmtpHost = rendered
	}
	if p := getFloat(params.Data, "smtpPort", 0); p > 0 {
		cfg.SmtpPort = int(p)
	}
	if h := getString(params.Data, "imapHost", ""); h != "" {
		rendered, _ := template.Render(h, params.Context)
		cfg.ImapHost = rendered
	}
	if p := getFloat(params.Data, "imapPort", 0); p > 0 {
		cfg.ImapPort = int(p)
	}
	if u := getString(params.Data, "user", ""); u != "" {
		rendered, _ := template.Render(u, params.Context)
		cfg.User = rendered
	}
	if pwd := getString(params.Data, "password", ""); pwd != "" {
		rendered, _ := template.Render(pwd, params.Context)
		cfg.Password = rendered
	}
	if fn := getString(params.Data, "fromName", ""); fn != "" {
		rendered, _ := template.Render(fn, params.Context)
		cfg.FromName = rendered
	}
	if fe := getString(params.Data, "fromEmail", ""); fe != "" {
		rendered, _ := template.Render(fe, params.Context)
		cfg.FromEmail = rendered
	}

	if cfg.FromEmail == "" && cfg.User != "" && strings.Contains(cfg.User, "@") {
		cfg.FromEmail = cfg.User
	}

	return cfg, nil
}

// connectIMAP establishes an authenticated IMAP connection
func connectIMAP(cfg *EmailConfig) (*client.Client, error) {
	if cfg.ImapHost == "" || cfg.User == "" {
		return nil, fmt.Errorf("configuração IMAP incompleta (imapHost e user são obrigatórios)")
	}

	port := cfg.ImapPort
	if port <= 0 {
		if cfg.ImapSecure {
			port = 993
		} else {
			port = 143
		}
	}

	addr := net.JoinHostPort(cfg.ImapHost, strconv.Itoa(port))
	tlsConfig := &tls.Config{
		ServerName:         cfg.ImapHost,
		InsecureSkipVerify: cfg.AllowInvalid,
	}

	var c *client.Client
	var err error

	if cfg.ImapSecure || port == 993 {
		c, err = client.DialTLS(addr, tlsConfig)
	} else {
		c, err = client.Dial(addr)
		if err == nil {
			if ok, _ := c.SupportStartTLS(); ok {
				_ = c.StartTLS(tlsConfig)
			}
		}
	}

	if err != nil {
		return nil, fmt.Errorf("falha ao conectar ao servidor IMAP (%s): %w", addr, err)
	}

	if err := c.Login(cfg.User, cfg.Password); err != nil {
		c.Logout()
		return nil, fmt.Errorf("falha de autenticação IMAP para '%s': %w", cfg.User, err)
	}

	return c, nil
}

// sendSMTPMessage connects to SMTP and transmits raw MIME message
func sendSMTPMessage(cfg *EmailConfig, from string, to []string, msgBytes []byte) error {
	if cfg.SmtpHost == "" {
		return fmt.Errorf("smtpHost é obrigatório")
	}

	port := cfg.SmtpPort
	if port <= 0 {
		if cfg.SmtpSecure {
			port = 465
		} else {
			port = 587
		}
	}

	addr := net.JoinHostPort(cfg.SmtpHost, strconv.Itoa(port))
	tlsConfig := &tls.Config{
		ServerName:         cfg.SmtpHost,
		InsecureSkipVerify: cfg.AllowInvalid,
	}

	var auth smtp.Auth
	if cfg.User != "" && cfg.Password != "" {
		auth = smtp.PlainAuth("", cfg.User, cfg.Password, cfg.SmtpHost)
	}

	// Direct SSL/TLS (Port 465)
	if cfg.SmtpSecure || port == 465 {
		conn, err := tls.DialWithDialer(&net.Dialer{Timeout: 30 * time.Second}, "tcp", addr, tlsConfig)
		if err != nil {
			return fmt.Errorf("falha na conexão TLS SMTP (%s): %w", addr, err)
		}
		defer conn.Close()

		c, err := smtp.NewClient(conn, cfg.SmtpHost)
		if err != nil {
			return fmt.Errorf("falha ao criar cliente SMTP: %w", err)
		}
		defer c.Close()

		if auth != nil {
			if err := c.Auth(auth); err != nil {
				return fmt.Errorf("falha na autenticação SMTP: %w", err)
			}
		}

		if err := c.Mail(from); err != nil {
			return fmt.Errorf("erro no comando MAIL FROM: %w", err)
		}
		for _, recipient := range to {
			if err := c.Rcpt(recipient); err != nil {
				return fmt.Errorf("erro no comando RCPT TO (%s): %w", recipient, err)
			}
		}

		w, err := c.Data()
		if err != nil {
			return fmt.Errorf("erro ao iniciar DATA no SMTP: %w", err)
		}
		if _, err := w.Write(msgBytes); err != nil {
			return fmt.Errorf("falha ao escrever corpo do e-mail: %w", err)
		}
		if err := w.Close(); err != nil {
			return fmt.Errorf("falha ao concluir envio: %w", err)
		}

		return c.Quit()
	}

	// STARTTLS / Plain (Port 587 / 25)
	c, err := smtp.Dial(addr)
	if err != nil {
		return fmt.Errorf("falha ao conectar ao servidor SMTP (%s): %w", addr, err)
	}
	defer c.Close()

	if ok, _ := c.Extension("STARTTLS"); ok {
		if err := c.StartTLS(tlsConfig); err != nil {
			return fmt.Errorf("falha ao iniciar STARTTLS: %w", err)
		}
	}

	if auth != nil {
		if err := c.Auth(auth); err != nil {
			return fmt.Errorf("falha na autenticação SMTP: %w", err)
		}
	}

	if err := c.Mail(from); err != nil {
		return fmt.Errorf("erro no comando MAIL FROM: %w", err)
	}
	for _, recipient := range to {
		if err := c.Rcpt(recipient); err != nil {
			return fmt.Errorf("erro no comando RCPT TO (%s): %w", recipient, err)
		}
	}

	w, err := c.Data()
	if err != nil {
		return fmt.Errorf("erro no comando DATA: %w", err)
	}
	if _, err := w.Write(msgBytes); err != nil {
		return fmt.Errorf("falha ao transmitir mensagem: %w", err)
	}
	if err := w.Close(); err != nil {
		return fmt.Errorf("falha ao encerrar dados: %w", err)
	}

	return c.Quit()
}

// Helpers
func getString(data map[string]any, key, def string) string {
	if v, ok := data[key].(string); ok {
		return v
	}
	return def
}

func getBool(data map[string]any, key string, def bool) bool {
	if v, ok := data[key].(bool); ok {
		return v
	}
	return def
}

func getFloat(data map[string]any, key string, def float64) float64 {
	if v, ok := data[key].(float64); ok {
		return v
	}
	if v, ok := data[key].(int); ok {
		return float64(v)
	}
	return def
}
