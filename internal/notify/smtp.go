package notify

import (
	"errors"
	"fmt"
	"net/smtp"
	"strconv"
)

type SMTPConfig struct {
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Username string `json:"username"`
	Password string `json:"password"`
	From     string `json:"from"`
}

func (c SMTPConfig) Validate() error {
	if c.Host == "" || c.Port <= 0 || c.From == "" {
		return errors.New("smtp host, port, and from address are required")
	}
	return nil
}

func SendEmail(cfg SMTPConfig, to, subject, body string) error {
	if err := cfg.Validate(); err != nil {
		return err
	}
	if to == "" {
		return errors.New("recipient email is required")
	}

	addr := cfg.Host + ":" + strconv.Itoa(cfg.Port)
	var auth smtp.Auth
	if cfg.Username != "" {
		auth = smtp.PlainAuth("", cfg.Username, cfg.Password, cfg.Host)
	}

	msg := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n%s\r\n",
		cfg.From, to, subject, body)

	return smtp.SendMail(addr, auth, cfg.From, []string{to}, []byte(msg))
}
