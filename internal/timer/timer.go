package timer

import (
	"fmt"
	"time"

	"github.com/dd7200/pomo-tui/internal/config"
)

type Phase int

const (
	PhaseFocus Phase = iota
	PhaseBreak
	PhaseLongBreak
)

func (p Phase) String() string {
	switch p {
	case PhaseFocus:
		return "FOCUS"
	case PhaseBreak:
		return "BREAK"
	case PhaseLongBreak:
		return "LONG BREAK"
	}
	return ""
}

type State int

const (
	StateIdle State = iota
	StateRunning
	StatePaused
	StateComplete
)

type Timer struct {
	Phase        Phase
	State        State
	CurrentCycle int
	TotalCycles  int
	Duration     time.Duration
	Remaining    time.Duration
	endTime      time.Time
}

func New(cfg config.Config) *Timer {
	dur := time.Duration(cfg.FocusMinutes) * time.Minute
	return &Timer{
		Phase:        PhaseFocus,
		State:        StateIdle,
		CurrentCycle: 1,
		TotalCycles:  cfg.CyclesBeforeLong,
		Duration:     dur,
		Remaining:    dur,
	}
}

func (t *Timer) Start() {
	if t.State == StateIdle || t.State == StatePaused {
		t.endTime = time.Now().Add(t.Remaining)
		t.State = StateRunning
	}
}

func (t *Timer) Pause() {
	if t.State == StateRunning {
		t.Remaining = time.Until(t.endTime)
		if t.Remaining < 0 {
			t.Remaining = 0
		}
		t.State = StatePaused
	}
}

func (t *Timer) Toggle() {
	if t.State == StateRunning {
		t.Pause()
	} else if t.State == StateIdle || t.State == StatePaused {
		t.Start()
	}
}

func (t *Timer) Reset() {
	t.Remaining = t.Duration
	t.State = StateIdle
}

func (t *Timer) Tick() bool {
	if t.State != StateRunning {
		return false
	}
	t.Remaining = time.Until(t.endTime)
	if t.Remaining <= 0 {
		t.Remaining = 0
		t.State = StateComplete
		return true
	}
	return false
}

func (t *Timer) Progress() float64 {
	if t.Duration == 0 {
		return 0
	}
	return 1.0 - (float64(t.Remaining) / float64(t.Duration))
}

func (t *Timer) NextPhase(cfg config.Config) {
	switch t.Phase {
	case PhaseFocus:
		if t.CurrentCycle >= t.TotalCycles {
			t.Phase = PhaseLongBreak
			t.Duration = time.Duration(cfg.LongBreakMinutes) * time.Minute
		} else {
			t.Phase = PhaseBreak
			t.Duration = time.Duration(cfg.BreakMinutes) * time.Minute
		}
	case PhaseBreak:
		t.CurrentCycle++
		t.Phase = PhaseFocus
		t.Duration = time.Duration(cfg.FocusMinutes) * time.Minute
	case PhaseLongBreak:
		t.CurrentCycle = 1
		t.Phase = PhaseFocus
		t.Duration = time.Duration(cfg.FocusMinutes) * time.Minute
	}
	t.Remaining = t.Duration
	t.State = StateIdle
}

func (t *Timer) FormatRemaining() string {
	total := int(t.Remaining.Seconds())
	if total < 0 {
		total = 0
	}
	m := total / 60
	s := total % 60
	return fmt.Sprintf("%02d:%02d", m, s)
}
