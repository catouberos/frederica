package main

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"os"
	"os/signal"

	"github.com/bwmarrin/discordgo"
	"github.com/catouberos/frederica/internal/app"
	"github.com/catouberos/frederica/internal/config"
	"github.com/catouberos/frederica/internal/models"
	"github.com/catouberos/frederica/lain"
	"github.com/catouberos/frederica/migrations"
	"github.com/go-co-op/gocron/v2"
	_ "modernc.org/sqlite"
)

func main() {
	// slog.SetDefault(otelslog.NewLogger("Frederica"))

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	config, err := config.LoadConfig()
	if err != nil {
		slog.Error("Cannot load configuration", "error", err)
		return
	}
	slog.Info("Parsed config")

	db, err := sql.Open("sqlite", "./db.sqlite3")
	if err != nil {
		slog.Error("Cannot open database", "error", err)
		return
	}
	defer db.Close()
	slog.Info("Connected to database")

	if err := migrations.RunMigrations(db); err != nil {
		slog.Error("Cannot perform migration", "error", err)
		return
	}
	slog.Info("Performed migrations!")

	queries := models.New(db)

	// create a scheduler
	scheduler, err := gocron.NewScheduler()
	if err != nil {
		slog.Error("Cannot create scheduler", "error", err)
		return
	}
	defer scheduler.Shutdown()
	slog.Info("Initialised scheduler")

	// create discord session
	session, err := discordgo.New(fmt.Sprintf("Bot %s", config.Discord.Token))
	if err != nil {
		slog.Error("Cannot create session", "error", err)
		return
	}
	defer session.Close()
	slog.Info("Initialised Discord client")

	lain := lain.NewLainClient()
	slog.Info("Initialised Lain client")

	app := app.NewApp(queries, scheduler, session, lain)

	app.Start()
	slog.Info("Started")

	if err := app.Schedule(); err != nil {
		slog.Error("Cannot start scheduler", "error", err)
		return
	}

	if err := app.HandleCommands(); err != nil {
		slog.Error("Cannot start command handler", "error", err)
		return
	}

	<-ctx.Done()
}
