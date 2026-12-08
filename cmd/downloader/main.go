package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/connoryoung/awair-downloader/internal/awair"
	"github.com/connoryoung/awair-downloader/internal/domain"
	"github.com/connoryoung/awair-downloader/internal/store"
)

// defaultLookback is how far back to start when the database has no readings yet.
const defaultLookback = 24 * time.Hour

type repository interface {
	domain.ReadingRepository
	io.Closer
}

func main() {
	token := flag.String("token", os.Getenv("AWAIR_TOKEN"), "Awair API token (or set AWAIR_TOKEN)")
	fromStr := flag.String("from", "", "Start date for download, e.g. 2026-03-01 (default: just after the newest stored reading, or 24h ago if there are none)")
	toStr := flag.String("to", "", "End date for download, e.g. 2026-03-22 (default: now)")
	interval := flag.Duration("interval", 0, "Sync interval for continuous mode, e.g. 15m (default: download once and exit)")
	dbPath := flag.String("db", "awair.db", "SQLite database file path (ignored when --database-url is set)")
	dbURL := flag.String("database-url", os.Getenv("DATABASE_URL"), "PostgreSQL connection URL; uses PostgreSQL instead of SQLite when set (or set DATABASE_URL)")
	flag.Parse()

	if *token == "" {
		fmt.Fprintln(os.Stderr, "error: --token or AWAIR_TOKEN is required")
		flag.Usage()
		os.Exit(1)
	}

	client := awair.NewClient(*token)

	devices, err := client.Devices()
	if err != nil {
		log.Fatalf("fetch devices: %v", err)
	}
	if len(devices) == 0 {
		log.Fatal("no devices found on this account")
	}
	dev := devices[0]
	log.Printf("using device: %s (%s/%d)", dev.Name, dev.DeviceType, dev.DeviceID)

	var s repository
	dest := *dbPath
	if *dbURL != "" {
		s, err = store.OpenPostgres(*dbURL)
		dest = "postgres"
	} else {
		s, err = store.Open(*dbPath)
	}
	if err != nil {
		log.Fatalf("open store: %v", err)
	}
	defer s.Close()

	// The first sync honours --from/--to; later syncs resume from the newest stored reading.
	var from, to time.Time
	if *fromStr != "" {
		from, err = time.ParseInLocation("2006-01-02", *fromStr, time.Local)
		if err != nil {
			log.Fatalf("invalid --from: %v", err)
		}
	}
	if *toStr != "" {
		to, err = time.ParseInLocation("2006-01-02", *toStr, time.Local)
		if err != nil {
			log.Fatalf("invalid --to: %v", err)
		}
		to = to.Add(24*time.Hour - time.Second) // inclusive end of day
	}

	if err := syncReadings(client, dev, s, from, to); err != nil {
		if *interval == 0 {
			log.Fatal(err)
		}
		log.Print(err)
	}
	if *interval == 0 {
		return
	}

	log.Printf("syncing every %s → %s", *interval, dest)
	ticker := time.NewTicker(*interval)
	defer ticker.Stop()

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)

	for {
		select {
		case <-ticker.C:
			if err := syncReadings(client, dev, s, time.Time{}, time.Time{}); err != nil {
				log.Print(err)
			}
		case <-sig:
			log.Println("shutting down")
			return
		}
	}
}

// syncReadings downloads raw readings between from and to and stores them.
// A zero from resumes just after the newest stored reading (or defaultLookback
// ago if there are none); a zero to means now.
func syncReadings(client *awair.Client, dev domain.Device, s domain.ReadingRepository, from, to time.Time) error {
	now := time.Now()
	if to.IsZero() {
		to = now
	}
	if from.IsZero() {
		latest, err := s.LatestTimestamp()
		if err != nil {
			return fmt.Errorf("find newest reading: %w", err)
		}
		if latest.IsZero() {
			from = now.Add(-defaultLookback)
		} else {
			from = latest.Add(time.Second)
		}
	}
	if !from.Before(to) {
		return nil
	}

	readings, err := client.RawData(dev.DeviceType, dev.DeviceID, from, to)
	if err != nil {
		return fmt.Errorf("fetch data: %w", err)
	}

	stored := 0
	for _, r := range readings {
		if err := s.InsertReading(r); err != nil {
			log.Printf("insert error: %v", err)
			continue
		}
		stored++
	}

	log.Printf("synced %s → %s: %d readings stored",
		from.Local().Format(time.DateTime), to.Local().Format(time.DateTime), stored)
	return nil
}
