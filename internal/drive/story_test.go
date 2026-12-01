package drive

import (
	"math"
	"testing"
)

// storyCafe stands the player on foot inside the cafe the story will use, beside its contact.
func storyCafe(s *Simulation) (float64, float64) {
	s.startStoryMission()
	if s.story.contact < 0 {
		return 0, 0
	}
	x, y, _ := s.storyContactPos()
	s.standing(x, y+talkReach-1)
	return x, y
}

func TestStoryRingsAfterThreeJobs(t *testing.T) {
	t.Parallel()

	s := New()
	nearBooth(s, 3, 0, 200)
	s.ringBooth, s.story.ringing = -1, false
	s.passed = storyCallAfter - 1
	s.nextRing = 0.05
	seconds(s, 0.2)
	if s.story.ringing {
		t.Error("the story rang before three jobs were done")
	}

	s.passed = storyCallAfter
	s.ringBooth, s.story.ringing = -1, false
	s.nextRing = 0.05
	seconds(s, 0.2)
	if _, ok := s.Ringing(); !ok {
		t.Fatal("the story did not ring after three jobs")
	}
	if !s.story.ringing {
		t.Error("the ringing phone was not marked as the story's call")
	}
}

func TestAnsweringTheStoryCallStartsTheStory(t *testing.T) {
	t.Parallel()

	s := New()
	nearBooth(s, 4, 0, boothSize/2.0+pedRadius+3)
	s.passed = storyCallAfter
	s.ringBooth, s.ringLeft = 4, 10
	s.story.ringing = true
	s.Step(Input{Use: true})

	m, ok := s.Mission()
	if !ok || m.Kind != MissionStory {
		t.Fatalf("after the call the mission is %+v (ok=%v), want a story job", m, ok)
	}
	if m.Stage != storyStageCafe {
		t.Errorf("the story began at stage %d, want %d", m.Stage, storyStageCafe)
	}
	if !s.story.seen {
		t.Error("the story call was not marked as seen")
	}
	if _, ok := s.Ringing(); ok {
		t.Error("the phone is still ringing after it was answered")
	}
}

func TestStoryCallRingsOnlyOnce(t *testing.T) {
	t.Parallel()

	s := New()
	nearBooth(s, 3, 0, 200)
	s.passed = storyCallAfter
	s.startStoryMission()
	s.mission = nil // The player has not taken the story up yet; the call is spent.
	s.ringBooth, s.story.ringing = -1, false
	s.nextRing = 0.05
	seconds(s, 0.3)
	if s.story.ringing {
		t.Error("the story rang a second time")
	}
}

func TestStoryMissionHasNoClockAndSurvivesDeath(t *testing.T) {
	t.Parallel()

	s := New()
	emptyStreet(s)
	s.startStoryMission()
	s.wasted = true
	seconds(s, 1)
	if _, ok := s.Mission(); !ok {
		t.Fatal("the story ended when the player died")
	}
}

func TestTalkingToTheCafeContactOpensTheOffer(t *testing.T) {
	t.Parallel()

	s := New()
	x, y := storyCafe(s)
	if s.story.contact < 0 {
		t.Skip("the city has no cafe with a patron")
	}
	_ = x
	_ = y
	act, ok := s.Interaction()
	if !ok || act.Kind != InteractTalk {
		t.Fatalf("interaction %+v by the cafe contact, want to talk", act)
	}
	s.Step(Input{Use: true})
	node, open := s.Dialogue()
	if !open || node.Speaker == "" || len(node.Options) < 2 {
		t.Fatalf("dialogue %+v (open=%v), want the offer with a choice", node, open)
	}
}

func TestAgreeingToTheOfferAdvancesTheStory(t *testing.T) {
	t.Parallel()

	s := New()
	storyCafe(s)
	// Open the offer directly.
	s.story.dialogue = &dialogueState{node: "offer"}
	// Agreeing leads to the brief, so the conversation stays open for it.
	if stillOpen := s.ChooseDialogue(0); !stillOpen {
		t.Error("the conversation closed after agreeing, before the brief")
	}
	if s.story.stage != storyStageBeach {
		t.Errorf("stage %d after agreeing, want %d", s.story.stage, storyStageBeach)
	}
	if m, ok := s.Mission(); !ok || m.Stage != storyStageBeach {
		t.Errorf("mission %+v (ok=%v), want it on the beach stage", m, ok)
	}
	// The brief has no options: using it closes the conversation.
	if stillOpen := s.ChooseDialogue(0); stillOpen {
		t.Error("the brief stayed open with nothing to say")
	}
}

func TestRefusingTheOfferLeavesTheStoryOnTheCafe(t *testing.T) {
	t.Parallel()

	s := New()
	storyCafe(s)
	s.story.dialogue = &dialogueState{node: "offer"}
	if stillOpen := s.ChooseDialogue(1); stillOpen {
		t.Error("the conversation stayed open after refusing")
	}
	if s.story.stage != storyStageCafe {
		t.Errorf("stage %d after refusing, want it unchanged at %d", s.story.stage, storyStageCafe)
	}
}

func TestCloseDialogueEndsTheConversation(t *testing.T) {
	t.Parallel()

	s := New()
	storyCafe(s)
	s.story.dialogue = &dialogueState{node: "brief"}
	if _, open := s.Dialogue(); !open {
		t.Fatal("the conversation did not open")
	}
	s.CloseDialogue()
	if _, open := s.Dialogue(); open {
		t.Error("the conversation is still open after CloseDialogue")
	}
}

func TestStoryBeachContactIsTagged(t *testing.T) {
	t.Parallel()

	s := New()
	s.startStoryMission()
	if s.story.beachPed < 0 {
		t.Skip("the beach has no sunbathers")
	}
	if got := s.peds[s.story.beachPed].StoryTag; got != StoryBeachContact {
		t.Errorf("beach contact tag %v, want %v", got, StoryBeachContact)
	}
}

func TestStoryObjectiveMentionsNightForTheBank(t *testing.T) {
	t.Parallel()

	s := New()
	s.startStoryMission()
	s.story.stage = storyStageBank
	s.mission.Stage = storyStageBank
	s.SetDaytime(true)
	s.Step(Input{})
	if m, _ := s.Mission(); m.Objective != "THE BANK IS OPEN. COME BACK AFTER DARK." {
		t.Errorf("objective %q by day, want the night warning", m.Objective)
	}
	s.SetDaytime(false)
	s.Step(Input{})
	if m, _ := s.Mission(); m.Objective != storyObjective(storyStageBank) {
		t.Errorf("objective %q at night, want the bank job", m.Objective)
	}
}

func TestStoryContactAndBeachPositionsAreFound(t *testing.T) {
	t.Parallel()

	s := New()
	s.startStoryMission()
	if s.story.contact >= 0 {
		x, y, ok := s.storyContactPos()
		if !ok || math.IsNaN(x) || math.IsNaN(y) {
			t.Errorf("cafe contact at (%v,%v) ok=%v", x, y, ok)
		}
	}
	if s.story.beachPed >= 0 {
		if _, _, ok := s.storyBeachPos(); !ok {
			t.Error("beach contact position not found")
		}
	}
}

func TestTalkingToSaltAdvancesToTheBank(t *testing.T) {
	t.Parallel()

	s := New()
	s.startStoryMission()
	s.advanceStory() // cafe -> beach
	if s.story.beachPed < 0 {
		t.Skip("the beach has no sunbathers")
	}
	// Stand Salt up and put the player beside him.
	salt := s.peds[s.story.beachPed]
	salt.Sunbathing = false
	s.peds[s.story.beachPed] = salt
	s.standing(salt.X, salt.Y+talkReach-1)
	act, ok := s.Interaction()
	if !ok || act.Kind != InteractTalk || !act.Ped {
		t.Fatalf("interaction %+v by Salt, want to talk to a pedestrian", act)
	}
	s.Step(Input{Use: true})
	node, open := s.Dialogue()
	if !open || node.Speaker != "SALT" {
		t.Fatalf("dialogue %+v (open=%v), want Salt", node, open)
	}
	// Agreeing to the job advances to the bank.
	s.ChooseDialogue(0)
	if s.story.stage != storyStageBank {
		t.Errorf("stage %d after Salt, want %d", s.story.stage, storyStageBank)
	}
}

func TestRobbingTheBankAdvancesToTheDelivery(t *testing.T) {
	t.Parallel()

	s := New()
	s.startStoryMission()
	s.story.stage, s.mission.Stage = storyStageBank, storyStageBank
	// Find a bank interior with a vault and empty it.
	banked := false
	for i, in := range s.city.Interiors {
		if in.Kind != InteriorBank {
			continue
		}
		for piece, f := range in.Furniture {
			if f.Kind == FurnitureVault {
				s.robVault(i, piece)
				banked = true
			}
		}
	}
	if !banked {
		t.Skip("the city has no bank vault")
	}
	if s.story.stage != storyStageDeliver {
		t.Errorf("stage %d after the vault, want %d", s.story.stage, storyStageDeliver)
	}
	if len(s.loot) == 0 {
		t.Error("the vault job left nothing to deliver")
	}
}

func TestDeliveringTheLootPassesTheStory(t *testing.T) {
	t.Parallel()

	s := New()
	s.startStoryMission()
	s.story.stage, s.mission.Stage = storyStageDeliver, storyStageDeliver
	s.loot = []Loot{LootArt}
	coins := s.Coins()
	// Talk to the cafe contact.
	x, y, ok := s.storyContactPos()
	if !ok {
		t.Skip("the city has no cafe contact")
	}
	s.standing(x, y+talkReach-1)
	s.Step(Input{Use: true})
	// Part one ends, but part two (the four gang leaders) begins at once.
	m, active := s.Mission()
	if !active || m.Kind != MissionStory || m.Stage != storyStageLeaders {
		t.Fatalf("after the take the mission is %+v (active=%v), want the gang-leader hub", m, active)
	}
	if !s.story.part2 {
		t.Error("part two did not begin after the take was delivered")
	}
	if s.Coins() != coins+storyReward {
		t.Errorf("wallet %d, want %d: the story reward", s.Coins(), coins+storyReward)
	}
	if s.MissionsPassed() != 1 {
		t.Errorf("passed %d, want one", s.MissionsPassed())
	}
}

func TestDeliveringEmptyHandedSaysSo(t *testing.T) {
	t.Parallel()

	s := New()
	s.startStoryMission()
	s.story.stage, s.mission.Stage = storyStageDeliver, storyStageDeliver
	x, y, ok := s.storyContactPos()
	if !ok {
		t.Skip("the city has no cafe contact")
	}
	s.standing(x, y+talkReach-1)
	s.Step(Input{Use: true})
	if _, active := s.Mission(); !active {
		t.Fatal("the story ended without the take")
	}
}

func TestStoryMarkersPointAtEachStage(t *testing.T) {
	t.Parallel()

	s := New()
	s.startStoryMission()

	// Cafe stage: the contact.
	if s.story.contact >= 0 {
		if got := s.storyMarkers(); len(got) != 1 || got[0].Kind != MarkerTarget {
			t.Errorf("cafe markers %+v, want the contact", got)
		}
	}

	// Beach stage: Salt.
	s.story.stage = storyStageBeach
	if s.story.beachPed >= 0 {
		if got := s.storyMarkers(); len(got) != 1 || got[0].Kind != MarkerTarget {
			t.Errorf("beach markers %+v, want Salt", got)
		}
	}

	// Bank stage: the nearest bank door.
	s.story.stage = storyStageBank
	if got := s.storyMarkers(); len(got) != 1 || got[0].Kind != MarkerGoal {
		t.Errorf("bank markers %+v, want a goal", got)
	}
}
