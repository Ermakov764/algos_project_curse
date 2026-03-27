package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"adtech-billing/core"
	"adtech-billing/internal/paths"
	"adtech-billing/targeting"
	"adtech-billing/wal"
)

func main() {
	logger := log.New(os.Stderr, "", log.LstdFlags)
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(2)
	}
	switch os.Args[1] {
	case "match":
		if err := runMatch(os.Args[2:]); err != nil {
			logger.Print(err)
			os.Exit(1)
		}
	case "log-click":
		if err := runLogClick(os.Args[2:]); err != nil {
			logger.Print(err)
			os.Exit(1)
		}
	default:
		printUsage()
		os.Exit(2)
	}
}

func printUsage() {
	fmt.Fprintf(os.Stderr, `Usage:
  %s match   [-campaigns path] [-tags t1,t2,...]   (defaults: tags=auto,sports)
  %s log-click [-wal path] [-ad_id] [-user_id] [-timestamp_ms] [-ip]
               (defaults: WAL next to go.mod=clicks.wal, demo-ad/demo-user, now, 192.0.2.10)

`, os.Args[0], os.Args[0])
}

func runMatch(args []string) error {
	fs := flag.NewFlagSet("match", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	campaigns := fs.String("campaigns", "fixtures_test/campaigns.csv", "path to campaigns CSV")
	tagsStr := fs.String("tags", "", "comma-separated user tags (optional; default auto,sports)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *tagsStr == "" {
		*tagsStr = "auto,sports"
		fmt.Fprintf(os.Stderr, "match: using default -tags=%s\n", *tagsStr)
	}
	idx, err := targeting.LoadCampaigns(paths.ResolveExisting(*campaigns))
	if err != nil {
		return err
	}
	tagParts := strings.Split(*tagsStr, ",")
	for _, id := range idx.MatchOR(tagParts) {
		fmt.Println(id)
	}
	return nil
}

func runLogClick(args []string) error {
	path, adID, userID, tsStr, ip := parseLogClickFlags(args)
	applyLogClickDefaults(&path, &adID, &userID, &tsStr, &ip)

	ts, err := strconv.ParseInt(tsStr, 10, 64)
	if err != nil {
		return fmt.Errorf("log-click: timestamp_ms: %w", err)
	}
	w, err := wal.Open(path)
	if err != nil {
		return err
	}
	err = w.AppendEntry(core.LogEntry{
		AdID:      adID,
		UserID:    userID,
		Timestamp: ts,
		IP:        ip,
	})
	cerr := w.Close()
	if err != nil {
		return err
	}
	return cerr
}

func parseLogClickFlags(args []string) (path, adID, userID, tsStr, ip string) {
	fs := flag.NewFlagSet("log-click", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	p := fs.String("wal", "", "WAL file path")
	a := fs.String("ad_id", "", "")
	u := fs.String("user_id", "", "")
	t := fs.String("timestamp_ms", "", "")
	i := fs.String("ip", "", "")
	_ = fs.Parse(args)
	return *p, *a, *u, *t, *i
}

func applyLogClickDefaults(path, adID, userID, tsStr, ip *string) {
	if *path == "" {
		*path = filepath.Join(paths.ModuleRoot(), "clicks.wal")
		fmt.Fprintf(os.Stderr, "log-click: using default -wal=%s\n", *path)
	}
	if *adID == "" {
		*adID = "demo-ad"
		fmt.Fprintln(os.Stderr, "log-click: using default -ad_id=demo-ad")
	}
	if *userID == "" {
		*userID = "demo-user"
		fmt.Fprintln(os.Stderr, "log-click: using default -user_id=demo-user")
	}
	if *tsStr == "" {
		*tsStr = strconv.FormatInt(time.Now().UnixMilli(), 10)
		fmt.Fprintf(os.Stderr, "log-click: using default -timestamp_ms=%s (now)\n", *tsStr)
	}
	if *ip == "" {
		*ip = "192.0.2.10"
		fmt.Fprintln(os.Stderr, "log-click: using default -ip=192.0.2.10")
	}
}
