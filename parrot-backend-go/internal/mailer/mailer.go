package mailer

import (
	"crypto/tls"
	"fmt"
	"net"
	"net/smtp"
	"strconv"
	"strings"
)

// Config SMTP 发送配置
type Config struct {
	Host   string
	Port   int
	Secure bool
	User   string
	Pass   string
	From   string
}

// Send 发送纯文本邮件。未配置 Host 时返回错误，由调用方决定是否降级为开发模式。
func Send(cfg Config, to, subject, body string) error {
	if strings.TrimSpace(cfg.Host) == "" {
		return fmt.Errorf("smtp host is empty")
	}
	if cfg.Port == 0 {
		cfg.Port = 587
	}
	from := cfg.From
	if from == "" {
		from = "Parrot Sound <noreply@example.com>"
	}

	addr := net.JoinHostPort(cfg.Host, strconv.Itoa(cfg.Port))
	msg := strings.Join([]string{
		"From: " + from,
		"To: " + to,
		"Subject: " + subject,
		"MIME-Version: 1.0",
		"Content-Type: text/plain; charset=UTF-8",
		"",
		body,
	}, "\r\n")

	auth := smtp.PlainAuth("", cfg.User, cfg.Pass, cfg.Host)

	if cfg.Secure || cfg.Port == 465 {
		return sendTLS(addr, cfg.Host, auth, envelopeFrom(from), []string{to}, []byte(msg))
	}
	return smtp.SendMail(addr, auth, envelopeFrom(from), []string{to}, []byte(msg))
}

func envelopeFrom(from string) string {
	if i := strings.LastIndex(from, "<"); i >= 0 {
		if j := strings.LastIndex(from, ">"); j > i {
			return from[i+1 : j]
		}
	}
	return from
}

func sendTLS(addr, host string, auth smtp.Auth, from string, to []string, msg []byte) error {
	conn, err := tls.Dial("tcp", addr, &tls.Config{ServerName: host, MinVersion: tls.VersionTLS12})
	if err != nil {
		return err
	}
	defer conn.Close()

	client, err := smtp.NewClient(conn, host)
	if err != nil {
		return err
	}
	defer client.Close()

	if auth != nil {
		if ok, _ := client.Extension("AUTH"); ok {
			if err := client.Auth(auth); err != nil {
				return err
			}
		}
	}
	if err := client.Mail(from); err != nil {
		return err
	}
	for _, rcpt := range to {
		if err := client.Rcpt(rcpt); err != nil {
			return err
		}
	}
	w, err := client.Data()
	if err != nil {
		return err
	}
	if _, err := w.Write(msg); err != nil {
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}
	return client.Quit()
}

// Available 探测 SMTP 端口是否可连（测试/启动诊断用）
func Available(host string, port int) bool {
	if host == "" {
		return false
	}
	if port == 0 {
		port = 587
	}
	conn, err := net.Dial("tcp", net.JoinHostPort(host, strconv.Itoa(port)))
	if err != nil {
		return false
	}
	_ = conn.Close()
	return true
}
