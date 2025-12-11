package telegram

import (
	"context"
	"time"
	"gopkg.in/telebot.v3"
	"errors"
	"github.com/mohammaddv/telegram-game/internal/machmaking"
	"fmt"
)

func (t *Telegram) joinMatchmaking(c telebot.Context) error {
	msg, err := t.Input(c, InputContext{
		Prompt: "Do you want to start a game?",
		Validator: chooseValidator(ConfirmText, DeclineText),
	})

	if err != nil {
		return err
	}

	if msg.Text == DeclineText {
		return t.myInfo(c)
	}

	lobby, _, err := t.mm.Join(context.Background(), c.Sender().ID, 10*time.Second)

	if err != nil {
		if errors.Is(err, machmaking.ErrTimeout) {
			c.Send("Timeout, please try again after 2 minutes")
			return t.myInfo(c)
		}
		return err
	}

	return c.Reply(fmt.Sprintf("You have joined the lobby: %s", lobby.ID))
}