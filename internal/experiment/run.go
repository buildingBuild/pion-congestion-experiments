package experiment

import (
	"fmt"
	"io"
)

func Run(mode Mode, config Config, output io.Writer) error {
	if err := config.Validate(); err != nil {
		return err
	}
	config.Metrics.Output = output
	switch mode {
	case Text:
		return runText(config.Message, output)
	case Audio:
		return runAudio(config.Duration, output)
	case Video:
		return runVideo(config, output)
	case All:
		if err := runText(config.Message, output); err != nil {
			return fmt.Errorf("text experiment: %w", err)
		}
		if err := runAudio(config.Duration, output); err != nil {
			return fmt.Errorf("audio experiment: %w", err)
		}
		if err := runVideo(config, output); err != nil {
			return fmt.Errorf("video experiment: %w", err)
		}
		return nil
	default:
		return fmt.Errorf("unknown option %q; choose text, audio, video, or all", mode)
	}
}
