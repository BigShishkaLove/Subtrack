package reminder

import (
	"testing"
	"time"
)

func date(y int, m time.Month, d int) time.Time {
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func TestNextDate(t *testing.T) {
	tests := []struct {
		name          string
		anchor, today time.Time
		months        int
		want          time.Time
	}{
		{"future anchor", date(2025, time.March, 10), date(2025, time.January, 1), 1, date(2025, time.March, 10)},
		{"clamp to short month", date(2025, time.January, 31), date(2025, time.February, 1), 1, date(2025, time.February, 28)},
		{"same day", date(2025, time.January, 15), date(2025, time.February, 15), 1, date(2025, time.February, 15)},
		{"next period", date(2025, time.January, 15), date(2025, time.February, 16), 1, date(2025, time.March, 15)},
		{"yearly", date(2024, time.June, 1), date(2025, time.January, 1), 12, date(2025, time.June, 1)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := nextDate(tt.anchor, tt.today, tt.months); !got.Equal(tt.want) {
				t.Fatalf("nextDate() = %s, want %s", got.Format(time.DateOnly), tt.want.Format(time.DateOnly))
			}
		})
	}
}
