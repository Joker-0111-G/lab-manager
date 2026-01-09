package utils

import (
	"fmt"
	"lab-manager/internal/config"
	"net/smtp"
)

func SendEmail(to, subject, body string) error {
	from := config.AppConfig.SMTP.User
	pass := config.AppConfig.SMTP.Password
	host := config.AppConfig.SMTP.Host
	port := config.AppConfig.SMTP.Port

	msg := "From: " + from + "\n" +
		"To: " + to + "\n" +
		"Subject: " + subject + "\n\n" +
		body

	auth := smtp.PlainAuth("", from, pass, host)
	addr := fmt.Sprintf("%s:%d", host, port)

	return smtp.SendMail(addr, auth, from, []string{to}, []byte(msg))
}