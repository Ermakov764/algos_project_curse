package main

import (
	"errors"
	"flag"
	"log"
	"os"
	"path/filepath"

	"adtech-billing/core"
	"adtech-billing/fileio"
	"adtech-billing/internal/paths"
	"adtech-billing/join"
	"adtech-billing/report"
)

// Config holds CLI paths and sort options (from flags).
type Config struct {
	Impressions string
	Clicks      string
	Out         string
	ChunkSize   int
}

// LoadConfig parses flags into Config and returns whether inputs should be sorted.
func LoadConfig() (cfg Config, sortInput bool) {
	flag.StringVar(&cfg.Impressions, "impressions", "", "path to impressions CSV (default: impressions.csv in cwd or parent)")
	flag.StringVar(&cfg.Clicks, "clicks", "", "path to clicks CSV (default: clicks.csv in cwd or parent)")
	flag.StringVar(&cfg.Out, "out", "", "output report CSV (default: billing_report.csv next to impressions)")
	flag.IntVar(&cfg.ChunkSize, "chunk-size", 0, "external sort chunk size (0 = fileio default)")
	sortInputPtr := flag.Bool("sort-input", true, "sort inputs with external sort before join; use -sort-input=false for pre-sorted files")
	flag.Parse()
	return cfg, *sortInputPtr
}

// applyDefaultPaths fills empty flags so the program runs without args (e.g. Run/Debug from IDE).
func applyDefaultPaths(cfg *Config) {
	if cfg.Impressions == "" {
		cfg.Impressions = paths.ResolveExisting("impressions.csv")
	}
	if cfg.Clicks == "" {
		cfg.Clicks = paths.ResolveExisting("clicks.csv")
	}
	if cfg.Out == "" {
		dir := filepath.Dir(cfg.Impressions)
		cfg.Out = filepath.Join(dir, "billing_report.csv")
	}
}

func main() {
	logger := log.New(os.Stderr, "", log.LstdFlags)
	if err := run(); err != nil {
		logger.Print(err)
		os.Exit(1)
	}
}

func run() (err error) {
	cfg, sortInput := LoadConfig()
	applyDefaultPaths(&cfg)

	if cfg.Impressions == "" || cfg.Clicks == "" || cfg.Out == "" {
		return errors.New("impressions and clicks paths could not be resolved (set -impressions / -clicks or place CSVs in cwd or parent)")
	}

	var impressions, clicks []core.LogEntry

	if sortInput {
		pathI, e := fileio.SortLargeFile(cfg.Impressions, cfg.ChunkSize)
		if e != nil {
			return e
		}
		defer os.Remove(pathI)
		impressions, e = fileio.ReadLogFile(pathI)
		if e != nil {
			return e
		}

		pathC, e := fileio.SortLargeFile(cfg.Clicks, cfg.ChunkSize)
		if e != nil {
			return e
		}
		defer os.Remove(pathC)
		clicks, e = fileio.ReadLogFile(pathC)
		if e != nil {
			return e
		}
	} else {
		var e error
		impressions, e = fileio.ReadLogFile(cfg.Impressions)
		if e != nil {
			return e
		}
		if e := fileio.ValidateSorted(impressions); e != nil {
			return e
		}
		clicks, e = fileio.ReadLogFile(cfg.Clicks)
		if e != nil {
			return e
		}
		if e := fileio.ValidateSorted(clicks); e != nil {
			return e
		}
	}

	rows := join.MergeJoin(impressions, clicks)
	w, e := report.NewReportWriter(cfg.Out)
	if e != nil {
		return e
	}
	defer func() {
		if cerr := w.Close(); err == nil {
			err = cerr
		}
	}()

	if e := w.WriteHeader(); e != nil {
		return e
	}
	for _, row := range rows {
		if e := w.WriteRow(row.AdID, row.UserID, row.Impressions, row.Clicks); e != nil {
			return e
		}
	}
	return nil
}
