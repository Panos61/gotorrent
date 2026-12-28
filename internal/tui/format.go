package tui

import "fmt"

// humanBytes formats a byte count using binary (IEC) units, e.g. "3.9 GiB".
func humanBytes(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for x := n / unit; x >= unit; x /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %ciB", float64(n)/float64(div), "KMGTPE"[exp])
}

// humanRate formats a bytes-per-second rate, e.g. "3.9 GiB/s".
func humanRate(bytesPerSec int64) string {
	return humanBytes(bytesPerSec) + "/s"
}
