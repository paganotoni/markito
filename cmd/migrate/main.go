package main

import (
	"log/slog"
	"os"

	"markito/internal"
	"markito/internal/system"

	_ "github.com/mattn/go-sqlite3" // sqlite3 driver
	"go.leapkit.dev/core/db"
	"go.leapkit.dev/core/env"
)

// The migrate command is used to ship our application
// with the latest database schema migrator. which can be invoked
// by running `migrate`.
func main() {
	if err := env.Load(); err != nil {
		slog.Error("loading .env file", "error", err)
	}

	conn, err := internal.DB()
	if err != nil {
		slog.Error("connecting to the database", "error", err)
		os.Exit(1)
	}

	err = db.RunMigrations(system.Migrations, conn)
	if err != nil {
		slog.Error("running migrations", "error", err)
		os.Exit(1)
	}
}
