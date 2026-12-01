package drive

import "math"

// StoryTag marks a person the story is about, so the game can point the player at them by name rather than by
// role. Ordinary people carry StoryNone.
type StoryTag int

const (
	StoryNone           StoryTag = iota
	StoryCafeContact             // The one who starts the story, behind the cafe counter.
	StoryBeachContact            // The man on the beach who sets up the bank job.
	StoryLeaderKestrels          // The Kestrels' leader, in the north-west.
	StoryLeaderDockside          // The Dockside Crew's leader, in the north-east.
	StoryLeaderFoundry           // The Foundry's leader, in the south-west.
	StoryLeaderMarrow            // The Marrow Boys' leader, in the south-east.
	storyTags
)

// valid reports whether a tag names someone the story cares about.
func (t StoryTag) valid() bool { return t > StoryNone && t < storyTags }

// leaderIndex reports which gang leader a tag names, or -1 if it is not a leader. The four leader tags are consecutive,
// in gang order, so the index is the offset from the first.
func (t StoryTag) leaderIndex() int {
	switch {
	case t >= StoryLeaderKestrels && t < StoryLeaderKestrels+gangLeaderCount:
		return int(t - StoryLeaderKestrels)
	}
	return -1
}

const (
	// storyCallAfter is how many ordinary jobs the player must pass before the story rings.
	storyCallAfter = 3
	storyTitle     = "A FAVOUR"
	storyCallLine  = "A VOICE: THREE JOBS DONE. COME TO THE CAFE. ASK FOR THE MAN AT THE COUNTER."
	storyReward    = 1500

	// Story stages, as the Mission.Stage counter runs.
	storyStageCafe    = 0 // Go to the cafe and hear the offer.
	storyStageBeach   = 1 // Speak to Salt on the beach.
	storyStageBank    = 2 // Rob the bank after dark.
	storyStageDeliver = 3 // Bring the take back to the cafe.
	storyStageLeaders = 4 // Part two: run a fetch for each of the four gang leaders, in any order.
)

// storyState is how the story is unfolding: whether the one-shot call has been made, which step the player is on,
// and where the people the story is about are.
type storyState struct {
	seen      bool // The story call has been answered at least once.
	ringing   bool // The booth that is ringing is the story's call.
	stage     int  // Which step the player is on; meaningful once a story mission is running.
	contact   int  // The interior holding the cafe contact, or -1.
	beachPed  int  // The index in Simulation.peds of the beach contact, or -1.
	part2     bool // The bank job is done and the four gang leaders are waiting.
	part2Done bool // All four fetches are done; the next part is set up.
	leaders   [gangLeaderCount]leaderState
	dialogue  *dialogueState
}

// dialogueState is an open conversation: which node of the graph is showing.
type dialogueState struct {
	node string
	// leader is 0 for the main story's conversation, or a gang leader's index plus one, so an accepting reply knows
	// whose fetch it is taking on.
	leader int
}

// DialogueOption is one thing the player can say in reply.
type DialogueOption struct {
	Text   string // What the player says.
	Next   string // The node it leads to; empty ends the conversation.
	Accept bool   // The option that agrees to the job.
}

// DialogueNode is one thing the other person says, and the replies it allows.
type DialogueNode struct {
	Speaker string // Who is talking, for the box over their head.
	Line    string
	Options []DialogueOption
}

// storyDialogue is the conversation graph. A node with no options is a dead end that closes on use.
var storyDialogue = map[string]DialogueNode{
	"offer": {
		Speaker: "THE MAN IN THE CAFE",
		Line:    "YOU'VE DONE WORK FOR US. I HAVE SOMETHING BIGGER. INTERESTED?",
		Options: []DialogueOption{
			{Text: "I'M IN. WHAT IS IT?", Next: "brief", Accept: true},
			{Text: "NOT TODAY.", Next: ""},
		},
	},
	"brief": {
		Speaker: "THE MAN IN THE CAFE",
		Line:    "TAKE A WALK TO THE BEACH. FIND A MAN NAMED SALT. HE'LL SET IT UP.",
	},
	"beach": {
		Speaker: "SALT",
		Line:    "THE BANK ON THE SQUARE. AFTER DARK. THE VAULT IS YOURS. BRING THE TAKE BACK TO THE CAFE.",
		Options: []DialogueOption{
			{Text: "I'LL DO IT.", Next: "", Accept: true},
		},
	},
	"again": {
		Speaker: "THE MAN IN THE CAFE",
		Line:    "SALT IS WAITING ON THE BEACH. GO SEE HIM.",
	},
	"waiting": {
		Speaker: "THE MAN IN THE CAFE",
		Line:    "NOT UNTIL THE JOB IS DONE. THEN WE TALK.",
	},
}

// Dialogue reports the conversation the player is in, if one is open.
func (s *Simulation) Dialogue() (DialogueNode, bool) {
	if s.story.dialogue == nil {
		return DialogueNode{}, false
	}
	node, ok := storyDialogue[s.story.dialogue.node]
	return node, ok
}

// CloseDialogue ends the conversation, if one is open.
func (s *Simulation) CloseDialogue() { s.story.dialogue = nil }

// ChooseDialogue picks the option at an index in the open conversation. It reports whether the conversation is
// still open afterwards, so the game knows whether to keep the dialogue screen up.
func (s *Simulation) ChooseDialogue(index int) bool {
	d := s.story.dialogue
	if d == nil {
		return false
	}
	node, ok := storyDialogue[d.node]
	if !ok || index < 0 || index >= len(node.Options) {
		return false
	}
	opt := node.Options[index]
	if opt.Accept {
		if d.leader > 0 {
			s.acceptLeaderFetch(d.leader - 1)
		} else {
			s.advanceStory()
		}
	}
	if opt.Next == "" {
		s.story.dialogue = nil
		return false
	}
	d.node = opt.Next
	return true
}

// startStoryMission begins the story: it rings the one call and puts the first step on the board.
func (s *Simulation) startStoryMission() {
	s.story.seen = true
	s.story.stage = storyStageCafe
	s.story.contact = s.findCafeContact()
	s.story.beachPed = s.findBeachContact()
	s.tagStoryFolk()
	s.mission = &Mission{
		Kind: MissionStory, Title: storyTitle, Reward: storyReward, Stage: storyStageCafe,
		Briefing:  []string{storyCallLine},
		Objective: storyObjective(storyStageCafe),
	}
	s.missionEvents = append(s.missionEvents, MissionEvent{Kind: MissionStarted, Title: storyTitle})
}

// tagStoryFolk marks the cafe patron and the beach sunbather the story is about, so the player can find them.
func (s *Simulation) tagStoryFolk() {
	if s.story.contact >= 0 {
		crowd := s.crowds[s.story.contact]
		if crowd == nil {
			crowd = s.city.Interiors[s.story.contact].Occupants
		}
		for i := range crowd {
			if crowd[i].Role == RolePatron {
				crowd[i].StoryTag = StoryCafeContact
				break
			}
		}
		if s.crowds[s.story.contact] != nil {
			s.crowds[s.story.contact] = crowd
		} else {
			s.city.Interiors[s.story.contact].Occupants = crowd
		}
	}
	if s.story.beachPed >= 0 && s.story.beachPed < len(s.peds) {
		s.peds[s.story.beachPed].StoryTag = StoryBeachContact
	}
}

// storyObjective is what the mission card says to do at a stage.
func storyObjective(stage int) string {
	switch stage {
	case storyStageCafe:
		return "GO TO THE CAFE. ASK FOR THE MAN AT THE COUNTER."
	case storyStageBeach:
		return "SPEAK TO SALT ON THE BEACH."
	case storyStageBank:
		return "ROB THE BANK AFTER DARK."
	case storyStageDeliver:
		return "BRING THE TAKE BACK TO THE CAFE."
	}
	return ""
}

// advanceStory moves the story to its next stage.
func (s *Simulation) advanceStory() {
	s.story.stage++
	if s.mission == nil || s.mission.Kind != MissionStory {
		return
	}
	s.mission.Stage = s.story.stage
	s.mission.Objective = storyObjective(s.story.stage)
}

// stepStoryMission runs the current step of the story, deciding when it is done.
func (s *Simulation) stepStoryMission(m *Mission) {
	// A story job has no clock: it waits as long as the player needs.
	if m.Stage == storyStageLeaders {
		m.Objective = s.gangObjective()
		return
	}
	switch m.Stage {
	case storyStageCafe, storyStageBeach, storyStageDeliver:
		m.Objective = storyObjective(m.Stage)
	case storyStageBank:
		if !s.daytime {
			m.Objective = storyObjective(storyStageBank)
		} else {
			m.Objective = "THE BANK IS OPEN. COME BACK AFTER DARK."
		}
	}
}

// storySaid opens the conversation the player is in, if the person they spoke to is part of the story.
func (s *Simulation) storySaid(who StoryTag) bool {
	if !who.valid() {
		return false
	}
	// The last step: hand the take to the cafe contact, which finishes the story.
	if who == StoryCafeContact && s.mission != nil && s.mission.Kind == MissionStory && s.story.stage == storyStageDeliver {
		if len(s.loot) == 0 {
			s.say(s.walker.X, s.walker.Y, "COME BACK WITH THE TAKE", true)
			return true
		}
		s.endMission(true, "")
		s.startGangStory()
		return true
	}
	// A leader the story is about is handled in its own file.
	if i := who.leaderIndex(); i >= 0 {
		return s.leaderSaid(i)
	}
	// In part two the cafe contact just points the player at the four leaders.
	if who == StoryCafeContact && s.story.part2 {
		s.say(s.walker.X, s.walker.Y, gangPart2CafeLine, false)
		return true
	}
	node := "offer"
	switch {
	case who == StoryBeachContact:
		if s.mission == nil || s.mission.Kind != MissionStory || s.story.stage != storyStageBeach {
			return false
		}
		node = "beach"
	case s.mission == nil || s.mission.Kind != MissionStory:
		return false
	case s.story.stage >= storyStageBeach:
		node = "again"
	default:
		node = "offer"
	}
	s.story.dialogue = &dialogueState{node: node}
	return true
}

// storyPedNearby returns the index of a story pedestrian the player is close enough to talk to, or -1.
func (s *Simulation) storyPedNearby() int {
	best, nearest := -1, talkReach
	for i, p := range s.peds {
		if p.StoryTag == StoryNone {
			continue
		}
		if d := math.Hypot(p.X-s.walker.X, p.Y-s.walker.Y); d <= nearest {
			best, nearest = i, d
		}
	}
	return best
}

// findCafeContact returns the interior of a cafe with a patron to be the story's contact, or -1 if there is none.
func (s *Simulation) findCafeContact() int {
	for i, in := range s.city.Interiors {
		if in.Kind != InteriorCafe {
			continue
		}
		for _, o := range in.Occupants {
			if o.Role == RolePatron {
				return i
			}
		}
	}
	return -1
}

// findBeachContact returns the index of a sunbather to be Salt, or -1 if the beach is empty.
func (s *Simulation) findBeachContact() int {
	for i, p := range s.peds {
		if p.Sunbathing {
			return i
		}
	}
	return -1
}

// storyMarkers points the player at whoever or wherever the current step is about.
func (s *Simulation) storyMarkers() []Marker {
	switch s.story.stage {
	case storyStageCafe, storyStageDeliver:
		if x, y, ok := s.storyContactPos(); ok {
			return []Marker{{X: x, Y: y, Kind: MarkerTarget}}
		}
	case storyStageBeach:
		if x, y, ok := s.storyBeachPos(); ok {
			return []Marker{{X: x, Y: y, Kind: MarkerTarget}}
		}
	case storyStageBank:
		px, py := s.playerPos()
		if p, ok := s.city.nearestBankDoor(vec{px, py}); ok {
			return []Marker{{X: p.x, Y: p.y, Kind: MarkerGoal}}
		}
	case storyStageLeaders:
		return s.leaderMarkers()
	}
	return nil
}

// storyContactPos is where the cafe contact stands, if the story has one.
func (s *Simulation) storyContactPos() (float64, float64, bool) {
	if s.story.contact < 0 {
		return 0, 0, false
	}
	for _, o := range s.Occupants(s.story.contact) {
		if o.StoryTag == StoryCafeContact {
			return o.X, o.Y, true
		}
	}
	return 0, 0, false
}

// storyBeachPos is where Salt stands, if the story has him.
func (s *Simulation) storyBeachPos() (float64, float64, bool) {
	if s.story.beachPed < 0 || s.story.beachPed >= len(s.peds) {
		return 0, 0, false
	}
	p := s.peds[s.story.beachPed]
	return p.X, p.Y, true
}
