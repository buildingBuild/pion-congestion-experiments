package cli

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/buildingBuild/pion-congestion-experiments/internal/experiment"
)

func promptMediaConfig(scanner *bufio.Scanner, output io.Writer, mode experiment.Mode, config *experiment.Config) error {
	duration, err := promptDuration(scanner, output, "Media duration", config.Duration)
	if err != nil {
		return err
	}
	config.Duration = duration

	if !includesVideo(mode) {
		return config.Validate()
	}
	fmt.Fprintln(output, "Video source:\n1. Synthetic bytes\n2. Local MP4")
	choice, err := promptString(scanner, output, "Source", "1")
	if err != nil {
		return err
	}
	switch strings.ToLower(choice) {
	case "1", "synthetic":
		config.Video.Source = experiment.SyntheticVideo
	case "2", "file", "mp4":
		config.Video.Source = experiment.FileVideo
		path, err := promptString(scanner, output, "MP4 path", "")
		if err != nil {
			return err
		}
		config.Video.InputPath = strings.Trim(path, "\"'")
		recording, err := promptString(scanner, output, "Save received video as .ivf (blank disables)", "")
		if err != nil {
			return err
		}
		config.Video.RecordPath = strings.Trim(recording, "\"'")
		loop, err := promptString(scanner, output, "Loop video until duration ends? y/n", "n")
		if err != nil {
			return err
		}
		switch strings.ToLower(loop) {
		case "y", "yes":
			config.Video.Loop = true
		case "n", "no":
			config.Video.Loop = false
		default:
			return fmt.Errorf("choose y or n for looping")
		}
		return config.Validate()
	default:
		return fmt.Errorf("choose synthetic or file for the video source")
	}

	startBytes, err := promptInteger(scanner, output, "Starting video bytes per sample", config.Video.InitialPayloadBytes)
	if err != nil {
		return err
	}
	config.Video.InitialPayloadBytes = startBytes

	stepBytes, err := promptInteger(scanner, output, "Video bytes to add at each step (0 disables)", config.Video.PayloadStepBytes)
	if err != nil {
		return err
	}
	config.Video.PayloadStepBytes = stepBytes

	if stepBytes > 0 {
		stepInterval, promptErr := promptDuration(scanner, output, "Increase video bytes every", config.Video.PayloadStepInterval)
		if promptErr != nil {
			return promptErr
		}
		config.Video.PayloadStepInterval = stepInterval
	}

	return config.Validate()
}

func promptString(scanner *bufio.Scanner, output io.Writer, label, fallback string) (string, error) {
	if fallback == "" {
		fmt.Fprintf(output, "%s: ", label)
	} else {
		fmt.Fprintf(output, "%s [%s]: ", label, fallback)
	}
	if !scanner.Scan() {
		return "", io.EOF
	}
	if value := strings.TrimSpace(scanner.Text()); value != "" {
		return value, nil
	}
	return fallback, nil
}

func promptDuration(scanner *bufio.Scanner, output io.Writer, label string, fallback time.Duration) (time.Duration, error) {
	fmt.Fprintf(output, "%s [%s]: ", label, fallback)
	if !scanner.Scan() {
		return 0, io.EOF
	}
	input := strings.TrimSpace(scanner.Text())
	if input == "" {
		return fallback, nil
	}

	value, err := time.ParseDuration(input)
	if err != nil {
		return 0, fmt.Errorf("invalid duration %q (examples: 500ms, 5s, 1m)", input)
	}
	return value, nil
}

func promptInteger(scanner *bufio.Scanner, output io.Writer, label string, fallback int) (int, error) {
	fmt.Fprintf(output, "%s [%d]: ", label, fallback)
	if !scanner.Scan() {
		return 0, io.EOF
	}
	input := strings.TrimSpace(scanner.Text())
	if input == "" {
		return fallback, nil
	}

	value, err := strconv.Atoi(input)
	if err != nil {
		return 0, fmt.Errorf("invalid integer %q", input)
	}
	return value, nil
}
