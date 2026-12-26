package bot

import (
	"errors"
	"testing"
)

func TestSendMessageToUserDisabledOutsideProduction(t *testing.T) {
	// Bot is nil, so an attempt to really send would panic instead of messaging anyone.
	bot := &TelegramBot{Platform: "Telegram"}
	if err := bot.SendMessageToUser("1", "hello"); !errors.Is(err, ErrSendingDisabled) {
		t.Fatalf("got %v, want ErrSendingDisabled", err)
	}
}

func TestWebhookHasSecret(t *testing.T) {
	if Telegram_Webhook.SecretToken == "" {
		t.Fatal("webhook has no secret token")
	}
	if webhookSecret("a") == webhookSecret("b") {
		t.Fatal("secret does not depend on the bot token")
	}
}
