package main

import (
	"strconv"

	tele "gopkg.in/telebot.v4"
)

// Function for get
func getHabits(habits map[string]bool, streaks map[string]int) string {
	var result string
	for key := range habits {
		result += key + " - " + strconv.Itoa(streaks[key]) + " days" + "\n"
	}
	return result
}

// Function for add
func addHabits(habits map[string]bool, c tele.Context) error {
	habit := c.Message().Payload
	if habit == "" {
		return c.Send("Add habit: /add habit")
	}
	habits[habit] = true
	saveHabits(habits)
	return c.Send("✅ Added: " + habit)
}

// Function for del
func delHabits(habits map[string]bool, c tele.Context) error {
	habit := c.Message().Payload
	if habit == "" {
		return c.Send("To remove the habit: /del habit")
	}
	delete(habits, habit)
	saveHabits(habits)
	return c.Send("❌ Habit " + habit + " deleted!")
}

// Function for done
func doneHabits(habits map[string]bool, streaks map[string]int, c tele.Context) error {
	habit := c.Message().Payload
	if habit == "" {
		return c.Send("To make a streak: /done habit")
	}
	if _, ok := habits[habit]; !ok {
		return c.Send("❌ There is no such habit, first /add")
	}
	streaks[habit]++
	saveStreaks(streaks)
	return c.Send("🔥 Streak of \"" + habit + "\": " + strconv.Itoa(streaks[habit]) + " days")
}
