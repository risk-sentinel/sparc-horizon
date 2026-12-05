package ledger

// The event types this slice writes. Attestations come in P4 and decisions in
// P5. "anchored" is reserved for the TM-4 anchor (risk-sentinel/sparc#1435)
// and is refused until that exists, so nothing can claim an anchor that was
// never made.
const (
	TypeDocumentReceived = "document-received"
	TypeDocumentRemoved  = "document-removed"
	TypeGrantChanged     = "grant-changed"
)

var knownTypes = map[string]bool{
	TypeDocumentReceived: true,
	TypeDocumentRemoved:  true,
	TypeGrantChanged:     true,
}

// Received records that Horizon took in a document. It references the bytes
// by digest, the way OSCAL back-matter references a resource, rather than
// copying them: SPARC holds the document, and a revision is retrievable from
// it by document UUID once risk-sentinel/sparc#1434 lands. Until then Path is
// where the bytes are, and a rebuild refuses a file whose digest differs.
type Received struct {
	// Path is the document's file name in the folder it was written to, and
	// the key later events about the same document use.
	Path string `json:"path"`
	// Kind is the SPARC document kind (ssp, sap, sar, poam, mapping).
	Kind string `json:"kind"`
	// SPARCID is the key SPARC serves the document under; empty for a
	// document `horizon ingest` read from a folder.
	SPARCID string `json:"sparc-id,omitempty"`
	// UUID is the document-level OSCAL uuid, which changes per revision.
	UUID string `json:"uuid,omitempty"`
	// URI is the export URL the bytes came from, without credentials.
	URI string `json:"uri,omitempty"`
	// ETag is SPARC's validator for the bytes, as served.
	ETag string `json:"etag,omitempty"`
	// SHA256 is the hex SHA-256 of the bytes as received (TM-9).
	SHA256 string `json:"sha256"`
	Size   int64  `json:"size"`
}

// Removed records that a document left Horizon's view: SPARC no longer lists
// it. SHA256 is the last digest recorded for it.
type Removed struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
}

// GrantChanged is one role grant added, removed or repointed in an SSP, kept
// apart from the content edit that carried it (TM-1). Path names the SSP.
type GrantChanged struct {
	Path      string `json:"path"`
	Op        string `json:"op"`
	Role      string `json:"role"`
	Party     string `json:"party"`
	Component string `json:"component,omitempty"`
	Name      string `json:"name,omitempty"`
}
