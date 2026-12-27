// Package adapters holds Adapter-pattern implementations for outbound
// ports: simulated email today, SMTP/SES/OpenSearch/webhooks tomorrow.
package adapters

import (
	"context"
	"log/slog"

	"forgecrm/internal/modules/automation/application"
)

// SimulatedEmailSender records intent instead of sending real mail. It
// delegates persistence to the effects port so the audit trail is queryable.
type SimulatedEmailSender struct {
	effects application.ActionEffects
	log     *slog.Logger
}

func NewSimulatedEmailSender(effects application.ActionEffects, log *slog.Logger) *SimulatedEmailSender {
	return &SimulatedEmailSender{effects: effects, log: log}
}

func (s *SimulatedEmailSender) Send(ctx context.Context, tenantID, to, subject, body string) error {
	s.log.InfoContext(ctx, "simulated email", "tenant_id", tenantID, "to", to, "subject", subject)
	return s.effects.SendEmail(ctx, tenantID, to, subject, body)
}

// NotificationChannelFactory picks a sender by channel name (Factory
// pattern). Only email exists in the MVP; sms/zalo slot in here.
func NotificationChannelFactory(channel string, effects application.ActionEffects, log *slog.Logger) (application.EmailSender, error) {
	switch channel {
	case "email", "":
		return NewSimulatedEmailSender(effects, log), nil
	default:
		return nil, errUnsupportedChannel(channel)
	}
}

type unsupportedChannelError struct{ channel string }

func (e unsupportedChannelError) Error() string {
	return "kênh thông báo chưa hỗ trợ: " + e.channel
}

func errUnsupportedChannel(channel string) error {
	return unsupportedChannelError{channel: channel}
}
