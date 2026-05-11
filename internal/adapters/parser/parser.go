package parser

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/afero"

	"event-game/internal/domain"
)

type EventParser struct {
	FS afero.Fs
}

func NewEventParser(fs afero.Fs) *EventParser {
	return &EventParser{FS: fs}
}

func ParseEvents(raw string) ([]domain.Event, error) {
	var out []domain.Event

	scanner := bufio.NewScanner(strings.NewReader(raw))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		if len(line) < 10 {
			return nil, fmt.Errorf("bad line: %s", line)
		}

		timePart := line[1:9]
		tm, err := time.Parse("15:04:05", timePart)
		if err != nil {
			return nil, err
		}

		full := time.Date(
			2000, 1, 1,
			tm.Hour(), tm.Minute(), tm.Second(),
			0,
			time.UTC,
		)

		rest := strings.TrimSpace(line[10:])
		parts := strings.Fields(rest)
		if len(parts) < 2 {
			return nil, fmt.Errorf("bad parts: %s", line)
		}

		pid, err := strconv.Atoi(parts[0])
		if err != nil {
			return nil, fmt.Errorf("bad player id %q: %w", parts[0], err)
		}

		eid, err := strconv.Atoi(parts[1])
		if err != nil {
			return nil, fmt.Errorf("bad event id %q: %w", parts[1], err)
		}

		extra := ""
		if len(parts) > 2 {
			extra = strings.Join(parts[2:], " ")
		}

		out = append(out, domain.Event{
			At:       full,
			PlayerID: pid,
			EventID:  eid,
			Extra:    extra,
		})
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return out, nil
}

func (p *EventParser) ParseEventsFile(path string) ([]domain.Event, error) {
	b, err := afero.ReadFile(p.FS, path)
	if err != nil {
		return nil, err
	}
	return ParseEvents(string(b))
}
