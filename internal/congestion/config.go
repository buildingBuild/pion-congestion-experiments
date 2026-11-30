package congestion

import "fmt"

const (
	Legacy = "legacy"
	Fixed  = "fixed"
	GCC    = "gcc"
)

type Config struct {
	Mode           string
	InitialBitrate int
	MinBitrate     int
	MaxBitrate     int
}

func (c Config) Validate() error {
	switch c.Mode {
	case Legacy, Fixed, GCC:
	default:
		return fmt.Errorf("unknown controller %q; choose legacy, fixed, or gcc", c.Mode)
	}
	if c.MinBitrate <= 0 || c.MinBitrate > c.InitialBitrate || c.InitialBitrate > c.MaxBitrate || c.MaxBitrate > 100_000_000 {
		return fmt.Errorf("bitrates must satisfy 0 < min-bitrate <= bitrate <= max-bitrate <= 100000000 bits/s")
	}
	return nil
}

func clampBitrate(rate, minimum, maximum int) int {
	return max(minimum, min(rate, maximum))
}
