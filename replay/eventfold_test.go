package replay_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/ChristopherDavenport/agenteval/replay"
	"github.com/ChristopherDavenport/agentsession"
	"github.com/ChristopherDavenport/agentturn"
	"github.com/ChristopherDavenport/agentturn/compact"
	"github.com/ChristopherDavenport/agentturn/session"
	"github.com/ChristopherDavenport/openresponses"
)

// A fold whose range holds an event is recorded, by agentturn up to v0.0.65,
// under the hash of a request with the event's frame in its place, where the
// fold now sends the event and offers the frame: no replay matches it. The
// divergence says so, by the frames where they give the recorded hash and by
// the record otherwise, and does not where the cause is another. A
// compaction of format 0.28, which records its request, is of the newer kind.
func TestAFoldRecordedWithEventFramesNamesIt(t *testing.T) {
	event, err := openresponses.UnmarshalItem([]byte(`{"type":"agenttool:event","id":"fake/1","name":"build.done","data":{"ok":true}}`))
	if err != nil {
		t.Fatal(err)
	}
	ctx := compact.MarkFold(context.Background())
	withEvent := openresponses.Items{openresponses.UserText("one"), event, openresponses.UserText("Summarise.")}
	plain := openresponses.Items{openresponses.UserText("one"), openresponses.UserText("Summarise.")}
	request := func(input openresponses.Items) openresponses.Request {
		return openresponses.WithOffers(openresponses.Request{Model: "echo-1", Input: input}, agentturn.EventOffers(ctx, input, nil))
	}
	hashOf := func(input openresponses.Items) string {
		t.Helper()
		h, err := agentsession.RequestHash(session.Canonical(openresponses.Request{Model: "echo-1", Input: input}))
		if err != nil {
			t.Fatal(err)
		}
		return h
	}
	frames := agentturn.EventOffers(ctx, withEvent, nil)
	if len(frames) != 1 || len(frames[0].Items) != 1 {
		t.Fatalf("offers %+v, want the event's frame", frames)
	}
	old := hashOf(openresponses.Items{withEvent[0], frames[0].Items[0], withEvent[2]})
	other := agentsession.HashText("another request")
	const measured, likely = "differs only in", "no request of the compaction's summary is recorded"
	for _, tt := range []struct {
		name     string
		recorded string
		request  *agentsession.SummaryRequest
		failed   bool
		sent     openresponses.Items
		want     string // "" for a divergence that names no event
	}{
		{"the frame gives the hash", old, nil, false, withEvent, measured},
		{"the frame gives a failed fold's hash", old, nil, true, withEvent, measured},
		{"the frame is another", other, nil, false, withEvent, likely},
		{"a recording of the newer kind", other, &agentsession.SummaryRequest{}, false, withEvent, ""},
		{"no event in the range", other, nil, false, plain, ""},
		{"the newer kind matches", hashOf(withEvent), nil, false, withEvent, "match"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			s := agentsession.New(agentsession.Header{ID: "event-fold"})
			add := func(e agentsession.Entry) string {
				t.Helper()
				id, err := s.Append(e)
				if err != nil {
					t.Fatal(err)
				}
				return id
			}
			add(agentsession.NewItemEntry(tt.sent[0]))
			kept := add(agentsession.NewItemEntry(openresponses.UserText("kept")))
			if tt.failed {
				data, err := json.Marshal(session.FailedFold{Error: "compact: summary: a fake failure", Attempts: 1, FoldCall: session.FoldCall{RequestHash: tt.recorded}})
				if err != nil {
					t.Fatal(err)
				}
				add(&agentsession.CustomEntry{NS: session.FailedFoldNS, Data: data})
			} else {
				comp, err := s.Compact(kept, openresponses.UserText("summary"))
				if err != nil {
					t.Fatal(err)
				}
				comp.Request = tt.request
				comp.Unknown = map[string]json.RawMessage{session.FoldMember: json.RawMessage(`{"request_hash":"` + tt.recorded + `"}`)}
				add(comp)
			}
			model, err := replay.NewModel(s, replay.Strict())
			if err != nil {
				t.Fatal(err)
			}
			_, err = model.Create(ctx, request(tt.sent))
			if tt.want == "match" {
				if err != nil {
					t.Fatal(err)
				}
				return
			}
			if !errors.Is(err, replay.ErrDiverged) {
				t.Fatalf("err = %v, want a divergence", err)
			}
			if named := strings.Contains(err.Error(), "event"); named != (tt.want != "") || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("the divergence says %q, want it to say %q", err, tt.want)
			}
		})
	}
}

// A fold recorded in format 0.28 holds the request of its summary, which the
// path rebuilds, and replays strictly from its file.
func TestAFoldOfFormat28Replays(t *testing.T) {
	prompts := []string{"one", "two"}
	live := summarizer{summary: shortSummary}
	recorded, _, err := rerunWith(t, fixtureConfig(live), localFold(live), prompts...)
	if err != nil {
		t.Fatal(err)
	}
	var file bytes.Buffer
	if err := agentsession.Write(&file, recorded); err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(file.Bytes(), []byte(`"format":"agentsession/0.28"`)) {
		t.Fatal("the recording is not of format 0.28")
	}
	s, err := agentsession.Read(&file)
	if err != nil {
		t.Fatal(err)
	}
	folds := 0
	for _, e := range s.Path(s.Leaf()) {
		if c, ok := e.(*agentsession.CompactionEntry); ok {
			folds++
			if c.Request == nil || s.Verify(c.ID) != nil {
				t.Errorf("the fold's request %+v does not verify: %v", c.Request, s.Verify(c.ID))
			}
		}
	}
	if folds == 0 {
		t.Fatal("the recording holds no fold")
	}
	model, err := replay.NewModel(s, replay.Strict())
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := rerunWith(t, fixtureConfig(model), localFold(model), prompts...); err != nil {
		t.Error(err)
	}
	if model.Served() != model.Steps() {
		t.Errorf("served %d of %d steps", model.Served(), model.Steps())
	}
}

// A redaction leaves no hash of the original's in the fold member, and gives
// the compaction's record of its summary's request the hash the redacted
// session rebuilds (agentredact, format 0.28): a strict replay checks the
// fold against that. A request that does not hash to it diverges, and with
// neither hash the fold is unverifiable, not diverged.
func TestAFoldIsCheckedAgainstItsRecordedRequest(t *testing.T) {
	prompts := []string{"one", "two"}
	live := summarizer{summary: shortSummary}
	for _, tt := range []struct {
		name string
		hash string // what the fold member holds in its hash's place
		bare bool   // no request of the summary is recorded
		opts []compact.Option
		want error
	}{
		{"redacted", "[REDACTED hash#1]", false, nil, nil},
		{"no hash", "", false, nil, nil},
		{"redacted, another prompt", "[REDACTED hash#1]", false, []compact.Option{compact.WithSummaryPrompt("Write a haiku.")}, replay.ErrDiverged},
		{"redacted, no request", "[REDACTED hash#1]", true, nil, replay.ErrUnverifiable},
	} {
		t.Run(tt.name, func(t *testing.T) {
			s, _, err := rerunWith(t, fixtureConfig(live), localFold(live), prompts...)
			if err != nil {
				t.Fatal(err)
			}
			setFoldHashes(t, s, tt.hash)
			for _, e := range s.Entries() {
				if c, ok := e.(*agentsession.CompactionEntry); ok && tt.bare {
					c.Request = nil
				}
			}
			model, err := replay.NewModel(s, replay.Strict())
			if err != nil {
				t.Fatal(err)
			}
			_, _, err = rerunWith(t, fixtureConfig(model), localFold(model, tt.opts...), prompts...)
			if !errors.Is(err, tt.want) || tt.want == nil && err != nil {
				t.Errorf("err = %v, want %v", err, tt.want)
			}
			if tt.want == nil && model.Served() != model.Steps() {
				t.Errorf("served %d of %d steps", model.Served(), model.Steps())
			}
		})
	}
}
