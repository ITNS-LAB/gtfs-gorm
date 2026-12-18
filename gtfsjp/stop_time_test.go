package gtfsjp

import (
	"encoding/csv"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestParseGTFSStopTime(t *testing.T) {
	tests := []struct {
		value       string
		wantExclude bool
		wantError   bool
	}{
		{"23:59:59", false, false},
		{"24:00:00", true, false},
		{"24:10:00", true, false},
		{"25:30:00", true, false},
		{"100:00:00", true, false},
		{"23:60:00", false, true},
		{"23:00:60", false, true},
		{"24:60:00", false, true},
		{"23:00:00extra", false, true},
		{"invalid", false, true},
	}
	for _, tt := range tests {
		t.Run(tt.value, func(t *testing.T) {
			_, excluded, err := parseGTFSStopTime(tt.value)
			if (err != nil) != tt.wantError || excluded != tt.wantExclude {
				t.Fatalf("parseGTFSStopTime(%q): excluded = %t, err = %v; want excluded = %t, error = %t", tt.value, excluded, err, tt.wantExclude, tt.wantError)
			}
		})
	}
}

func TestParseStopTimesRejectsInvalidTimes(t *testing.T) {
	tests := []struct {
		name       string
		arrival    string
		departure  string
		wantColumn string
	}{
		{"invalid arrival minute", "23:60:00", "23:00:00", "arrival_time"},
		{"invalid departure second", "23:00:00", "23:00:60", "departure_time"},
		{"invalid 24 hour time", "24:60:00", "23:00:00", "arrival_time"},
		{"invalid time in excluded trip", "23:60:00", "24:00:00", "arrival_time"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "stop_times.txt")
			data := "trip_id,arrival_time,departure_time,stop_id,stop_sequence\n" +
				"trip," + tt.arrival + "," + tt.departure + ",A,1\n"
			if err := os.WriteFile(path, []byte(data), 0600); err != nil {
				t.Fatal(err)
			}
			for _, parser := range []struct {
				name string
				fn   func(string) error
			}{
				{"regular", func(path string) error { _, err := ParseStopTimes(path); return err }},
				{"geom", func(path string) error { _, err := ParseStopTimesGeom(path); return err }},
			} {
				t.Run(parser.name, func(t *testing.T) {
					if err := parser.fn(path); err == nil || !strings.Contains(err.Error(), tt.wantColumn) {
						t.Fatalf("got error %v, want invalid %s error", err, tt.wantColumn)
					}
				})
			}
		})
	}
}

func TestParseStopTimesExcludesEntireOvernightTrips(t *testing.T) {
	path := filepath.Join(t.TempDir(), "stop_times.txt")
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	writer := csv.NewWriter(file)
	rows := [][]string{
		{"trip_id", "arrival_time", "departure_time", "stop_id", "stop_sequence"},
		{"new arrival", "23:00:00", "23:01:00", "A", "1"},
		{"keep", "23:59:59", "23:59:59", "B", "1"},
		{"new departure", "23:00:00", "23:01:00", "C", "1"},
		{"new arrival", "24:00:00", "23:01:00", "D", "2"},
		{"new departure", "23:30:00", "24:10:00", "E", "2"},
		{"new later hour", "25:30:00", "25:31:00", "F", "1"},
		{"平日_17時55分_系統901", "24:00:00", "24:00:00", "G", "1"},
		{"土日祝_17時55分_系統901", "24:00:00", "24:00:00", "H", "1"},
		{"年末・年始_17時55分_系統901", "24:00:00", "24:00:00", "I", "1"},
		{"平日_19時20分_系統905", "24:00:00", "24:00:00", "J", "1"},
		{"土日祝_19時20分_系統905", "24:00:00", "24:00:00", "K", "1"},
		{"年末・年始_19時20分_系統905", "24:00:00", "24:00:00", "L", "1"},
		{"平日_17時55分_系統901", "23:00:00", "23:01:00", "M", "2"},
	}
	for _, row := range rows {
		if err := writer.Write(row); err != nil {
			t.Fatal(err)
		}
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}

	stopTimes, err := ParseStopTimes(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(stopTimes) != 1 || stopTimes[0].TripId != "keep" || stopTimes[0].StopId != "B" {
		t.Fatalf("ParseStopTimes returned unexpected rows: %+v", stopTimes)
	}

	geomStopTimes, err := ParseStopTimesGeom(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(geomStopTimes) != len(stopTimes) {
		t.Fatalf("ParseStopTimesGeom returned %d rows, want %d", len(geomStopTimes), len(stopTimes))
	}
	for i, got := range geomStopTimes {
		if !reflect.DeepEqual(StopTime(got), stopTimes[i]) {
			t.Fatalf("ParseStopTimesGeom row %d = %+v, want %+v", i, got, stopTimes[i])
		}
	}
}

func TestParseStopTimesKeepsFormerlyExcludedIDWithNormalTimes(t *testing.T) {
	path := filepath.Join(t.TempDir(), "stop_times.txt")
	data := "trip_id,arrival_time,departure_time,stop_id,stop_sequence\n" +
		"平日_17時55分_系統901,23:00:00,23:01:00,A,1\n"
	if err := os.WriteFile(path, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	for _, parse := range []struct {
		name string
		fn   func(string) (int, error)
	}{
		{"regular", func(path string) (int, error) {
			rows, err := ParseStopTimes(path)
			return len(rows), err
		}},
		{"geom", func(path string) (int, error) {
			rows, err := ParseStopTimesGeom(path)
			return len(rows), err
		}},
	} {
		t.Run(parse.name, func(t *testing.T) {
			count, err := parse.fn(path)
			if err != nil {
				t.Fatal(err)
			}
			if count != 1 {
				t.Fatalf("got %d rows, want 1", count)
			}
		})
	}
}
