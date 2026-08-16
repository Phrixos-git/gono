/*
Copyright © 2026 Phrixos
*/
package main

import (
	"Gono/cmd"
	"Gono/internal/memo"
	"Gono/internal/store"
	"context"
	"fmt"
	"os"
	"path/filepath"
)

var (
	g_dir string
)

func init() {
	home, err := os.UserHomeDir()
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	g_dir = filepath.Join(home, ".local", "share", "gono")

	err = os.MkdirAll(g_dir, 0755)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	dbPath := filepath.Join(g_dir, "gono.db")

	repository, err := store.NewSQLiteRepository(dbPath)
	if err != nil {
		return fmt.Errorf("open repository: %w", err)
	}

	defer repository.Close()

	service := memo.NewService(repository)
	rootCmd := cmd.NewRootCmd(service)

	return rootCmd.ExecuteContext(context.Background())
}
