package usecase

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"event-game/internal/config"
	"event-game/internal/domain"
)

type player struct {
	id               int
	registered       bool
	disqualified     bool
	dead             bool
	inDungeon        bool
	finished         bool
	state            domain.State
	hp               int
	floor            int
	onBossFloor      bool
	bossKilled       bool
	floorKills       map[int]int
	floorStartAt     *time.Time
	bossEnterAt      *time.Time
	dungeonEnterAt   *time.Time
	endAt            *time.Time
	floorClearTimes  []time.Duration
	bossKillDuration time.Duration
}

type Simulator struct {
	cfg       config.Config
	openAt    time.Time
	closeAt   time.Time
	dayAnchor time.Time
	players   map[int]*player
	logs      []domain.LogEntry
	allPlayer map[int]struct{}
}

func NewSimulator(cfg config.Config) (*Simulator, error) {
	base := time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)
	op, err := time.Parse("15:04:05", cfg.OpenAt)
	if err != nil {
		return nil, err
	}
	openAt := time.Date(base.Year(), base.Month(), base.Day(), op.Hour(), op.Minute(), op.Second(), 0, time.UTC)
	closeAt := openAt.Add(time.Duration(cfg.Duration) * time.Hour)
	return &Simulator{cfg: cfg, openAt: openAt, closeAt: closeAt, dayAnchor: base, players: map[int]*player{}, allPlayer: map[int]struct{}{}}, nil
}

func (s *Simulator) Process(events []domain.Event) ([]domain.LogEntry, []domain.ReportRow) {
	for _, ev := range events {
		s.allPlayer[ev.PlayerID] = struct{}{}
		s.applyEvent(ev)
	}
	reports := s.buildReports()
	return s.logs, reports
}

func (s *Simulator) applyEvent(ev domain.Event) {
	p := s.players[ev.PlayerID]
	if p == nil {
		p = &player{id: ev.PlayerID, hp: 100, state: domain.StateDisqual, floorKills: map[int]int{}}
		s.players[ev.PlayerID] = p
	}
	if p.finished {
		return
	}

	switch ev.EventID {
	case 1:
		s.registration(ev, p)
	case 2:
		if s.entering(ev, p) {
			return
		}
	case 3:
		if s.killing(ev, p) {
			return
		}
	case 4:
		if s.nextFloor(ev, p) {
			return
		}
	case 5:
		if s.previousFloor(ev, p) {
			return
		}
	case 6:
		if s.bossFloor(ev, p) {
			return
		}
	case 7:
		if s.killingBoss(ev, p) {
			return
		}
	case 8:
		if s.exiting(ev, p) {
			return
		}
	case 9:
		s.disqualified(ev, p)
	case 10:
		s.healing(ev, p)
	case 11:
		s.damaging(ev, p)
	}
}

func (s *Simulator) previousFloor(ev domain.Event, p *player) bool {
	if !p.inDungeon {
		s.impossible(ev, p)
		return true
	}

	if p.floor == 0 {
		s.impossible(ev, p)
		return true
	}

	p.floor--

	if p.onBossFloor {
		p.onBossFloor = false
		p.bossEnterAt = nil
	}

	s.log(ev.At, fmt.Sprintf("Player [%d] went to the previous floor", p.id))
	return false
}

func (s *Simulator) damaging(ev domain.Event, p *player) {
	var dmg int
	_, _ = fmt.Sscanf(ev.Extra, "%d", &dmg)
	p.hp -= dmg
	s.log(ev.At, fmt.Sprintf("Player [%d] recieved [%d] of damage", p.id, dmg))
	if p.hp <= 0 {
		p.hp = 0
		p.dead = true
		t := ev.At
		p.endAt = &t
		p.finished = true
		s.log(ev.At, fmt.Sprintf("Player [%d] is dead", p.id))
	}
}

func (s *Simulator) healing(ev domain.Event, p *player) {
	var heal int
	_, _ = fmt.Sscanf(ev.Extra, "%d", &heal)
	p.hp += heal
	if p.hp > 100 {
		p.hp = 100
	}
	s.log(ev.At, fmt.Sprintf("Player [%d] has restored [%d] of health", p.id, heal))
}

func (s *Simulator) disqualified(ev domain.Event, p *player) {
	p.disqualified = true
	t := ev.At
	p.endAt = &t
	p.finished = true
	s.log(ev.At, fmt.Sprintf("Player [%d] cannot continue due to [%s]", p.id, ev.Extra))
}

func (s *Simulator) exiting(ev domain.Event, p *player) bool {
	if !p.inDungeon {
		s.impossible(ev, p)
		return true
	}
	p.inDungeon = false
	t := ev.At
	p.endAt = &t
	p.finished = true
	s.log(ev.At, fmt.Sprintf("Player [%d] left the dungeon", p.id))
	return false
}

func (s *Simulator) killingBoss(ev domain.Event, p *player) bool {
	if !p.onBossFloor {
		s.impossible(ev, p)
		return true
	}
	p.bossKilled = true
	if p.bossEnterAt != nil {
		p.bossKillDuration = ev.At.Sub(*p.bossEnterAt)
	}
	s.log(ev.At, fmt.Sprintf("Player [%d] killed the boss", p.id))
	return false
}

func (s *Simulator) bossFloor(ev domain.Event, p *player) bool {
	if !p.inDungeon {
		s.impossible(ev, p)
		return true
	}
	p.onBossFloor = true
	t := ev.At
	p.bossEnterAt = &t
	s.log(ev.At, fmt.Sprintf("Player [%d] entered the boss's floor", p.id))
	return false
}

func (s *Simulator) nextFloor(ev domain.Event, p *player) bool {
	if !p.inDungeon {
		s.impossible(ev, p)
		return true
	}
	p.floor++
	if p.floorStartAt == nil && p.floor < s.cfg.Floors {
		t := ev.At
		p.floorStartAt = &t
	}
	s.log(ev.At, fmt.Sprintf("Player [%d] went to the next floor", p.id))
	return false
}

func (s *Simulator) killing(ev domain.Event, p *player) bool {
	if !p.inDungeon || p.onBossFloor {
		s.impossible(ev, p)
		return true
	}
	p.floorKills[p.floor]++
	s.log(ev.At, fmt.Sprintf("Player [%d] killed the monster", p.id))
	if p.floorKills[p.floor] >= s.cfg.Monsters {
		if p.floorStartAt != nil {
			p.floorClearTimes = append(p.floorClearTimes, ev.At.Sub(*p.floorStartAt))
		}
		p.floorStartAt = nil
	}
	return false
}

func (s *Simulator) entering(ev domain.Event, p *player) bool {
	if !p.registered || ev.At.Before(s.openAt) || !ev.At.Before(s.closeAt) {
		s.disqualify(ev.At, p)
		return true
	}
	p.inDungeon = true
	if p.dungeonEnterAt == nil {
		t := ev.At
		p.dungeonEnterAt = &t
	}
	if p.floorStartAt == nil {
		t := ev.At
		p.floorStartAt = &t
	}
	s.log(ev.At, fmt.Sprintf("Player [%d] entered the dungeon", p.id))
	return false
}

func (s *Simulator) registration(ev domain.Event, p *player) {
	p.registered = true
	s.log(ev.At, fmt.Sprintf("Player [%d] registered", p.id))
}

func (s *Simulator) disqualify(at time.Time, p *player) {
	p.disqualified = true
	p.finished = true
	t := at
	p.endAt = &t
	s.log(at, fmt.Sprintf("Player [%d] is disqualified", p.id))
}

func (s *Simulator) impossible(ev domain.Event, p *player) {
	s.log(ev.At, fmt.Sprintf("Player [%d] makes imposible move [%d]", p.id, ev.EventID))
}

func (s *Simulator) log(at time.Time, msg string) {
	s.logs = append(s.logs, domain.LogEntry{At: at, Message: msg})
}

func (s *Simulator) buildReports() []domain.ReportRow {
	ids := make([]int, 0, len(s.allPlayer))
	for id := range s.allPlayer {
		ids = append(ids, id)
	}
	sort.Ints(ids)

	var rows []domain.ReportRow
	for _, id := range ids {
		p := s.players[id]
		if p == nil {
			rows = append(rows, domain.ReportRow{State: domain.StateDisqual, PlayerID: id, FinalHP: 100})
			continue
		}
		state := domain.StateFail
		if p.disqualified || !p.registered {
			state = domain.StateDisqual
		} else if p.dead {
			state = domain.StateFail
		} else if len(p.floorClearTimes) == s.cfg.Floors-1 && p.bossKilled {
			state = domain.StateSuccess
		}
		spent := time.Duration(0)
		if p.dungeonEnterAt != nil {
			end := s.closeAt
			if p.endAt != nil && p.endAt.Before(end) {
				end = *p.endAt
			}
			spent = end.Sub(*p.dungeonEnterAt)
			if spent < 0 {
				spent = 0
			}
		}
		avg := time.Duration(0)
		if len(p.floorClearTimes) > 0 {
			var sum time.Duration
			for _, d := range p.floorClearTimes {
				sum += d
			}
			avg = sum / time.Duration(len(p.floorClearTimes))
		}
		rows = append(rows, domain.ReportRow{State: state, PlayerID: id, TimeSpent: spent, AvgFloorClear: avg, BossKillTime: p.bossKillDuration, FinalHP: p.hp})
	}
	return rows
}

func FormatDuration(d time.Duration) string {
	if d < 0 {
		d = 0
	}
	h := int(d.Hours())
	m := int(d.Minutes()) % 60
	s := int(d.Seconds()) % 60
	return fmt.Sprintf("%02d:%02d:%02d", h, m, s)
}

func FormatLogs(logs []domain.LogEntry) string {
	var b strings.Builder
	for _, l := range logs {
		b.WriteString(fmt.Sprintf("[%s] %s\n", l.At.Format("15:04:05"), l.Message))
	}
	return strings.TrimRight(b.String(), "\n")
}

func FormatReport(rows []domain.ReportRow) string {
	var b strings.Builder
	b.WriteString("Final report:\n")
	for i, r := range rows {
		line := fmt.Sprintf("[%s] %d [%s, %s, %s] HP:%d", r.State, r.PlayerID, FormatDuration(r.TimeSpent), FormatDuration(r.AvgFloorClear), FormatDuration(r.BossKillTime), r.FinalHP)
		b.WriteString(line)
		if i < len(rows)-1 {
			b.WriteByte('\n')
		}
	}
	return b.String()
}
