package external

import (
	"context"
	"fmt"
	"your-girlfriend-golang/internal/utils"
)

type EmailSmtpServer struct {
	from string
	port int16
}

func NewEmailSmtpServer(envConfig utils.EnvConfig) *EmailSmtpServer {
	return &EmailSmtpServer{
		from: envConfig.GetFromEmail(),
		port: 4444,
	}
}

func (e *EmailSmtpServer) Send(ctx context.Context, to string, subject string, body string) error {
	fmt.Println(e.from, to, subject, body)
	return nil
}
