package bedrock

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/NhanAZ/BedrockEngineeringSuite/internal/capture"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

type sourceReport struct {
	Capture  string    `json:"capture_id"`
	Flow     worldFlow `json:"flow"`
	First    uint64    `json:"first_sequence"`
	Last     uint64    `json:"last_sequence"`
	Events   int       `json:"observations"`
	Issues   int       `json:"issues"`
	Tails    int       `json:"tails"`
	Overlaid int       `json:"overlaid_sections"`
}

type sourceIdentity struct {
	derived   string
	signature [32]byte
	named     bool
	hashed    bool
}

type worldHints struct {
	LevelID   string          `json:"LevelID"`
	WorldID   string          `json:"WorldID"`
	WorldName string          `json:"WorldName"`
	WorldSeed json.RawMessage `json:"WorldSeed"`
	Blocks    json.RawMessage `json:"Blocks"`
}

func (f worldHints) identity(hashed bool) (sourceIdentity, error) {
	raw, err := json.Marshal(f)
	if err != nil {
		return sourceIdentity{}, err
	}
	return sourceIdentity{signature: sha256.Sum256(raw), named: f.LevelID != "" || f.WorldID != "" || f.WorldName != "", hashed: hashed}, nil
}

// FinishSource consumes deferred references while the verified cursor is open.
// Only the terrain and actor unique IDs survive source changes.
func (w *World) FinishSource(cursor *capture.Cursor) error {
	if w.pages == nil || len(w.inputs) == 0 {
		return errors.New("no selected world observations for save")
	}
	origin := w.inputs[0].flow
	var start *worldInput
	for i := range w.inputs {
		in := &w.inputs[i]
		if in.flow != origin {
			return errors.New("multiple world flows, select one channel, connection and hop")
		}
		if in.id == packet.IDStartGame {
			if start != nil {
				return errors.New("multiple StartGame records in save source")
			}
			start = in
		}
	}
	if start == nil || start.mode.hashes == nil || start.problem != "" {
		return errors.New("mcworld requires one decoded StartGame per source")
	}
	if start.registryIssue != "" {
		return errors.New(start.registryIssue)
	}
	start.identity.derived = start.mode.signature
	if len(w.sources) == 0 {
		w.identity = start.identity
		w.saveFlow = origin
	} else if !start.identity.named || start.identity != w.identity {
		return errors.New("incompatible world identity, seed, hash mode or block definitions across captures")
	}
	for _, source := range w.sources {
		if source.Capture == w.manifest.CaptureID {
			return errors.New("duplicate capture ID in world selection")
		}
	}
	source := sourceReport{Capture: w.manifest.CaptureID, Flow: origin, First: w.inputs[0].sequence, Last: w.inputs[len(w.inputs)-1].sequence, Events: len(w.inputs)}
	beforeIssues, beforeTails := len(w.issues), len(w.tails)
	clear(w.items)
	clear(w.modes)
	clear(w.dimensions)
	if idx := w.entities[w.saveFlow]; idx != nil {
		clear(idx.byRuntime)
		clear(idx.retired)
	}
	w.overlaid = 0
	if origin != w.saveFlow {
		remapped := make(map[cacheKey]cachedSection, len(w.cache))
		for k, v := range w.cache {
			k.flow = w.saveFlow
			remapped[k] = v
		}
		w.cache = remapped
	}
	for _, in := range w.inputs {
		in.flow = w.saveFlow
		if in.ref != nil {
			raw, err := cursor.Blob(*in.ref, 8<<20)
			if err != nil {
				return fmt.Errorf("read world event %d: %w", in.sequence, err)
			}
			in.raw = raw
		}
		if err := w.apply(in); err != nil {
			w.issue(in, err.Error())
		}
		if err := w.checkLimits(); err != nil {
			return err
		}
	}
	w.finishEffects()
	source.Overlaid = w.overlaid
	source.Issues = len(w.issues) - beforeIssues
	source.Tails = len(w.tails) - beforeTails
	w.sources = append(w.sources, source)
	w.inputs = nil
	clear(w.cache)
	w.budget = 0
	w.registryBytes = 0
	clear(w.rawStarts)
	w.generatedBytes, w.generatedCount, w.generatedFlows = 0, 0, 0
	return nil
}

func (w *World) NextSource(m capture.Manifest) error {
	if len(w.sources) == 0 || len(w.sources) >= 32 || !NativeProtocol(m) {
		return errors.New("a save accepts 1 to 32 native captures at the current protocol")
	}
	w.manifest = m
	return nil
}
