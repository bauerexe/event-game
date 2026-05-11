package usecase

import (
	"testing"

	"event-game/internal/adapters/parser"
	"event-game/internal/config"
)

func TestSampleReport(t *testing.T) {
	eventsRaw := `[14:00:00] 1 1
[14:00:00] 2 1
[14:10:00] 2 2
[14:10:00] 3 2
[14:11:00] 2 5
[14:12:00] 3 3
[14:14:00] 2 3
[14:27:00] 2 11 60
[14:29:00] 2 11 50
[14:40:00] 1 2
[14:41:00] 1 3
[14:44:00] 1 11 50
[14:45:00] 1 3
[14:48:00] 1 4
[14:48:00] 1 6
[14:49:00] 1 11 25
[14:49:02] 1 10 80
[14:50:00] 1 11 65
[14:59:00] 1 7
[15:04:00] 1 8`
	events, err := parser.ParseEvents(eventsRaw)
	if err != nil {
		t.Fatal(err)
	}
	sim, err := NewSimulator(config.Config{Floors: 2, Monsters: 2, OpenAt: "14:05:00", Duration: 2})
	if err != nil {
		t.Fatal(err)
	}
	_, report := sim.Process(events)
	got := FormatReport(report)
	want := "Final report:\n[SUCCESS] 1 [00:24:00, 00:05:00, 00:11:00] HP:35\n[FAIL] 2 [00:19:00, 00:00:00, 00:00:00] HP:0\n[DISQUAL] 3 [00:00:00, 00:00:00, 00:00:00] HP:100"
	if got != want {
		t.Fatalf("\nwant:\n%s\n\ngot:\n%s", want, got)
	}
}
