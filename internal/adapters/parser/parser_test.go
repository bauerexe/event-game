package parser

import (
	"reflect"
	"testing"
	"time"

	"github.com/spf13/afero"

	"event-game/internal/domain"
)

func testTime(h, m, s int) time.Time {
	return time.Date(2000, 1, 1, h, m, s, 0, time.UTC)
}

func TestParseEvents(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		want    []domain.Event
		wantErr bool
	}{
		{
			name: "single event without extra",
			raw:  "[14:00:00] 1 1",
			want: []domain.Event{
				{
					At:       testTime(14, 0, 0),
					PlayerID: 1,
					EventID:  1,
					Extra:    "",
				},
			},
		},
		{
			name: "single event with extra",
			raw:  "[14:27:00] 2 11 60",
			want: []domain.Event{
				{
					At:       testTime(14, 27, 0),
					PlayerID: 2,
					EventID:  11,
					Extra:    "60",
				},
			},
		},
		{
			name: "extra with multiple words",
			raw:  "[15:10:30] 7 9 cannot continue due to injury",
			want: []domain.Event{
				{
					At:       testTime(15, 10, 30),
					PlayerID: 7,
					EventID:  9,
					Extra:    "cannot continue due to injury",
				},
			},
		},
		{
			name: "multiple events with empty lines",
			raw: `
[14:00:00] 1 1

[14:10:00] 1 2
[14:11:00] 1 3
`,
			want: []domain.Event{
				{
					At:       testTime(14, 0, 0),
					PlayerID: 1,
					EventID:  1,
					Extra:    "",
				},
				{
					At:       testTime(14, 10, 0),
					PlayerID: 1,
					EventID:  2,
					Extra:    "",
				},
				{
					At:       testTime(14, 11, 0),
					PlayerID: 1,
					EventID:  3,
					Extra:    "",
				},
			},
		},
		{
			name:    "bad short line",
			raw:     "[14]",
			wantErr: true,
		},
		{
			name:    "bad time",
			raw:     "[99:00:00] 1 1",
			wantErr: true,
		},
		{
			name:    "missing event id",
			raw:     "[14:00:00] 1",
			wantErr: true,
		},
		{
			name:    "bad player id",
			raw:     "[14:00:00] abc 1",
			wantErr: true,
		},
		{
			name:    "bad event id",
			raw:     "[14:00:00] 1 abc",
			wantErr: true,
		},
		{
			name: "empty input",
			raw:  "",
			want: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseEvents(tt.raw)

			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("ParseEvents() = %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestEventParser_ParseEventsFile(t *testing.T) {
	tests := []struct {
		name    string
		path    string
		content string
		want    []domain.Event
		wantErr bool
	}{
		{
			name: "read events from file",
			path: "events.txt",
			content: `[14:00:00] 1 1
[14:10:00] 1 2
`,
			want: []domain.Event{
				{
					At:       testTime(14, 0, 0),
					PlayerID: 1,
					EventID:  1,
					Extra:    "",
				},
				{
					At:       testTime(14, 10, 0),
					PlayerID: 1,
					EventID:  2,
					Extra:    "",
				},
			},
		},
		{
			name:    "file does not exist",
			path:    "missing.txt",
			wantErr: true,
		},
		{
			name:    "file contains bad event",
			path:    "bad.txt",
			content: "[14:00:00] 1 abc",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fs := afero.NewMemMapFs()

			if tt.content != "" {
				err := afero.WriteFile(fs, tt.path, []byte(tt.content), 0644)
				if err != nil {
					t.Fatalf("write test file: %v", err)
				}
			}

			p := NewEventParser(fs)

			got, err := p.ParseEventsFile(tt.path)

			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("ParseEventsFile() = %#v, want %#v", got, tt.want)
			}
		})
	}
}
