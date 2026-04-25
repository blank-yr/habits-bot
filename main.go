package main

import (
	"log"
	"os"
	"time"

	tele "gopkg.in/telebot.v4"
)

func main() {

	// Settings
	pref := tele.Settings{
		Token:  os.Getenv("BOT_TOKEN"),
		Poller: &tele.LongPoller{Timeout: 10 * time.Second},
	}

	b, err := tele.NewBot(pref)
	if err != nil {
		log.Fatal(err)
		return
	}

	habits := loadHabits()
	streaks := loadStreaks()

	// For menu
	menu := &tele.ReplyMarkup{}
	btnAdd := menu.Data("➕ Add habit", "add")
	btnInfo := menu.Data("📒 My habits", "info")
	btnDone := menu.Data("🔥 Done habit", "done")
	btnDel := menu.Data("❌ Delete habit", "del")

	menu.Inline(
		menu.Row(btnAdd, btnInfo),
		menu.Row(btnDone, btnDel),
	)

	// Add habit
	b.Handle("/add", func(c tele.Context) error {
		return addHabits(habits, c)
	})

	// Delete habit
	b.Handle("/del", func(c tele.Context) error {
		return delHabits(habits, c)
	})

	// Done habit
	b.Handle("/done", func(c tele.Context) error {
		return doneHabits(habits, streaks, c)
	})

	// Info of habits
	b.Handle("/info", func(c tele.Context) error {
		return c.Send("📒 Habits:\n" + getHabits(habits, streaks))
	})

	// Habiter menu
	b.Handle("/menu", func(c tele.Context) error {
		return c.Send("Choose:", menu)
	})

	b.Handle(&btnAdd, func(c tele.Context) error {
		return c.Send("Write the name of the habit in the format:\n/add habit")
	})

	b.Handle(&btnInfo, func(c tele.Context) error {
		return c.Send("📒 Habits:\n" + getHabits(habits, streaks))
	})

	b.Handle(&btnDone, func(c tele.Context) error {
		return c.Send("Write the name of the habit in the format:\n/done habit")
	})

	b.Handle(&btnDel, func(c tele.Context) error {
		return c.Send("Write the name of the habit in the format:\n/del habit")
	})
	b.Start()
}
