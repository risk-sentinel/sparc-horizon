package sparc

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"

	"github.com/risk-sentinel/sparc-horizon/internal/grants"
	"github.com/risk-sentinel/sparc-horizon/internal/ledger"
)

// Recording to the ledger (P2-3). Each document's ledger entries and its file
// are one step: the file is written inside the ledger's transaction, so a
// file that fails to write records nothing, and entries that fail to record
// leave the old file in place.
//
// Grant changes are attributed against what the LEDGER last saw, not against
// whatever is in the folder. The two agree while the folder's copy is the one
// the ledger last recorded, and that is checked: a copy that differs was
// changed outside sparcpull, and the grants it held are not ones the ledger
// can vouch for. A document the ledger has never seen starts from no grants,
// so a new ledger over an existing folder records every grant as added.

// store writes one export and, with a ledger, records it.
func (p *puller) store(ctx context.Context, d Document, name string, res Result) error {
	write := func() error {
		if err := writeAtomic(p.root, name, res.Body); err != nil {
			return fmt.Errorf("writing %s: %w", name, err)
		}
		return nil
	}
	if p.led == nil {
		return write()
	}
	entries, err := p.received(ctx, d, name, res)
	if err != nil {
		return err
	}
	if len(entries) == 0 {
		return write()
	}
	if _, err := p.led.Append(ctx, write, entries...); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	return nil
}

// received is the entries for one export: nothing if the ledger already
// holds these bytes for name, otherwise document-received and, for an SSP,
// one grant-changed per grant that differs from what the ledger last saw.
func (p *puller) received(ctx context.Context, d Document, name string, res Result) ([]ledger.Entry, error) {
	digest := sha256Hex(res.Body)
	last, seen, err := p.ledger.LastDigest(ctx, name)
	if err != nil {
		return nil, err
	}
	if seen && last == digest {
		return nil, nil
	}
	before := grants.Set{}
	if seen {
		if err := p.matchesLedger(name, last); err != nil {
			return nil, err
		}
		if d.Kind == SSP {
			if before, err = p.previousGrants(name); err != nil {
				return nil, err
			}
		}
	}
	out := []ledger.Entry{{Type: ledger.TypeDocumentReceived, Payload: ledger.Received{
		Path:    name,
		Kind:    string(d.Kind),
		SPARCID: d.Key(),
		UUID:    documentUUID(res.Body, d.Kind),
		URI:     res.URI,
		ETag:    res.ETag,
		SHA256:  digest,
		Size:    int64(len(res.Body)),
	}}}
	if d.Kind == SSP {
		after, err := grants.Read(res.Body)
		if err != nil {
			return nil, fmt.Errorf("%s: the export's grants cannot be read, so it was not written: %w", name, err)
		}
		out = append(out, grantEntries(name, grants.Diff(before, after))...)
	}
	return out, nil
}

// remover is how prune removes a file: directly without a ledger, and with
// one, recorded as document-removed after the SSP's grants are recorded as
// removed.
func (p *puller) remover(ctx context.Context) func(string) error {
	if p.led == nil {
		return p.root.Remove
	}
	return func(name string) error {
		last, seen, err := p.ledger.LastDigest(ctx, name)
		if err != nil {
			return err
		}
		if !seen {
			// The ledger never recorded it, so there is nothing to retract.
			return p.root.Remove(name)
		}
		if err := p.matchesLedger(name, last); err != nil {
			return err
		}
		var entries []ledger.Entry
		if isKind(name, SSP) {
			before, err := p.previousGrants(name)
			if err != nil {
				return err
			}
			entries = grantEntries(name, grants.Diff(before, grants.Set{}))
		}
		entries = append(entries, ledger.Entry{Type: ledger.TypeDocumentRemoved, Payload: ledger.Removed{Path: name, SHA256: last}})
		if _, err := p.led.Append(ctx, func() error { return p.root.Remove(name) }, entries...); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		return nil
	}
}

// matchesLedger requires the folder's copy of name to be the bytes the
// ledger last recorded for it.
//
// NIST: SI-7 — a change is attributed only against bytes whose digest the
// ledger holds (TM-9).
func (p *puller) matchesLedger(name, last string) error {
	b, err := p.root.ReadFile(name)
	if err != nil {
		return fmt.Errorf("%s: the ledger has a copy on record and the folder's cannot be read, so changes to it cannot be attributed: %w", name, err)
	}
	if sha256Hex(b) != last {
		return fmt.Errorf("%s: the folder's copy is not the one the ledger last recorded (sha256 %s), so changes to it cannot be attributed; restore that copy, or start a new ledger", name, last)
	}
	return nil
}

// reportHead logs the ledger's head, which is what an anchor stores (TM-4).
func (p *puller) reportHead(ctx context.Context) {
	h, err := p.ledger.Head(ctx)
	if err != nil {
		report(p.log, err)
		return
	}
	_, _ = fmt.Fprintf(p.log, "ledger %s at entry %d, head %s\n", h.ID, h.Seq, h.Hash)
}

func grantEntries(name string, changes []grants.Change) []ledger.Entry {
	out := make([]ledger.Entry, 0, len(changes))
	for _, c := range changes {
		out = append(out, ledger.Entry{Type: ledger.TypeGrantChanged, Payload: ledger.GrantChanged{
			Path: name, Op: string(c.Op), Role: c.Role, Party: c.Party, Component: c.Component, Name: c.Name,
		}})
	}
	return out
}

// documentUUID is the document-level OSCAL uuid, which changes per revision,
// or empty if the body has none.
func documentUUID(body []byte, k Kind) string {
	var doc map[string]struct {
		UUID string `json:"uuid"`
	}
	if json.Unmarshal(body, &doc) != nil {
		return ""
	}
	return doc[k.root()].UUID
}

func sha256Hex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func isKind(name string, k Kind) bool {
	return len(name) > len(k)+1 && name[:len(k)+1] == string(k)+"-"
}
