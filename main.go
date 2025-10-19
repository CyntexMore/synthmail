package synthmail

import (
	"fmt"
	"net/smtp"
)

type Client struct {
	Host     string
	Port     string
	From     string
	Password string
}

func New(host, port, from, password string) *Client {
	return &Client{host, port, from, password}
}

func (m *Client) Send(to, subject, body string) error {
	msg := []byte(fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\n\r\n%s",
		m.From, to, subject, body))

	auth := smtp.PlainAuth("", m.From, m.Password, m.Host)
	return smtp.SendMail(m.Host+":"+m.Port, auth, m.From, []string{to}, msg)
}
