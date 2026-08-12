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
		selection, options, err := parseCommandLine(os.Args[1:])
		if err != nil {
			fmt.Fprintln(os.Stderr, "Error:", err)
			os.Exit(1)
		}

		if err := runSelection(selection, options); err != nil {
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

		options := defaultExperimentOptions()
		if isTextSelection(selection) {
			fmt.Print("Message from Peer A: ")
			if !scanner.Scan() {
				return
			}
			if enteredMessage := strings.TrimSpace(scanner.Text()); enteredMessage != "" {
				options.textMessage = enteredMessage
			}
		}
		if isMediaSelection(selection) {
			if err := promptForMediaOptions(scanner, selection, &options); err != nil {
				fmt.Println("Error:", err)
				continue
			}
		}

		if err := runSelection(selection, options); err != nil {
			fmt.Println("Error:", err)
		}
	}
}

func runSelection(selection string, options experimentOptions) error {
	switch strings.ToLower(strings.TrimSpace(selection)) {
	case "1", "text":
		return runTextExperiment(options.textMessage)
	case "2", "audio":
		return runAudioExperiment(options.mediaDuration)
	case "3", "video":
		return runVideoExperiment(options)
	case "4", "all":
		if err := runTextExperiment(options.textMessage); err != nil {
			return fmt.Errorf("text experiment: %w", err)
		}
		if err := runAudioExperiment(options.mediaDuration); err != nil {
			return fmt.Errorf("audio experiment: %w", err)
		}
		if err := runVideoExperiment(options); err != nil {
			return fmt.Errorf("video experiment: %w", err)
		}
		return nil
	default:
		return fmt.Errorf("unknown option %q; choose text, audio, video, or all", selection)
	}
}
