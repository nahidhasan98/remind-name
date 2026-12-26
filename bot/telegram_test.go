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
