package drive

import (
	"slices"
	"testing"
)

func TestDebugStartMissionStartsEachKind(t *testing.T) {
	t.Parallel()

	for _, kind := range debugMissionCycle {
		s := New()
		if !s.DebugStartMission(kind) {
			t.Fatalf("could not start a %s job", MissionName(kind))
		}
		m, ok := s.Mission()
		if !ok || m.Kind != kind {
			t.Errorf("mission %+v (ok=%v), want kind %v", m, ok, kind)
		}
	}
}

func TestDebugStartStoryMissionBeginsPartOne(t *testing.T) {
	t.Parallel()

	s := New()
	if !s.DebugStartMission(MissionStory) {
		t.Fatal("could not start the story")
	}
	m, ok := s.Mission()
	if !ok || m.Kind != MissionStory || m.Stage != storyStageCafe {
		t.Errorf("mission %+v (ok=%v), want the story at the cafe", m, ok)
	}
}

func TestDebugStartMissionReplacesTheCurrentJob(t *testing.T) {
	t.Parallel()

	s := New()
	if !s.DebugStartMission(MissionWarehouse) {
		t.Fatal("could not start a warehouse job")
	}
	// A target mission marks a pedestrian; starting a new job must clear that mark.
	if !s.DebugStartMission(MissionTarget) {
		t.Fatal("could not start a target job")
	}
	if i := slices.IndexFunc(s.peds, func(p Pedestrian) bool { return p.Target }); i < 0 {
		t.Fatal("the target job marked no one")
	}
	if !s.DebugStartMission(MissionCar) {
		t.Fatal("could not start a car job")
	}
	if slices.ContainsFunc(s.peds, func(p Pedestrian) bool { return p.Target }) {
		t.Error("the old target mark survived into the new job")
	}
	if m, _ := s.Mission(); m.Kind != MissionCar {
		t.Errorf("mission kind %v after replacing, want a car job", m.Kind)
	}
}

func TestDebugCycleStepsThroughEveryKindAndWraps(t *testing.T) {
	t.Parallel()

	s := New()
	var seen []MissionKind
	for range len(debugMissionCycle) {
		kind, ok := s.DebugCycleMission()
		if !ok {
			t.Fatalf("cycle failed at %v", kind)
		}
		seen = append(seen, kind)
	}
	if !slices.Equal(seen, debugMissionCycle) {
		t.Errorf("cycled %v, want %v", seen, debugMissionCycle)
	}
	// One more step wraps back to the first.
	if kind, _ := s.DebugCycleMission(); kind != debugMissionCycle[0] {
		t.Errorf("after a full loop the next is %v, want %v", kind, debugMissionCycle[0])
	}
}

func TestDebugClearMissionDropsTheJob(t *testing.T) {
	t.Parallel()

	s := New()
	s.DebugStartMission(MissionTarget)
	s.DebugClearMission()
	if _, ok := s.Mission(); ok {
		t.Error("a job is still on after DebugClearMission")
	}
	if slices.ContainsFunc(s.peds, func(p Pedestrian) bool { return p.Target }) {
		t.Error("the target mark survived DebugClearMission")
	}
}

func TestMissionNameRoundTrips(t *testing.T) {
	t.Parallel()

	for _, kind := range debugMissionCycle {
		name := MissionName(kind)
		if name == "" {
			t.Errorf("kind %v has no name", kind)
			continue
		}
		got, ok := MissionKindByName(name)
		if !ok || got != kind {
			t.Errorf("MissionKindByName(%q) = %v, %v; want %v", name, got, ok, kind)
		}
	}
	if _, ok := MissionKindByName("NOPE"); ok {
		t.Error("an unknown name resolved to a kind")
	}
}
