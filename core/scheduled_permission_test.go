package core

import "testing"

func TestScheduledPermissionAmbiguous(t *testing.T) {
	e := newTestEngine()
	p := &stubPlatformEngine{n: "test"}
	base := "test:chat:user1"
	cron, timer := &recordingAgentSession{}, &recordingAgentSession{}
	add := func(key, id string, agent *recordingAgentSession) {
		e.interactiveStates[base+key] = &interactiveState{
			baseSessionKey: base,
			agentSession:   agent,
			platform:       p,
			replyCtx:       "ctx",
			pending: &pendingPermission{
				RequestID: id, CallbackID: id,
				ToolInput: map[string]any{"path": "/tmp/x"},
				Resolved:  make(chan struct{}),
			},
		}
	}
	add("#cron:sid1", "req-cron", cron)
	add("#timer:sid2", "req-timer", timer)

	msg := &Message{SessionKey: base, ReplyCtx: "ctx"}
	if !e.handlePendingPermission(p, msg, "allow", "") {
		t.Fatal("ambiguous decision was not handled")
	}
	if cron.calls != 0 || timer.calls != 0 {
		t.Fatalf("ambiguous decision resolved cron=%d timer=%d", cron.calls, timer.calls)
	}
	if got := p.getSent(); len(got) != 1 || got[0] != e.i18n.T(MsgBgMultiplePending) {
		t.Fatalf("expected ambiguity message, got %q", got)
	}

	msg.IsPermissionResponse = true
	if !e.handlePendingPermission(p, msg, "allow", "") {
		t.Fatal("ambiguous legacy callback was not handled")
	}
	if cron.calls != 0 || timer.calls != 0 {
		t.Fatal("ambiguous callback resolved a request")
	}
	if !e.handlePendingPermission(p, msg, "perm:req-timer:allow", "") {
		t.Fatal("scoped callback was not handled")
	}
	if cron.calls != 0 || timer.calls != 1 || timer.lastID != "req-timer" {
		t.Fatalf("scoped callback resolved wrong request: cron=%d timer=%d", cron.calls, timer.calls)
	}
	if !e.handlePendingPermission(p, msg, "allow", "") || cron.calls != 1 || cron.lastID != "req-cron" {
		t.Fatal("single remaining legacy callback did not resolve")
	}
}
