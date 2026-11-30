package protocol

import "slices"

// The standard world types (common entity.type). A game may report any type for the things in its world: these
// are the ones with a shared meaning, which tools rely on. See the README's "World types" section.
const (
	WorldExit = "exit" // leaves the scene for another when the player reaches it; properties.to names that scene
)

// ExitTo is the property an exit names its destination scene by, as the scene's id (a locator matches it as
// prop.to).
const ExitTo = "to"

// WorldTypes is every standard world type, in the order common.schema.json lists them.
var WorldTypes = []string{WorldExit}

// IsWorldType reports whether typ is one of WorldTypes.
func IsWorldType(typ string) bool { return slices.Contains(WorldTypes, typ) }
