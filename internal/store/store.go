// Package store keeps the player's high scores between games, in a small JSON file in their home directory.
package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
)

const (
	// FileName is the state file's name inside the player's home directory.
	FileName = ".stastate"
	// EnvPath names an environment variable that, when set, replaces the default location of the state file. It is how
	// tests, and anyone who wants the file elsewhere, keep it out of their home directory.
	EnvPath = "STA_STATE"
	// Version is the format of the file this package reads and writes.
	Version = 1
)

var (
	// ErrCorrupt means the file was not valid JSON. It has been moved aside to path + ".corrupt".
	ErrCorrupt = errors.New("state file is corrupt")
	// ErrNewer means the file was written by a newer version of the game. It is left alone, and must not be saved over.
	ErrNewer = errors.New("state file is from a newer version of the game")
)

// Life is how one stretch of play, from a fresh start to a death, went.
type Life struct {
	Money int     // Coins earned during it, whatever became of them since.
	Days  float64 // How long it lasted, in days of game time.
}

// HighScores are the best of every life so far.
type HighScores struct {
	Money int     `json:"money"` // The most coins earned in a single life.
	Days  float64 `json:"days"`  // The longest life, in days of game time.
}

// State is everything kept between games.
type State struct {
	Version    int        `json:"version"`
	HighScores HighScores `json:"high_scores"`
}

// Records says which high scores a life has just broken.
type Records struct {
	Money bool
	Days  bool
}

// Any reports whether a life broke a record.
func (r Records) Any() bool { return r.Money || r.Days }

// roundDays keeps days to a tenth, which is as much as the file or the screen shows.
func roundDays(days float64) float64 { return math.Round(math.Max(0, days)*10) / 10 }

// Record adds a life to the state and reports which high scores it broke.
func (s *State) Record(life Life) Records {
	var broke Records
	if life.Money > s.HighScores.Money {
		s.HighScores.Money, broke.Money = life.Money, true
	}
	if days := roundDays(life.Days); days > s.HighScores.Days {
		s.HighScores.Days, broke.Days = days, true
	}
	return broke
}

// DefaultPath is where the state file lives: the path in the STA_STATE environment variable if there is one, and
// otherwise ".stastate" in the player's home directory, which is %USERPROFILE% on Windows and $HOME on Linux.
func DefaultPath() (string, error) {
	if path := os.Getenv(EnvPath); path != "" {
		return path, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("find the home directory: %w", err)
	}
	return filepath.Join(home, FileName), nil
}

// Load reads the state file. A missing file is not an error: it is a first game, and the state is empty. A file that
// is not valid JSON is moved aside and reported as ErrCorrupt, with an empty state to carry on with. A file from a
// newer version of the game is reported as ErrNewer, and the caller should not save over it.
func Load(path string) (State, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return State{Version: Version}, nil
	}
	if err != nil {
		return State{Version: Version}, fmt.Errorf("read state file: %w", err)
	}
	var state State
	if err := json.Unmarshal(data, &state); err != nil {
		_ = os.Rename(path, path+".corrupt")
		return State{Version: Version}, fmt.Errorf("%w: %v", ErrCorrupt, err)
	}
	if state.Version > Version {
		return State{Version: Version}, fmt.Errorf("%w (version %d, this game reads up to %d)", ErrNewer, state.Version, Version)
	}
	state.Version = Version
	state.HighScores.Money = max(0, state.HighScores.Money)
	state.HighScores.Days = roundDays(state.HighScores.Days)
	return state, nil
}

// Save writes the state file. It writes a temporary file next to it and renames that over it, so a crash or a full disk
// leaves the old file whole instead of half a new one.
func Save(path string, state State) (err error) {
	state.Version = Version
	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return fmt.Errorf("encode state: %w", err)
	}
	data = append(data, '\n')

	tmp, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".tmp-*")
	if err != nil {
		return fmt.Errorf("create temporary state file: %w", err)
	}
	defer func() {
		if err != nil {
			_ = os.Remove(tmp.Name())
		}
	}()
	if _, err = tmp.Write(data); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("write state file: %w", err)
	}
	if err = tmp.Close(); err != nil {
		return fmt.Errorf("write state file: %w", err)
	}
	if err = os.Chmod(tmp.Name(), 0o600); err != nil {
		return fmt.Errorf("protect state file: %w", err)
	}
	if err = os.Rename(tmp.Name(), path); err != nil {
		return fmt.Errorf("replace state file: %w", err)
	}
	return nil
}
