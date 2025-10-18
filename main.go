package main

import (
	"fmt"
	"time"
)

func main() {
	// create a *time.Location one hour (3600 seconds) east of UTC.
	var t time.Duration = time.Duration(time.Now().UnixNano())
	fmt.Println(millisecondToHMSMS(t))
	// fmt.Println(t2)))
}

type DisplayTime struct {
	hours        int64
	minutes      int64
	seconds      int64
	milliseconds int64
}

func (d *DisplayTime) String() string {
	return fmt.Sprintf("%v: %v: %v: %v", d.hours, d.minutes, d.seconds, d.milliseconds)
}

// ms to hours, minutes, seconds, milliseconds
func millisecondToHMSMS(nanoseconds time.Duration) *DisplayTime {
	hours := int64(nanoseconds.Hours())
	nanoseconds -= time.Duration(hours)
	minutes := int64(nanoseconds.Minutes())
	nanoseconds -= time.Duration(minutes)
	seconds := int64(nanoseconds.Seconds())
	nanoseconds -= time.Duration(seconds)
	milliseconds := int64(nanoseconds.Milliseconds())
	return &DisplayTime{
		hours:        int64(hours),
		minutes:      int64(minutes),
		seconds:      int64(seconds),
		milliseconds: (milliseconds)}
}
