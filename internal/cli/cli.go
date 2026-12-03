package cli

import (
	"bufio"
	"fmt"
	"io"
	"strings"

	"github.com/buildingBuild/pion-congestion-experiments/internal/experiment"
)

func Run(args []string, input io.Reader, output io.Writer) error {
	if len(args) == 0 {
		return runMenu(input, output)
	}
	mode, config, err := parseArgs(args)
	if err != nil {
		return err
	}
	return experiment.Run(mode, config, output)
}

func runMenu(input io.Reader, output io.Writer) error {
	scanner := bufio.NewScanner(input)
	for {
		fmt.Fprintln(output, "\nWebRTC transfer experiments\n1. Text transfer\n2. Audio transfer\n3. Video transfer\n4. Run all\n0. Exit")
		fmt.Fprint(output, "Choose an option: ")
		if !scanner.Scan() {
			return scanner.Err()
		}
		value := strings.TrimSpace(scanner.Text())
		if value == "0" || strings.EqualFold(value, "exit") {
			return nil
		}
		mode, err := parseMode(value)
		if err != nil {
			fmt.Fprintln(output, "Error:", err)
			continue
		}
		config := experiment.DefaultConfig()
		if includesText(mode) {
			fmt.Fprint(output, "Message from Peer A: ")
			if !scanner.Scan() {
				return scanner.Err()
			}
			if message := strings.TrimSpace(scanner.Text()); message != "" {
				config.Message = message
			}
		}
		if mode != experiment.Text {
			if err := promptMediaConfig(scanner, output, mode, &config); err != nil {
				if err == io.EOF {
					return scanner.Err()
				}
				fmt.Fprintln(output, "Error:", err)
				continue
			}
		}
		if err := experiment.Run(mode, config, output); err != nil {
			fmt.Fprintln(output, "Error:", err)
		}
	}
}
