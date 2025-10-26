package model

// Habit represents a single habit to track
type Habit struct {
	Name string
	Done bool
}

// HabitList manages a collection of habits
type HabitList struct {
	Habits []Habit
}

// NewHabitList creates a new habit list with default habits
func NewHabitList() *HabitList {
	return &HabitList{
		Habits: []Habit{
			{Name: "drink water", Done: false},
			{Name: "meditate", Done: false},
			{Name: "exercise", Done: false},
		},
	}
}

// Toggle toggles the done status of a habit at the given index
func (hl *HabitList) Toggle(index int) {
	if index >= 0 && index < len(hl.Habits) {
		hl.Habits[index].Done = !hl.Habits[index].Done
	}
}
