package protocol

import "slices"

// The standard world types (entity.type and interactable.type). A game may report any type for the things in its
// world: these are the ones with a shared meaning, which tools rely on. See the README's "World types" section.
const (
	WorldExit       = "exit"       // leaves the scene for another when the player reaches it; properties.to names that scene
	WorldDoor       = "door"       // lets the player through once open
	WorldPickup     = "pickup"     // collected by the player, usually by touching it
	WorldNPC        = "npc"        // a character the player talks to
	WorldContainer  = "container"  // opened to take what is inside: a chest, a crate, a cupboard
	WorldSwitch     = "switch"     // turned on or off to change something else: a lever, a wall button
	WorldCheckpoint = "checkpoint" // saves progress or moves the respawn point when the player reaches it
)

// WorldTypes is every standard world type, in the order the schemas list them.
var WorldTypes = []string{WorldExit, WorldDoor, WorldPickup, WorldNPC, WorldContainer, WorldSwitch, WorldCheckpoint}

// IsWorldType reports whether typ is one of WorldTypes.
func IsWorldType(typ string) bool { return slices.Contains(WorldTypes, typ) }

// The properties standard world types report (an entity's properties).
const (
	ExitTo     = "to"   // the scene an exit leads to, as the scene's id (a locator matches it as prop.to)
	PickupItem = "item" // the inventory item a pickup gives
)

// The states standard world types report (an interactable's state).
const (
	StateOpen   = "open"
	StateClosed = "closed"
	StateLocked = "locked"
	StateOn     = "on"
	StateOff    = "off"
)

// What a player does with a standard world type.
const (
	VerbGoTo     = "go_to"    // walks to it
	VerbInteract = "interact" // presses the interact action on it: opens, talks, toggles
	VerbCollect  = "collect"  // picks it up
)

// Verbs is every verb a standard world type can name.
var Verbs = []string{VerbGoTo, VerbInteract, VerbCollect}

// WorldType says what a standard world type means and what it reports. States and Properties are what a game
// usually reports for it; only Required is a must, and the conformance suite checks it.
type WorldType struct {
	Type       string
	Means      string
	States     []string // an interactable's state, when it reports one
	Properties []string // an entity's properties
	Required   []string // properties an entity of this type must report
	Verbs      []string
}

// WorldTypeInfo describes each of WorldTypes, in the same order.
var WorldTypeInfo = []WorldType{
	{Type: WorldExit, Means: "leaves the scene for another when the player reaches it",
		Properties: []string{ExitTo}, Required: []string{ExitTo}, Verbs: []string{VerbGoTo}},
	{Type: WorldDoor, Means: "lets the player through once open",
		States: []string{StateOpen, StateClosed, StateLocked}, Verbs: []string{VerbGoTo, VerbInteract}},
	{Type: WorldPickup, Means: "an item the player collects, usually by touching it",
		Properties: []string{PickupItem}, Verbs: []string{VerbGoTo, VerbCollect}},
	{Type: WorldNPC, Means: "a character the player talks to",
		Verbs: []string{VerbGoTo, VerbInteract}},
	{Type: WorldContainer, Means: "opened to take what is inside, such as a chest or a crate",
		States: []string{StateOpen, StateClosed, StateLocked}, Verbs: []string{VerbGoTo, VerbInteract}},
	{Type: WorldSwitch, Means: "turned on or off to change something else, such as a lever or a wall button",
		States: []string{StateOn, StateOff}, Verbs: []string{VerbGoTo, VerbInteract}},
	{Type: WorldCheckpoint, Means: "saves progress or moves the respawn point when the player reaches it",
		Verbs: []string{VerbGoTo}},
}

// World returns the description of a standard world type.
func World(typ string) (WorldType, bool) {
	i := slices.IndexFunc(WorldTypeInfo, func(w WorldType) bool { return w.Type == typ })
	if i < 0 {
		return WorldType{}, false
	}
	return WorldTypeInfo[i], true
}
