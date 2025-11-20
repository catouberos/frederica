package app

import (
	"log/slog"

	"github.com/bwmarrin/discordgo"
	"github.com/catouberos/frederica/internal/models"
	"github.com/catouberos/frederica/lain"
	"github.com/go-co-op/gocron/v2"
)

type App interface {
	Start()

	Schedule() error
	HandleCommands() error

	Scheduler() gocron.Scheduler
	Session() *discordgo.Session
	Lain() lain.Lain
}

type app struct {
	queries   *models.Queries
	scheduler gocron.Scheduler
	session   *discordgo.Session

	lain lain.Lain
}

func NewApp(queries *models.Queries, scheduler gocron.Scheduler, session *discordgo.Session, lain lain.Lain) App {
	return &app{queries, scheduler, session, lain}
}

func (a *app) Start() {
	go func() {
		// start the scheduler
		a.Scheduler().Start()
		slog.Info("Scheduler is running...")
	}()

	go func() {
		// start discord session
		err := a.Session().Open()
		if err != nil {
			slog.Error("Cannot open the session", "error", err)
			return
		}
		slog.Info("Frederica is running...")
	}()
}

func (a *app) Queries() *models.Queries {
	return a.queries
}

func (a *app) Scheduler() gocron.Scheduler {
	return a.scheduler
}

func (a *app) Session() *discordgo.Session {
	return a.session
}

func (a *app) Lain() lain.Lain {
	return a.lain
}
