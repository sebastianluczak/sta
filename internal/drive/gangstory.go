package drive

import (
	"fmt"
	"slices"
)

// Part two of the story. With the bank take delivered, the four crews that carve up the city each want a cut, and
// their leaders each send the player on a small fetch: bring back a kind of loot and the crew stands with you. The
// four fetches run in any order; when all four are done the story points at something bigger.
const (
	gangLeaderCount = 4

	gangStoryTitle  = "THE FOUR"
	gangStoryReward = 1000

	gangStoryCallLine = "THE BANK SCORE PUT YOUR NAME IN EVERY CLUBHOUSE. FOUR LEADERS WANT A WORD. FIND THEM."
	gangStoryWrapLine = "THE FOUR STAND WITH YOU NOW. THIS WAS ONLY THE WARM-UP."
	gangPart2CafeLine = "THE FOUR LEADERS ARE WAITING, ONE IN EACH CORNER OF THE CITY. GO SEE THEM."
)

// gangLeader is one crew's boss: who they are, which gang they run, what they want fetched, and what they pay.
type gangLeader struct {
	name   string
	wants  Loot
	reward int
	tag    StoryTag
}

// gangLeaders is the four bosses, in gang order, so a leader's index lines up with City.Gangs and the leader tags.
var gangLeaders = [gangLeaderCount]gangLeader{
	{"WREN", LootArt, 500, StoryLeaderKestrels},
	{"BRINE", LootWhiskey, 500, StoryLeaderDockside},
	{"CINDER", LootWatches, 500, StoryLeaderFoundry},
	{"SCAR", LootElectronics, 500, StoryLeaderMarrow},
}

// leaderQuest is how far a leader's fetch has got.
type leaderQuest int

const (
	LeaderUnmet leaderQuest = iota // The player has not spoken to them yet.
	LeaderAsked                    // The fetch is taken; go and get the loot.
	LeaderDone                     // The loot is delivered and the crew is with you.
)

// leaderState is one leader's fetch: how far it has got, and where their pedestrian stands.
type leaderState struct {
	quest leaderQuest
	ped   int // The index in Simulation.peds of the leader, or -1.
}

// init fills in the conversation graph for the four leaders, one intro, waiting and thanks node each.
func init() {
	for i, l := range gangLeaders {
		gang := gangNames[i]
		want := l.wants.Name()
		storyDialogue[fmt.Sprintf("leader%d_intro", i)] = DialogueNode{
			Speaker: l.name,
			Line:    fmt.Sprintf("YOU HIT THE BANK. NICE. BRING ME %s AND THE %s STAND WITH YOU.", want, gang),
			Options: []DialogueOption{
				{Text: fmt.Sprintf("I'LL GET YOUR %s.", want), Next: "", Accept: true},
				{Text: "NOT NOW.", Next: ""},
			},
		}
		storyDialogue[fmt.Sprintf("leader%d_wait", i)] = DialogueNode{
			Speaker: l.name,
			Line:    fmt.Sprintf("NO %s, NO DEAL. COME BACK WHEN YOU'VE GOT IT.", want),
		}
		storyDialogue[fmt.Sprintf("leader%d_thanks", i)] = DialogueNode{
			Speaker: l.name,
			Line:    fmt.Sprintf("%s. GOOD. THE %s ARE WITH YOU.", want, gang),
		}
	}
}

// startGangStory begins part two: it plants the four leaders in their corners and puts the hub on the board.
func (s *Simulation) startGangStory() {
	if s.story.part2 {
		return
	}
	s.story.part2 = true
	s.placeGangLeaders()
	s.mission = &Mission{
		Kind: MissionStory, Title: gangStoryTitle, Reward: gangStoryReward, Stage: storyStageLeaders,
		Briefing:  []string{gangStoryCallLine},
		Objective: s.gangObjective(),
	}
	s.missionEvents = append(s.missionEvents, MissionEvent{Kind: MissionStarted, Title: gangStoryTitle})
	px, py := s.playerPos()
	s.say(px, py, gangStoryCallLine, false)
}

// placeGangLeaders stands each leader on a sidewalk near the middle of their gang's area, holding their spot.
func (s *Simulation) placeGangLeaders() {
	for i := range gangLeaderCount {
		s.story.leaders[i] = leaderState{ped: -1}
		if i >= len(s.city.Gangs) {
			continue
		}
		g := s.city.Gangs[i]
		col := (g.Col0 + g.Col1) / 2
		row := (g.Row0 + g.Row1) / 2
		x := float64(col*blockPitch + blockPitch/2)
		y := float64(row*blockPitch + blockPitch/2)
		node := s.nearestWalkableNode(x, y)
		pos := s.city.Nodes[node].Pos
		s.peds = append(s.peds, Pedestrian{
			X: float64(pos.X), Y: float64(pos.Y), State: PedWalking,
			Look: s.missionRng.IntN(PedLooks), Still: true, StoryTag: gangLeaders[i].tag,
			from: node, to: node,
		})
		s.story.leaders[i].ped = len(s.peds) - 1
	}
}

// leaderSaid handles a conversation with a gang leader: the offer, the reminder, or handing the loot over.
func (s *Simulation) leaderSaid(i int) bool {
	l := &s.story.leaders[i]
	meta := gangLeaders[i]
	switch l.quest {
	case LeaderUnmet:
		s.story.dialogue = &dialogueState{node: fmt.Sprintf("leader%d_intro", i), leader: i + 1}
	case LeaderAsked:
		if !s.hasLoot(meta.wants) {
			s.story.dialogue = &dialogueState{node: fmt.Sprintf("leader%d_wait", i), leader: i + 1}
			return true
		}
		s.completeLeaderFetch(i)
		s.story.dialogue = &dialogueState{node: fmt.Sprintf("leader%d_thanks", i), leader: i + 1}
	case LeaderDone:
		px, py, _ := s.leaderPos(i)
		s.say(px, py, "WE'RE SQUARE. GO ON.", false)
		return true
	}
	return true
}

// acceptLeaderFetch takes on a leader's fetch.
func (s *Simulation) acceptLeaderFetch(i int) {
	if i < 0 || i >= gangLeaderCount || s.story.leaders[i].quest != LeaderUnmet {
		return
	}
	s.story.leaders[i].quest = LeaderAsked
	if s.mission != nil && s.mission.Kind == MissionStory {
		s.mission.Objective = s.gangObjective()
	}
}

// completeLeaderFetch hands over the wanted loot, pays the leader's reward, and checks whether that was the last.
func (s *Simulation) completeLeaderFetch(i int) {
	l := &s.story.leaders[i]
	if l.quest == LeaderDone {
		return
	}
	meta := gangLeaders[i]
	s.removeLoot(meta.wants)
	l.quest = LeaderDone
	s.coins += meta.reward
	s.earned += meta.reward
	px, py, _ := s.leaderPos(i)
	s.payouts = append(s.payouts, Payout{Kind: PayoutMission, Amount: meta.reward, Multiplier: 1, X: px, Y: py})
	if s.mission != nil && s.mission.Kind == MissionStory {
		s.mission.Objective = s.gangObjective()
	}
	s.checkGangStoryDone()
}

// checkGangStoryDone ends part two once all four fetches are done, setting up the next part.
func (s *Simulation) checkGangStoryDone() {
	if s.story.part2Done {
		return
	}
	for _, l := range s.story.leaders {
		if l.quest != LeaderDone {
			return
		}
	}
	s.story.part2Done = true
	px, py := s.playerPos()
	s.say(px, py, gangStoryWrapLine, true)
	s.endMission(true, "")
}

// gangObjective is what the hub mission card says: how many fetches are done.
func (s *Simulation) gangObjective() string {
	done := 0
	for _, l := range s.story.leaders {
		if l.quest == LeaderDone {
			done++
		}
	}
	return fmt.Sprintf("RUN FETCHES FOR THE GANG LEADERS: %d OF %d DONE", done, gangLeaderCount)
}

// leaderMarkers points at every leader whose fetch is not yet done, so the player can find them in any order.
func (s *Simulation) leaderMarkers() []Marker {
	var markers []Marker
	for i, l := range s.story.leaders {
		if l.quest == LeaderDone {
			continue
		}
		if x, y, ok := s.leaderPos(i); ok {
			markers = append(markers, Marker{X: x, Y: y, Kind: MarkerTarget})
		}
	}
	return markers
}

// leaderPos is where a leader stands, if their pedestrian is still about.
func (s *Simulation) leaderPos(i int) (float64, float64, bool) {
	ped := s.story.leaders[i].ped
	if ped < 0 || ped >= len(s.peds) {
		return 0, 0, false
	}
	p := s.peds[ped]
	return p.X, p.Y, true
}

// hasLoot reports whether the player is carrying a kind of loot.
func (s *Simulation) hasLoot(l Loot) bool { return slices.Contains(s.loot, l) }

// removeLoot takes one of a kind of loot out of the player's bag, if they have it.
func (s *Simulation) removeLoot(l Loot) {
	if i := slices.Index(s.loot, l); i >= 0 {
		s.loot = slices.Delete(s.loot, i, i+1)
	}
}
