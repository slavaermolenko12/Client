package main

import (
	"bytes"
	"encoding/json"
	"log"
	"net/http"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type UserState struct {
	Step     string
	Username string
}

var userStates = make(map[int64]*UserState)

func main() {
	bot, err := tgbotapi.NewBotAPI("TELEGRAM_BOT_TOKEN")
	if err != nil {
		log.Fatal(err)
	}

	bot.Debug = true
	log.Printf("Authorized as %s", bot.Self.UserName)

	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	updates := bot.GetUpdatesChan(u)

	for update := range updates {
		if update.Message != nil {
			handleMessage(bot, update.Message)
		}
	}
}

func handleMessage(bot *tgbotapi.BotAPI, msg *tgbotapi.Message) {
	chatID := msg.Chat.ID

	// /start
	if msg.Text == "/start" {
		button := tgbotapi.NewKeyboardButton("Регистрация")
		keyboard := tgbotapi.NewReplyKeyboard(
			tgbotapi.NewKeyboardButtonRow(button),
		)

		message := tgbotapi.NewMessage(chatID, "Нажми кнопку для регистрации")
		message.ReplyMarkup = keyboard
		bot.Send(message)
		return
	}

	// Инициализация состояния
	if _, ok := userStates[chatID]; !ok {
		userStates[chatID] = &UserState{}
	}

	state := userStates[chatID]

	switch msg.Text {

	case "Регистрация":
		state.Step = "username"
		bot.Send(tgbotapi.NewMessage(chatID, "Введите имя пользователя:"))

	default:
		if state.Step == "username" {
			state.Username = msg.Text
			state.Step = "password"
			bot.Send(tgbotapi.NewMessage(chatID, "Введите пароль:"))
			return
		}

		if state.Step == "password" {
			password := msg.Text

			err := sendToMicroservice(state.Username, password)
			if err != nil {
				bot.Send(tgbotapi.NewMessage(chatID, "Ошибка регистрации ❌"))
			} else {
				bot.Send(tgbotapi.NewMessage(chatID, "Регистрация успешна ✅"))
			}

			delete(userStates, chatID)
		}
	}
}

func sendToMicroservice(username, password string) error {
	payload := map[string]string{
		"username": username,
		"password": password,
	}

	body, _ := json.Marshal(payload)

	req, err := http.NewRequest(
		"POST",
		"http://localhost:8080/register",
		bytes.NewBuffer(body),
	)
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return err
	}

	return nil
}
