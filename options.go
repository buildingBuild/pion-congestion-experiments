package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"
)

const (
	defaultMediaDuration     = 2 * time.Second
	defaultVideoStartBytes   = 4000
	defaultVideoStepBytes    = 1000
	defaultVideoStepInterval = time.Second
)

type experimentOptions struct {
	textMessage       string
	mediaDuration     time.Duration
	videoStartBytes   int
	videoStepBytes    int
	videoStepInterval time.Duration
}

func defaultExperimentOptions() experimentOptions {
	return experimentOptions{
		textMessage:       defaultTextMessage,
		mediaDuration:     defaultMediaDuration,
		videoStartBytes:   defaultVideoStartBytes,
		videoStepBytes:    defaultVideoStepBytes,
		videoStepInterval: defaultVideoStepInterval,
	}
}

func parseCommandLine(arguments []string) (string, experimentOptions, error) {
	if len(arguments) == 0 {
		return "", experimentOptions{}, fmt.Errorf("a transfer mode is required")
	}

	selection := arguments[0]
	options := defaultExperimentOptions()
	flags := flag.NewFlagSet("pion-congestion-experiments", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.DurationVar(&options.mediaDuration, "duration", options.mediaDuration, "audio/video transmission duration")
	flags.StringVar(&options.textMessage, "message", options.textMessage, "text sent by Peer A")
	flags.IntVar(&options.videoStartBytes, "video-start-bytes", options.videoStartBytes, "initial bytes in each video sample")
	flags.IntVar(&options.videoStepBytes, "video-step-bytes", options.videoStepBytes, "bytes added to each video sample at every step")
	flags.DurationVar(&options.videoStepInterval, "video-step-every", options.videoStepInterval, "interval between video payload increases")

	if err := flags.Parse(arguments[1:]); err != nil {
		return "", experimentOptions{}, err
	}

	// Preserve the original convenient form: go run . text hello from A
	if remaining := flags.Args(); len(remaining) > 0 {
		options.textMessage = strings.Join(remaining, " ")
	}

	if err := options.validate(); err != nil {
		return "", experimentOptions{}, err
	}

	return selection, options, nil
}

func (options experimentOptions) validate() error {
	if options.mediaDuration <= 0 {
		return fmt.Errorf("duration must be greater than zero")
	}
	if options.videoStartBytes <= 0 {
		return fmt.Errorf("video-start-bytes must be greater than zero")
	}
	if options.videoStepBytes < 0 {
		return fmt.Errorf("video-step-bytes cannot be negative")
	}
	if options.videoStepBytes > 0 && options.videoStepInterval <= 0 {
		return fmt.Errorf("video-step-every must be greater than zero when video-step-bytes is enabled")
	}

	return nil
}

func isTextSelection(selection string) bool {
	selection = strings.ToLower(strings.TrimSpace(selection))
	return selection == "1" || selection == "text" || selection == "4" || selection == "all"
}

func isMediaSelection(selection string) bool {
	selection = strings.ToLower(strings.TrimSpace(selection))
	return selection == "2" || selection == "audio" || selection == "3" || selection == "video" ||
		selection == "4" || selection == "all"
}

func isVideoSelection(selection string) bool {
	selection = strings.ToLower(strings.TrimSpace(selection))
	return selection == "3" || selection == "video" || selection == "4" || selection == "all"
}

func promptForMediaOptions(scanner *bufio.Scanner, selection string, options *experimentOptions) error {
	duration, err := promptDuration(scanner, "Media duration", options.mediaDuration)
	if err != nil {
		return err
	}
	options.mediaDuration = duration

	if !isVideoSelection(selection) {
		return options.validate()
	}

	startBytes, err := promptInteger(scanner, "Starting video bytes per sample", options.videoStartBytes)
	if err != nil {
		return err
	}
	options.videoStartBytes = startBytes

	stepBytes, err := promptInteger(scanner, "Video bytes to add at each step (0 disables)", options.videoStepBytes)
	if err != nil {
		return err
	}
	options.videoStepBytes = stepBytes

	if stepBytes > 0 {
		stepInterval, promptErr := promptDuration(scanner, "Increase video bytes every", options.videoStepInterval)
		if promptErr != nil {
			return promptErr
		}
		options.videoStepInterval = stepInterval
	}

	return options.validate()
}

func promptDuration(scanner *bufio.Scanner, label string, fallback time.Duration) (time.Duration, error) {
	fmt.Printf("%s [%s]: ", label, fallback)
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

func promptInteger(scanner *bufio.Scanner, label string, fallback int) (int, error) {
	fmt.Printf("%s [%d]: ", label, fallback)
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
