package auth

import (
	"fmt"
	"html"
	"net/url"
	"strings"

	"github.com/gelsoncosta/autoyetu/internal/model"
)

// O texto dos emails vive em código, como o resto dos textos da aplicação: são três frases e um
// link, e um sistema de templates para isto acrescentaria um ficheiro a manter em sincronia com o
// código que o preenche.

// verificationLink monta o endereço que o utilizador abre. O token vai na query porque é um link
// de email — não há outra forma de o transportar.
func verificationLink(appPublicURL, token string) string {
	base := strings.TrimRight(appPublicURL, "/")
	return fmt.Sprintf("%s/verify-email?token=%s", base, url.QueryEscape(token))
}

// verificationEmail devolve o assunto e as duas versões do corpo.
//
// O nome do utilizador é interpolado, por isso é escapado antes de entrar no HTML: um nome é texto
// que a pessoa escolheu, e texto escolhido por uma pessoa não se mete em marcação sem o tratar.
func verificationEmail(appPublicURL string, user *model.User, token string) (subject, htmlBody, textBody string) {
	link := verificationLink(appPublicURL, token)
	name := html.EscapeString(displayNameFor(user))

	subject = "Confirme o seu email"

	textBody = fmt.Sprintf(`Olá %s,

Falta um passo para activar a sua conta no Autoyetu: confirme este endereço de email.

%s

O link é válido durante 24 horas. Se não foi você a criar a conta, ignore este email — nada
acontece sem clicar no link.
`, displayNameFor(user), link)

	htmlBody = fmt.Sprintf(`<!doctype html>
<html lang="pt">
  <body style="margin:0;padding:24px;background:#fafafa;font-family:-apple-system,Segoe UI,Roboto,Helvetica,Arial,sans-serif;color:#09090b;">
    <div style="max-width:480px;margin:0 auto;background:#ffffff;border:1px solid #e4e4e7;border-radius:12px;padding:32px;">
      <h1 style="margin:0 0 16px;font-size:20px;line-height:1.3;">Confirme o seu email</h1>
      <p style="margin:0 0 16px;font-size:14px;line-height:1.6;color:#3f3f46;">
        Olá %s, falta um passo para activar a sua conta no Autoyetu.
      </p>
      <p style="margin:0 0 24px;">
        <a href="%s" style="display:inline-block;background:#0891b2;color:#ffffff;text-decoration:none;font-weight:600;font-size:14px;padding:12px 20px;border-radius:8px;">
          Confirmar email
        </a>
      </p>
      <p style="margin:0 0 8px;font-size:13px;line-height:1.6;color:#71717a;">
        O link é válido durante 24 horas.
      </p>
      <p style="margin:0;font-size:13px;line-height:1.6;color:#71717a;">
        Se não foi você a criar a conta, ignore este email — nada acontece sem clicar no link.
      </p>
      <p style="margin:24px 0 0;padding-top:16px;border-top:1px solid #e4e4e7;font-size:12px;line-height:1.5;color:#a1a1aa;word-break:break-all;">
        Se o botão não funcionar, copie este endereço:<br />
        <a href="%s" style="color:#0891b2;">%s</a>
      </p>
    </div>
  </body>
</html>`, name, link, link, link)

	return subject, htmlBody, textBody
}

// sendVerificationEmail envia o link. Um erro aqui não deve impedir a conta de existir — o
// utilizador já está criado e pode pedir outro email — mas tem de chegar à interface.
func (s *Service) sendVerificationEmail(user *model.User, token string) error {
	if !s.mailer.Configured() {
		return fmt.Errorf("o envio de email ainda não está configurado nesta instalação")
	}

	subject, htmlBody, textBody := verificationEmail(s.appPublicURL, user, token)
	return s.mailer.Send([]string{user.Email}, subject, htmlBody, textBody)
}

func displayNameFor(user *model.User) string {
	if name := strings.TrimSpace(user.Name); name != "" {
		return name
	}
	if i := strings.IndexByte(user.Email, '@'); i > 0 {
		return user.Email[:i]
	}
	return "utilizador"
}

// ── Recuperação de senha ──────────────────────────────────────────────────────

func resetLink(appPublicURL, token string) string {
	base := strings.TrimRight(appPublicURL, "/")
	return fmt.Sprintf("%s/reset-password?token=%s", base, url.QueryEscape(token))
}

// resetEmail é mais sóbrio do que o de confirmação, de propósito: quem o recebe pode não ter sido
// quem o pediu, e a mensagem tem de fazer sentido nesse caso.
func resetEmail(appPublicURL string, user *model.User, token string) (subject, htmlBody, textBody string) {
	link := resetLink(appPublicURL, token)
	name := html.EscapeString(displayNameFor(user))

	subject = "Repor a sua senha"

	textBody = fmt.Sprintf(`Olá %s,

Alguém pediu para repor a senha da sua conta no Autoyetu. Se foi você, abra o endereço abaixo e
escolha uma nova.

%s

O link é válido durante 1 hora e só pode ser usado uma vez. Repor a senha termina a sessão em
todos os dispositivos.

Se não foi você, ignore este email: a sua senha continua a mesma e ninguém entra na conta sem
este link.
`, displayNameFor(user), link)

	htmlBody = fmt.Sprintf(`<!doctype html>
<html lang="pt">
  <body style="margin:0;padding:24px;background:#fafafa;font-family:-apple-system,Segoe UI,Roboto,Helvetica,Arial,sans-serif;color:#09090b;">
    <div style="max-width:480px;margin:0 auto;background:#ffffff;border:1px solid #e4e4e7;border-radius:12px;padding:32px;">
      <h1 style="margin:0 0 16px;font-size:20px;line-height:1.3;">Repor a sua senha</h1>
      <p style="margin:0 0 16px;font-size:14px;line-height:1.6;color:#3f3f46;">
        Olá %s, foi pedido um link para repor a senha da sua conta no Autoyetu.
      </p>
      <p style="margin:0 0 24px;">
        <a href="%s" style="display:inline-block;background:#0891b2;color:#ffffff;text-decoration:none;font-weight:600;font-size:14px;padding:12px 20px;border-radius:8px;">
          Escolher nova senha
        </a>
      </p>
      <p style="margin:0 0 8px;font-size:13px;line-height:1.6;color:#71717a;">
        O link é válido durante 1 hora e só pode ser usado uma vez.
      </p>
      <p style="margin:0 0 8px;font-size:13px;line-height:1.6;color:#71717a;">
        Repor a senha termina a sessão em todos os dispositivos.
      </p>
      <p style="margin:0;font-size:13px;line-height:1.6;color:#71717a;">
        Se não foi você, ignore este email — a sua senha continua a mesma e ninguém entra na conta
        sem este link.
      </p>
      <p style="margin:24px 0 0;padding-top:16px;border-top:1px solid #e4e4e7;font-size:12px;line-height:1.5;color:#a1a1aa;word-break:break-all;">
        Se o botão não funcionar, copie este endereço:<br />
        <a href="%s" style="color:#0891b2;">%s</a>
      </p>
    </div>
  </body>
</html>`, name, link, link, link)

	return subject, htmlBody, textBody
}

// sendResetEmail envia o link de recuperação.
func (s *Service) sendResetEmail(user *model.User, token string) error {
	if !s.mailer.Configured() {
		return fmt.Errorf("o envio de email ainda não está configurado nesta instalação")
	}

	subject, htmlBody, textBody := resetEmail(s.appPublicURL, user, token)
	return s.mailer.Send([]string{user.Email}, subject, htmlBody, textBody)
}
