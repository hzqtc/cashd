package main

import (
	"cashd/internal/model"
	_ "embed"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/pflag"
)

//go:embed .version
var version string

var (
	flagShowHelp    = pflag.BoolP("help", "h", false, "Show help message")
	flagShowVersion = pflag.BoolP("version", "v", false, "Show app version")
	flagDebug       = pflag.Bool("debug", false, "Enable debug mode to print stack trace on panic")
)

func main() {
	pflag.Parse()

	if *flagShowVersion {
		fmt.Print(version)
		os.Exit(0)
	}

	if *flagShowHelp {
		pflag.Usage()
		os.Exit(0)
	}

	logPath := filepath.Join(os.TempDir(), "cashd.log")
	f, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to create log file: %v\n", err)
		log.SetOutput(io.Discard)
	} else {
		defer f.Close()
		// Send log output to the file
		log.SetOutput(f)
	}

	opts := []tea.ProgramOption{tea.WithAltScreen()}
	if *flagDebug {
		opts = append(opts, tea.WithoutCatchPanics())
	}
	p := tea.NewProgram(model.NewModel(), opts...)
	if _, err := p.Run(); err != nil {
		fmt.Printf("Alas, there's been an error: %v", err)
		os.Exit(1)
	}
}
