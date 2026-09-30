// Package mailer envia os emails da própria plataforma: hoje a verificação de conta, amanhã o que
// vier. É distinto das integrações de email — essas são nós de workflow, com as credenciais que
// cada workspace registou, e servem para o utilizador mandar emails dentro das suas automações.
// Isto é a plataforma a falar com os seus utilizadores, com um servidor configurado no ambiente.
package mailer

import (
	"crypto/rand"
	"crypto/tls"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"mime"
	"net"
	"net/smtp"
	"strconv"
	"strings"
	"time"
)

// Config é a ligação SMTP da plataforma, vinda do ambiente.
type Config struct {
	Host     string
	Port     int
	User     string
	Password string
	From     string
	FromName string

	// TLS é TLS desde o primeiro byte (porta 465). Sem ele, a ligação começa em claro e sobe com
	// STARTTLS quando o servidor o oferece. São coisas diferentes e não se inferem da porta.
	TLS bool

	// AllowInvalidCerts desliga a verificação do certificado. Existe para um servidor interno com
	// certificado próprio; deixá-lo ligado contra a internet é um homem no meio à espera.
	AllowInvalidCerts bool
}

// Configured diz se há servidor e remetente suficientes para tentar enviar.
//
// Exige os dois. Um servidor configurado sem remetente é meia configuração, e falhar só na altura
// do envio dá uma mensagem pior do que admitir de início que ainda não está pronto.
func (c Config) Configured() bool {
	return strings.TrimSpace(c.Host) != "" && strings.TrimSpace(c.From) != ""
}

func (c Config) port() int {
	if c.Port > 0 {
		return c.Port
	}
	if c.TLS {
		return 465
	}
	return 587
}

// fromHeader é o que aparece no campo From. O nome vai entre aspas se tiver caracteres que o
// partiriam.
func (c Config) fromHeader() string {
	name := strings.TrimSpace(c.FromName)
	if name == "" {
		return c.From
	}
	if strings.ContainsAny(name, `",<>@;:\`) {
		name = strconv.Quote(name)
	}
	return fmt.Sprintf("%s <%s>", mime.QEncoding.Encode("utf-8", name), c.From)
}

// Send entrega uma mensagem com alternativa em texto simples e HTML.
//
// O corpo em texto não é decoração: há clientes que não mostram HTML, e um email só com HTML acaba
// no spam com mais frequência.
func (c Config) Send(to []string, subject, htmlBody, textBody string) error {
	if !c.Configured() {
		return errors.New("servidor de email não configurado")
	}
	if len(to) == 0 {
		return errors.New("sem destinatários")
	}

	msg, err := c.buildMessage(to, subject, htmlBody, textBody)
	if err != nil {
		return err
	}
	return c.transmit(to, msg)
}

// buildMessage monta a mensagem MIME completa.
func (c Config) buildMessage(to []string, subject, htmlBody, textBody string) ([]byte, error) {
	boundary, err := randomBoundary()
	if err != nil {
		return nil, err
	}
	messageID, err := randomMessageID()
	if err != nil {
		return nil, err
	}

	var b strings.Builder

	// Os cabeçalhos vão por esta ordem por convenção; nenhum cliente se queixa da ordem, mas um
	// assunto com acentos tem de ser codificado (RFC 2047) ou chega trocado.
	fmt.Fprintf(&b, "From: %s\r\n", c.fromHeader())
	fmt.Fprintf(&b, "To: %s\r\n", strings.Join(to, ", "))
	fmt.Fprintf(&b, "Subject: %s\r\n", mime.QEncoding.Encode("utf-8", subject))
	fmt.Fprintf(&b, "Date: %s\r\n", time.Now().Format(time.RFC1123Z))
	fmt.Fprintf(&b, "Message-ID: <%s>\r\n", messageID)
	b.WriteString("MIME-Version: 1.0\r\n")
	fmt.Fprintf(&b, "Content-Type: multipart/alternative; boundary=%q\r\n", boundary)
	b.WriteString("\r\n")

	// A parte em texto vem primeiro, de propósito: um cliente que não entenda multipart mostra a
	// primeira parte, e é melhor mostrar texto do que marcação.
	b.WriteString("--" + boundary + "\r\n")
	b.WriteString("Content-Type: text/plain; charset=UTF-8\r\n")
	b.WriteString("Content-Transfer-Encoding: base64\r\n\r\n")
	b.WriteString(base64Lines(textBody))
	b.WriteString("\r\n")

	b.WriteString("--" + boundary + "\r\n")
	b.WriteString("Content-Type: text/html; charset=UTF-8\r\n")
	b.WriteString("Content-Transfer-Encoding: base64\r\n\r\n")
	b.WriteString(base64Lines(htmlBody))
	b.WriteString("\r\n")

	b.WriteString("--" + boundary + "--\r\n")

	return []byte(b.String()), nil
}

// base64Lines codifica em base64 e parte em linhas de 76 caracteres, como o MIME exige. Sem isto,
// um corpo com mais de 998 caracteres numa linha é cortado por servidores a meio do caminho.
func base64Lines(body string) string {
	encoded := base64.StdEncoding.EncodeToString([]byte(body))

	var b strings.Builder
	for len(encoded) > 76 {
		b.WriteString(encoded[:76])
		b.WriteString("\r\n")
		encoded = encoded[76:]
	}
	b.WriteString(encoded)
	b.WriteString("\r\n")

	return b.String()
}

// transmit abre a ligação e entrega a mensagem já montada.
func (c Config) transmit(to []string, msg []byte) error {
	addr := net.JoinHostPort(c.Host, strconv.Itoa(c.port()))
	tlsConfig := &tls.Config{
		ServerName:         c.Host,
		InsecureSkipVerify: c.AllowInvalidCerts, //nolint:gosec // opt-in explícito para servidor interno
	}

	var auth smtp.Auth
	if c.User != "" && c.Password != "" {
		auth = smtp.PlainAuth("", c.User, c.Password, c.Host)
	}

	// TLS desde o início (465).
	if c.TLS || c.port() == 465 {
		conn, err := tls.DialWithDialer(&net.Dialer{Timeout: 30 * time.Second}, "tcp", addr, tlsConfig)
		if err != nil {
			return fmt.Errorf("falha na ligação TLS ao servidor de email: %w", err)
		}
		defer conn.Close()

		client, err := smtp.NewClient(conn, c.Host)
		if err != nil {
			return fmt.Errorf("falha ao iniciar o cliente SMTP: %w", err)
		}
		defer client.Close()

		return c.deliver(client, auth, to, msg)
	}

	// Claro, a subir para TLS com STARTTLS quando o servidor o oferece (587/25).
	client, err := smtp.Dial(addr)
	if err != nil {
		return fmt.Errorf("falha ao ligar ao servidor de email (%s): %w", addr, err)
	}
	defer client.Close()

	if ok, _ := client.Extension("STARTTLS"); ok {
		if err := client.StartTLS(tlsConfig); err != nil {
			return fmt.Errorf("falha ao iniciar STARTTLS: %w", err)
		}
	}

	return c.deliver(client, auth, to, msg)
}

func (c Config) deliver(client *smtp.Client, auth smtp.Auth, to []string, msg []byte) error {
	if auth != nil {
		if err := client.Auth(auth); err != nil {
			return fmt.Errorf("falha na autenticação SMTP: %w", err)
		}
	}

	if err := client.Mail(c.From); err != nil {
		return fmt.Errorf("erro no comando MAIL FROM: %w", err)
	}
	for _, recipient := range to {
		if err := client.Rcpt(recipient); err != nil {
			return fmt.Errorf("erro no comando RCPT TO (%s): %w", recipient, err)
		}
	}

	w, err := client.Data()
	if err != nil {
		return fmt.Errorf("erro no comando DATA: %w", err)
	}
	if _, err := w.Write(msg); err != nil {
		return fmt.Errorf("falha ao transmitir a mensagem: %w", err)
	}
	if err := w.Close(); err != nil {
		return fmt.Errorf("falha ao concluir o envio: %w", err)
	}

	return client.Quit()
}

func randomBoundary() (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("falha ao gerar o separador MIME: %w", err)
	}
	return "autoyetu-" + hex.EncodeToString(buf), nil
}

func randomMessageID() (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("falha ao gerar o Message-ID: %w", err)
	}
	domain := "autoyetu.local"
	return hex.EncodeToString(buf) + "@" + domain, nil
}
