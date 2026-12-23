package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"unicode/utf16"
)

func fixture(t *testing.T) Manager {
	t.Helper()
	dir := t.TempDir()
	project := filepath.Join(dir, "workspace")
	if err := os.Mkdir(project, 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CODEX_HOME", filepath.Join(dir, ".codex"))
	t.Setenv("CLAUDE_CONFIG_DIR", dir)
	t.Setenv("GEMINI_CLI_HOME", dir)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(dir, ".config"))
	t.Setenv("APPDATA", filepath.Join(dir, "appdata"))
	return Manager{Home: dir, Project: project, StateDir: filepath.Join(dir, "manager")}
}
func getTarget(t *testing.T, m Manager, id, scope string) Target {
	t.Helper()
	for _, target := range targets(m.Home, m.Project) {
		if target.ID == id && target.Scope == scope {
			return target
		}
	}
	t.Fatalf("target %s %s unavailable", id, scope)
	return Target{}
}
func getRow(t *testing.T, m Manager, target Target, name string) Registration {
	t.Helper()
	rows, warnings := m.List([]Target{target})
	if len(warnings) > 0 {
		t.Fatal(warnings)
	}
	for _, r := range rows {
		if r.Name == name {
			return r
		}
	}
	t.Fatalf("missing %s", name)
	return Registration{}
}
func writeFixture(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := atomicWrite(path, data, 0600); err != nil {
		t.Fatal(err)
	}
}
func readFixture(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}
func playwright() Definition {
	return Definition{Name: "playwright", Transport: "stdio", Command: "npx", Args: []string{"-y", "@playwright/mcp@latest"}}
}
func TestAllClientLifecycles(t *testing.T) {
	m := fixture(t)
	for _, target := range targets(m.Home, m.Project) {
		t.Run(target.String(), func(t *testing.T) {
			spec := playwright()
			if _, err := m.Add([]Target{target}, spec, nil); err != nil {
				t.Fatal(err)
			}
			row := getRow(t, m, target, spec.Name)
			if row.State != "Registered" || row.Transport != "stdio" {
				t.Fatal(row.State, row.Transport)
			}
			if err := m.Act(row, "disable", Definition{}); err != nil {
				t.Fatal(err)
			}
			row = getRow(t, m, target, spec.Name)
			if row.State == "Registered" {
				t.Fatal("did not disable")
			}
			if err := m.Act(row, "enable", Definition{}); err != nil {
				t.Fatal(err)
			}
			row = getRow(t, m, target, spec.Name)
			if row.State != "Registered" || !includes(stringsValue(row.entry["args"]), "@playwright/mcp@latest") {
				t.Fatal("resume lost configuration")
			}
			if err := m.Act(row, "remove", Definition{}); err != nil {
				t.Fatal(err)
			}
			rows, warnings := m.List([]Target{target})
			if len(rows) != 0 || len(warnings) != 0 {
				t.Fatal(rows, warnings)
			}
		})
	}
}
func TestAutoInitializeVSCodeSettings(t *testing.T) {
	utf16Data := []byte{0xff, 0xfe}
	for _, unit := range utf16.Encode([]rune(`{"keep":"✨"}`)) {
		utf16Data = binary.LittleEndian.AppendUint16(utf16Data, unit)
	}
	for _, tc := range []struct {
		name  string
		input []byte
		keep  string
	}{
		{"missing parent and file", nil, ""},
		{"zero bytes", []byte{}, ""},
		{"whitespace", []byte("  \r\n\t"), ""},
		{"UTF-8 BOM only", []byte{0xef, 0xbb, 0xbf}, ""},
		{"line comment only", []byte("// preserve comment"), "preserve comment"},
		{"block comment only", []byte("/* preserve comment */"), "preserve comment"},
		{"unset servers", []byte(`{"servers":null,"keep":true}`), "keep"},
		{"UTF-16 file", utf16Data, "✨"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := fixture(t)
			vs := getTarget(t, m, "vscode", "User")
			if tc.input != nil {
				writeFixture(t, vs.Path, tc.input)
			}
			if _, err := m.Add([]Target{vs}, playwright(), nil); err != nil {
				t.Fatal(err)
			}
			r := getRow(t, m, vs, "playwright")
			if r.entry["type"] != "stdio" || r.entry["command"] != "npx" {
				t.Fatal("wrong VS Code entry")
			}
			raw := readFixture(t, vs.Path)
			if tc.keep != "" && !strings.Contains(string(raw), tc.keep) {
				t.Fatal("lost existing data")
			}
			if tc.name == "UTF-8 BOM only" && !bytes.HasPrefix(raw, tc.input) {
				t.Fatal("UTF-8 BOM lost")
			}
		})
	}
}
func TestRecoveryRequiresMatchingApprovalAndBackup(t *testing.T) {
	m := fixture(t)
	vs, codex := getTarget(t, m, "vscode", "User"), getTarget(t, m, "codex", "User")
	raw := []byte("{\n  \"servers\": {\n  \"private\": ???\n}")
	writeFixture(t, vs.Path, raw)
	batch := []Target{codex, vs}
	_, err := m.Add(batch, playwright(), nil)
	var issue *RecoveryNeeded
	if !errors.As(err, &issue) || issue.Target.ID != "vscode" || !strings.Contains(issue.Error(), "line 3") {
		t.Fatalf("unexpected diagnostic: %v", err)
	}
	if !bytes.Equal(readFixture(t, vs.Path), raw) {
		t.Fatal("modified malformed file")
	}
	if _, err := os.Stat(codex.Path); !os.IsNotExist(err) {
		t.Fatal("batch preflight wrote a config")
	}
	writeFixture(t, vs.Path, append(bytes.Clone(raw), '\n'))
	approval := map[string]*ConfigError{vs.Path: issue.Issue}
	if _, err := m.Add(batch, playwright(), approval); !errors.As(err, &issue) {
		t.Fatalf("accepted stale recovery approval: %v", err)
	}
	writeFixture(t, vs.Path, raw)
	backups, err := m.Add(batch, playwright(), approval)
	if err != nil || len(backups) != 1 {
		t.Fatal(backups, err)
	}
	if !bytes.Equal(readFixture(t, backups[0]), raw) {
		t.Fatal("backup differs from original")
	}
	getRow(t, m, vs, "playwright")
	getRow(t, m, codex, "playwright")
}
func TestRecoverWrongServerCollectionPreservesUnrelatedSettings(t *testing.T) {
	m := fixture(t)
	vs := getTarget(t, m, "vscode", "User")
	raw := []byte(`{"servers":[],"inputs":[{"id":"keep","type":"promptString"}]}`)
	writeFixture(t, vs.Path, raw)
	_, err := m.Add([]Target{vs}, playwright(), nil)
	var issue *RecoveryNeeded
	if !errors.As(err, &issue) {
		t.Fatal(err)
	}
	backups, err := m.Add([]Target{vs}, playwright(), map[string]*ConfigError{vs.Path: issue.Issue})
	if err != nil || len(backups) != 1 {
		t.Fatal(backups, err)
	}
	if !bytes.Contains(readFixture(t, vs.Path), []byte("\"keep\"")) {
		t.Fatal("removed unrelated settings")
	}
}
func TestAuthPreservationAndConnectionChange(t *testing.T) {
	m := fixture(t)
	codex, cursor := getTarget(t, m, "codex", "User"), getTarget(t, m, "cursor", "User")
	writeFixture(t, cursor.Path, []byte("{\n // keep comment\n \"mcpServers\":{\"existing\":{\"command\":\"npx\"}},\n}"))
	t.Setenv("MCP_TOKEN", "secret-sentinel-never-store")
	d := Definition{Name: "remote", Transport: "http", URL: "https://example.com/mcp", Bearer: "MCP_TOKEN", Headers: map[string]string{"X-API-Key": "KEY"}}
	if _, err := m.Add([]Target{codex, cursor}, d, nil); err != nil {
		t.Fatal(err)
	}
	raw := string(readFixture(t, cursor.Path))
	if !strings.Contains(raw, "keep comment") || !strings.Contains(raw, "Bearer ${env:MCP_TOKEN}") || strings.Contains(raw, "secret-sentinel") {
		t.Fatal("config did not preserve comments and environment references")
	}
	r := getRow(t, m, codex, d.Name)
	if err := m.Act(r, "disable", Definition{}); err != nil {
		t.Fatal(err)
	}
	r = getRow(t, m, codex, d.Name)
	change := Definition{URL: "https://other.example/mcp"}
	if err := m.Act(r, "connection", change); err == nil {
		t.Fatal("allowed credentials to follow changed destination")
	}
	change.ResetAuth = true
	if err := m.Act(r, "connection", change); err != nil {
		t.Fatal(err)
	}
	r = getRow(t, m, codex, d.Name)
	if r.entry["bearer_token_env_var"] != nil || r.entry["url"] != change.URL || r.State != "Disabled" {
		t.Fatal("connection edit removed or preserved the wrong fields")
	}
}
func TestProbeWithEnvironment(t *testing.T) {
	t.Setenv("TEST_TOKEN", "my-secret")
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer my-secret" {
			w.WriteHeader(401)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, "data: {\"jsonrpc\":\"2.0\",\"id\":1,\"result\":{\"protocolVersion\":\"2025-11-25\"}}\n\n")
	}))
	defer s.Close()
	r := Registration{Transport: "http", entry: object{"url": s.URL, "headers": object{"Authorization": "Bearer ${env:TEST_TOKEN}"}}}
	if result, err := probe(context.Background(), r); err != nil || !strings.Contains(result, "succeeded") {
		t.Fatal(result, err)
	}
}
func TestUnchangedConnectionWithEmptyArgumentsKeepsAuth(t *testing.T) {
	m := fixture(t)
	cursor := getTarget(t, m, "cursor", "User")
	writeFixture(t, cursor.Path, []byte(`{"mcpServers":{"local":{"command":"uvx","args":[],"env":{"API_KEY":"${env:API_KEY}"}}}}`))
	unchanged := Definition{Command: "uvx", ResetAuth: true}
	if err := m.Act(getRow(t, m, cursor, "local"), "connection", unchanged); err != nil {
		t.Fatal(err)
	}
	if env, _ := getRow(t, m, cursor, "local").entry["env"].(map[string]any); env["API_KEY"] != "${env:API_KEY}" {
		t.Fatalf("saving an unchanged connection cleared its environment: %v", env)
	}
}

func TestCommandChangeKeepsCommentsInUnchangedArguments(t *testing.T) {
	m := fixture(t)
	cursor := getTarget(t, m, "cursor", "User")
	writeFixture(t, cursor.Path, []byte("{\"mcpServers\":{\"local\":{\"command\":\"npx\",\"args\":[\n// keep argument comment\n\"--headless\"\n]}}}"))
	if err := m.Act(getRow(t, m, cursor, "local"), "connection", Definition{Command: "bunx", Args: []string{"--headless"}}); err != nil {
		t.Fatal(err)
	}
	if raw := string(readFixture(t, cursor.Path)); !strings.Contains(raw, "bunx") || !strings.Contains(raw, "keep argument comment") {
		t.Fatalf("changing the command lost the comment in unchanged arguments:\n%s", raw)
	}
}

func TestPauseDoesNotDiscardAnotherPausedDefinitionWithTheSameName(t *testing.T) {
	m := fixture(t)
	cursor := getTarget(t, m, "cursor", "User")
	spec := playwright()
	spec.Args = []string{"--original-definition"}
	if _, err := m.Add([]Target{cursor}, spec, nil); err != nil {
		t.Fatal(err)
	}
	if err := m.Act(getRow(t, m, cursor, spec.Name), "disable", Definition{}); err != nil {
		t.Fatal(err)
	}
	// The client registers a different server under the paused name.
	writeFixture(t, cursor.Path, []byte(`{"mcpServers":{"playwright":{"command":"replacement"}}}`))
	pauseErr := m.Act(getRow(t, m, cursor, spec.Name), "disable", Definition{})

	// Refusing the pause or keeping a copy are both safe outcomes.
	kept := false
	err := filepath.WalkDir(m.StateDir, func(path string, entry os.DirEntry, err error) error {
		if err == nil && !entry.IsDir() && entry.Name() != "write.lock" {
			kept = kept || bytes.Contains(readFixture(t, path), []byte("--original-definition"))
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if !kept {
		t.Fatalf("pause discarded the earlier paused definition without a copy; pause error = %v", pauseErr)
	}
}
func TestPauseSucceedsWhenAnIdenticalCopyIsAlreadyPaused(t *testing.T) {
	m := fixture(t)
	cursor := getTarget(t, m, "cursor", "User")
	spec := playwright()
	if _, err := m.Add([]Target{cursor}, spec, nil); err != nil {
		t.Fatal(err)
	}
	active := readFixture(t, cursor.Path)
	if err := m.Act(getRow(t, m, cursor, spec.Name), "disable", Definition{}); err != nil {
		t.Fatal(err)
	}
	writeFixture(t, cursor.Path, active)
	if err := m.Act(getRow(t, m, cursor, spec.Name), "disable", Definition{}); err != nil {
		t.Fatal(err)
	}
	if !getRow(t, m, cursor, spec.Name).Parked {
		t.Fatal("identical copy was not paused")
	}
}

func TestCodexConnectionChangeClearsOAuthScopes(t *testing.T) {
	m := fixture(t)
	codex := getTarget(t, m, "codex", "User")
	writeFixture(t, codex.Path, []byte("[mcp_servers.remote]\nurl = \"https://example.com/mcp\"\nscopes = [\"files.read\"]\noauth_resource = \"https://example.com\"\n"))
	change := Definition{URL: "https://other.example/mcp", ResetAuth: true}
	if err := m.Act(getRow(t, m, codex, "remote"), "connection", change); err != nil {
		t.Fatal(err)
	}
	if entry := getRow(t, m, codex, "remote").entry; entry["url"] != change.URL || entry["oauth_resource"] != nil || entry["scopes"] != nil {
		t.Fatalf("connection change kept the previous server's OAuth settings: %v", entry)
	}
}

func TestEditsAcceptExistingClientServerName(t *testing.T) {
	m := fixture(t)
	cursor := getTarget(t, m, "cursor", "User")
	writeFixture(t, cursor.Path, []byte(`{"mcpServers":{"My Server":{"command":"npx"}}}`))
	if err := m.Act(getRow(t, m, cursor, "My Server"), "connection", Definition{Command: "bunx"}); err != nil {
		t.Errorf("connection edit rejected an existing registration: %v", err)
	}
	if err := m.Act(getRow(t, m, cursor, "My Server"), "auth", Definition{Env: []string{"API_KEY"}}); err != nil {
		t.Errorf("auth edit rejected an existing registration: %v", err)
	}
}
func TestAddRejectsInvalidServerName(t *testing.T) {
	m := fixture(t)
	cursor := getTarget(t, m, "cursor", "User")
	for _, name := range []string{"", "My Server", "-flag"} {
		d := playwright()
		d.Name = name
		if _, err := m.Add([]Target{cursor}, d, nil); err == nil || !strings.Contains(err.Error(), "use a server name") {
			t.Errorf("name %q: %v", name, err)
		}
	}
	if rows, _ := m.List([]Target{cursor}); len(rows) != 0 {
		t.Errorf("rejected names were saved: %v", rows)
	}
}

func TestGeminiTypedURLIsListedAsStreamableHTTP(t *testing.T) {
	m := fixture(t)
	gemini := getTarget(t, m, "gemini", "User")
	// "gemini mcp add --transport http" writes url with an explicit type.
	writeFixture(t, gemini.Path, []byte(`{"mcpServers":{"remote":{"url":"https://example.com/mcp","type":"http"}}}`))
	if row := getRow(t, m, gemini, "remote"); row.Transport != "http" {
		t.Fatalf("transport = %q, want %q", row.Transport, "http")
	}
}

func TestGeminiTypedURLConnectionStaysInURLField(t *testing.T) {
	m := fixture(t)
	gemini := getTarget(t, m, "gemini", "User")
	original := `{"mcpServers":{"remote":{"url":"https://example.com/mcp","type":"http","headers":{"Authorization":"Bearer ${API_TOKEN}"}}}}`
	writeFixture(t, gemini.Path, []byte(original))
	if err := m.Act(getRow(t, m, gemini, "remote"), "connection", Definition{URL: "https://example.com/mcp"}); err != nil {
		t.Fatal(err)
	}
	if raw := string(readFixture(t, gemini.Path)); raw != original {
		t.Fatalf("saving an unchanged connection rewrote the entry:\n%s", raw)
	}
	if err := m.Act(getRow(t, m, gemini, "remote"), "connection", Definition{URL: "https://example.com/v2", ResetAuth: true}); err != nil {
		t.Fatal(err)
	}
	if e := getRow(t, m, gemini, "remote").entry; len(e) != 2 || e["url"] != "https://example.com/v2" || e["type"] != "http" {
		t.Fatalf("changed entry = %v, want only the new url and type http", e)
	}
}

func TestAddAfterRemovingDisabledServerRegistersItEnabled(t *testing.T) {
	m := fixture(t)
	for _, target := range targets(m.Home, m.Project) {
		t.Run(target.String(), func(t *testing.T) {
			spec := playwright()
			if _, err := m.Add([]Target{target}, spec, nil); err != nil {
				t.Fatal(err)
			}
			for _, action := range []string{"disable", "remove"} {
				if err := m.Act(getRow(t, m, target, spec.Name), action, Definition{}); err != nil {
					t.Fatal(action, err)
				}
			}
			if _, err := m.Add([]Target{target}, spec, nil); err != nil {
				t.Fatal(err)
			}
			if state := getRow(t, m, target, spec.Name).State; state != "Registered" {
				t.Fatalf("new registration inherited the removed one's state: %s", state)
			}
		})
	}
}

func TestRemoveClaudeServerClearsOnlyItsOwnWorkspaceToggle(t *testing.T) {
	m := fixture(t)
	target := getTarget(t, m, "claude", "User")
	shared := getTarget(t, m, "claude", "Workspace").Path
	key := strconv.Quote(filepath.ToSlash(m.Project))
	disabled := `{` + key + `:{"disabledMcpServers":["zeta","playwright","alpha"]}}`
	cleared := `{` + key + `:{"disabledMcpServers":["zeta","alpha"]}}`
	own := `{` + key + `:{"mcpServers":{"playwright":{"command":"own"}},"disabledMcpServers":["playwright"]}}`
	for _, test := range []struct{ name, workspace, shared, before, after string }{
		{"keeps other names in order", m.Project, "", disabled, cleared},
		{"keeps the toggle of the project's own server", m.Project, "", own, own},
		{"no workspace selected", "", "", disabled, disabled},
		{"no entry for the workspace", m.Project, "", `{}`, `{}`},
		{"no projects section", m.Project, "", "", ""},
		{"malformed projects section", m.Project, "", `5`, `5`},
		{"shared file defines another server", m.Project, `{"mcpServers":{"other":{"command":"npx"}}}`, disabled, cleared},
		{"shared file defines the same server", m.Project, `{"mcpServers":{"playwright":{"command":"own"}}}`, disabled, disabled},
		{"shared file is malformed", m.Project, `{"mcpServers":`, disabled, disabled},
		{"shared file has malformed servers", m.Project, `{"mcpServers":5}`, disabled, disabled},
		{"shared file is unreadable", m.Project, "directory", disabled, disabled},
	} {
		t.Run(test.name, func(t *testing.T) {
			m.Project = test.workspace
			if err := os.RemoveAll(shared); err != nil {
				t.Fatal(err)
			}
			if test.shared == "directory" {
				if err := os.Mkdir(shared, 0700); err != nil {
					t.Fatal(err)
				}
			} else if test.shared != "" {
				writeFixture(t, shared, []byte(test.shared))
			}
			document := func(servers, projects string) string {
				if projects != "" {
					projects = `,"projects":` + projects
				}
				return `{"mcpServers":` + servers + projects + `}`
			}
			writeFixture(t, target.Path, []byte(document(`{"playwright":{"command":"npx"}}`, test.before)))
			if err := m.Act(getRow(t, m, target, "playwright"), "remove", Definition{}); err != nil {
				t.Fatal(err)
			}
			var got, want any
			if err := json.Unmarshal(readFixture(t, target.Path), &got); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal([]byte(document(`{}`, test.after)), &want); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("configuration after removal = %v, want %v", got, want)
			}
			if test.shared == "" {
				if _, err := os.Stat(shared); !os.IsNotExist(err) {
					t.Fatal("removal created the shared workspace file", err)
				}
			} else if test.shared != "directory" && string(readFixture(t, shared)) != test.shared {
				t.Fatal("removal changed the shared workspace file")
			}
		})
	}
}

func TestAddToCommentedGeminiSettingsKeepsJSONWithoutTrailingCommas(t *testing.T) {
	m := fixture(t)
	gemini := getTarget(t, m, "gemini", "User")
	comment := []byte("// keep comment")
	// Gemini CLI strips comments and then parses strict JSON.
	loadable := func(data []byte) bool { return json.Valid(bytes.ReplaceAll(data, comment, nil)) }
	input := []byte("{\n  // keep comment\n  \"theme\": \"dark\",\n  \"mcpServers\": {\n    \"existing\": {\"command\": \"npx\"}\n  }\n}\n")
	if !loadable(input) {
		t.Fatal("fixture must be loadable before the change")
	}
	writeFixture(t, gemini.Path, input)
	if _, err := m.Add([]Target{gemini}, playwright(), nil); err != nil {
		t.Fatal(err)
	}
	getRow(t, m, gemini, "playwright")
	raw := readFixture(t, gemini.Path)
	if !bytes.Contains(raw, comment) {
		t.Fatal("lost existing comment")
	}
	if !loadable(raw) {
		t.Fatalf("saving introduced trailing commas that Gemini CLI rejects:\n%s", raw)
	}
}
func TestEncodeChangesOnlyEditedJSONMembers(t *testing.T) {
	for _, tc := range []struct {
		name, input, want string
		change            func(object)
	}{
		{"remove before a spaced comma", `{"a":1 ,"b":2}`, `{"a":1 }`, func(v object) { delete(v, "b") }},
		{"remove after a comment before the comma", `{"a":1 /* why */ ,"b":2}`, `{"a":1 /* why */ }`, func(v object) { delete(v, "b") }},
		{"remove the only member", "{\n\t\"a\": 1\n}\n", "{}\n", func(v object) { delete(v, "a") }},
		{"add after a comment", "{\n    \"a\": 1 // why\n    // spare\n\n    // last\n}", "{\n    \"a\": 1, // why\n    // spare\n    \"b\": {\n        \"c\": \"<&>\"\n    }\n\n    // last\n}", func(v object) { v["b"] = object{"c": "<&>"} }},
		{"add a value to a one-line object", `{"a":[1,  2]}`, `{"a":[1,  2], "b": ["<x>"]}`, func(v object) { v["b"] = []string{"<x>"} }},
		{"add an object to a one-line document", `{"a":{},"k":"\u0026"}`, "{\"a\":{\n    \"b\": {\n      \"c\": 1\n    }\n  },\"k\":\"\\u0026\"}", func(v object) { v["a"].(object)["b"] = object{"c": 1} }},
		{"keep Windows line endings", "{\r\n\t\"a\": {} // why\r\n}\r\n", "{\r\n\t\"a\": {}, // why\r\n\t\"b\": {\r\n\t\t\"c\": 1\r\n\t}\r\n}\r\n", func(v object) { v["b"] = object{"c": 1} }},
		{"replace a value", "{\n  \"a\": [1], // why\n  \"b\" : 2,\n}", "{\n  \"a\": [1,3], // why\n  \"b\" : 2,\n}", func(v object) { v["a"] = []int{1, 3} }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "settings.json")
			writeFixture(t, path, []byte(tc.input))
			c, err := loadConfig(path, false, nil)
			if err != nil {
				t.Fatal(err)
			}
			tc.change(c.values)
			got, err := c.encode()
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != tc.want {
				t.Fatalf("got:\n%s\nwant:\n%s", got, tc.want)
			}
		})
	}
}

func TestConnectionChangeWithEmptyEnvironmentNeedsNoAuthConfirmation(t *testing.T) {
	m := fixture(t)
	claude := getTarget(t, m, "claude", "User")
	writeFixture(t, claude.Path, []byte(`{"mcpServers":{"local":{"type":"stdio","command":"npx","args":["-y","server"],"env":{}}}}`))
	if err := m.Act(getRow(t, m, claude, "local"), "connection", Definition{Command: "bunx", Args: []string{"server"}}); err != nil {
		t.Fatalf("connection change without existing auth was refused: %v", err)
	}
	if command := getRow(t, m, claude, "local").entry["command"]; command != "bunx" {
		t.Fatalf("connection change was not saved: %v", command)
	}
}

func TestConnectionChangeWithEnvironmentRequiresAuthConfirmation(t *testing.T) {
	m := fixture(t)
	claude := getTarget(t, m, "claude", "User")
	original := `{"mcpServers":{"local":{"type":"stdio","command":"npx","env":{"API_KEY":"${API_KEY}"},"headers":{}}}}`
	writeFixture(t, claude.Path, []byte(original))
	if err := m.Act(getRow(t, m, claude, "local"), "connection", Definition{Command: "bunx"}); err == nil || !strings.Contains(err.Error(), "confirm clearing") {
		t.Fatalf("connection change with existing auth was not refused: %v", err)
	}
	if raw := string(readFixture(t, claude.Path)); raw != original {
		t.Fatalf("refused change modified the file:\n%s", raw)
	}
	if err := m.Act(getRow(t, m, claude, "local"), "connection", Definition{Command: "bunx", ResetAuth: true}); err != nil {
		t.Fatal(err)
	}
	if e := getRow(t, m, claude, "local").entry; len(e) != 2 || e["command"] != "bunx" {
		t.Fatalf("changed entry = %v, want every auth field cleared", e)
	}
}

func TestAddPreservesUnpairedSurrogateEscapeInUnrelatedSetting(t *testing.T) {
	m := fixture(t)
	claude := getTarget(t, m, "claude", "User")
	// JavaScript clients write text truncated inside an emoji as a lone surrogate escape.
	writeFixture(t, claude.Path, []byte(`{"history":[{"display":"cut \ud83d"}],"mcpServers":{}}`))
	if _, err := m.Add([]Target{claude}, playwright(), nil); err != nil {
		t.Fatal(err)
	}
	if raw := readFixture(t, claude.Path); !bytes.Contains(bytes.ToLower(raw), []byte(`cut \ud83d`)) {
		t.Fatalf("unrelated setting was rewritten:\n%s", raw)
	}
}

func TestEmptyEnvironmentIsNotReportedAsAuthentication(t *testing.T) {
	m := fixture(t)
	claude := getTarget(t, m, "claude", "User")
	// "claude mcp add" writes an empty env object when no variables are given.
	writeFixture(t, claude.Path, []byte(`{"mcpServers":{"playwright":{"type":"stdio","command":"npx","args":["-y","@playwright/mcp@latest"],"env":{}}}}`))
	if row := getRow(t, m, claude, "playwright"); row.Auth != "—" {
		t.Fatalf("authentication = %q, want %q", row.Auth, "—")
	}
}

func TestEnvironmentFileIsReportedAsEnvironmentAuthentication(t *testing.T) {
	m := fixture(t)
	vs := getTarget(t, m, "vscode", "Workspace")
	writeFixture(t, vs.Path, []byte(`{"servers":{"files":{"type":"stdio","command":"npx","args":["-y","files"],"envFile":"${workspaceFolder}/.env"}}}`))
	if row := getRow(t, m, vs, "files"); row.Auth != "Environment" {
		t.Fatalf("authentication = %q, want %q", row.Auth, "Environment")
	}
}

func TestRemoveRegistrationPreservesCommentedServerBelowIt(t *testing.T) {
	m := fixture(t)
	cursor := getTarget(t, m, "cursor", "User")
	writeFixture(t, cursor.Path, []byte(`{
  "mcpServers": {
    "first": {"command": "npx"},
    // "spare": {"command": "uvx"},

    "last": {"command": "npx"},
  },
}
`))
	if err := m.Act(getRow(t, m, cursor, "first"), "remove", Definition{}); err != nil {
		t.Fatal(err)
	}
	if raw := readFixture(t, cursor.Path); !bytes.Contains(raw, []byte(`// "spare": {"command": "uvx"}`)) {
		t.Fatalf("removing one registration deleted a comment outside it:\n%s", raw)
	}
}

func TestRemoveMemberKeepsCommentsOutsideItsLine(t *testing.T) {
	for _, tc := range []struct{ name, input, want string }{
		{"first member", "{\n  // above\n  \"x\": 1, // same line\n  // below\n\n  \"b\" :2,\n}", "{\n  // above\n  // below\n\n  \"b\" :2,\n}"},
		{"last member", "{\n  \"b\": 2, // two\n  \"x\": 1 // same line\n  // below\n}\n", "{\n  \"b\": 2 // two\n  // below\n}\n"},
		{"last member with a trailing comma", "{\n  \"b\": 2,\n  \"x\": 1, /* same line */\n  /* below */\n}", "{\n  \"b\": 2,\n  /* below */\n}"},
		{"only member", "{\n  /* above\n     too */\n  /* same line */ \"x\": 1\n  // below\n}", "{\n  /* above\n     too */\n  // below\n}"},
		{"only member of one line", `{ "x": 1 /* same line */ }`, `{}`},
		{"one-line object", `{"a": 1, /* unsure */ "x": 1, /* next */ "b": 2}`, `{"a": 1, /* unsure */ /* next */ "b": 2}`},
		{"comma on the next line", "{\n  \"x\": 1 // same line\n  // below\n  , \"b\": 2}", "{\n  // below\n   \"b\": 2}"},
		{"nested values", "{\n  \"x\": {\n    // inside\n  },\n  // below\n  \"b\": 2\n}", "{\n  // below\n  \"b\": 2\n}"},
		{"Windows line endings", "{\r\n\t\"a\": 1,\r\n\t\"x\": 1 // same line\r\n\t// below\r\n}\r\n", "{\r\n\t\"a\": 1\r\n\t// below\r\n}\r\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := &config{document: []byte(tc.input)}
			var err error
			if c.original, err = parseConfig(c.document, false); err != nil {
				t.Fatal(err)
			}
			if c.values, err = parseConfig(c.document, false); err != nil {
				t.Fatal(err)
			}
			delete(c.values, "x")
			got, err := c.encode()
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != tc.want {
				t.Fatalf("got:\n%s\nwant:\n%s", got, tc.want)
			}
		})
	}
}

func TestAddToRepeatedServerCollectionIsNeverSilentlyShadowed(t *testing.T) {
	m := fixture(t)
	cursor := getTarget(t, m, "cursor", "User")
	raw := []byte(`{"mcpServers":{"first":{"command":"one"}},"mcpServers":{"second":{"command":"two"}}}`)
	writeFixture(t, cursor.Path, raw)
	if _, err := m.Add([]Target{cursor}, playwright(), nil); err != nil {
		if !bytes.Equal(readFixture(t, cursor.Path), raw) {
			t.Fatal("rejected the file but modified it")
		}
		return
	}
	// JSON readers use the last repeated member, so a successful save must be visible there.
	getRow(t, m, cursor, "playwright")
	getRow(t, m, cursor, "second")
}

func TestEditsToRepeatedNamesAreRefusedWithoutWriting(t *testing.T) {
	for _, tc := range []struct{ name, input string }{
		{"collection", `{"mcpServers":{"local":{"command":"one"}},"mcpServers":{"local":{"command":"two"}}}`},
		{"collection without the server first", `{"mcpServers":{},"mcpServers":{"local":{"command":"two"}}}`},
		{"server", `{"mcpServers":{"local":{"command":"one"},"local":{"command":"two"}}}`},
	} {
		for _, action := range []string{"remove", "disable", "connection"} {
			t.Run(tc.name+" "+action, func(t *testing.T) {
				m := fixture(t)
				cursor := getTarget(t, m, "cursor", "User")
				writeFixture(t, cursor.Path, []byte(tc.input))
				err := m.Act(getRow(t, m, cursor, "local"), action, Definition{Command: "bunx"})
				// The error names the resolved file; temp folders are short names or links on some systems.
				resolved, pathErr := filepath.EvalSymlinks(cursor.Path)
				if pathErr != nil {
					t.Fatal(pathErr)
				}
				if err == nil || !strings.Contains(err.Error(), resolved+": configuration repeats a setting name; remove the duplicate and retry") {
					t.Fatalf("repeated name was not reported: %v", err)
				}
				if raw := readFixture(t, cursor.Path); string(raw) != tc.input {
					t.Fatalf("refused edit changed the file:\n%s", raw)
				}
				if _, err := os.Stat(m.parkedFile(cursor)); !errors.Is(err, os.ErrNotExist) {
					t.Fatalf("refused edit left a paused copy: %v", err)
				}
			})
		}
	}
}

func TestRepeatedNamesOutsideTheEditDoNotBlockSaving(t *testing.T) {
	m := fixture(t)
	cursor := getTarget(t, m, "cursor", "User")
	writeFixture(t, cursor.Path, []byte(`{"big":12345678901234567890,"n":1.50,"theme":"a","theme":"b","mcpServers":{"local":{"command":"npx"},"other":{"env":{"A":"1","A":"2"}}}}`))
	if _, err := m.Add([]Target{cursor}, playwright(), nil); err != nil {
		t.Fatal(err)
	}
	if err := m.Act(getRow(t, m, cursor, "local"), "disable", Definition{}); err != nil {
		t.Fatal(err)
	}
	if raw := readFixture(t, cursor.Path); !bytes.Contains(raw, []byte(`"big":12345678901234567890,"n":1.50,"theme":"a","theme":"b"`)) || !bytes.Contains(raw, []byte(`{"A":"1","A":"2"}`)) {
		t.Fatalf("unrelated settings changed:\n%s", raw)
	}
}
