package mailer

import (
	"fmt"
	"net/smtp"
)

type Mailer struct {
	host     string
	port     string
	user     string
	password string
	from     string
}

func NewMailer(host, port, user, password string) *Mailer {
	from := user
	if from == "" {
		from = "no-reply@hostd.local"
	}
	return &Mailer{host: host, port: port, user: user, password: password, from: from}
}

func (m *Mailer) Send(to, subject, body string) error {
	if m.host == "" {
		return fmt.Errorf("SMTP is not configured")
	}

	addr := fmt.Sprintf("%s:%s", m.host, m.port)
	auth := smtp.PlainAuth("", m.user, m.password, m.host)

	msg := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n%s", m.from, to, subject, body)

	return smtp.SendMail(addr, auth, m.from, []string{to}, []byte(msg))
}
