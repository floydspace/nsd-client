package tghelper

import (
	"testing"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api"
	log "github.com/sirupsen/logrus"
)

func TestTg(t *testing.T) {
	tg, ok := New(`{
		"message": {
			"text": "/test", 
			"entities": [{"type": "bot_command", "offset": 0, "length": 5}]
		}
	}`)
	if !ok {
		t.FailNow()
	}
	tg.AddCommandHandler("test", func(update tgbotapi.Update) *tgbotapi.MessageConfig {
		log.Info(update)
		msg := tgbotapi.NewMessage(391551269, "test1")
		return &msg
	})
	tg.AddCommandHandler("test", func(update tgbotapi.Update) *tgbotapi.MessageConfig {
		log.Info(update)
		msg := tgbotapi.NewMessage(391551269, "test2")
		return &msg
	})
	ok = tg.HandleCommand()
	if !ok {
		t.FailNow()
	}
}
