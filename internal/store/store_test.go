package store

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestDefaultPathIsInTheHomeDirectory(t *testing.T) {
	t.Setenv(EnvPath, "")
	home := t.TempDir()
	// os.UserHomeDir reads USERPROFILE on Windows and HOME everywhere else.
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)

	got, err := DefaultPath()
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(home, ".stastate"); got != want {
		t.Errorf("DefaultPath() = %q, want %q", got, want)
	}
	if runtime.GOOS == "windows" && !strings.HasPrefix(got, home) {
		t.Errorf("on Windows the path %q should be under USERPROFILE %q", got, home)
	}
}

func TestEnvironmentOverridesTheDefaultPath(t *testing.T) {
	custom := filepath.Join(t.TempDir(), "elsewhere.json")
	t.Setenv(EnvPath, custom)
	got, err := DefaultPath()
	if err != nil || got != custom {
		t.Errorf("DefaultPath() = %q, %v; want %q", got, err, custom)
	}
}

func TestDefaultPathFailsWithoutAHomeDirectory(t *testing.T) {
	t.Setenv(EnvPath, "")
	t.Setenv("HOME", "")
	t.Setenv("USERPROFILE", "")
	if runtime.GOOS == "plan9" {
		t.Skip("plan9 uses $home")
	}
	if got, err := DefaultPath(); err == nil {
		t.Errorf("DefaultPath() = %q with no home directory, want an error", got)
	}
}

func TestMissingFileIsAFirstGame(t *testing.T) {
	t.Parallel()

	state, err := Load(filepath.Join(t.TempDir(), FileName))
	if err != nil {
		t.Fatalf("a missing file should not be an error: %v", err)
	}
	if state.HighScores != (HighScores{}) || state.Version != Version {
		t.Errorf("state %+v, want empty at version %d", state, Version)
	}
}

func TestSaveThenLoadRoundTrips(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), FileName)
	want := State{HighScores: HighScores{Money: 4210, Days: 3.4}}
	if err := Save(path, want); err != nil {
		t.Fatal(err)
	}
	got, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	want.Version = Version
	if got != want {
		t.Errorf("loaded %+v, want %+v", got, want)
	}
}

func TestFileIsSmallReadableJSON(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), FileName)
	if err := Save(path, State{HighScores: HighScores{Money: 90, Days: 1.5}}); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(data) > 200 || data[len(data)-1] != '\n' {
		t.Errorf("file is %d bytes and ends with %q; want a tiny file ending in a newline", len(data), data[len(data)-1])
	}
	var raw map[string]any
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatalf("the file is not JSON: %v", err)
	}
	scores, ok := raw["high_scores"].(map[string]any)
	if !ok || scores["money"] != float64(90) || scores["days"] != 1.5 || raw["version"] != float64(Version) {
		t.Errorf("file contents %s: want version, high_scores.money and high_scores.days", data)
	}
}

func TestSaveLeavesNothingBehindAndKeepsThePermissionsPrivate(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	path := filepath.Join(dir, FileName)
	for range 3 {
		if err := Save(path, State{}); err != nil {
			t.Fatal(err)
		}
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 1 || entries[0].Name() != FileName {
		t.Fatalf("directory holds %v (%v), want only %s", entries, err, FileName)
	}
	if runtime.GOOS != "windows" {
		info, err := os.Stat(path)
		if err != nil || info.Mode().Perm() != 0o600 {
			t.Errorf("file mode %v (%v), want 0600", info.Mode().Perm(), err)
		}
	}
}

func TestFailedSaveKeepsTheOldFile(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	path := filepath.Join(dir, FileName)
	if err := Save(path, State{HighScores: HighScores{Money: 7}}); err != nil {
		t.Fatal(err)
	}
	// A directory in the way of the rename makes the replace fail after the temporary file was written.
	blocked := filepath.Join(dir, "blocked")
	if err := os.Mkdir(blocked, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(blocked, "x"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Save(blocked, State{}); err == nil {
		t.Fatal("saving over a directory should fail")
	}
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if strings.Contains(e.Name(), ".tmp-") {
			t.Errorf("a failed save left %s behind", e.Name())
		}
	}
	got, err := Load(path)
	if err != nil || got.HighScores.Money != 7 {
		t.Errorf("the original file was damaged: %+v, %v", got, err)
	}
}

func TestSavingIntoAMissingDirectoryFails(t *testing.T) {
	t.Parallel()

	if err := Save(filepath.Join(t.TempDir(), "no", "such", "dir", FileName), State{}); err == nil {
		t.Error("saving into a directory that does not exist should fail")
	}
}

func TestCorruptFileIsMovedAsideAndReported(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), FileName)
	if err := os.WriteFile(path, []byte(`{"high_scores": {"money": `), 0o600); err != nil {
		t.Fatal(err)
	}
	state, err := Load(path)
	if !errors.Is(err, ErrCorrupt) {
		t.Fatalf("error %v, want ErrCorrupt", err)
	}
	if state.HighScores != (HighScores{}) {
		t.Errorf("a corrupt file produced scores %+v", state.HighScores)
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Error("the corrupt file was left where the next save would overwrite it")
	}
	if kept, err := os.ReadFile(path + ".corrupt"); err != nil || !strings.Contains(string(kept), "money") {
		t.Errorf("the corrupt file was not kept: %q, %v", kept, err)
	}
}

func TestNewerFileIsLeftAlone(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), FileName)
	body := `{"version": 99, "high_scores": {"money": 5, "days": 1}, "future": true}`
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); !errors.Is(err, ErrNewer) {
		t.Fatalf("error %v, want ErrNewer", err)
	}
	if kept, _ := os.ReadFile(path); string(kept) != body {
		t.Error("a file from a newer version was modified")
	}
}

func TestLoadToleratesUnknownFieldsAndOddNumbers(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), FileName)
	if err := os.WriteFile(path, []byte(`{"version": 1, "extra": 1, "high_scores": {"money": -50, "days": 2.349, "x": 0}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	state, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if state.HighScores.Money != 0 || state.HighScores.Days != 2.3 {
		t.Errorf("scores %+v, want a negative score clamped to 0 and days rounded to a tenth", state.HighScores)
	}
}

func TestOldFileWithoutAVersionIsAccepted(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), FileName)
	if err := os.WriteFile(path, []byte(`{"high_scores": {"money": 12, "days": 1}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if state, err := Load(path); err != nil || state.HighScores.Money != 12 || state.Version != Version {
		t.Errorf("state %+v, %v", state, err)
	}
}

func TestRecordKeepsTheBestOfEachScoreSeparately(t *testing.T) {
	t.Parallel()

	var s State
	if got := s.Record(Life{Money: 500, Days: 1.0}); !got.Money || !got.Days || !got.Any() {
		t.Errorf("the first life broke %+v, want both records", got)
	}
	// Richer but shorter: only the money record falls.
	if got := s.Record(Life{Money: 900, Days: 0.4}); !got.Money || got.Days {
		t.Errorf("a richer, shorter life broke %+v, want only money", got)
	}
	// Poorer but longer: only the days record falls.
	if got := s.Record(Life{Money: 100, Days: 2.04}); got.Money || !got.Days {
		t.Errorf("a poorer, longer life broke %+v, want only days", got)
	}
	if want := (HighScores{Money: 900, Days: 2.0}); s.HighScores != want {
		t.Errorf("high scores %+v, want %+v", s.HighScores, want)
	}
	// Equal is not better.
	if got := s.Record(Life{Money: 900, Days: 2.0}); got.Any() {
		t.Errorf("matching the records broke %+v", got)
	}
	if got := s.Record(Life{Money: 0, Days: 0}); got.Any() || s.HighScores.Money != 900 {
		t.Errorf("a life of nothing broke %+v", got)
	}
}

func TestRecordRoundsDaysToATenth(t *testing.T) {
	t.Parallel()

	var s State
	s.Record(Life{Days: 1.04})
	if s.HighScores.Days != 1.0 {
		t.Errorf("1.04 days stored as %v, want 1.0", s.HighScores.Days)
	}
	if got := s.Record(Life{Days: 1.03}); got.Days {
		t.Error("a difference too small to show counted as a new record")
	}
	if got := s.Record(Life{Days: -4}); got.Any() || s.HighScores.Days != 1.0 {
		t.Error("a negative life changed the scores")
	}
	if got := s.Record(Life{Days: 1.06}); !got.Days || s.HighScores.Days != 1.1 {
		t.Errorf("1.06 days gave %v, %+v; want a record of 1.1", s.HighScores.Days, got)
	}
}
