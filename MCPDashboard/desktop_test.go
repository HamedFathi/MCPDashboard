package main

import (
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

func screenshot(t *testing.T, w fyne.Window, name string) {
	t.Helper()
	path := os.Getenv("MCP_MANAGER_PREVIEWS")
	if path == "" {
		return
	}
	file, err := os.Create(filepath.Join(path, name))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if err = png.Encode(file, w.Canvas().Capture()); err != nil {
		t.Fatal(err)
	}
}
func TestDashboardAndEditor(t *testing.T) {
	m := fixture(t)
	vs, codex := getTarget(t, m, "vscode", "User"), getTarget(t, m, "codex", "User")
	writeFixture(t, vs.Path, []byte("  \r\n"))
	app := test.NewApp()
	defer app.Quit()
	d := buildDesktop(app, m)
	d.window.Show()
	defer d.window.Close()
	e := d.buildEditor(playwright(), nil)
	e.window.Show()
	e.destinations.SetSelected([]string{vs.String(), codex.String()})
	if e.args.MinSize().Height <= e.command.MinSize().Height*2 {
		t.Fatal("Arguments editor is too short")
	}
	screenshot(t, e.window, "Registration.png")
	test.Tap(e.save)
	if len(d.rows) != 2 {
		t.Fatalf("save failed: %s", e.message.Text)
	}
	d.search.SetText("playwright")
	d.client.SetSelected("Codex")
	if len(d.filtered) != 1 {
		t.Fatal("filter failed")
	}
	d.table.Select(widget.TableCellID{Row: 0, Col: 0})
	test.Tap(d.disable)
	d.table.Select(widget.TableCellID{Row: 0, Col: 0})
	if r, ok := d.row(); !ok || r.State != "Disabled" {
		t.Fatal("disable button failed")
	}
	test.Tap(d.enable)
	d.client.SetSelected("All clients")
	d.project.SetText("Example workspace")
	d.table.Select(widget.TableCellID{Row: 0, Col: 0})
	d.details.SetText("playwright  ·  ~/.codex/config.toml")
	screenshot(t, d.window, "Dashboard.png")
	d.tabs.SelectIndex(1)
	d.tabs.Refresh()
	screenshot(t, d.window, "Profiles.png")
}
func TestEditorCanSkipDamagedDestination(t *testing.T) {
	m := fixture(t)
	vs, codex := getTarget(t, m, "vscode", "User"), getTarget(t, m, "codex", "User")
	raw := []byte("{bad")
	writeFixture(t, vs.Path, raw)
	app := test.NewApp()
	defer app.Quit()
	d := buildDesktop(app, m)
	d.window.Show()
	defer d.window.Close()
	e := d.buildEditor(playwright(), nil)
	e.window.Show()
	e.destinations.SetSelected([]string{vs.String(), codex.String()})
	test.Tap(e.save)
	if !e.recover.Visible() || !e.skip.Visible() {
		t.Fatalf("recovery actions unavailable: %s", e.message.Text)
	}
	test.Tap(e.skip)
	getRow(t, m, codex, "playwright")
	if string(readFixture(t, vs.Path)) != string(raw) {
		t.Fatal("skip wrote the damaged file")
	}
}

func TestClaudeUserPauseWithoutWorkspace(t *testing.T) {
	m := fixture(t)
	workspace := m.Project
	m.Project = ""
	destinations := targets(m.Home, "")
	claude := getTarget(t, m, "claude", "User")
	if _, err := m.Add(destinations, playwright(), nil); err != nil {
		t.Fatal(err)
	}
	before := string(readFixture(t, claude.Path))

	app := test.NewApp()
	defer app.Quit()
	d := buildDesktop(app, m)
	d.window.Show()
	defer d.window.Close()
	d.client.SetSelected("Claude Code")
	d.table.Select(widget.TableCellID{Row: 0, Col: 0})
	if d.disable.Disabled() || d.disable.Text != "Pause in workspace…" {
		t.Fatalf("missing workspace action: %q", d.disable.Text)
	}
	test.Tap(d.disable)
	overlays := d.window.Canvas().Overlays()
	if overlays.Top() == nil {
		t.Fatal("pause did not open the folder picker")
	}
	if d.manager.Project != "" || string(readFixture(t, claude.Path)) != before {
		t.Fatal("pause changed configuration before folder selection")
	}
	overlays.Remove(overlays.Top())

	d.setWorkspace(workspace)
	d.table.Select(widget.TableCellID{Row: 0, Col: 0})
	test.Tap(d.disable)
	if row, ok := d.row(); !ok || row.State != "Disabled in workspace" || d.enable.Disabled() {
		t.Fatal("pause did not update the selected row and expose resume")
	}
	m.Project = t.TempDir()
	if getRow(t, m, claude, "playwright").State != "Registered" {
		t.Fatal("pause changed the user registration outside the chosen workspace")
	}
	test.Tap(d.enable)
	if row, ok := d.row(); !ok || row.State != "Registered" || d.disable.Disabled() {
		t.Fatal("resume did not restore the row")
	}
}

func TestImportedPausedClaudeUserCanResumeWithoutWorkspace(t *testing.T) {
	m := fixture(t)
	m.Project = ""
	claude := getTarget(t, m, "claude", "User")
	plan, err := m.planProfile(Profile{Schema: profileSchema, Destinations: []ProfileDestination{{
		Client: claude.ID, Scope: claude.Scope, Format: "json", Active: "{}",
		Paused: `{"mcpServers":{"playwright":{"type":"stdio","command":"npx"}}}`,
	}}})
	if err != nil {
		t.Fatal(err)
	}
	if report, err := m.importProfile(plan); err != nil || report.Paused != 1 {
		t.Fatal(report, err)
	}
	app := test.NewApp()
	defer app.Quit()
	d := buildDesktop(app, m)
	defer d.window.Close()
	d.table.Select(widget.TableCellID{Row: 0, Col: 0})
	if row, ok := d.row(); !ok || row.State != "Paused" {
		t.Fatalf("paused import is not selected: %+v", row)
	}
	test.Tap(d.enable)
	if row := getRow(t, m, claude, "playwright"); row.State != "Registered" {
		t.Fatalf("resume left the registration %q", row.State)
	}
}

func TestOAuthCommandDoesNotExposeShellSyntaxFromServerName(t *testing.T) {
	m := fixture(t)
	t.Setenv("PATH", t.TempDir())
	claude := getTarget(t, m, "claude", "Workspace")
	writeFixture(t, claude.Path, []byte(`{"mcpServers":{"docs; echo unexpected":{"type":"http","url":"https://example.com/mcp"}}}`))

	app := test.NewApp()
	defer app.Quit()
	d := buildDesktop(app, m)
	d.window.Show()
	defer d.window.Close()
	d.table.Select(widget.TableCellID{Row: 0, Col: 0})
	if row, ok := d.row(); !ok || row.Name != "docs; echo unexpected" || d.login.Disabled() {
		t.Fatal("the remote registration does not offer OAuth setup")
	}
	test.Tap(d.login)
	overlay := d.window.Canvas().Overlays().Top()
	if overlay == nil {
		t.Fatal("OAuth setup did not open a dialog")
	}
	quoted := regexp.MustCompile(`'[^']*'|"[^"]*"`)
	for _, object := range test.LaidOutObjects(overlay) {
		entry, ok := object.(*widget.Entry)
		if ok && strings.Contains(quoted.ReplaceAllString(entry.Text, ""), ";") {
			t.Fatalf("copyable command contains unquoted shell syntax from the server name: %s", entry.Text)
		}
	}
}

func TestOAuthOffersCopyableCommandOnlyForSafeServerNames(t *testing.T) {
	for name, want := range map[string]string{"docs": "claude mcp login docs", "docs & echo unexpected": "", "my docs": ""} {
		t.Run(name, func(t *testing.T) {
			if want != "" && runtime.GOOS == "darwin" {
				t.Skip("an installed client outside PATH would open a terminal")
			}
			m := fixture(t)
			t.Setenv("PATH", t.TempDir())
			claude := getTarget(t, m, "claude", "Workspace")
			writeFixture(t, claude.Path, []byte(`{"mcpServers":{"`+name+`":{"type":"http","url":"https://example.com/mcp"}}}`))

			app := test.NewApp()
			defer app.Quit()
			d := buildDesktop(app, m)
			d.window.Show()
			defer d.window.Close()
			d.table.Select(widget.TableCellID{Row: 0, Col: 0})
			test.Tap(d.login)
			overlay := d.window.Canvas().Overlays().Top()
			if overlay == nil {
				t.Fatal("OAuth setup did not open a dialog")
			}
			command, guidance := "", false
			for _, object := range test.LaidOutObjects(overlay) {
				switch o := object.(type) {
				case *widget.Entry:
					command = o.Text
				case *widget.Label:
					guidance = guidance || strings.Contains(o.Text, "MCP panel")
				}
			}
			if command != want || guidance != (want == "") {
				t.Fatalf("command = %q, MCP panel guidance = %v; want command %q", command, guidance, want)
			}
		})
	}
}

type queuedDriver struct {
	fyne.Driver
	calls chan func()
}

func (d queuedDriver) DoFromGoroutine(f func(), _ bool) { d.calls <- f }

type queuedApp struct {
	fyne.App
	driver queuedDriver
}

func (a queuedApp) Driver() fyne.Driver { return a.driver }

func TestHTTPTestKeepsNewestResultWhenEarlierProbeFinishesLast(t *testing.T) {
	m := fixture(t)
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/beta" {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		<-release
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":{"protocolVersion":"2025-11-25"}}`))
	}))
	defer server.Close()
	unblock := sync.OnceFunc(func() { close(release) })
	defer unblock()
	for _, name := range []string{"alpha", "beta"} {
		spec := Definition{Name: name, Transport: "http", URL: server.URL + "/" + name}
		if _, err := m.Add([]Target{getTarget(t, m, "cursor", "User")}, spec, nil); err != nil {
			t.Fatal(err)
		}
	}

	base := test.NewApp()
	defer base.Quit()
	driver := queuedDriver{base.Driver(), make(chan func(), 2)}
	app := queuedApp{base, driver}
	fyne.SetCurrentApp(app)
	d := buildDesktop(app, m)
	d.window.Show()
	defer d.window.Close()
	for row := range d.filtered {
		d.table.Select(widget.TableCellID{Row: row, Col: 0})
		test.Tap(d.probeButton)
		confirmed := false
		for _, object := range test.LaidOutObjects(d.window.Canvas().Overlays().Top()) {
			if button, ok := object.(*widget.Button); ok && button.Importance == widget.HighImportance {
				test.Tap(button)
				confirmed = true
				break
			}
		}
		if !confirmed {
			t.Fatal("test confirmation is unavailable")
		}
	}
	(<-driver.calls)()
	if !strings.Contains(d.status.Text, "HTTP 500") {
		t.Fatalf("newest test did not report its failure: %q", d.status.Text)
	}
	unblock()
	(<-driver.calls)()
	if strings.Contains(d.status.Text, "succeeded") && !strings.Contains(d.status.Text, "alpha") {
		t.Fatalf("earlier test replaced the newest result: %q", d.status.Text)
	}
}

func TestEditConnectionPreservesUntouchedArguments(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
	}{
		{"empty argument", []string{"--profile", "", "--verbose"}},
		{"multiline argument", []string{"-c", "import server\nserver.run()"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := fixture(t)
			cursor := getTarget(t, m, "cursor", "User")
			spec := Definition{Name: "local", Transport: "stdio", Command: "python", Args: tc.args}
			if _, err := m.Add([]Target{cursor}, spec, nil); err != nil {
				t.Fatal(err)
			}
			app := test.NewApp()
			defer app.Quit()
			d := buildDesktop(app, m)
			d.window.Show()
			defer d.window.Close()
			d.table.Select(widget.TableCellID{Row: 0, Col: 0})
			test.Tap(d.edit)

			var command *widget.Entry
			var save *widget.Button
			for _, w := range app.Driver().AllWindows() {
				if w.Title() != "Edit connection" {
					continue
				}
				for _, o := range test.LaidOutObjects(w.Content()) {
					switch x := o.(type) {
					case *widget.Entry:
						if !x.MultiLine {
							command = x
						}
					case *widget.Button:
						if x.Text == "Save connection" {
							save = x
						}
					}
				}
			}
			if command == nil || save == nil || command.Text != "python" {
				t.Fatal("connection editor unavailable")
			}
			command.SetText("python3")
			test.Tap(save)

			entry := getRow(t, m, cursor, "local").entry
			if entry["command"] != "python3" {
				t.Fatalf("executable was not saved: %v", entry["command"])
			}
			if got := stringsValue(entry["args"]); !reflect.DeepEqual(got, tc.args) {
				t.Fatalf("editing the executable changed its arguments: got %q, want %q", got, tc.args)
			}
		})
	}
}

func TestEditConnectionRefusesArgumentEditsItCannotRepresent(t *testing.T) {
	for _, original := range [][]string{
		{"--profile", "", "--verbose"},
		{"--verbose", "-c", "import server\nserver.run()"},
	} {
		m := fixture(t)
		cursor := getTarget(t, m, "cursor", "User")
		spec := Definition{Name: "local", Transport: "stdio", Command: "python", Args: original}
		if _, err := m.Add([]Target{cursor}, spec, nil); err != nil {
			t.Fatal(err)
		}
		app := test.NewApp()
		defer app.Quit()
		d := buildDesktop(app, m)
		d.window.Show()
		defer d.window.Close()
		d.table.Select(widget.TableCellID{Row: 0, Col: 0})
		test.Tap(d.edit)

		var args *widget.Entry
		var save *widget.Button
		for _, w := range app.Driver().AllWindows() {
			if w.Title() != "Edit connection" {
				continue
			}
			for _, o := range test.LaidOutObjects(w.Content()) {
				switch x := o.(type) {
				case *widget.Entry:
					if x.MultiLine {
						args = x
					}
				case *widget.Button:
					if x.Text == "Save connection" {
						save = x
					}
				}
			}
		}
		if args == nil || save == nil {
			t.Fatal("connection editor unavailable")
		}
		args.SetText(strings.Replace(args.Text, "--verbose", "--quiet", 1))
		test.Tap(save)

		if got := stringsValue(getRow(t, m, cursor, "local").entry["args"]); !reflect.DeepEqual(got, original) {
			t.Fatalf("editing one argument changed the others: got %q, want %q", got, original)
		}
		explained := false
		for _, w := range app.Driver().AllWindows() {
			if w.Title() != "Edit connection" {
				continue
			}
			for _, o := range test.LaidOutObjects(w.Content()) {
				if l, ok := o.(*widget.Label); ok && l.Visible() && strings.Contains(l.Text, "cannot be edited here") {
					explained = true
				}
			}
		}
		if !explained {
			t.Fatal("refused edit was not explained")
		}
	}
}

func TestSelectingClaudeUserWithoutWorkspaceShowsFilePath(t *testing.T) {
	m := fixture(t)
	m.Project = ""
	claude := getTarget(t, m, "claude", "User")
	if _, err := m.Add([]Target{claude}, playwright(), nil); err != nil {
		t.Fatal(err)
	}
	app := test.NewApp()
	defer app.Quit()
	d := buildDesktop(app, m)
	defer d.window.Close()
	d.table.Select(widget.TableCellID{Row: 0, Col: 0})
	if !strings.Contains(d.details.Text, claude.Path) {
		t.Fatalf("selected registration details omit the file path: %q", d.details.Text)
	}
}

func TestResumingPausedClaudeUserReportsUserDestination(t *testing.T) {
	m := fixture(t)
	m.Project = ""
	claude := getTarget(t, m, "claude", "User")
	plan, err := m.planProfile(Profile{Schema: profileSchema, Destinations: []ProfileDestination{{
		Client: claude.ID, Scope: claude.Scope, Format: "json", Active: "{}",
		Paused: `{"mcpServers":{"playwright":{"type":"stdio","command":"npx"}}}`,
	}}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := m.importProfile(plan); err != nil {
		t.Fatal(err)
	}
	app := test.NewApp()
	defer app.Quit()
	d := buildDesktop(app, m)
	defer d.window.Close()
	d.table.Select(widget.TableCellID{Row: 0, Col: 0})
	test.Tap(d.enable)
	if want := "Updated playwright in " + claude.String() + "."; !strings.Contains(d.status.Text, want) {
		t.Fatalf("resume status = %q, want %q", d.status.Text, want)
	}
}
