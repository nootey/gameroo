// Command import reads a gaming history file from stdin and adds it to a user.
package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"gameroo/config"
	"gameroo/internal/database"
	"gameroo/internal/domains/game"
	"gameroo/internal/store"
	"gameroo/pkg/logging"
	"os"
	"time"

	_ "github.com/joho/godotenv/autoload"

	"go.uber.org/zap"
)

func main() {
	if err := config.Load(); err != nil {
		panic("failed to load config: " + err.Error())
	}
	cfg := config.Get()

	logger := logging.InitLogger(cfg.App.Environment == "production", cfg.App.LogLevel)
	defer func(log *zap.Logger) {
		_ = log.Sync() // Ignore sync errors
	}(logger)
	logger = logger.Named("import")

	args := os.Args[1:]
	if len(args) != 1 {
		logger.Fatal("usage: import <user email> < history.json")
	}
	email := args[0]

	var history game.History
	if err := json.NewDecoder(os.Stdin).Decode(&history); err != nil {
		logger.Fatal("failed to read the history file", zap.Error(err))
	}

	db, err := store.NewDB(cfg.Database)
	if err != nil {
		logger.Fatal("failed to connect to database", zap.Error(err))
	}
	defer func(db *sql.DB) {
		err := db.Close()
		if err != nil {
			panic(err)
		}
	}(db)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	queries := database.New(db)
	user, err := queries.GetUserByEmail(ctx, email)
	if err != nil {
		logger.Fatal("failed to find the user", zap.String("email", email), zap.Error(err))
	}

	result, err := game.NewGameService(db, queries).ImportHistory(ctx, user.ID, &history)
	if err != nil {
		logger.Fatal("import failed", zap.Error(err))
	}

	logger.Info("import completed successfully",
		zap.Int("games", result.Games),
		zap.Int("dlcs", result.DLCs),
		zap.Int("playthroughs", result.Playthroughs),
		zap.Int("skipped_playthroughs", result.SkippedPlaythroughs),
	)
}
