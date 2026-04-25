package main

import (
	"encoding/json"
	"os"
)

func saveHabits(habits map[string]bool) {
	data, _ := json.Marshal(habits)
	os.WriteFile("habits.json", data, 0644)
}

func loadHabits() map[string]bool {
	data, err := os.ReadFile("habits.json")
	if err != nil {
		return make(map[string]bool)
	}
	habits := make(map[string]bool)
	json.Unmarshal(data, &habits)
	return habits
}

func saveStreaks(streaks map[string]int) {
	data, _ := json.Marshal(streaks)
	os.WriteFile("streaks.json", data, 0644)
}

func loadStreaks() map[string]int {
	data, err := os.ReadFile("streaks.json")
	if err != nil {
		return make(map[string]int)
	}
	streaks := make(map[string]int)
	json.Unmarshal(data, &streaks)
	return streaks
}
