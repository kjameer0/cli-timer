package main

import (
	"fmt"
	"time"
)

const clear = "\033[2K\r"

func main() {
	start := time.Now()

	ticker := time.NewTicker(time.Second / 60) // 60 updates per second
	defer ticker.Stop()

	for range ticker.C {
		elapsed := time.Since(start)
		h, m, s, ms := expandTime(elapsed)

		// \r moves to line start, so no need for clear on every frame
		fmt.Printf("\r%02d:%02d:%02d.%03d", h, m, s, ms)
	}
}

func expandTime(d time.Duration) (int, int, int, int) {
	h := int(d / time.Hour)
	d %= time.Hour
	m := int(d / time.Minute)
	d %= time.Minute
	s := int(d / time.Second)
	d %= time.Second
	ms := int(d / time.Millisecond)
	return h, m, s, ms
}
