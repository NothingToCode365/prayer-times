// Command prayer-times runs the kiosk: a 1-second ticker drives the
// countdown/schedule panels, written to the terminal with ANSI escapes.
//
// Usage: prayer-times [config.toml]
// The config path defaults to /etc/prayer-times/config.toml, then
// ~/.config/prayer-times/config.toml, then built-in defaults.
package main

import (
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/nothingasis/prayer-times/kiosk/internal/app"
	"github.com/nothingasis/prayer-times/kiosk/internal/config"
	"github.com/nothingasis/prayer-times/kiosk/internal/ui"
)

func findConfig(explicit string) (string, error) {
	if explicit != "" {
		if _, err := os.Stat(explicit); err != nil {
			return "", fmt.Errorf("config %s: %w", explicit, err)
		}
		return explicit, nil
	}
	candidates := []string{
		"/etc/prayer-times/config.toml",
		filepath.Join(os.Getenv("HOME"), ".config", "prayer-times", "config.toml"),
	}
	for _, c := range candidates {
		if _, err := os.Stat(c); err == nil {
			return c, nil
		}
	}
	return "", nil // no config — use defaults
}

func main() {
	// --- Config -----------------------------------------------------------
	var pathArg string
	if len(os.Args) > 1 {
		pathArg = os.Args[1]
	}
	cfgPath, err := findConfig(pathArg)
	if err != nil {
		fmt.Fprintln(os.Stderr, "prayer-times:", err)
		os.Exit(1)
	}
	cfg, err := config.Load(cfgPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "prayer-times: warning:", err)
	}
	if cfgPath != "" {
		fmt.Fprintln(os.Stderr, "prayer-times: using config", cfgPath)
	}

	// --- Terminal setup ---------------------------------------------------
	fmt.Print(ui.ClearScreen(), ui.HideCursor())
	defer func() {
		fmt.Print(ui.ShowCursor(), ui.ClearScreen())
	}()

	// --- Signals ----------------------------------------------------------
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sig
		fmt.Print(ui.ShowCursor(), ui.ClearScreen())
		os.Exit(0)
	}()

	// --- Loop -------------------------------------------------------------
	kiosk := app.New(cfg)
	term := app.TermSize{Width: 80, Height: 24}
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	for {
		now := time.Now()
		st, err := kiosk.Tick(now)
		if err != nil {
			// Log and keep going (e.g. transient polar-circle state).
			fmt.Fprintf(os.Stderr, "prayer-times: %v\n", err)
		} else {
			lines := kiosk.Render(st, term)
			fmt.Print(ui.RenderFrame(lines, term.Width, term.Height))
		}
		<-ticker.C
	}
}
