package service

import (
	"testing"
	"time"

	"github.com/shangnings/lake/internal/domain/entity"
)

func TestParseCalendarRange(t *testing.T) {
	start, end, err := parseCalendarRange("2026-12-01", "2026-12-31")
	if err != nil {
		t.Fatalf("parseCalendarRange() error = %v", err)
	}
	if start.Format("2006-01-02") != "2026-12-01" || end.Format("2006-01-02") != "2026-12-31" {
		t.Fatalf("unexpected range: %s - %s", start, end)
	}

	if _, _, err := parseCalendarRange("2026-12-31", "2026-12-01"); err == nil {
		t.Fatal("expected reversed date range to fail")
	}
}

func TestGroupCalendarEventsExpandsCrossDayEvent(t *testing.T) {
	start := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, 12, 3, 0, 0, 0, 0, time.UTC)
	events := []entity.CalendarEvent{
		{
			StartDate: time.Date(2026, 11, 30, 9, 0, 0, 0, time.UTC),
			EndDate:   time.Date(2026, 12, 2, 18, 0, 0, 0, time.UTC),
			EventCode: "E1",
			EventName: "跨天会议",
		},
	}

	result := groupCalendarEvents(events, start, end)
	if len(result) != 2 {
		t.Fatalf("grouped days = %d, want 2", len(result))
	}
	if result[0].Date != "2026-12-01" || result[1].Date != "2026-12-02" {
		t.Fatalf("unexpected grouped dates: %#v", result)
	}
	if len(result[0].Events[0].EventDays) != 2 {
		t.Fatalf("event days = %#v, want 2 dates", result[0].Events[0].EventDays)
	}
}
