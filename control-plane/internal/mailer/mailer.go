package mailer

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"mime"
	"net/smtp"
	"os"
	"strings"
)

type Mailer struct {
	host      string
	port      string
	user      string
	password  string
	from      string
	logoBlack []byte
	confirmGIF []byte
}

func NewMailer(host, port, user, password string) *Mailer {
	from := user
	if from == "" {
		from = "no-reply@hostd.local"
	}
	return &Mailer{
		host:       host,
		port:       port,
		user:       strings.TrimSpace(user),
		password:   strings.ReplaceAll(strings.TrimSpace(password), " ", ""),
		from:       from,
		logoBlack:  readAssetOrNil("internal/mailer/assets/logo-black.png"),
		confirmGIF: readAssetOrNil("internal/mailer/assets/confirm.gif"),
	}
}

func readAssetOrNil(path string) []byte {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	return data
}

func (m *Mailer) configured() bool {
	return m.host != "" && m.user != "" && m.password != ""
}

type EmailAction struct {
	To           string
	Subject      string
	Heading      string
	Body         string
	ActionLabel  string
	ActionURL    string
	ValidityText string
	ShowGIF      bool
}

func (m *Mailer) SendAction(a EmailAction) error {
	if !m.configured() {
		return fmt.Errorf("smtp is not configured: host=%q user_set=%v password_set=%v", m.host, m.user != "", m.password != "")
	}

	html := buildActionHTML(a, m)
	boundary := "hostd-related-boundary"

	var buf bytes.Buffer
	fmt.Fprintf(&buf, "From: HOSTD <%s>\r\n", m.from)
	fmt.Fprintf(&buf, "To: %s\r\n", a.To)
	fmt.Fprintf(&buf, "Subject: %s\r\n", mime.QEncoding.Encode("utf-8", a.Subject))
	fmt.Fprintf(&buf, "MIME-Version: 1.0\r\n")
	fmt.Fprintf(&buf, "Content-Type: multipart/related; boundary=%s\r\n\r\n", boundary)

	fmt.Fprintf(&buf, "--%s\r\n", boundary)
	fmt.Fprintf(&buf, "Content-Type: text/html; charset=UTF-8\r\n")
	fmt.Fprintf(&buf, "Content-Transfer-Encoding: 7bit\r\n\r\n")
	buf.WriteString(html)
	buf.WriteString("\r\n")

	writeInlineImage(&buf, boundary, "logo-black", "logo.png", "image/png", m.logoBlack)
	if a.ShowGIF {
		writeInlineImage(&buf, boundary, "confirm-gif", "confirm.gif", "image/gif", m.confirmGIF)
	}

	fmt.Fprintf(&buf, "--%s--\r\n", boundary)

	addr := fmt.Sprintf("%s:%s", m.host, m.port)
	auth := smtp.PlainAuth("", m.user, m.password, m.host)

	if err := smtp.SendMail(addr, auth, m.from, []string{a.To}, buf.Bytes()); err != nil {
		return fmt.Errorf("smtp send to %s via %s failed: %w", a.To, addr, err)
	}
	return nil
}

func writeInlineImage(buf *bytes.Buffer, boundary, cid, filename, mimeType string, data []byte) {
	if len(data) == 0 {
		return
	}
	fmt.Fprintf(buf, "--%s\r\n", boundary)
	fmt.Fprintf(buf, "Content-Type: %s; name=%q\r\n", mimeType, filename)
	fmt.Fprintf(buf, "Content-Transfer-Encoding: base64\r\n")
	fmt.Fprintf(buf, "Content-ID: <%s>\r\n", cid)
	fmt.Fprintf(buf, "Content-Disposition: inline; filename=%q\r\n\r\n", filename)
	encoded := base64.StdEncoding.EncodeToString(data)
	for i := 0; i < len(encoded); i += 76 {
		end := i + 76
		if end > len(encoded) {
			end = len(encoded)
		}
		buf.WriteString(encoded[i:end])
		buf.WriteString("\r\n")
	}
}

func buildActionHTML(a EmailAction, m *Mailer) string {
	logoBlock := ""
	if len(m.logoBlack) > 0 {
		logoBlock = `<img src="cid:logo-black" width="64" height="64" alt="HOSTD" style="display:block;margin:0 auto 22px auto;">`
	}
	gifBlock := ""
	if a.ShowGIF && len(m.confirmGIF) > 0 {
		gifBlock = `<img src="cid:confirm-gif" width="120" alt="" style="display:block;margin:0 auto 20px auto;border-radius:10px;max-width:100%;height:auto;">`
	}

	return fmt.Sprintf(`<!DOCTYPE html>
<html>
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<style>
*{box-sizing:border-box}
body{margin:0;padding:0;background:#f4f4f5;font-family:-apple-system,BlinkMacSystemFont,"Segoe UI",Roboto,sans-serif}
.wrapper{width:100%%;padding:40px 16px;background:#f4f4f5}
.card{max-width:460px;margin:0 auto;background:#ffffff;border-radius:16px;padding:40px 32px;text-align:center}
h1{font-size:20px;color:#09090b;margin:0 0 12px 0}
p{font-size:14px;color:#52525b;line-height:1.6;margin:0 0 28px 0}
.btn{display:inline-block;background:#09090b;color:#ffffff !important;text-decoration:none;font-weight:600;font-size:14px;padding:14px 32px;border-radius:10px}
.expiry{font-size:12px;color:#a1a1aa;margin-top:24px}
</style>
</head>
<body>
<div class="wrapper">
<div class="card">
%s
%s
<h1>%s</h1>
<p>%s</p>
<a class="btn" href="%s">%s</a>
<p class="expiry">This link is valid for %s and can only be used once.</p>
</div>
</div>
</body>
</html>`, logoBlock, gifBlock, a.Heading, a.Body, a.ActionURL, a.ActionLabel, a.ValidityText)
}
