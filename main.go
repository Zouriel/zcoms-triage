// Command zcoms-triage is the zcoms triage component: a standalone, pure-Go
// process that periodically reads the owner's unread Telegram (via the core
// daemon's IPC socket) and WhatsApp (via the Baileys sidecar), asks an AI agent
// which messages matter, DMs the owner a digest, and marks the rest read.
//
// It owns no Telegram session — the core daemon (zc init agent) does. This
// process just talks to it over IPC, so it builds and runs without cgo/TDLib.
package main

import (
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/Zouriel/zcoms-sdk/agent"
	"github.com/Zouriel/zcoms-sdk/ipc"
)

func main() {
	log.SetFlags(log.LstdFlags)
	log.Println("[triage] component starting")

	client, err := ipc.NewDefault()
	if err != nil {
		log.Fatalf("[triage] cannot resolve daemon socket: %v", err)
	}

	// Brief warm-up so we don't race the daemon coming up after a co-restart,
	// then an initial pass, then follow the schedule (re-read from disk so
	// `zc triage <schedule>`/on/off take effect without restarting this process).
	time.Sleep(20 * time.Second)
	if s, _, err := agent.LoadOrSeedSettings(); err == nil && s.Triage.Enabled {
		runOnce(client, s)
	}

	lastKey := ""
	nextRun := time.Now()
	for {
		time.Sleep(30 * time.Second)
		s, _, err := agent.LoadOrSeedSettings()
		if err != nil {
			continue
		}
		if !s.Triage.Enabled {
			lastKey = ""
			continue
		}
		key := strings.ToLower(strings.TrimSpace(s.Triage.Schedule))
		if key != lastKey {
			lastKey = key
			nextRun = s.Triage.NextRun(time.Now()) // schedule changed -> reschedule
		}
		if !time.Now().Before(nextRun) {
			runOnce(client, s)
			nextRun = s.Triage.NextRun(time.Now())
		}
	}
}

// platformLabel renders a triage source for the digest prompt.
func platformLabel(source string) string {
	if source == "wa" {
		return "WhatsApp"
	}
	return "Telegram"
}

// snippet truncates long message text for the prompt.
func snippet(s string, max int) string {
	s = strings.TrimSpace(s)
	if len(s) <= max {
		return s
	}
	return s[:max] + "…"
}

// timeLabel renders when a message arrived, e.g. "2h ago (Sat 14:32)".
func timeLabel(t time.Time) string {
	if t.IsZero() {
		return "unknown time"
	}
	return fmt.Sprintf("%s (%s)", humanAgo(t), t.Format("Mon 15:04"))
}

func humanAgo(t time.Time) string {
	d := time.Since(t)
	switch {
	case d < time.Minute:
		return "just now"
	case d < time.Hour:
		return fmt.Sprintf("%dm ago", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh ago", int(d.Hours()))
	default:
		return fmt.Sprintf("%dd ago", int(d.Hours()/24))
	}
}
