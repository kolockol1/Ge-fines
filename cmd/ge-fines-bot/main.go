package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"ge-fines/internal/config"
	"ge-fines/internal/police"
	"ge-fines/internal/state"
	"ge-fines/internal/telegram"
)

func main() {
	log.SetFlags(log.LstdFlags | log.LUTC)

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}
	log.Printf("starting ge-fines-bot: %s", cfg.DebugString())

	store := state.New(cfg.StateFilePath)
	if err := store.Load(); err != nil {
		log.Fatalf("state: %v", err)
	}

	client := police.NewClient(cfg)
	notify := telegram.New(cfg.TelegramBotToken, cfg.TelegramChatID, cfg.HTTPTimeout)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	seed := getenvBool("SEED_KNOWN_ON_START", true)
	if err := runOnce(ctx, cfg, client, store, notify, seed); err != nil {
		log.Printf("poll error: %v", err)
	}

	t := time.NewTicker(cfg.PollInterval)
	defer t.Stop()

	for {
		select {
		case <-ctx.Done():
			log.Printf("shutdown: %v", ctx.Err())
			return
		case <-t.C:
			if err := runOnce(ctx, cfg, client, store, notify, false); err != nil {
				log.Printf("poll error: %v", err)
			}
		}
	}
}

func runOnce(ctx context.Context, cfg *config.Config, client *police.Client, store *state.Store, notify *telegram.Notifier, seed bool) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	fines, err := client.ListFines(cfg.Plate)
	if err != nil {
		return err
	}
	if len(fines) == 0 {
		log.Printf("no rows matched selector (plate=%q); check POLICE_FINE_LIST_SELECTOR", cfg.Plate)
	}

	if seed {
		ids := make([]string, 0, len(fines))
		for _, f := range fines {
			ids = append(ids, f.ID)
		}
		if err := store.AddMany(ids); err != nil {
			return fmt.Errorf("seed state: %w", err)
		}
		log.Printf("seeded %d known fine id(s); new fines will be notified from next run onward", len(ids))
		return nil
	}

	for _, f := range fines {
		if store.Has(f.ID) {
			continue
		}
		msg := formatMessage(cfg.Plate, f)
		if err := notify.Send(msg); err != nil {
			log.Printf("telegram send failed for id=%s: %v", f.ID, err)
			continue
		}
		if err := store.Add(f.ID); err != nil {
			return fmt.Errorf("persist state: %w", err)
		}
		log.Printf("notified new fine id=%s", f.ID)
	}
	return nil
}

func formatMessage(plate string, f police.Fine) string {
	var b strings.Builder
	b.WriteString("New published fine on police.ge\n")
	b.WriteString("Plate: ")
	b.WriteString(plate)
	b.WriteString("\n")
	if f.Text != "" {
		b.WriteString(f.Text)
		b.WriteString("\n")
	}
	b.WriteString("https://police.ge/protocol/index.php?lang=en")
	return b.String()
}

func getenvBool(key string, def bool) bool {
	v := strings.TrimSpace(strings.ToLower(os.Getenv(key)))
	if v == "" {
		return def
	}
	switch v {
	case "1", "true", "yes", "on":
		return true
	case "0", "false", "no", "off":
		return false
	default:
		return def
	}
}
