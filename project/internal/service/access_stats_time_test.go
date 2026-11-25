package service

import (
	"testing"
	"time"
)

func TestAccessStatsTime(t *testing.T) {
	beijing := time.FixedZone("UTC+8", 8*60*60)
	tests := []struct {
		name    string
		now     time.Time
		date    string
		hour    int
		weekday int
	}{
		{
			name:    "sunday just after midnight beijing keeps local date",
			now:     time.Date(2026, 11, 22, 0, 30, 0, 0, beijing),
			date:    "2026-11-22",
			hour:    0,
			weekday: 7,
		},
		{
			name:    "equivalent utc instant still uses beijing date",
			now:     time.Date(2026, 11, 21, 16, 30, 0, 0, time.UTC),
			date:    "2026-11-22",
			hour:    0,
			weekday: 7,
		},
		{
			name:    "monday afternoon",
			now:     time.Date(2026, 11, 23, 15, 4, 5, 0, beijing),
			date:    "2026-11-23",
			hour:    15,
			weekday: 1,
		},
		{
			name:    "saturday late evening",
			now:     time.Date(2026, 11, 21, 23, 0, 0, 0, beijing),
			date:    "2026-11-21",
			hour:    23,
			weekday: 6,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, hour, weekday := accessStatsTime(tt.now)
			if date := got.Format("2006-01-02"); date != tt.date || hour != tt.hour || weekday != tt.weekday {
				t.Fatalf("got date=%s hour=%d weekday=%d, want date=%s hour=%d weekday=%d", date, hour, weekday, tt.date, tt.hour, tt.weekday)
			}
		})
	}
}
