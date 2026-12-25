package board

import (
	"database/sql"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/zalshy/tkt/internal/config"
)

const frameTime = 90 * time.Millisecond

// Model is the app behind `tkt board`, `tkt lanes` and `tkt timeline`.
type Model struct {
	db            *sql.DB
	kind          view
	poll          time.Duration
	width, height int
	data          Data
	err           error // of the last load
	now           time.Time
	frame         int
}

// view is what a Model shows.
type view int

const (
	showBoard view = iota
	showLanes
	showTimeline
)

type loadedMsg struct {
	data Data
	err  error
}

type pollMsg struct{}

type frameMsg time.Time

// New returns the board of the project cfg, reading from db.
func New(db *sql.DB, cfg *config.ProjectConfig) Model {
	poll := time.Duration(cfg.MonitorInterval) * time.Second
	if poll <= 0 {
		poll = 3 * time.Second
	}
	return Model{db: db, poll: poll, now: time.Now()}
}

// NewLanes returns Lanes of the project cfg, reading from db.
func NewLanes(db *sql.DB, cfg *config.ProjectConfig) Model {
	m := New(db, cfg)
	m.kind = showLanes
	return m
}

// NewTimeline returns the timeline of the project cfg, reading from db.
func NewTimeline(db *sql.DB, cfg *config.ProjectConfig) Model {
	m := New(db, cfg)
	m.kind = showTimeline
	return m
}

// Init starts loading and the two clocks.
func (m Model) Init() tea.Cmd {
	return tea.Batch(m.load, m.nextPoll(), nextFrame())
}

func (m Model) load() tea.Msg {
	data, err := Load(m.db, time.Now())
	return loadedMsg{data, err}
}

func (m Model) nextPoll() tea.Cmd {
	return tea.Tick(m.poll, func(time.Time) tea.Msg { return pollMsg{} })
}

func nextFrame() tea.Cmd {
	return tea.Tick(frameTime, func(t time.Time) tea.Msg { return frameMsg(t) })
}

// Update handles the keys, the window size, the clocks and loaded data.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if k := msg.String(); k == "q" || k == "ctrl+c" {
			return m, tea.Quit
		}
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case loadedMsg:
		m.err = msg.err
		if msg.err == nil {
			m.data = msg.data
		}
	case pollMsg:
		return m, tea.Batch(m.load, m.nextPoll())
	case frameMsg:
		m.now = time.Time(msg)
		m.frame++
		return m, nextFrame()
	}
	return m, nil
}
