package main

import (
	"testing"
	"time"
)

func Test_millisecondToHMSMS(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		nanoseconds time.Duration
		want        *DisplayTime
	}{
		// TODO: Add test cases.
		{name: "under 1 second",
			nanoseconds: 500 * time.Millisecond,
			want: &DisplayTime{
				hours:        0,
				minutes:      0,
				seconds:      0,
				milliseconds: 500,
			}},
		{name: "1 second",
			nanoseconds: time.Second,
			want: &DisplayTime{
				hours:        0,
				minutes:      0,
				seconds:      1,
				milliseconds: 0,
			}},
		// {name: "1 hour",
		// 	nanoseconds: time.Hour,
		// 	want: &DisplayTime{
		// 		hours:        1,
		// 		minutes:      0,
		// 		seconds:      0,
		// 		milliseconds: 0,
		// 	}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := millisecondToHMSMS(tt.nanoseconds)
			// TODO: update the condition below to compare got with tt.want.
			if !(got.hours == tt.want.hours &&
				got.minutes == tt.want.minutes &&
				got.seconds == tt.want.seconds &&
				got.milliseconds == tt.want.milliseconds) {
				t.Errorf("millisecondToHMSMS() = %v, want %v", got, tt.want)
			}
		})
	}
}
