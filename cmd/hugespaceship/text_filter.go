package main

import (
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/HugeSpaceship/HugeSpaceship/internal/config"
	"github.com/HugeSpaceship/HugeSpaceship/internal/textfilter"
)

// loadTextFilter makes the filter for text players write in game from the configured words and
// word list file
func loadTextFilter(cfg *config.Config) (*textfilter.Live, error) {
	f, err := textfilter.Load(cfg.GameAPI.FilteredWords, cfg.GameAPI.FilteredWordsFile)
	if err != nil {
		return nil, err
	}
	slog.Info("Loaded filtered words", "entries", f.Size())
	return textfilter.NewLive(f), nil
}

// reloadTextFilterOnSIGHUP reads the word list file again each time the server gets SIGHUP. If it
// can't be read, the filter in use is kept.
func reloadTextFilterOnSIGHUP(cfg *config.Config, live *textfilter.Live) {
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGHUP)
	go func() {
		for range signals {
			f, err := textfilter.Load(cfg.GameAPI.FilteredWords, cfg.GameAPI.FilteredWordsFile)
			if err != nil {
				slog.Error("Failed to reload filtered words, keeping the old list", "err", err)
				continue
			}
			live.Store(f)
			slog.Info("Reloaded filtered words", "entries", f.Size())
		}
	}()
}
