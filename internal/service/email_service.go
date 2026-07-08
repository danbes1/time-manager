package service

import (
	"fmt"
	"net/smtp"
	"time-manager/internal/config"
)

type EmailService struct {
	cfg *config.Config
}

func NewEmailService(cfg config.Config) *EmailService {
	return &EmailService{cfg: &cfg}
}

func (s *EmailService) SendInvitation(toEmail string, eventTitle, description string, startTime string) error {
	if s.cfg.SMTPHost == "" || s.cfg.SMTPUser == "" {
		return nil
	}

	subject := fmt.Sprintf("Subject: Приглашение на мероприятие: %s\n", eventTitle)
	mime := "MIME-version: 1.0;\nContent-Type: text/html; charset=\"UTF-8\";\n\n"

	body := fmt.Sprintf(`
		<html>
		<body style="font-family: sans-serif; color: #1e293b;">
			<div style="max-width: 600px; margin: 0 auto; padding: 24px; border: 1px solid #e2e8f0; rounded-radius: 16px;">
				<h2 style="color: #4f46e5;">Вас пригласили на встречу!</h2>
				<p>Приветствуем!</p>
				<p>Коллега запланировал мероприятие <strong>«%s»</strong> и добавил вас в список участников.</p>
				<div style="background-color: #f8fafc; padding: 16px; border-radius: 12px; margin: 16px 0;">
					<p style="margin: 0;"><strong>Время начала:</strong> %s (локальное время)</p>
					<p style="margin: 8px 0 0 0;"><strong>Повестка:</strong> %s</p>
				</div>
				<p style="font-size: 12px; color: #94a3b8; margin-top: 24px;">Письмо отправлено автоматически системой Тайм-Менеджер.</p>
			</div>
		</body>
		</html>
	`, eventTitle, startTime, description)

	msg := []byte(subject + mime + body)

	auth := smtp.PlainAuth("", s.cfg.SMTPUser, s.cfg.SMTPPassword, s.cfg.SMTPHost)

	addr := fmt.Sprintf("%s:%s", s.cfg.SMTPHost, s.cfg.SMTPPort)
	err := smtp.SendMail(addr, auth, s.cfg.SMTPUser, []string{toEmail}, msg)
	if err != nil {
		return fmt.Errorf("failed to send smtp email: %w", err)
	}

	return nil
}
