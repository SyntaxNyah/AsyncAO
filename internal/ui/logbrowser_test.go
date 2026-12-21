package ui

import (
	"context"
	"testing"
	"time"

	"github.com/SyntaxNyah/AsyncAO/internal/logbrowser"
	"github.com/SyntaxNyah/AsyncAO/internal/tab"
	"github.com/SyntaxNyah/AsyncAO/internal/uikit"
)

func TestBuildModcallClip(t *testing.T) {
	now := time.Date(2026, 6, 29, 14, 32, 0, 0, time.UTC)
	log := []tab.ICLine{
		{Text: "Phoenix: one", Stamp: "14:30"},
		{Text: "Maya: two", Stamp: "14:31"},
		{Text: "Edgeworth: three", Stamp: "14:32"},
	}
	clip := modcallClipFromLog(log)
	// n caps to the last 2 lines; header is 5 lines.
	got := buildModcallClip("miku.pizza", "Phoenix called a mod: spam", clip, 2, now)
	if len(got) != 7 {
		t.Fatalf("clip lines = %d, want 7 (5 header + 2 IC)\n%q", len(got), got)
	}
	if got[0] != "AsyncAO modcall clip" || got[1] != "Server : miku.pizza" {
		t.Errorf("header = %q", got[:2])
	}
	if got[3] != "Notice : Phoenix called a mod: spam" {
		t.Errorf("notice line = %q", got[3])
	}
	// Only the last 2 IC lines, with timestamps, in order.
	if got[5] != "[14:31] Maya: two" || got[6] != "[14:32] Edgeworth: three" {
		t.Errorf("IC tail = %q", got[5:])
	}
	// n larger than the log keeps every line (no panic / negative slice).
	if all := buildModcallClip("s", "x", clip, 99, now); len(all) != 5+3 {
		t.Errorf("oversized n: lines = %d, want 8", len(all))
	}
}

// TestPollLogBrowserDropsCancelledResult pins latest-wins: a superseded scope load finishes late and cannot replace
// the newer scope that already landed.
func TestPollLogBrowserDropsCancelledResult(t *testing.T) {
	a := newTestApp(t, bareTestApp, nil)
	wake := make(chan struct{}, 1)
	a.logBrowserRes = uikit.NewAsyncResult[logbrowser.Result](a.async, func() { wake <- struct{}{} })
	a.logBrowser.loading = true
	release := make(chan struct{})
	a.logBrowserRes.Start("stale scope", func(context.Context) (logbrowser.Result, error) {
		<-release
		return logbrowser.Result{Servers: []string{"stale"}}, nil
	})
	a.logBrowserRes.Cancel()
	startTestAsyncResult(t, a.logBrowserRes, func(context.Context) (logbrowser.Result, error) {
		return logbrowser.Result{Servers: []string{"miku.pizza"}}, nil
	})
	waitTestWake(t, wake)
	a.pollLogBrowser()
	close(release)
	waitTestWake(t, wake)
	a.pollLogBrowser()
	if a.logBrowser.loading || len(a.logBrowser.servers) != 1 || a.logBrowser.servers[0] != "miku.pizza" {
		t.Fatalf("cancelled result replaced the fresh scope: loading=%v servers=%v", a.logBrowser.loading, a.logBrowser.servers)
	}
}
