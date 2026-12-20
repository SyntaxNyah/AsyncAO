package ui

import (
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
)

// TestCharMetaResultIsSingleFlight pins one result per URL: a repeated miss cannot start a duplicate, and the normal
// poll lands the result and frees the key for a later fetch.
func TestCharMetaResultIsSingleFlight(t *testing.T) {
	a, cleanup := roomFactoryApp(t)
	defer cleanup()
	a.activeState().urls = courtroom.NewURLBuilder(gateOrigin)
	url := a.charINIURL("Phoenix")

	_ = a.charMetaFor(a.activeState().urls, "Phoenix")
	result := a.charMetaRes[url]
	if result == nil {
		t.Fatal("first miss did not start a result")
	}
	if _, settled := a.charMetaCache[url]; settled {
		t.Fatal("an in-flight fetch was marked settled")
	}
	_ = a.charMetaFor(a.activeState().urls, "Phoenix")
	if len(a.charMetaRes) != 1 || a.charMetaRes[url] != result {
		t.Fatal("a repeated miss replaced the in-flight result")
	}

	waitTestAsyncResult(t, result)
	a.pollCharMeta()
	if !a.charMetaCache[url].done {
		t.Fatal("the completed result did not land through pollCharMeta")
	}
	if _, loading := a.charMetaRes[url]; loading {
		t.Fatal("the landed result stayed in flight")
	}
}
