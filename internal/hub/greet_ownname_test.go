package hub

import (
	"context"
	"testing"
	"time"

	"github.com/ernie/trinity-tracker/internal/storage"
)

func seedAccount(t *testing.T, store *storage.Store, guid, username, displayName string) *storage.User {
	t.Helper()
	ctx := context.Background()
	pg, err := store.UpsertPlayerGUID(ctx, guid, displayName, displayName, time.Now().UTC(), false)
	if err != nil {
		t.Fatalf("UpsertPlayerGUID: %v", err)
	}
	if err := store.CreateUser(ctx, username, "hash", false, &pg.PlayerID); err != nil {
		t.Fatalf("CreateUser: %v", err)
	}
	user, err := store.GetUserByUsername(ctx, username)
	if err != nil {
		t.Fatalf("GetUserByUsername: %v", err)
	}
	if err := store.AdminSetUserDisplayName(ctx, user.ID, displayName, storage.CanonicalizeDisplayName(displayName)); err != nil {
		t.Fatalf("AdminSetUserDisplayName: %v", err)
	}
	if _, err := store.RotateGameToken(ctx, user.ID); err != nil {
		t.Fatalf("RotateGameToken: %v", err)
	}
	user, err = store.GetUserByUsername(ctx, username)
	if err != nil {
		t.Fatalf("GetUserByUsername: %v", err)
	}
	return user
}

func TestGreet_OwnNameWithoutSignInIsOwnConflict(t *testing.T) {
	w, store := newTestWriter(t)
	seedAccount(t, store, "guid-own", "wookie", "Disco_Wookie")

	reply, err := w.Greet(context.Background(), GreetRequest{GUID: "guid-own", ClientName: "^2Disco_Wookie", CleanName: "Disco_Wookie"})
	if err != nil {
		t.Fatalf("Greet: %v", err)
	}
	if !reply.NameConflict || !reply.OwnName {
		t.Errorf("NameConflict=%v OwnName=%v, want both true", reply.NameConflict, reply.OwnName)
	}
}

func TestGreet_OwnNameSignedInIsNoConflict(t *testing.T) {
	w, store := newTestWriter(t)
	user := seedAccount(t, store, "guid-own", "wookie", "Disco_Wookie")

	nonce := "n1"
	reply, err := w.Greet(context.Background(), GreetRequest{
		GUID:       "guid-own",
		ClientName: "Disco_Wookie",
		CleanName:  "Disco_Wookie",
		Auth:       &AuthProof{Username: "wookie", Nonce: nonce, TokenHash: sipHashHex(user.GameToken, nonce)},
	})
	if err != nil {
		t.Fatalf("Greet: %v", err)
	}
	if reply.NameConflict || reply.OwnName {
		t.Errorf("NameConflict=%v OwnName=%v, want both false", reply.NameConflict, reply.OwnName)
	}
}

func TestGreet_OtherAccountsNameIsPlainConflict(t *testing.T) {
	w, store := newTestWriter(t)
	seedAccount(t, store, "guid-owner", "wookie", "Disco_Wookie")
	if _, err := store.UpsertPlayerGUID(context.Background(), "guid-other", "Disco_Wookie", "Disco_Wookie", time.Now().UTC(), false); err != nil {
		t.Fatalf("UpsertPlayerGUID: %v", err)
	}

	reply, err := w.Greet(context.Background(), GreetRequest{GUID: "guid-other", ClientName: "Disco_Wookie", CleanName: "Disco_Wookie"})
	if err != nil {
		t.Fatalf("Greet: %v", err)
	}
	if !reply.NameConflict || reply.OwnName {
		t.Errorf("NameConflict=%v OwnName=%v, want true, false", reply.NameConflict, reply.OwnName)
	}
}

func TestGreet_BotNameIsPlainConflict(t *testing.T) {
	w, store := newTestWriter(t)
	seedAccount(t, store, "guid-own", "wookie", "Disco_Wookie")

	reply, err := w.Greet(context.Background(), GreetRequest{GUID: "guid-own", ClientName: "Sarge", CleanName: "Sarge"})
	if err != nil {
		t.Fatalf("Greet: %v", err)
	}
	if !reply.NameConflict || reply.OwnName {
		t.Errorf("NameConflict=%v OwnName=%v, want true, false", reply.NameConflict, reply.OwnName)
	}
}

func TestIsNameReserved_ReportsOwnName(t *testing.T) {
	w, store := newTestWriter(t)
	seedAccount(t, store, "guid-own", "wookie", "Disco_Wookie")
	pg, err := store.GetPlayerGUIDByGUID(context.Background(), "guid-own")
	if err != nil {
		t.Fatalf("GetPlayerGUIDByGUID: %v", err)
	}
	ctx := context.Background()

	cases := []struct {
		name     string
		playerID int64
		signedIn bool
		want     NameCheck
	}{
		{"Disco_Wookie", pg.PlayerID, false, NameCheck{Reserved: true, OwnName: true}},
		{"Disco_Wookie", pg.PlayerID, true, NameCheck{}},
		{"Disco_Wookie", pg.PlayerID + 1, false, NameCheck{Reserved: true}},
		{"Sarge", pg.PlayerID, false, NameCheck{Reserved: true}},
		{"Somebody", pg.PlayerID, false, NameCheck{}},
	}
	for _, c := range cases {
		got, err := w.IsNameReserved(ctx, c.name, c.playerID, c.signedIn)
		if err != nil {
			t.Fatalf("IsNameReserved(%q): %v", c.name, err)
		}
		if got != c.want {
			t.Errorf("IsNameReserved(%q, %d, %v) = %+v, want %+v", c.name, c.playerID, c.signedIn, got, c.want)
		}
	}
}
