package main

import (
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/HugeSpaceship/HugeSpaceship/internal/config"
	"github.com/HugeSpaceship/HugeSpaceship/internal/textfilter"
	"github.com/HugeSpaceship/HugeSpaceship/internal/utils"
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

// loadAnnouncement reads the announcement file, if one is configured
func loadAnnouncement(cfg *config.Config) (*utils.Live[string], error) {
	text, err := utils.ReadTextFile(cfg.GameAPI.AnnouncementFile)
	if err != nil {
		return nil, fmt.Errorf("read announcement: %w", err)
	}
	if cfg.GameAPI.AnnouncementFile != "" {
		slog.Info("Loaded announcement", "file", cfg.GameAPI.AnnouncementFile, "length", len(text))
	}
	return utils.NewLive(text), nil
}

// reloadOnSIGHUP reads the word list file and the announcement file again each time the server
// gets SIGHUP. If one can't be read, what is in use is kept.
func reloadOnSIGHUP(cfg *config.Config, filter *textfilter.Live, announcement *utils.Live[string]) {
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGHUP)
	go func() {
		for range signals {
			if f, err := textfilter.Load(cfg.GameAPI.FilteredWords, cfg.GameAPI.FilteredWordsFile); err != nil {
				slog.Error("Failed to reload filtered words, keeping the old list", "err", err)
			} else {
				filter.Store(f)
				slog.Info("Reloaded filtered words", "entries", f.Size())
			}

			if cfg.GameAPI.AnnouncementFile != "" {
				if text, err := utils.ReadTextFile(cfg.GameAPI.AnnouncementFile); err != nil {
					slog.Error("Failed to reload announcement, keeping the old one", "err", err)
				} else {
					announcement.Store(text)
					slog.Info("Reloaded announcement", "length", len(text))
				}
			}
		}
	}()
}
