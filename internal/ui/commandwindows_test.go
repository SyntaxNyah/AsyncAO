package ui

import (
	"slices"
	"testing"

	"github.com/SyntaxNyah/AsyncAO/internal/config"
	"github.com/SyntaxNyah/AsyncAO/internal/courtroom"
	"github.com/SyntaxNyah/AsyncAO/internal/protocol"
	"github.com/SyntaxNyah/AsyncAO/internal/sdl"
)

const (
	aboutCommand = `{"name":"about","description":"Who made this.","group":"Server","section":"Server","forms":[{"usage":"/about"}]}`
	areaCommand  = `{"name":"area","aliases":["goto"],"group":"This area","icon":"home","section":"Areas","forms":[{"usage":"/area <id>","arguments":[{"name":"id","type":"number","list":"area","choices":["0","1"],"meanings":["Lobby","Courtroom"]}]}]}`
	banCommand   = `{"name":"ban","group":"Bans","icon":"hammer","section":"Moderation","forms":[{"usage":"/ban","arguments":[{"name":"person","type":"person"},{"name":"duration","type":"duration"},{"name":"reason","type":"text","optional":true,"rest":true}]}]}`
)

// commandApp is on a server with these commands.
func commandApp(t *testing.T, sent *[]string, commands ...string) *App {
	t.Helper()
	a, cleanup := stageThemedCourtroom(t)
	t.Cleanup(cleanup)
	a.activeState().sess = courtroom.NewSession(func(p protocol.Packet) error {
		*sent = append(*sent, p.String())
		return nil
	}, "hdid")
	a.activeState().sess.HandlePacket(protocol.NewPacket("FL", protocol.FeatureCommandPackets))
	a.activeState().sess.HandlePacket(protocol.NewPacket("DONE"))
	a.activeState().sess.HandlePacket(protocol.NewPacket("CML", commands...))
	*sent = nil
	a.d.Prefs.SetMacros(nil)
	return a
}

// toolFrame draws a window with the mouse at a place.
func toolFrame(a *App, kind int, x, y int32, down bool) {
	widgetFrame(a.ctx, x, y, down)
	k := &toolKinds[kind]
	k.draw(a, k.w, k.h)
}

func clickTool(a *App, kind int, x, y int32) {
	toolFrame(a, kind, x, y, true)
	toolFrame(a, kind, x, y, false)
}

func TestCommandLookupRunsAForm(t *testing.T) {
	var sent []string
	a := commandApp(t, &sent, areaCommand, aboutCommand)
	toolFrame(a, toolCommands, -1, -1, false)
	if a.activeScreen().cmdLookup.group != "This area" {
		t.Fatalf("starts with the group %q, want the first one of the server", a.activeScreen().cmdLookup.group)
	}
	_, form, bar := toolRects(toolKinds[toolCommands].w, toolKinds[toolCommands].h)
	clickTool(a, toolCommands, form.X+2*setPad, form.Y+setHeadH+cmdRowH/2)
	look := &a.activeScreen().cmdLookup
	if look.fill.name != "area" {
		t.Fatalf("the row opened %q", look.fill.name)
	}
	runX, runY := bar.X+bar.W-setPad-setGap, bar.Y+bar.H/2
	clickTool(a, toolCommands, runX, runY)
	if len(sent) != 0 {
		t.Fatalf("ran without its argument: %q", sent)
	}
	look.fill.typed[0] = "1"
	clickTool(a, toolCommands, runX, runY)
	if want := []string{"CMD#" + a.oocNameOrDefault() + "#area#1#%"}; !slices.Equal(sent, want) {
		t.Errorf("sent %q, want %q", sent, want)
	}
	if look.fill.sent != "/area 1" || !slices.Equal(a.commandsUsed, []string{"area"}) {
		t.Errorf("says it sent %q, used %q", look.fill.sent, a.commandsUsed)
	}
}

func TestValuesAreAddedAndTakenOut(t *testing.T) {
	argument := &courtroom.CommandArgument{Separator: ","}
	fill := &commandFill{typed: []string{"4,1"}}
	for _, step := range []struct{ pick, want string }{
		{"12", "4,12"}, // in place of the half-typed 1
		{"7", "4,12,7"},
		{"12", "4,7"},
		{"7", "4"},
		{"4", ""},
		{"4", "4"},
	} {
		fill.toggleValue(argument, step.pick)
		if fill.typed[0] != step.want {
			t.Errorf("after %s: %q, want %q", step.pick, fill.typed[0], step.want)
		}
	}
}

func TestCommandLookupFindsAndStars(t *testing.T) {
	var sent []string
	a := commandApp(t, &sent, areaCommand, aboutCommand, banCommand)
	shown := func() (names []string) {
		for _, part := range a.commandParts() {
			for _, command := range part.commands {
				names = append(names, command.Name)
			}
		}
		return names
	}
	a.activeScreen().cmdLookup.search = "/goto"
	if got := shown(); !slices.Equal(got, []string{"area"}) {
		t.Errorf("the alias finds %q", got)
	}
	a.activeScreen().cmdLookup.search = "a"
	if got := shown(); !slices.Equal(got, []string{"about", "area", "ban"}) {
		t.Errorf("a letter finds %q", got)
	}
	a.activeScreen().cmdLookup.search, a.activeScreen().cmdLookup.group = "", cmdFavourites
	if got := shown(); len(got) != 0 {
		t.Errorf("favourites %q before any star", got)
	}
	a.starCommand("ban", true)
	a.starCommand("ban", true)
	if got := shown(); !slices.Equal(got, []string{"ban"}) {
		t.Errorf("favourites %q", got)
	}
	a.starCommand("ban", false)
	if got := shown(); len(got) != 0 {
		t.Errorf("favourites %q after taking the star away", got)
	}
}

func TestCommandAnswer(t *testing.T) {
	var sent []string
	a := commandApp(t, &sent, aboutCommand)
	a.pushOOC("Server: before", "Server", true)
	a.openCommandForm("about", 0)
	a.startCommand()
	fill := &a.activeScreen().cmdLookup.fill
	const width = int32(400)
	if got := a.commandAnswer(fill, width); len(got) != 0 {
		t.Errorf("an old line counts as the answer: %q", got)
	}
	a.pushOOC("Ben: hello", "Ben", false)
	a.pushOOC("Server: one\ntwo", "Server", true)
	if got := a.commandAnswer(fill, width); !slices.Equal(got, []string{"one", "two"}) {
		t.Errorf("answer %q", got)
	}
}

// keepAs makes a quick command of /ban with these values.
func keepAs(t *testing.T, a *App, label string, typed ...string) config.MacroSpec {
	t.Helper()
	fill := &commandFill{name: "ban", typed: typed}
	command, form := a.filledCommand(fill)
	a.startNaming(fill, command, form)
	if label != "" {
		fill.label = label
	}
	if news, ok := a.keepQuick(fill, command, form); !ok {
		t.Fatalf("not kept: %s", news)
	}
	macros := a.d.Prefs.Load().Macros()
	return macros[len(macros)-1]
}

func TestKeepQuickCommand(t *testing.T) {
	var sent []string
	a := commandApp(t, &sent, areaCommand, banCommand)
	whole := keepAs(t, a, "Out with spam", "3", "1d", "Spam")
	if whole.Name != "Out with spam" || whole.Lines[0] != "/ban 3 1d Spam" || whole.Asks || whole.Icon != "hammer" || whole.Color != "green" {
		t.Errorf("kept %+v", whole)
	}
	open := keepAs(t, a, "", "", "1d", "")
	if open.Name != "Ban 1d" || open.Lines[0] != "/ban ? 1d" || !open.Asks {
		t.Errorf("kept %+v", open)
	}

	a.runQuick(a.d.Prefs.Load().Macros(), 1)
	quick := &a.activeScreen().cmdQuick
	if len(a.activeState().oocQueue) != 0 || quick.fill.name != "ban" || !slices.Equal(quick.fill.typed, []string{"", "1d", ""}) {
		t.Fatalf("an open one has to ask first: %+v", quick.fill)
	}
	quick.fill.typed[0] = "4"
	a.runQuickFill()
	if want := []string{"CMD#" + a.oocNameOrDefault() + "#ban#4#1d#%"}; !slices.Equal(sent, want) {
		t.Errorf("sent %q, want %q", sent, want)
	}
	a.runQuick(a.d.Prefs.Load().Macros(), 0)
	if len(a.activeState().oocQueue) != 1 || a.activeState().oocQueue[0].line != "/ban 3 1d Spam" {
		t.Errorf("queued %+v", a.activeState().oocQueue)
	}
}

// A command without arguments runs on a click, but not while one picks the command for a new button.
func TestPickCommandForQuickButton(t *testing.T) {
	var sent []string
	a := commandApp(t, &sent, aboutCommand, areaCommand)
	toolFrame(a, toolQuick, -1, -1, false)
	clickTool(a, toolQuick, setGap+quickPad, 2*quickPad+quickSearchH+quickHeadH+quickTileH/2) // New
	quick := &a.activeScreen().cmdQuick
	if !quick.isPicking {
		t.Fatal("New does not show the commands")
	}
	rows := a.quickParts(nil)[1].rows
	if len(rows) != 2 {
		t.Fatalf("%d commands to pick from, want 2", len(rows))
	}
	clickTool(a, toolQuick, setGap+quickPad, 2*quickPad+quickSearchH+quickHeadH+wardRowH/2) // the first, /about
	if quick.fill.name != "about" || !quick.fill.naming || len(sent) != 0 {
		t.Fatalf("open %q, naming %v, sent %q", quick.fill.name, quick.fill.naming, sent)
	}
	toolFrame(a, toolQuick, -1, -1, false)
	a.ctx.Frame.Begin(0)
	a.ctx.Focus.Set(commandLabelID)
	keyDown(a.ctx, sdl.K_RETURN, 0)
	a.drawQuickCommands(toolKinds[toolQuick].w, toolKinds[toolQuick].h)
	macros := a.d.Prefs.Load().Macros()
	if len(macros) != 1 || macros[0].Lines[0] != "/about" || quick.isPicking || len(sent) != 0 {
		t.Errorf("kept %+v, still picking %v, sent %q", macros, quick.isPicking, sent)
	}
}

func TestEditQuickCommands(t *testing.T) {
	a := commandApp(t, &[]string{}, aboutCommand)
	a.d.Prefs.SetMacros([]config.MacroSpec{{Name: "one", Lines: []string{"/about"}}, {Name: "two", Key: "q", Lines: []string{"/a", "/b"}}, {Name: "three", Lines: []string{"/c"}}})
	a.startQuickEdit()
	a.activeScreen().cmdQuick.labels[0], a.activeScreen().cmdQuick.labels[1] = "  First ", " "
	toolFrame(a, toolQuick, -1, -1, false)
	a.removeQuick(2)
	a.finishQuickEdit()
	var got []string
	for _, macro := range a.d.Prefs.Load().Macros() {
		got = append(got, macro.Name+macro.Key)
	}
	if !slices.Equal(got, []string{"First", "twoq"}) {
		t.Errorf("macros %q", got)
	}
}

func TestQuickCommandsWithTheKeyboard(t *testing.T) {
	var sent []string
	a := commandApp(t, &sent, aboutCommand, areaCommand)
	a.starCommand("about", true)
	defer a.starCommand("about", false)
	a.activeScreen().cmdQuick.search = "a"
	press := func(key sdl.Keycode) {
		widgetFrame(a.ctx, -1, -1, false)
		a.ctx.Focus.Set(commandSearchID)
		keyDown(a.ctx, key, 0)
		a.drawQuickCommands(toolKinds[toolQuick].w, toolKinds[toolQuick].h)
	}
	press(sdl.K_DOWN)
	if a.activeScreen().cmdQuick.marked != 1 {
		t.Fatalf("marked %d after Down", a.activeScreen().cmdQuick.marked)
	}
	press(sdl.K_UP)
	a.takeQuickRow(nil, a.quickParts(nil)[1].rows[a.activeScreen().cmdQuick.marked])
	if want := []string{"CMD#" + a.oocNameOrDefault() + "#about#%"}; !slices.Equal(sent, want) {
		t.Errorf("sent %q, want %q", sent, want)
	}
	if a.activeScreen().cmdQuick.search != "" {
		t.Errorf("the search stays at %q", a.activeScreen().cmdQuick.search)
	}
}

// A server without a command list still has the macros.
func TestQuickCommandsOnAnyServer(t *testing.T) {
	a := commandApp(t, &[]string{})
	a.d.Prefs.SetMacros([]config.MacroSpec{{Name: "area", Lines: []string{"/area ?"}, Asks: true}})
	toolFrame(a, toolQuick, -1, -1, false)
	a.runQuick(a.d.Prefs.Load().Macros(), 0)
	if a.activeScreen().cmdQuick.foot != "This server has no /area" || len(a.activeState().oocQueue) != 0 {
		t.Errorf("says %q, queued %d", a.activeScreen().cmdQuick.foot, len(a.activeState().oocQueue))
	}
}
