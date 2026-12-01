package drive

import (
	"testing"
)

// gangTalk stands the player beside a leader and uses the talk key, returning the conversation it opens.
func gangTalk(s *Simulation, i int) (DialogueNode, bool) {
	x, y, ok := s.leaderPos(i)
	if !ok {
		return DialogueNode{}, false
	}
	s.standing(x, y+talkReach-1)
	s.Step(Input{Use: true})
	return s.Dialogue()
}

func TestDeliveringTheTakeStartsTheGangStory(t *testing.T) {
	t.Parallel()

	s := New()
	s.startStoryMission()
	s.story.stage, s.mission.Stage = storyStageDeliver, storyStageDeliver
	s.loot = []Loot{LootArt}
	if x, y, ok := s.storyContactPos(); ok {
		s.standing(x, y+talkReach-1)
		s.Step(Input{Use: true})
	}
	if !s.story.part2 {
		t.Fatal("part two did not begin after the take was delivered")
	}
	done := 0
	for i := range gangLeaderCount {
		if _, _, ok := s.leaderPos(i); ok {
			done++
		}
	}
	if done != gangLeaderCount {
		t.Errorf("%d leaders placed, want %d", done, gangLeaderCount)
	}
}

func TestGangLeadersStandInTheirOwnTerritory(t *testing.T) {
	t.Parallel()

	s := New()
	s.startGangStory()
	for i := range gangLeaderCount {
		x, y, ok := s.leaderPos(i)
		if !ok {
			t.Fatalf("leader %d not placed", i)
		}
		g, ok := s.city.GangAt(x, y)
		if !ok || g.Name != s.city.Gangs[i].Name {
			t.Errorf("leader %d at (%v,%v) is in %q, want %q", i, x, y, g.Name, s.city.Gangs[i].Name)
		}
		if tag := s.peds[s.story.leaders[i].ped].StoryTag; tag.leaderIndex() != i {
			t.Errorf("leader %d tag %v, want index %d", i, tag, i)
		}
	}
}

func TestTalkingToAnUnmetLeaderOffersTheFetch(t *testing.T) {
	t.Parallel()

	s := New()
	s.startGangStory()
	node, open := gangTalk(s, 0)
	if !open || node.Speaker != gangLeaders[0].name || len(node.Options) < 2 {
		t.Fatalf("intro %+v (open=%v), want %s with a choice", node, open, gangLeaders[0].name)
	}
	// Accepting takes on the fetch without closing part two.
	if stillOpen := s.ChooseDialogue(0); stillOpen {
		t.Error("the intro stayed open after accepting")
	}
	if s.story.leaders[0].quest != LeaderAsked {
		t.Errorf("quest %v after accepting, want %v", s.story.leaders[0].quest, LeaderAsked)
	}
}

func TestRefusingAFetchLeavesTheLeaderUnmet(t *testing.T) {
	t.Parallel()

	s := New()
	s.startGangStory()
	gangTalk(s, 1)
	if stillOpen := s.ChooseDialogue(1); stillOpen {
		t.Error("the intro stayed open after refusing")
	}
	if s.story.leaders[1].quest != LeaderUnmet {
		t.Errorf("quest %v after refusing, want %v", s.story.leaders[1].quest, LeaderUnmet)
	}
}

func TestAnAskedLeaderWaitsForTheLoot(t *testing.T) {
	t.Parallel()

	s := New()
	s.startGangStory()
	s.acceptLeaderFetch(2)
	node, open := gangTalk(s, 2)
	if !open || node.Speaker != gangLeaders[2].name {
		t.Fatalf("reminder %+v (open=%v), want %s", node, open, gangLeaders[2].name)
	}
	if s.story.leaders[2].quest != LeaderAsked {
		t.Error("the fetch ended without the loot")
	}
}

func TestHandingOverTheLootCompletesTheFetch(t *testing.T) {
	t.Parallel()

	s := New()
	s.startGangStory()
	s.acceptLeaderFetch(3)
	s.loot = []Loot{gangLeaders[3].wants}
	coins := s.Coins()
	node, open := gangTalk(s, 3)
	if !open || node.Speaker != gangLeaders[3].name {
		t.Fatalf("thanks %+v (open=%v), want %s", node, open, gangLeaders[3].name)
	}
	if s.story.leaders[3].quest != LeaderDone {
		t.Errorf("quest %v after delivery, want %v", s.story.leaders[3].quest, LeaderDone)
	}
	if s.Coins() != coins+gangLeaders[3].reward {
		t.Errorf("wallet %d, want %d: the leader's reward", s.Coins(), coins+gangLeaders[3].reward)
	}
	if len(s.loot) != 0 {
		t.Errorf("carrying %v after delivery, want the loot handed over", s.loot)
	}
}

func TestFinishingAllFourFetchesEndsPartTwo(t *testing.T) {
	t.Parallel()

	s := New()
	s.startGangStory()
	coins := s.Coins()
	for i := range gangLeaderCount {
		s.acceptLeaderFetch(i)
		s.loot = []Loot{gangLeaders[i].wants}
		gangTalk(s, i)
	}
	if !s.story.part2Done {
		t.Fatal("part two did not finish after all four fetches")
	}
	if _, active := s.Mission(); active {
		t.Error("the hub mission is still on after the fourth fetch")
	}
	want := coins + gangLeaderCount*gangLeaders[0].reward + gangStoryReward
	if s.Coins() != want {
		t.Errorf("wallet %d, want %d: four rewards and the completion bonus", s.Coins(), want)
	}
}

func TestLeaderMarkersPointAtEveryUnfinishedFetch(t *testing.T) {
	t.Parallel()

	s := New()
	s.startGangStory()
	if got := s.leaderMarkers(); len(got) != gangLeaderCount {
		t.Errorf("%d markers, want %d", len(got), gangLeaderCount)
	}
	s.story.leaders[0].quest = LeaderDone
	s.story.leaders[2].quest = LeaderDone
	got := s.leaderMarkers()
	if len(got) != gangLeaderCount-2 {
		t.Errorf("%d markers after two done, want %d", len(got), gangLeaderCount-2)
	}
	for _, m := range got {
		if m.Kind != MarkerTarget {
			t.Errorf("marker kind %v, want a target", m.Kind)
		}
	}
}

func TestGangObjectiveCountsFinishedFetches(t *testing.T) {
	t.Parallel()

	s := New()
	s.startGangStory()
	s.story.leaders[1].quest = LeaderDone
	if got := s.gangObjective(); got != "RUN FETCHES FOR THE GANG LEADERS: 1 OF 4 DONE" {
		t.Errorf("objective %q, want the 1 of 4 line", got)
	}
}

func TestLeadersHoldTheirSpot(t *testing.T) {
	t.Parallel()

	s := New()
	emptyStreet(s)
	s.startGangStory()
	x, y, ok := s.leaderPos(0)
	if !ok {
		t.Fatal("leader 0 not placed")
	}
	seconds(s, 5)
	nx, ny, ok := s.leaderPos(0)
	if !ok || nx != x || ny != y {
		t.Errorf("leader moved from (%v,%v) to (%v,%v)", x, y, nx, ny)
	}
}
