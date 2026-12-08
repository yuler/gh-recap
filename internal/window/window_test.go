package window

import (
	"testing"
	"time"
)

func TestResolve(t *testing.T) {
	loc := time.FixedZone("CST", 8*3600)
	now := time.Date(2026, 12, 8, 22, 30, 0, 0, loc)

	tests := []struct {
		name     string
		opts     Options
		wantFrom time.Time
		wantTo   time.Time
		wantErr  bool
	}{
		{
			name:     "default today",
			opts:     Options{},
			wantFrom: time.Date(2026, 12, 8, 0, 0, 0, 0, loc),
			wantTo:   now,
		},
		{
			name:     "yesterday",
			opts:     Options{Yesterday: true},
			wantFrom: time.Date(2026, 12, 7, 0, 0, 0, 0, loc),
			wantTo:   time.Date(2026, 12, 7, 23, 59, 59, 999999999, loc),
		},
		{
			name:     "specific past date",
			opts:     Options{Date: "2026-12-01"},
			wantFrom: time.Date(2026, 12, 1, 0, 0, 0, 0, loc),
			wantTo:   time.Date(2026, 12, 1, 23, 59, 59, 999999999, loc),
		},
		{
			name:     "specific date today caps at now",
			opts:     Options{Date: "2026-12-08"},
			wantFrom: time.Date(2026, 12, 8, 0, 0, 0, 0, loc),
			wantTo:   now,
		},
		{
			name:     "last 7 days",
			opts:     Options{Days: 7},
			wantFrom: time.Date(2026, 12, 2, 0, 0, 0, 0, loc),
			wantTo:   now,
		},
		{
			name:     "since and until dates",
			opts:     Options{Since: "2026-12-01", Until: "2026-12-05"},
			wantFrom: time.Date(2026, 12, 1, 0, 0, 0, 0, loc),
			wantTo:   time.Date(2026, 12, 5, 23, 59, 59, 999999999, loc),
		},
		{
			name:    "conflicting flags",
			opts:    Options{Yesterday: true, Days: 3},
			wantErr: true,
		},
		{
			name:    "since after until",
			opts:    Options{Since: "2026-12-06", Until: "2026-12-05"},
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Resolve(now, tc.opts)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !got.From.Equal(tc.wantFrom) {
				t.Errorf("From = %v, want %v", got.From, tc.wantFrom)
			}
			if !got.To.Equal(tc.wantTo) {
				t.Errorf("To = %v, want %v", got.To, tc.wantTo)
			}
		})
	}
}
