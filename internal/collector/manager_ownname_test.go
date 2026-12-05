package collector

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/ernie/trinity-tracker/internal/hub"
)

type nameCheckCall struct {
	rawName  string
	playerID int64
	signedIn bool
}

type ownNameTestServer struct {
	hub.ServerClient
	calls []nameCheckCall
}

func (s *ownNameTestServer) UpsertPlayerIdentity(ctx context.Context, guid, name, cleanName string, ts time.Time, isVR bool) (hub.PlayerIdentity, error) {
	return hub.PlayerIdentity{Found: true, PlayerID: 124}, nil
}

func (s *ownNameTestServer) IsNameReserved(ctx context.Context, rawName string, playerID int64, signedIn bool) (hub.NameCheck, error) {
	s.calls = append(s.calls, nameCheckCall{rawName, playerID, signedIn})
	return hub.NameCheck{}, nil
}

func TestRenameChecksNameWithPlayerIDWhenNotSignedIn(t *testing.T) {
	m, state, _ := newVRTestManager(false)
	state.clients[4].name = "UnnamedPlayer"
	state.clients[4].cleanName = "UnnamedPlayer"
	srv := &ownNameTestServer{}
	m.server = srv

	m.handleLogEvent(context.Background(), 7, LogEvent{
		Timestamp: time.Date(2026, 12, 5, 5, 20, 0, 0, time.UTC),
		Type:      EventTypeClientUserinfo,
		Data:      ClientUserinfoData{ClientID: 4, Name: "Disco_Wookie", GUID: "GUID4", Userinfo: map[string]string{}},
	}, false)

	want := []nameCheckCall{{"Disco_Wookie", 124, false}}
	if len(srv.calls) != 1 || srv.calls[0] != want[0] {
		t.Fatalf("IsNameReserved calls = %+v, want %+v", srv.calls, want)
	}
}

func TestWelcomeForOwnNamePromptsSignIn(t *testing.T) {
	reply := hub.GreetReply{Claimed: true, NameConflict: true, OwnName: true, CompletedMatches: 11, KDRatio: 0.88}
	message, cp := welcomeMessages(reply, "Disco_Wookie")

	wantMessage := "Welcome back! Disco_Wookie^7 is your account's name. Use ^3Sign In ^7on the main menu to play under it."
	if message != wantMessage {
		t.Errorf("message = %q, want %q", message, wantMessage)
	}
	wantCP := "Welcome back!\nSign in to play as Disco_Wookie^7\n^3Sign In ^7on the main menu"
	if cp != wantCP {
		t.Errorf("center print = %q, want %q", cp, wantCP)
	}
}

func TestWelcomeForClaimedPlayerKeepsStats(t *testing.T) {
	reply := hub.GreetReply{Claimed: true, CompletedMatches: 11, KDRatio: 0.88}
	message, _ := welcomeMessages(reply, "Disco_Wookie")
	if !strings.HasPrefix(message, "Welcome back, Disco_Wookie^7! K/D: ^30.88") {
		t.Errorf("message = %q, want the stats welcome", message)
	}
}
