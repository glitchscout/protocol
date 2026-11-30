package protocol

import (
	"encoding/json"
	"slices"
	"testing"
)

type typeSchema struct {
	Properties struct {
		Type struct {
			Examples []string `json:"examples"`
		} `json:"type"`
	} `json:"properties"`
}

// The Go list is the schemas': entity.type and interactable.type list the standard world types as examples, in the
// same order.
func TestWorldTypesAreTheSchemas(t *testing.T) {
	want := []string{"exit", "door", "pickup", "npc", "container", "switch", "checkpoint"}
	if !slices.Equal(WorldTypes, want) {
		t.Fatalf("WorldTypes = %v, want %v", WorldTypes, want)
	}
	var common struct {
		Defs struct {
			Entity typeSchema `json:"entity"`
		} `json:"$defs"`
	}
	readSchema(t, "schemas/common.schema.json", &common)
	if got := common.Defs.Entity.Properties.Type.Examples; !slices.Equal(got, WorldTypes) {
		t.Errorf("schema entity.type examples = %v, want WorldTypes %v", got, WorldTypes)
	}
	var obs struct {
		Defs struct {
			Interactable typeSchema `json:"interactable"`
		} `json:"$defs"`
	}
	readSchema(t, "schemas/observation.schema.json", &obs)
	if got := obs.Defs.Interactable.Properties.Type.Examples; !slices.Equal(got, WorldTypes) {
		t.Errorf("schema interactable.type examples = %v, want WorldTypes %v", got, WorldTypes)
	}
	for _, typ := range WorldTypes {
		if !IsWorldType(typ) {
			t.Errorf("IsWorldType(%q) = false", typ)
		}
	}
	for _, typ := range []string{"portal", "Door", ""} {
		if IsWorldType(typ) {
			t.Errorf("IsWorldType(%q) = true", typ)
		}
	}
}

// Every standard world type says what it means, what states and properties it reports, which properties it must
// report, and what a player does with it, so tools act on it the same way in every engine.
func TestEveryWorldTypeIsDescribed(t *testing.T) {
	if len(WorldTypeInfo) != len(WorldTypes) {
		t.Fatalf("WorldTypeInfo has %d types, WorldTypes %d", len(WorldTypeInfo), len(WorldTypes))
	}
	for i, w := range WorldTypeInfo {
		if w.Type != WorldTypes[i] {
			t.Errorf("WorldTypeInfo[%d] is %q, want %q (WorldTypes order)", i, w.Type, WorldTypes[i])
		}
		if w.Means == "" {
			t.Errorf("%s says nothing about what it means", w.Type)
		}
		if len(w.Verbs) == 0 {
			t.Errorf("%s has no verbs", w.Type)
		}
		for _, v := range w.Verbs {
			if !slices.Contains(Verbs, v) {
				t.Errorf("%s has verb %q, which isn't one of %v", w.Type, v, Verbs)
			}
		}
		for _, p := range w.Required {
			if !slices.Contains(w.Properties, p) {
				t.Errorf("%s requires %q but doesn't list it among its properties", w.Type, p)
			}
		}
		if got, ok := World(w.Type); !ok || got.Type != w.Type {
			t.Errorf("World(%q) = %v, %v", w.Type, got, ok)
		}
	}
	if _, ok := World("portal"); ok {
		t.Error("World(portal) found a standard type")
	}
	exit, _ := World(WorldExit)
	if !slices.Equal(exit.Required, []string{ExitTo}) {
		t.Errorf("exit requires %v, want [%s]", exit.Required, ExitTo)
	}
	for _, typ := range WorldTypes {
		if w, _ := World(typ); typ != WorldExit && len(w.Required) > 0 {
			t.Errorf("%s requires %v; only an exit requires a property", typ, w.Required)
		}
	}
	door, _ := World(WorldDoor)
	if !slices.Equal(door.States, []string{StateOpen, StateClosed, StateLocked}) {
		t.Errorf("door states = %v", door.States)
	}
	pickup, _ := World(WorldPickup)
	if !slices.Contains(pickup.Verbs, VerbCollect) || !slices.Contains(pickup.Properties, PickupItem) {
		t.Errorf("pickup = %+v, want the collect verb and the item property", pickup)
	}
}

// A manifest's custom world type can be "like" a standard one, and only a standard one.
func TestAManifestTypeIsLikeAStandardOne(t *testing.T) {
	var s struct {
		Properties struct {
			WorldTypes struct {
				AdditionalProperties struct {
					Properties struct {
						Like struct {
							Enum []string `json:"enum"`
						} `json:"like"`
					} `json:"properties"`
				} `json:"additionalProperties"`
			} `json:"world_types"`
		} `json:"properties"`
	}
	readSchema(t, "schemas/manifest.schema.json", &s)
	if got := s.Properties.WorldTypes.AdditionalProperties.Properties.Like.Enum; !slices.Equal(got, WorldTypes) {
		t.Fatalf("manifest world_types like enum = %v, want WorldTypes %v", got, WorldTypes)
	}
}

// A valid fixture reports an exit with the scene it leads to, so SDK authors have an example.
func TestAValidFixtureHasAnExitWithItsDestination(t *testing.T) {
	var msg struct {
		Payload struct {
			Entities []struct {
				Type       string         `json:"type"`
				Properties map[string]any `json:"properties"`
			} `json:"entities"`
		} `json:"payload"`
	}
	readSchema(t, "fixtures/valid/OBSERVATION/exit.json", &msg)
	for _, e := range msg.Payload.Entities {
		if to, ok := e.Properties[ExitTo].(string); e.Type == WorldExit && ok && to != "" {
			return
		}
	}
	t.Fatal("exit.json has no exit with properties.to")
}

// A valid fixture reports every standard world type, so SDK authors see each one tagged.
func TestAValidFixtureHasEveryWorldType(t *testing.T) {
	var msg struct {
		Payload struct {
			Entities      []struct{ Type string } `json:"entities"`
			Interactables []struct{ Type string } `json:"interactables"`
		} `json:"payload"`
	}
	readSchema(t, "fixtures/valid/OBSERVATION/world-types.json", &msg)
	var seen []string
	for _, e := range msg.Payload.Entities {
		seen = append(seen, e.Type)
	}
	for _, e := range msg.Payload.Interactables {
		seen = append(seen, e.Type)
	}
	for _, typ := range WorldTypes {
		if !slices.Contains(seen, typ) {
			t.Errorf("world-types.json reports no %s", typ)
		}
	}
}

func readSchema(t *testing.T, name string, v any) {
	t.Helper()
	b, err := FS.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, v); err != nil {
		t.Fatal(err)
	}
}
