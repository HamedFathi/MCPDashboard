package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestProfileRoundTripAndRepeatedImport(t *testing.T) {
	source := fixture(t)
	vs := getTarget(t, source, "vscode", "User")
	codex := getTarget(t, source, "codex", "User")
	cursor := getTarget(t, source, "cursor", "Workspace")
	claude := getTarget(t, source, "claude", "User")
	writeFixture(t, vs.Path, []byte(`{"editorSetting":true,"inputs":[{"id":"token","type":"promptString"}]}`))
	writeFixture(t, codex.Path, []byte("[mcp_servers.typed]\ncommand='npx'\nstartup_timeout_sec=23\nenabled=false\n"))
	if _, err := source.Add([]Target{vs, cursor, claude}, playwright(), nil); err != nil {
		t.Fatal(err)
	}
	for _, target := range []Target{cursor, claude} {
		if err := source.Act(getRow(t, source, target, "playwright"), "disable", Definition{}); err != nil {
			t.Fatal(err)
		}
	}
	profile, err := source.exportProfile()
	if err != nil || len(profile.Destinations) != 4 {
		t.Fatal(len(profile.Destinations), err)
	}
	path, err := saveProfile(t.TempDir(), profile)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Ext(path) != profileExtension {
		t.Fatalf("unexpected export extension: %s", path)
	}
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	profile, err = readProfile(file)
	_ = file.Close()
	if err != nil {
		t.Fatal(err)
	}
	content, err := json.Marshal(profile)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(content), source.Project) || strings.Contains(string(content), "editorSetting") {
		t.Fatal("profile contains source paths or unrelated settings")
	}
	destination := fixture(t)
	project := destination.Project
	destination.Project = ""
	if _, err := destination.planProfile(profile); err == nil || !strings.Contains(err.Error(), "choose a workspace") {
		t.Fatalf("workspace was not required: %v", err)
	}
	destination.Project = project
	newVS := getTarget(t, destination, "vscode", "User")
	writeFixture(t, newVS.Path, []byte(`{"keepMe":true,"inputs":[{"id":"different","type":"promptString"}]}`))
	plan, err := destination.planProfile(profile)
	if err != nil {
		t.Fatal(err)
	}
	first, err := destination.importProfile(plan)
	if err != nil || first.Added != 3 || first.Paused != 1 || first.Kept != 0 || first.Settings != 1 {
		t.Fatal(first, err)
	}
	newCodex := getRow(t, destination, getTarget(t, destination, "codex", "User"), "typed")
	if newCodex.State != "Disabled" || newCodex.entry["startup_timeout_sec"] != int64(23) {
		t.Fatal("TOML state or native types lost")
	}
	if !getRow(t, destination, getTarget(t, destination, "cursor", "Workspace"), "playwright").Parked {
		t.Fatal("paused state lost")
	}
	if getRow(t, destination, getTarget(t, destination, "claude", "User"), "playwright").State != "Disabled in workspace" {
		t.Fatal("Claude workspace disabled state lost")
	}
	vsConfig := string(readFixture(t, newVS.Path))
	for _, want := range []string{"keepMe", "different", "token"} {
		if !strings.Contains(vsConfig, want) {
			t.Fatalf("missing %s", want)
		}
	}
	second, err := destination.importProfile(plan)
	if err != nil || second.Added != 0 || second.Paused != 0 || second.Kept != 4 || second.Settings != 0 {
		t.Fatal(second, err)
	}
}
func TestProfileErrorsAndExistingRegistration(t *testing.T) {
	m := fixture(t)
	vs := getTarget(t, m, "vscode", "User")
	if _, err := m.Add([]Target{vs}, playwright(), nil); err != nil {
		t.Fatal(err)
	}
	duplicate := ProfileDestination{Client: "vscode", Scope: "User", Format: "json", Active: `{"servers":{"playwright":{"command":"other"}}}`}
	if _, err := m.planProfile(Profile{Schema: profileSchema, Destinations: []ProfileDestination{duplicate, duplicate}}); err == nil {
		t.Fatal("accepted duplicate destinations")
	}
	if _, err := readLegacyProfile(strings.NewReader(`{"schema":"other","destinations":[]}`)); err == nil {
		t.Fatal("accepted wrong schema")
	}
	plan, err := m.planProfile(Profile{Schema: profileSchema, Destinations: []ProfileDestination{duplicate}})
	if err != nil {
		t.Fatal(err)
	}
	report, err := m.importProfile(plan)
	if err != nil || report.Kept != 1 {
		t.Fatal(report, err)
	}
	if getRow(t, m, vs, "playwright").entry["command"] != "npx" {
		t.Fatal("import overwrote existing registration")
	}
	if _, err := os.Stat(filepath.Dir(vs.Path)); err != nil {
		t.Fatal(err)
	}
}

func linkDirectory(t *testing.T, target, link string) {
	t.Helper()
	err := os.Symlink(target, link)
	if err != nil && runtime.GOOS == "windows" {
		// Junctions work without the privilege Windows requires for symlinks.
		err = exec.Command("cmd", "/c", "mklink", "/J", link, target).Run()
	}
	if err != nil {
		t.Skipf("linking directories is unavailable: %v", err)
	}
}
func TestProfileDryRunMatchesImportWhenDestinationsShareLinkedDirectory(t *testing.T) {
	m := fixture(t)
	shared := filepath.Dir(getTarget(t, m, "cursor", "User").Path)
	if err := os.Mkdir(shared, 0700); err != nil {
		t.Fatal(err)
	}
	linkDirectory(t, shared, filepath.Dir(getTarget(t, m, "cursor", "Workspace").Path))
	active := `{"mcpServers":{"playwright":{"command":"npx"}}}`
	plan, err := m.planProfile(Profile{Schema: profileSchema, Destinations: []ProfileDestination{
		{Client: "cursor", Scope: "User", Format: "json", Active: active},
		{Client: "cursor", Scope: "Workspace", Format: "json", Active: active},
	}})
	if err != nil {
		t.Fatal(err)
	}
	_, _, dryErr := m.prepareProfileImport(plan)
	_, importErr := m.importProfile(plan)
	if (dryErr == nil) != (importErr == nil) {
		t.Fatalf("dry run and import disagree: dry run accepted %t, import accepted %t", dryErr == nil, importErr == nil)
	}
}
func TestDestinationsSharingLinkedDirectoryAreRefusedWithoutWriting(t *testing.T) {
	original := []byte(`{"mcpServers":{"existing":{"command":"npx"}}}`)
	for _, linked := range []bool{true, false} {
		m := fixture(t)
		user, workspace := getTarget(t, m, "cursor", "User"), getTarget(t, m, "cursor", "Workspace")
		writeFixture(t, user.Path, original)
		if linked {
			linkDirectory(t, filepath.Dir(user.Path), filepath.Dir(workspace.Path))
		}
		active := `{"mcpServers":{"imported":{"command":"npx"}}}`
		plan, err := m.planProfile(Profile{Schema: profileSchema, Destinations: []ProfileDestination{
			{Client: "cursor", Scope: "User", Format: "json", Active: active},
			{Client: "cursor", Scope: "Workspace", Format: "json", Active: active},
		}})
		if err != nil {
			t.Fatal(err)
		}
		_, addErr := m.Add([]Target{user, workspace}, playwright(), nil)
		_, importErr := m.importProfile(plan)
		for _, err := range []error{addErr, importErr} {
			if linked && (err == nil || !strings.Contains(err.Error(), "resolve to the same file")) {
				t.Fatalf("shared file was not refused: %v", err)
			}
			if !linked && err != nil {
				t.Fatalf("separate files were refused: %v", err)
			}
		}
		if linked && string(readFixture(t, user.Path)) != string(original) {
			t.Fatal("refused change modified the shared file")
		}
		if !linked {
			for _, target := range []Target{user, workspace} {
				getRow(t, m, target, "imported")
				getRow(t, m, target, "playwright")
			}
		}
	}
}

func TestProfileImportRestoresInputsWhenDestinationInputsAreNull(t *testing.T) {
	m := fixture(t)
	vs := getTarget(t, m, "vscode", "User")
	writeFixture(t, vs.Path, []byte(`{"servers":null,"inputs":null}`))
	plan, err := m.planProfile(Profile{Schema: profileSchema, Destinations: []ProfileDestination{{
		Client: "vscode", Scope: "User", Format: "json",
		Active: `{"servers":{"docs":{"command":"npx","env":{"TOKEN":"${input:token}"}}},"inputs":[{"id":"token","type":"promptString"}]}`,
	}}})
	if err != nil {
		t.Fatal(err)
	}
	report, err := m.importProfile(plan)
	if err != nil || report.Added != 1 {
		t.Fatal(report, err)
	}
	c, err := targetConfig(vs, nil)
	if err != nil {
		t.Fatal(err)
	}
	inputs, _ := c.values["inputs"].([]any)
	if len(inputs) != 1 || report.Settings != 1 {
		t.Fatalf("imported server lost its input definition: %d inputs, %d option groups restored", len(inputs), report.Settings)
	}
}

func TestProfileImportAppliesGeminiPolicyWhenDestinationPolicyIsNull(t *testing.T) {
	m := fixture(t)
	g := getTarget(t, m, "gemini", "User")
	writeFixture(t, g.Path, []byte(`{"mcp":null}`))
	plan, err := m.planProfile(Profile{Schema: profileSchema, Destinations: []ProfileDestination{{
		Client: "gemini", Scope: "User", Format: "json",
		Active: `{"mcpServers":{"docs":{"command":"npx"}},"mcp":{"excluded":["docs"]}}`,
	}}})
	if err != nil {
		t.Fatal(err)
	}
	report, err := m.importProfile(plan)
	if err != nil || report.Added != 1 {
		t.Fatal(report, err)
	}
	if state := getRow(t, m, g, "docs").State; state != "Filtered by config" || report.Settings != 1 {
		t.Fatalf("excluded server imported as %q, %d option groups restored", state, report.Settings)
	}
}

func TestProfileImportIgnoresNullOptions(t *testing.T) {
	m := fixture(t)
	vs := getTarget(t, m, "vscode", "User")
	writeFixture(t, vs.Path, []byte(`{"inputs":null}`))
	plan, err := m.planProfile(Profile{Schema: profileSchema, Destinations: []ProfileDestination{{
		Client: "vscode", Scope: "User", Format: "json", Active: `{"inputs":null}`,
	}}})
	if err != nil {
		t.Fatal(err)
	}
	if report, err := m.importProfile(plan); err != nil || report.Settings != 0 {
		t.Fatal("null options reported as restored", report, err)
	}
}

func TestExportedProfileImportsWhenWorkspaceIsHomeFolder(t *testing.T) {
	m := fixture(t)
	m.Project = m.Home
	cursor := getTarget(t, m, "cursor", "User")
	if _, err := m.Add([]Target{cursor}, playwright(), nil); err != nil {
		t.Fatal(err)
	}
	profile, err := m.exportProfile()
	if err != nil {
		t.Fatal(err)
	}
	plan, err := m.planProfile(profile)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := m.importProfile(plan); err != nil {
		t.Fatalf("could not import a profile into the setup that exported it: %v", err)
	}
	if entry := getRow(t, m, cursor, "playwright").entry; entry["command"] != "npx" {
		t.Fatalf("existing registration changed: %v", entry)
	}
}

func TestExportCombinesScopesSharingFileAndKeepsOtherClients(t *testing.T) {
	m := fixture(t)
	user, workspace := getTarget(t, m, "cursor", "User"), getTarget(t, m, "cursor", "Workspace")
	vscode := getTarget(t, m, "vscode", "User")
	writeFixture(t, user.Path, []byte(`{"mcpServers":{"user-paused":{"command":"npx"},"workspace-paused":{"command":"npx"}},"servers":{"editor":{"command":"npx"}}}`))
	if err := os.MkdirAll(filepath.Dir(filepath.Dir(vscode.Path)), 0700); err != nil {
		t.Fatal(err)
	}
	linkDirectory(t, filepath.Dir(user.Path), filepath.Dir(workspace.Path))
	linkDirectory(t, filepath.Dir(user.Path), filepath.Dir(vscode.Path))
	for name, target := range map[string]Target{"user-paused": user, "workspace-paused": workspace} {
		if err := m.Act(getRow(t, m, target, name), "disable", Definition{}); err != nil {
			t.Fatal(err)
		}
	}
	profile, err := m.exportProfile()
	if err != nil {
		t.Fatal(err)
	}
	var exported []string
	for _, d := range profile.Destinations {
		exported = append(exported, d.Client+" "+d.Scope)
	}
	if strings.Join(exported, ",") != "cursor User,vscode User" {
		t.Fatalf("unexpected destinations: %v", exported)
	}
	other := fixture(t)
	other.Project = ""
	plan, err := other.planProfile(profile)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := other.importProfile(plan); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"user-paused", "workspace-paused"} {
		if !getRow(t, other, getTarget(t, other, "cursor", "User"), name).Parked {
			t.Fatalf("%s is no longer paused", name)
		}
	}
	getRow(t, other, getTarget(t, other, "vscode", "User"), "editor")
}

func TestExportFromHomeWorkspaceKeepsClaudeDisabledList(t *testing.T) {
	m := fixture(t)
	m.Project = m.Home
	claude := getTarget(t, m, "claude", "User")
	if _, err := m.Add([]Target{claude}, playwright(), nil); err != nil {
		t.Fatal(err)
	}
	if err := m.Act(getRow(t, m, claude, "playwright"), "disable", Definition{}); err != nil {
		t.Fatal(err)
	}
	profile, err := m.exportProfile()
	if err != nil {
		t.Fatal(err)
	}
	if len(profile.Destinations) != 1 || !includes(profile.Destinations[0].Disabled, "playwright") {
		t.Fatalf("workspace disabled list was not exported: %+v", profile.Destinations)
	}
}

func TestExportReportsConflictingPausedEntriesOfScopesSharingFile(t *testing.T) {
	for _, test := range []struct {
		name, workspaceToken string
		active, conflict     bool
	}{
		{"identical", "first-secret", false, false},
		{"different", "second-secret", false, true},
		{"different but active", "second-secret", true, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			m := fixture(t)
			user, workspace := getTarget(t, m, "cursor", "User"), getTarget(t, m, "cursor", "Workspace")
			write := func(token string) {
				writeFixture(t, user.Path, []byte(`{"mcpServers":{"docs":{"command":"npx","env":{"TOKEN":"`+token+`"}}}}`))
			}
			write("first-secret")
			linkDirectory(t, filepath.Dir(user.Path), filepath.Dir(workspace.Path))
			if err := m.Act(getRow(t, m, user, "docs"), "disable", Definition{}); err != nil {
				t.Fatal(err)
			}
			write(test.workspaceToken)
			if err := m.Act(getRow(t, m, workspace, "docs"), "disable", Definition{}); err != nil {
				t.Fatal(err)
			}
			if test.active {
				write("third-secret")
			}
			profile, err := m.exportProfile()
			if !test.conflict {
				if err != nil || len(profile.Destinations) != 1 {
					t.Fatalf("export failed: %d destinations, %v", len(profile.Destinations), err)
				}
				return
			}
			if err == nil {
				t.Fatal("conflicting paused entries were exported without an error")
			}
			for _, part := range []string{"docs", user.String(), workspace.String(), "rename or remove"} {
				if !strings.Contains(err.Error(), part) {
					t.Fatalf("error omits %q: %v", part, err)
				}
			}
			if strings.Contains(err.Error(), "secret") {
				t.Fatal("error exposes entry values")
			}
		})
	}
}

func TestRepeatedImportKeepsEntryPausedThroughLinkedScope(t *testing.T) {
	m := fixture(t)
	user, workspace := getTarget(t, m, "cursor", "User"), getTarget(t, m, "cursor", "Workspace")
	writeFixture(t, user.Path, []byte(`{"mcpServers":{"docs":{"command":"npx"}}}`))
	linkDirectory(t, filepath.Dir(user.Path), filepath.Dir(workspace.Path))
	active, err := m.exportProfile()
	if err != nil {
		t.Fatal(err)
	}
	if err := m.Act(getRow(t, m, workspace, "docs"), "disable", Definition{}); err != nil {
		t.Fatal(err)
	}
	paused, err := m.exportProfile()
	if err != nil {
		t.Fatal(err)
	}
	for i, profile := range []Profile{paused, active} {
		name := []string{"paused", "active"}[i]
		plan, err := m.planProfile(profile)
		if err != nil {
			t.Fatal(err)
		}
		planned, _, err := m.prepareProfileImport(plan)
		if err != nil {
			t.Fatal(err)
		}
		report, err := m.importProfile(plan)
		if err != nil {
			t.Fatal(err)
		}
		if planned != report || report != (ProfileReport{Kept: 1}) {
			t.Fatalf("%s profile: planned %+v, imported %+v, expected one kept registration", name, planned, report)
		}
		if rows, _ := m.List([]Target{user, workspace}); len(rows) != 1 || !rows[0].Parked {
			t.Fatalf("%s profile: expected one paused registration, got %d", name, len(rows))
		}
	}
}

func TestImportIgnoresBrokenConfigurationOfSeparateScope(t *testing.T) {
	m := fixture(t)
	writeFixture(t, getTarget(t, m, "cursor", "Workspace").Path, []byte(`{"mcpServers":`))
	plan, err := m.planProfile(Profile{Schema: profileSchema, Destinations: []ProfileDestination{
		{Client: "cursor", Scope: "User", Format: "json", Active: `{"mcpServers":{"docs":{"command":"npx"}}}`},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if report, err := m.importProfile(plan); err != nil || report.Added != 1 {
		t.Fatal(report, err)
	}
}
