package ledger

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
)

// Documents replays the ledger into the documents it currently holds: for
// each path, the last document-received, unless a document-removed came
// after it. Sorted by path. This is what `horizon serve` and `rebuild` read.
func (r *Reader) Documents(ctx context.Context) ([]Received, error) {
	held := map[string]Received{}
	err := r.Events(ctx, func(ev Event) error {
		switch ev.Type {
		case TypeDocumentReceived:
			var d Received
			if err := json.Unmarshal(ev.Payload, &d); err != nil {
				return fmt.Errorf("ledger: entry %d: %w", ev.Seq, err)
			}
			held[d.Path] = d
		case TypeDocumentRemoved:
			var d Removed
			if err := json.Unmarshal(ev.Payload, &d); err != nil {
				return fmt.Errorf("ledger: entry %d: %w", ev.Seq, err)
			}
			delete(held, d.Path)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	out := make([]Received, 0, len(held))
	for _, d := range held {
		out = append(out, d)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out, nil
}

// Grant is one role held by one party, as the ledger's grant-changed entries
// record it.
type Grant struct {
	Role      string
	Party     string
	Component string
}

// Grants replays the grant-changed entries for one SSP into the grants the
// ledger last recorded for it: added minus removed. A repointed grant is
// still held. Sorted by role, party, component.
func (r *Reader) Grants(ctx context.Context, path string) ([]Grant, error) {
	held := map[Grant]bool{}
	err := r.Events(ctx, func(ev Event) error {
		if ev.Type != TypeGrantChanged {
			return nil
		}
		var g GrantChanged
		if err := json.Unmarshal(ev.Payload, &g); err != nil {
			return fmt.Errorf("ledger: entry %d: %w", ev.Seq, err)
		}
		if g.Path != path {
			return nil
		}
		k := Grant{g.Role, g.Party, g.Component}
		switch g.Op {
		case "added":
			held[k] = true
		case "removed":
			delete(held, k)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	out := make([]Grant, 0, len(held))
	for g := range held {
		out = append(out, g)
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.Role != b.Role {
			return a.Role < b.Role
		}
		if a.Party != b.Party {
			return a.Party < b.Party
		}
		return a.Component < b.Component
	})
	return out, nil
}
