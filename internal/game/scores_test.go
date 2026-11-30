package game

import (
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sabre-internal/personal.sebastian-luczak1-ctr/sta/internal/drive"
	"github.com/sabre-internal/personal.sebastian-luczak1-ctr/sta/internal/store"
)

// stateFile points the game's state file at a fresh temporary directory for one test.
func stateFile(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), store.FileName)
	t.Setenv(store.EnvPath, path)
	return path
}

func TestScoreboardStartsEmptyAndRemembersRecords(t *testing.T) {
	path := stateFile(t)

	board := loadScoreboard()
	if board.path != path || board.state.HighScores != (store.HighScores{}) {
		t.Fatalf("a first game starts with %+v at %q, want empty scores at %q", board.state, board.path, path)
	}
	if _, err := os.Stat(path); err == nil {
		t.Error("loading scores that do not exist created a file")
	}

	records := board.record(store.Life{Money: 800, Days: 2.5})
	if !records.Money || !records.Days {
		t.Fatalf("the first life broke %+v, want both records", records)
	}
	again := loadScoreboard()
	if again.state.HighScores != (store.HighScores{Money: 800, Days: 2.5}) {
		t.Errorf("a second game sees %+v, want the first life's scores", again.state.HighScores)
	}
}

func TestScoreboardOnlyWritesWhenARecordFalls(t *testing.T) {
	path := stateFile(t)
	board := loadScoreboard()
	board.record(store.Life{Money: 500, Days: 1})
	before, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if records := board.record(store.Life{Money: 10, Days: 0.1}); records.Any() {
		t.Fatalf("a poor, short life broke %+v", records)
	}
	if _, err := os.Stat(path); err == nil {
		t.Errorf("the file was rewritten (was %v) though no record fell", before.ModTime())
	}
}

func TestScoreboardCarriesOnWithoutAFile(t *testing.T) {
	// A home directory that is not there: the game must still start, and the scores last the session.
	t.Setenv(store.EnvPath, filepath.Join(t.TempDir(), "no", "such", "dir", store.FileName))
	board := loadScoreboard()
	if records := board.record(store.Life{Money: 5, Days: 1}); !records.Money {
		t.Error("an unwritable state file stopped scores being counted")
	}
	if board.state.HighScores.Money != 5 {
		t.Error("the score was not kept in memory")
	}
}

func TestScoreboardSurvivesACorruptFile(t *testing.T) {
	path := stateFile(t)
	if err := os.WriteFile(path, []byte("not json at all"), 0o600); err != nil {
		t.Fatal(err)
	}
	board := loadScoreboard()
	if board.state.HighScores != (store.HighScores{}) || board.path != path {
		t.Fatalf("a corrupt file gave %+v at %q, want empty scores and the same place to save", board.state, board.path)
	}
	board.record(store.Life{Money: 40, Days: 1})
	if again := loadScoreboard(); again.state.HighScores.Money != 40 {
		t.Errorf("after a corrupt file the next game sees %+v", again.state)
	}
	if kept, err := os.ReadFile(path + ".corrupt"); err != nil || string(kept) != "not json at all" {
		t.Errorf("the corrupt file was not kept for the player: %q, %v", kept, err)
	}
}

func TestScoreboardNeverOverwritesANewerFile(t *testing.T) {
	path := stateFile(t)
	body := `{"version": 42, "high_scores": {"money": 1, "days": 1}}`
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	board := loadScoreboard()
	if board.path != "" {
		t.Errorf("a newer file left the save path set to %q", board.path)
	}
	board.record(store.Life{Money: 9999, Days: 9})
	if kept, _ := os.ReadFile(path); string(kept) != body {
		t.Errorf("a newer game's file was overwritten: %s", kept)
	}
}

func TestClockStepMatchesAFourMinuteDay(t *testing.T) {
	t.Parallel()

	if got := clockStep(0) * 240 * drive.TicksPerSecond; math.Abs(got-24) > 1e-9 {
		t.Errorf("normal speed: %v hours in four minutes, want 24", got)
	}
	for i, speed := range timeSpeeds {
		if got := clockStep(i); got != float64(speed)/ticksPerGameHour {
			t.Errorf("speed %d steps %v hours a tick", i, got)
		}
	}
	if clockStep(len(timeSpeeds)-1) != 0 {
		t.Error("the paused clock should not move")
	}
}

func TestLifeLastsAsLongAsTheClockRuns(t *testing.T) {
	t.Parallel()

	g := &Game{timeSpeed: 0, hour: startHour}
	// timeSpeeds[0] is normal speed: a day is four real minutes.
	for range 4 * 60 * drive.TicksPerSecond {
		g.updateClock()
	}
	if days := g.life.days(); days < 0.999 || days > 1.001 {
		t.Errorf("lived %v days after four minutes at normal speed, want 1", days)
	}

	g = &Game{timeSpeed: 1, hour: startHour} // Fast: eight times quicker.
	for range 30 * drive.TicksPerSecond {
		g.updateClock()
	}
	if days := g.life.days(); days < 0.999 || days > 1.001 {
		t.Errorf("lived %v days after thirty seconds at fast speed, want 1", days)
	}

	g = &Game{timeSpeed: len(timeSpeeds) - 1, hour: startHour}
	for range 10 * drive.TicksPerSecond {
		g.updateClock()
	}
	if g.life.hours != 0 {
		t.Errorf("a paused clock aged the player %v hours", g.life.hours)
	}
}

func TestEndingALifeRecordsItOnce(t *testing.T) {
	path := stateFile(t)
	g := &Game{sim: drive.New(), scores: loadScoreboard()}
	g.life.hours = 60 // Two and a half days.

	g.checkDeath()
	if g.life.recorded {
		t.Fatal("a living player's life was recorded")
	}
	g.endLife()
	if !g.life.recorded || g.life.result.life.Days != 2.5 || !g.life.result.records.Days {
		t.Errorf("result %+v recorded=%v, want 2.5 days and a days record", g.life.result, g.life.recorded)
	}
	if again := loadScoreboard(); again.state.HighScores.Days != 2.5 {
		t.Errorf("the file at %s holds %+v, want 2.5 days", path, again.state.HighScores)
	}

	// A death screen can be on for several ticks: it must not record the life more than once.
	g.life.hours = 400
	g.checkDeath()
	if g.life.result.life.Days != 2.5 {
		t.Errorf("a later tick re-recorded the life as %v days", g.life.result.life.Days)
	}
}

func TestStartingAGameStartsALife(t *testing.T) {
	stateFile(t)
	g := newMenuTestGame()
	g.scores = loadScoreboard()
	g.life = lifeTracker{hours: 90, recorded: true, result: lifeResult{life: store.Life{Money: 5}}}
	g.startGame(true)
	if g.life != (lifeTracker{}) {
		t.Errorf("a new life began with %+v", g.life)
	}
	if g.sim.Earned() != 0 {
		t.Errorf("a new life began with %d earned", g.sim.Earned())
	}
}

func TestLifeLines(t *testing.T) {
	t.Parallel()

	best := store.HighScores{Money: 12500, Days: 3.4}
	summary, records, bests := lifeLines(lifeResult{life: store.Life{Money: 1250, Days: 1.26}}, best)
	if summary != "EARNED 1,250   LIVED 1.3 DAYS" || len(records) != 0 || bests != "BEST  12,500 COINS   3.4 DAYS" {
		t.Errorf("got %q %v %q", summary, records, bests)
	}
	_, records, _ = lifeLines(lifeResult{records: store.Records{Money: true, Days: true}}, best)
	if strings.Join(records, "|") != "NEW BEST MONEY!|NEW BEST DAYS!" {
		t.Errorf("records %v, want both announced", records)
	}
	_, records, _ = lifeLines(lifeResult{records: store.Records{Days: true}}, best)
	if len(records) != 1 || records[0] != "NEW BEST DAYS!" {
		t.Errorf("records %v, want only days announced", records)
	}
	if got := bestLine(store.HighScores{}); got != "NO HIGH SCORES YET" {
		t.Errorf("empty best line %q", got)
	}
	if got := formatDays(-3); got != "0.0" {
		t.Errorf("formatDays(-3) = %q", got)
	}
}
