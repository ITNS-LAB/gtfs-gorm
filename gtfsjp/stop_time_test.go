package gtfsjp

import "testing"

func TestShouldExcludeStopTimeTrip(t *testing.T) {
	tests := []struct {
		name   string
		tripID string
		want   bool
	}{
		{name: "weekday route 901", tripID: "平日_17時55分_系統901", want: true},
		{name: "holiday route 901", tripID: "土日祝_17時55分_系統901", want: true},
		{name: "new year route 901", tripID: "年末・年始_17時55分_系統901", want: true},
		{name: "weekday route 905", tripID: "平日_19時20分_系統905", want: true},
		{name: "holiday route 905", tripID: "土日祝_19時20分_系統905", want: true},
		{name: "new year route 905", tripID: "年末・年始_19時20分_系統905", want: true},
		{name: "airport route", tripID: "平日_16時40分_系統258", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := shouldExcludeStopTimeTrip(tt.tripID); got != tt.want {
				t.Fatalf("shouldExcludeStopTimeTrip(%q) = %t, want %t", tt.tripID, got, tt.want)
			}
		})
	}
}
