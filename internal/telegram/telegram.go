package telegram

import (
	"github.com/mohammaddv/telegram-game/internal/service"
	"github.com/mohammaddv/telegram-game/internal/telegram/teleprompt"
	"github.com/sirupsen/logrus"
	"gopkg.in/telebot.v3"
	"time"
	"github.com/mohammaddv/telegram-game/internal/machmaking"
)

type Telegram struct {
	App        *service.App
	bot        *telebot.Bot
	TelePrompt *TelePrompt.TelePrompt
	mm         machmaking.Matchmaking
}

func NewTelegram(app *service.App, mm machmaking.Matchmaking, apiKey string) (*Telegram, error) {
	
	t := &Telegram{
		App:        app,
		TelePrompt: TelePrompt.NewTelePrompt(),
		mm: mm,
	}

	pref := telebot.Settings{
		Token:  apiKey,
		Poller: &telebot.LongPoller{Timeout: 60 * time.Second},
		OnError: t.OnError,
	}

	bot, err := telebot.NewBot(pref)

	t.bot = bot

	if err != nil {
		logrus.WithError(err).Errorln("failed to create bot")
		return nil, err
	}

	

	t.setupHandlers()

	return t, nil

}

func (t *Telegram) Start() {
	t.bot.Start()
}
