package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/spf13/afero"
	"go.uber.org/fx"

	"event-game/internal/adapters/parser"
	"event-game/internal/config"
	"event-game/internal/usecase"
)

type In struct {
	fx.In
	Cfg         config.Config
	EventParser *parser.EventParser
	EventsPath  string `name:"eventsPath"`
}

func run(in In) error {
	events, err := in.EventParser.ParseEventsFile(in.EventsPath)
	if err != nil {
		return err
	}
	sim, err := usecase.NewSimulator(in.Cfg)
	if err != nil {
		return err
	}
	logs, report := sim.Process(events)
	fmt.Println(usecase.FormatLogs(logs))
	fmt.Println(usecase.FormatReport(report))
	return nil
}

func main() {
	app := fx.New(
		fx.NopLogger,
		fx.Provide(
			afero.NewOsFs,
			func() string { return "config.json" },
			fx.Annotate(func() string { return "events" }, fx.ResultTags(`name:"eventsPath"`)),
			config.NewLoader,
			func(loader *config.Loader, configPath string) (config.Config, error) { return loader.Load(configPath) },
			parser.NewEventParser,
		),
		fx.Invoke(func(in In) {
			if err := run(in); err != nil {
				log.Fatal(err)
			}
		}),
	)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := app.Start(ctx); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	_ = app.Stop(ctx)
}
