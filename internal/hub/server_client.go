package hub

import (
	"context"
	"time"

	"github.com/ernie/trinity-tracker/internal/domain"
)

// ServerClient is the collector → hub server/identity contract.
type ServerClient interface {
	RegisterServer(ctx context.Context, source, key, address string) (*domain.Server, error)

	UpsertPlayerIdentity(ctx context.Context, guid, name, cleanName string, ts time.Time, isVR bool) (PlayerIdentity, error)
	UpsertBotPlayerIdentity(ctx context.Context, name, cleanName string, ts time.Time) (PlayerIdentity, error)
	LookupPlayerIdentity(ctx context.Context, guid string) (PlayerIdentity, error)

	IsNameReserved(ctx context.Context, rawName string, playerID int64, signedIn bool) (NameCheck, error)

	// GetSourceProgress returns the hub's dedup watermark for source, so
	// a reinstalled collector starts its publisher seq above it.
	GetSourceProgress(ctx context.Context, source string) (SourceProgressReply, error)
}

type SourceProgressRequest struct {
	Source string `json:"source"`
}

type SourceProgressReply struct {
	ConsumedSeq    uint64    `json:"consumed_seq"`
	LastConsumedTS time.Time `json:"last_consumed_ts"`
	Error          string    `json:"error,omitempty"`
}

// RegisterServerRequest carries the RegisterServer RPC payload. The hub
// tags the upserted row with (source, local_id=servers.id) so envelopes
// resolve to it.
type RegisterServerRequest struct {
	Source  string `json:"source"`
	Key     string `json:"key"`
	Address string `json:"address"`
}

type RegisterServerReply struct {
	Server *domain.Server `json:"server,omitempty"`
	Error  string         `json:"error,omitempty"`
}

type UpsertIdentityRequest struct {
	GUID      string    `json:"guid"`
	Name      string    `json:"name"`
	CleanName string    `json:"clean_name"`
	Timestamp time.Time `json:"ts"`
	IsVR      bool      `json:"is_vr"`
}

type UpsertBotIdentityRequest struct {
	Name      string    `json:"name"`
	CleanName string    `json:"clean_name"`
	Timestamp time.Time `json:"ts"`
}

type LookupIdentityRequest struct {
	GUID string `json:"guid"`
}

type IdentityReply struct {
	Identity PlayerIdentity `json:"identity"`
	Error    string         `json:"error,omitempty"`
}

type IsNameReservedRequest struct {
	RawName  string `json:"raw_name"`
	PlayerID int64  `json:"player_id"`
	SignedIn bool   `json:"signed_in"`
}

// NameCheck's OwnName means the name belongs to the player's own account,
// usable once signed in.
type NameCheck struct {
	Reserved bool `json:"reserved"`
	OwnName  bool `json:"own_name"`
}

type IsNameReservedReply struct {
	Check NameCheck `json:"check"`
	Error string    `json:"error,omitempty"`
}
