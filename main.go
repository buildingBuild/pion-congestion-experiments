package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

const defaultTextMessage = "Hello from Peer A"

func main() {
	if len(os.Args) > 1 {
		selection := os.Args[1]
		message := strings.Join(os.Args[2:], " ")
		if message == "" {
			message = defaultTextMessage
		}

		if err := runSelection(selection, message); err != nil {
			fmt.Fprintln(os.Stderr, "Error:", err)
			os.Exit(1)
		}
		return
	}

	runMenu()
}

func runMenu() {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Println("\nWebRTC transfer experiments")
		fmt.Println("1. Text transfer")
		fmt.Println("2. Audio transfer")
		fmt.Println("3. Video transfer")
		fmt.Println("4. Run all")
		fmt.Println("0. Exit")
		fmt.Print("Choose an option: ")

		if !scanner.Scan() {
			return
		}

		selection := strings.TrimSpace(scanner.Text())
		if selection == "0" || strings.EqualFold(selection, "exit") {
			return
		}

		message := defaultTextMessage
		if selection == "1" || strings.EqualFold(selection, "text") {
			fmt.Print("Message from Peer A: ")
			if !scanner.Scan() {
				return
			}
			if enteredMessage := strings.TrimSpace(scanner.Text()); enteredMessage != "" {
				message = enteredMessage
			}
		}

		if err := runSelection(selection, message); err != nil {
			fmt.Println("Error:", err)
		}
	}
}

func runSelection(selection, message string) error {
	switch strings.ToLower(strings.TrimSpace(selection)) {
	case "1", "text":
		return runTextExperiment(message)
	case "2", "audio":
		return runAudioExperiment()
	case "3", "video":
		return runVideoExperiment()
	case "4", "all":
		if err := runTextExperiment(message); err != nil {
			return fmt.Errorf("text experiment: %w", err)
		}
		if err := runAudioExperiment(); err != nil {
			return fmt.Errorf("audio experiment: %w", err)
		}
		if err := runVideoExperiment(); err != nil {
			return fmt.Errorf("video experiment: %w", err)
		}
		return nil
	default:
		return fmt.Errorf("unknown option %q; choose text, audio, video, or all", selection)
	}
}
