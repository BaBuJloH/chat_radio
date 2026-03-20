package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/fatih/color"
	"github.com/google/uuid"
	"github.com/nats-io/nats.go"
)

type Message struct {
	UUID      string    `json:"uuid"`
	Username  string    `json:"username"`
	Text      string    `json:"text"`
	Timestamp time.Time `json:"timestamp"`
}

func main() {

	dbConnect()

	nc, err := nats.Connect("nats://127.0.0.1:4222") // изменил url
	if err != nil {
		log.Fatal("Connection error: ", err)
	}
	defer nc.Close()

	js, err := nc.JetStream()
	if err != nil {
		log.Fatal("JetStream error: ", err)
	}

	js.AddStream(&nats.StreamConfig{
		Name:     "CHAT_STREAM",
		Subjects: []string{"chat.room"},
		MaxAge:   time.Hour * 24,
	})

	fmt.Println("Ты кто по жизни? Назовись. ")
	reader := bufio.NewReader(os.Stdin)
	username, _ := reader.ReadString('\n')
	username = strings.TrimSpace(username)
	userUUID := uuid.NewString()

	sub, err := js.Subscribe("chat.room", func(msg *nats.Msg) {
		var recievedMessage Message
		if err := json.Unmarshal(msg.Data, &recievedMessage); err != nil {
			log.Println("Ошибка дисериализации: ", err.Error())
		}

		if recievedMessage.UUID == userUUID { // что бы пользоватлю не приходили его же сообщения
			return
		}

		yellow := color.New(color.FgYellow).SprintFunc()
		red := color.New(color.FgRed).SprintFunc()

		fmt.Printf(
			"\n[%s] %s: %s\n",
			yellow(recievedMessage.Timestamp.Format("15:04:05")),
			red(recievedMessage.Username),
			recievedMessage.Text,
		)
		msg.Ack()
	}, nats.AckExplicit())
	if err != nil {
		log.Fatal("Subscriber error: ", err)
	}
	defer sub.Unsubscribe()

	fmt.Println("Вы в чате, для выхода - выходите...")
	for {
		fmt.Println("> ")
		text, _ := reader.ReadString('\n')
		text = strings.TrimSpace(text)

		if text == "" {
			continue
		}
		message := Message{
			UUID:      userUUID,
			Username:  username,
			Text:      text,
			Timestamp: time.Now(),
		}

		msgData, err := json.Marshal(message)
		if err != nil {
			log.Fatal("Marshal error: ", err)
		}
		_, err = js.Publish("chat.room", msgData)
		if err != nil {
			log.Fatal("Publish error: ", err)
		}
	}

}

func dbConnect() {
	pool, err := pgxpool.New(context.Background(), "postgres://postgres:1234@localhost:5432/chat")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Database connect successfuly!")
	defer pool.Close()

	row := pool.QueryRow(context.Background(), "SELECT COUNT(*) FROM users")
	var count int
	if err := row.Scan(&count); err != nil {
		log.Fatal(err)
	}
	fmt.Println("Пользвателей в системе: ", count)
}
