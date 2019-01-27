package tghelper

import (
	"encoding/json"
	"fmt"
	"os"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api"
	log "github.com/sirupsen/logrus"
)

// TgHelper is @NsdClientBot command handler.
type TgHelper struct {
	bot             *tgbotapi.BotAPI
	Update          tgbotapi.Update
	commandHandlers map[string](func(update tgbotapi.Update) *tgbotapi.MessageConfig)
}

// New TgHelper instance.
func New(payload string) (instance *TgHelper, ok bool) {
	ok = false
	update, err := parseTgbotBody(payload)
	if err != nil {
		log.Errorf("unable to parse body, %v", err)
		return
	}

	bot, err := tgbotapi.NewBotAPI(os.Getenv("TGBOT_API_TOKEN"))
	if err != nil {
		return
	}

	instance = &TgHelper{
		bot:             bot,
		Update:          update,
		commandHandlers: make(map[string](func(update tgbotapi.Update) *tgbotapi.MessageConfig)),
	}
	ok = true
	return
}

// SendStartResponse sends /start command response.
func (helper *TgHelper) SendStartResponse() (err error) {
	text := fmt.Sprintf("Привет, %s. Выбери действие:", helper.Update.Message.From.String())

	msg := tgbotapi.NewMessage(helper.Update.Message.Chat.ID, text)

	msg.ReplyMarkup = tgbotapi.NewReplyKeyboard(
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("Test"),
		),
	)

	_, err = helper.bot.Send(msg)
	return
}

// AddCommandHandler adds a command collback to the map.
func (helper *TgHelper) AddCommandHandler(commandName string, callback func(update tgbotapi.Update) *tgbotapi.MessageConfig) {
	helper.commandHandlers[commandName] = callback
}

// HandleCommand handles command collback.
func (helper *TgHelper) HandleCommand() bool {
	commandName := helper.Update.Message.Command()
	if len(commandName) > 0 {
		log.Info(commandName)
		msg := helper.commandHandlers[commandName](helper.Update)
		_, err := helper.bot.Send(*msg)
		if err != nil {
			log.Errorf("unable to send '%v' command response: %v", commandName, err)
			return false
		}
		return true
	}
	return true
}

// NoMessage indicates does the bot got a message.
func (helper *TgHelper) NoMessage() bool {
	return helper.Update.Message == nil
}

// IsMessageFromBot indicates whether a message is from bot.
func (helper *TgHelper) IsMessageFromBot() bool {
	return helper.NoMessage() || helper.Update.Message.From.IsBot
}

func parseTgbotBody(body string) (update tgbotapi.Update, err error) {
	log.Info(body)
	err = json.Unmarshal([]byte(body), &update)
	return
}
