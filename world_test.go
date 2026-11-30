package protocol

import (
	"encoding/json"
	"slices"
	"testing"
)

// The Go list is the schema's: entity.type lists the standard world types as examples, in the same order.
func TestWorldTypesAreTheSchemas(t *testing.T) {
	b, err := FS.ReadFile("schemas/common.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	var s struct {
		Defs struct {
			Entity struct {
				Properties struct {
					Type struct {
						Examples []string `json:"examples"`
					} `json:"type"`
				} `json:"properties"`
			} `json:"entity"`
		} `json:"$defs"`
	}
	if err := json.Unmarshal(b, &s); err != nil {
		t.Fatal(err)
	}
	if got := s.Defs.Entity.Properties.Type.Examples; !slices.Equal(got, WorldTypes) {
		t.Fatalf("schema entity.type examples = %v, want WorldTypes %v", got, WorldTypes)
	}
	if !IsWorldType("exit") || IsWorldType("portal") || IsWorldType("") {
		t.Fatal("IsWorldType should know exit and nothing else")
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
	b, err := FS.ReadFile("fixtures/valid/OBSERVATION/exit.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, &msg); err != nil {
		t.Fatal(err)
	}
	for _, e := range msg.Payload.Entities {
		if to, ok := e.Properties[ExitTo].(string); e.Type == WorldExit && ok && to != "" {
			return
		}
	}
	t.Fatal("exit.json has no exit with properties.to")
}
