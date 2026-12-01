package drive

import "slices"

// Debug mission spawning. These let the developer console jump straight to any
// job, or step through them in turn, without ringing a booth and waiting. They
// are debug aids and are not part of normal play.

// debugMissionCycle is the order the console steps through the jobs in.
var debugMissionCycle = []MissionKind{MissionWarehouse, MissionTarget, MissionCar, MissionEscort, MissionStory}

// MissionName is the console name of a mission kind, or "" if it has none.
func MissionName(kind MissionKind) string {
	switch kind {
	case MissionWarehouse:
		return "WAREHOUSE"
	case MissionTarget:
		return "TARGET"
	case MissionCar:
		return "CAR"
	case MissionEscort:
		return "ESCORT"
	case MissionStory:
		return "STORY"
	}
	return ""
}

// MissionKindByName resolves a console name to a mission kind.
func MissionKindByName(name string) (MissionKind, bool) {
	for _, kind := range debugMissionCycle {
		if MissionName(kind) == name {
			return kind, true
		}
	}
	return 0, false
}

// MissionCycle is the order the console steps through the jobs in.
func MissionCycle() []MissionKind { return debugMissionCycle }

// MissionNames are the console names of every job, in cycle order, for prompts.
func MissionNames() []string {
	names := make([]string, len(debugMissionCycle))
	for i, kind := range debugMissionCycle {
		names[i] = MissionName(kind)
	}
	return names
}

// DebugStartMission starts a job of a kind at once, replacing whatever the player is on. It reports whether the
// city could offer one just now.
func (s *Simulation) DebugStartMission(kind MissionKind) bool {
	s.clearMissionMarks()
	s.mission = nil
	if kind == MissionStory {
		s.startStoryMission()
		return true
	}
	m, ok := s.buildMission(kind)
	if !ok {
		return false
	}
	s.mission = m
	s.missionEvents = append(s.missionEvents, MissionEvent{Kind: MissionStarted, Title: m.Title})
	return true
}

// DebugCycleMission starts the next job in the cycle after the one the player is on, wrapping around, and reports
// the kind it started.
func (s *Simulation) DebugCycleMission() (MissionKind, bool) {
	next := debugMissionCycle[0]
	if s.mission != nil {
		if i := slices.Index(debugMissionCycle, s.mission.Kind); i >= 0 {
			next = debugMissionCycle[(i+1)%len(debugMissionCycle)]
		}
	}
	return next, s.DebugStartMission(next)
}

// DebugClearMission drops the player's job and its marks, leaving them free.
func (s *Simulation) DebugClearMission() {
	s.clearMissionMarks()
	s.mission = nil
}
