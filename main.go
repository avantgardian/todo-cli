package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"text/tabwriter"
)

// Task represents a single to-do item
type Task struct {
	ID          int    `json:"id"`
	Description string `json:"description"`
	Completed   bool   `json:"completed"`
}

const fileName = "tasks.json"

func main() {
	tasks, err := loadTasks()
	if err != nil {
		fmt.Printf("Error loading tasks: %v\n", err)
		os.Exit(1)
	}

	if len(os.Args) > 1 {
		// CLI Mode: Pass arguments starting from the command (index 1)
		handleCommand(tasks, os.Args[1:])
		return
	}

	// Interactive Mode
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Println("Welcome to Todo CLI Interactive Mode!")
	fmt.Println("Type 'exit' to quit, or commands like 'list', 'add <task>', 'complete <id>'")

	for {
		fmt.Print("> ")
		if !scanner.Scan() {
			break
		}
		input := scanner.Text()
		parts := strings.Fields(input) // Split by whitespace
		if len(parts) == 0 {
			continue
		}

		if parts[0] == "exit" {
			fmt.Println("Bye!")
			break
		}

		// Update tasks with the result of the command
		tasks = handleCommand(tasks, parts)
	}
}

func handleCommand(tasks []Task, args []string) []Task {
	if len(args) == 0 {
		return tasks
	}

	command := args[0]

	switch command {
	case "add":
		if len(args) < 2 {
			fmt.Println("Error: Missing task description")
			return tasks
		}
		description := args[1]

		id := 1
		if len(tasks) > 0 {
			id = tasks[len(tasks)-1].ID + 1
		}

		newTask := Task{
			ID:          id,
			Description: description,
			Completed:   false,
		}
		tasks = append(tasks, newTask)
		saveTasks(tasks)
		fmt.Printf("Task added: %s (ID: %d)\n", description, id)

	case "list":
		if len(tasks) == 0 {
			fmt.Println("No tasks found.")
			return tasks
		}

		w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
		fmt.Fprintln(w, "ID\tTask\tStatus")
		for _, task := range tasks {
			status := "Pending"
			color := "\033[31m" // Red
			if task.Completed {
				status = "Done"
				color = "\033[32m" // Green
			}
			reset := "\033[0m"
			fmt.Fprintf(w, "%d\t%s\t%s%s%s\n", task.ID, task.Description, color, status, reset)
		}
		w.Flush()

	case "complete":
		if len(args) < 2 {
			fmt.Println("Error: Missing task ID")
			return tasks
		}
		id, err := strconv.Atoi(args[1])
		if err != nil {
			fmt.Println("Error: Invalid ID. Please provide a number.")
			return tasks
		}

		found := false
		for i, task := range tasks {
			if task.ID == id {
				tasks[i].Completed = true
				found = true
				break
			}
		}

		if !found {
			fmt.Printf("Task with ID %d not found.\n", id)
			return tasks
		}

		saveTasks(tasks)
		fmt.Printf("Task %d marked as complete.\n", id)

	case "delete":
		if len(args) < 2 {
			fmt.Println("Error: Missing task ID")
			return tasks
		}
		id, err := strconv.Atoi(args[1])
		if err != nil {
			fmt.Println("Error: Invalid ID. Please provide a number.")
			return tasks
		}

		found := false
		for i, task := range tasks {
			if task.ID == id {
				tasks = append(tasks[:i], tasks[i+1:]...)
				found = true
				break
			}
		}

		if !found {
			fmt.Printf("Task with ID %d not found.\n", id)
			return tasks
		}

		saveTasks(tasks)
		fmt.Printf("Task %d deleted.\n", id)

	default:
		fmt.Println("Unknown command")
	}
	return tasks
}

func loadTasks() ([]Task, error) {
	if _, err := os.Stat(fileName); os.IsNotExist(err) {
		return []Task{}, nil
	}

	file, err := os.ReadFile(fileName)
	if err != nil {
		return nil, err
	}

	var tasks []Task
	err = json.Unmarshal(file, &tasks)
	if err != nil {
		return nil, err
	}

	return tasks, nil
}

func saveTasks(tasks []Task) error {
	data, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(fileName, data, 0644)
}
