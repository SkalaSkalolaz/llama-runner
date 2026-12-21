package slack

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

func TestParseCommand(t *testing.T) {
	cases := []struct {
		name     string
		in       string
		wantName string
		wantArgs string
	}{
		{"full slash", "/llama status", "status", ""},
		{"slash with args", "/llama retry 3", "retry", "3"},
		{"no slash", "status", "status", ""},
		{"no slash with args", "ask hello world", "ask", "hello world"},
		{"empty", "", "", ""},
		{"slash only", "/llama", "", ""},
		{"uppercase name", "/llama STATUS", "status", ""},
		{"extra spaces", "/llama   skip   5  ", "skip", "5"},
		{"different slash path", "/llama-runner pause", "pause", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := ParseCommand(c.in)
			if got.Name != c.wantName {
				t.Errorf("ParseCommand(%q).Name = %q, want %q", c.in, got.Name, c.wantName)
			}
			if got.Args != c.wantArgs {
				t.Errorf("ParseCommand(%q).Args = %q, want %q", c.in, got.Args, c.wantArgs)
			}
		})
	}
}

func TestDispatcherAutoRouting(t *testing.T) {
	adapter := &mockAdapter{statusVal: Status{Task: "t", Running: true, StepTotal: 2}}
	notify := &mockNotifier{}
	d := NewDispatcher(adapter, ModeAuto, notify, nil)
	ctx := context.Background()

	cases := []struct {
		cmd      string
		wantCall string
	}{
		{"/llama pause", "pause"},
		{"/llama resume", "resume"},
		{"/llama abort", "abort"},
		{"/llama retry 3", "retry:3"},
		{"/llama skip 4", "skip:4"},
	}
	for _, c := range cases {
		notify.messages = nil
		adapter.calls = nil
		if err := d.Handle(ctx, "U1", c.cmd); err != nil {
			t.Fatalf("Handle(%q) returned %v", c.cmd, err)
		}
		if len(adapter.callList()) == 0 || adapter.callList()[0] != c.wantCall {
			t.Errorf("Handle(%q) calls = %v, want first %q", c.cmd, adapter.callList(), c.wantCall)
		}
		if notify.count() == 0 {
			t.Errorf("Handle(%q) posted no reply", c.cmd)
		}
	}
}

func TestDispatcherAutoStatus(t *testing.T) {
	adapter := &mockAdapter{statusVal: Status{Task: "mytask", Running: true, StepDone: 1, StepTotal: 3}}
	notify := &mockNotifier{}
	d := NewDispatcher(adapter, ModeAuto, notify, nil)

	if err := d.Handle(context.Background(), "U1", "/llama status"); err != nil {
		t.Fatalf("status returned %v", err)
	}
	if !strings.Contains(notify.last(), "mytask") {
		t.Errorf("status reply must mention the task, got %q", notify.last())
	}
}

func TestDispatcherMissingArg(t *testing.T) {
	adapter := &mockAdapter{}
	notify := &mockNotifier{}
	d := NewDispatcher(adapter, ModeAuto, notify, nil)

	// retry with no argument must not call the adapter and must post help.
	if err := d.Handle(context.Background(), "U1", "/llama retry"); err != nil {
		t.Fatalf("retry returned %v", err)
	}
	if len(adapter.callList()) != 0 {
		t.Errorf("retry with no arg must not call the adapter, calls = %v", adapter.callList())
	}
	if notify.count() == 0 {
		t.Error("retry with no arg must post a reply")
	}
}

func TestDispatcherUnknownCommand(t *testing.T) {
	adapter := &mockAdapter{}
	notify := &mockNotifier{}
	d := NewDispatcher(adapter, ModeAuto, notify, nil)

	if err := d.Handle(context.Background(), "U1", "/llama frobnicate"); err != nil {
		t.Fatalf("unknown returned %v", err)
	}
	if len(adapter.callList()) != 0 {
		t.Errorf("unknown command must not call the adapter, calls = %v", adapter.callList())
	}
	if !strings.Contains(notify.last(), "frobnicate") {
		t.Errorf("unknown reply must mention the command, got %q", notify.last())
	}
}

func TestDispatcherEmptyCommandShowsHelp(t *testing.T) {
	adapter := &mockAdapter{}
	notify := &mockNotifier{}
	d := NewDispatcher(adapter, ModeAuto, notify, nil)

	if err := d.Handle(context.Background(), "U1", "/llama"); err != nil {
		t.Fatalf("empty returned %v", err)
	}
	if !strings.Contains(notify.last(), "status") {
		t.Errorf("empty command must show help, got %q", notify.last())
	}
}

func TestDispatcherChatRouting(t *testing.T) {
	adapter := &mockAdapter{askVal: "model reply", models: []string{"a", "b"}, current: "a"}
	notify := &mockNotifier{}
	d := NewDispatcher(adapter, ModeChat, notify, nil)
	ctx := context.Background()

	// ask
	if err := d.Handle(ctx, "U1", "/llama ask what is go"); err != nil {
		t.Fatalf("ask returned %v", err)
	}
	if adapter.callList()[0] != "ask:what is go" {
		t.Errorf("ask call = %q", adapter.callList()[0])
	}
	if notify.last() != "model reply" {
		t.Errorf("ask reply = %q, want the model answer", notify.last())
	}

	// model list
	adapter.calls = nil
	notify.messages = nil
	if err := d.Handle(ctx, "U1", "/llama model"); err != nil {
		t.Fatalf("model returned %v", err)
	}
	if !strings.Contains(notify.last(), "a") || !strings.Contains(notify.last(), "b") {
		t.Errorf("model list must mention all models, got %q", notify.last())
	}

	// model switch
	adapter.calls = nil
	if err := d.Handle(ctx, "U1", "/llama model qwen4-deep"); err != nil {
		t.Fatalf("model switch returned %v", err)
	}
	if adapter.callList()[0] != "switch:qwen4-deep" {
		t.Errorf("model switch call = %q", adapter.callList()[0])
	}

	// clear
	adapter.calls = nil
	notify.messages = nil
	if err := d.Handle(ctx, "U1", "/llama clear"); err != nil {
		t.Fatalf("clear returned %v", err)
	}
	if notify.count() == 0 {
		t.Error("clear must post a confirmation")
	}
}

func TestDispatcherAllowlist(t *testing.T) {
	adapter := &mockAdapter{}
	notify := &mockNotifier{}
	allowed := map[string]bool{"U1": true}
	d := NewDispatcher(adapter, ModeAuto, notify, allowed)

	// Allowed user: command goes through.
	if err := d.Handle(context.Background(), "U1", "/llama pause"); err != nil {
		t.Fatalf("allowed user returned %v", err)
	}
	if len(adapter.callList()) == 0 {
		t.Error("allowed user command must reach the adapter")
	}

	// Disallowed user: blocked, adapter untouched.
	adapter.calls = nil
	notify.messages = nil
	if err := d.Handle(context.Background(), "U9", "/llama pause"); err != nil {
		t.Fatalf("disallowed user returned %v", err)
	}
	if len(adapter.callList()) != 0 {
		t.Errorf("disallowed user must not reach the adapter, calls = %v", adapter.callList())
	}
	if !strings.Contains(notify.last(), "нет прав") && !strings.Contains(strings.ToLower(notify.last()), "not allowed") {
		t.Errorf("disallowed reply must be the unauthorized message, got %q", notify.last())
	}
}

func TestDispatcherEmptyAllowlistPermitsAll(t *testing.T) {
	adapter := &mockAdapter{}
	notify := &mockNotifier{}
	d := NewDispatcher(adapter, ModeAuto, notify, nil)

	if err := d.Handle(context.Background(), "Anyone", "/llama pause"); err != nil {
		t.Fatalf("returned %v", err)
	}
	if len(adapter.callList()) == 0 {
		t.Error("empty allowlist must permit everyone")
	}
}

func TestHandleAction(t *testing.T) {
	adapter := &mockAdapter{}
	notify := &mockNotifier{}
	d := NewDispatcher(adapter, ModeAuto, notify, nil)

	cases := []struct {
		value    string
		wantCall string
	}{
		{"retry:5", "retry:5"},
		{"skip:6", "skip:6"},
		{"abort", "abort"},
	}
	for _, c := range cases {
		adapter.calls = nil
		if err := d.HandleAction("U1", c.value); err != nil {
			t.Fatalf("HandleAction(%q) returned %v", c.value, err)
		}
		if len(adapter.callList()) == 0 || adapter.callList()[0] != c.wantCall {
			t.Errorf("HandleAction(%q) calls = %v, want %q", c.value, adapter.callList(), c.wantCall)
		}
	}
}

func TestHandleActionAllowlist(t *testing.T) {
	adapter := &mockAdapter{}
	notify := &mockNotifier{}
	d := NewDispatcher(adapter, ModeAuto, notify, map[string]bool{"U1": true})

	if err := d.HandleAction("U9", "abort"); err != nil {
		t.Fatalf("returned %v", err)
	}
	if len(adapter.callList()) != 0 {
		t.Errorf("disallowed action must not reach the adapter, calls = %v", adapter.callList())
	}
}

func TestHandleActionUnknown(t *testing.T) {
	adapter := &mockAdapter{}
	notify := &mockNotifier{}
	d := NewDispatcher(adapter, ModeAuto, notify, nil)

	if err := d.HandleAction("U1", "explode"); err != nil {
		t.Fatalf("returned %v", err)
	}
	if len(adapter.callList()) != 0 {
		t.Errorf("unknown action must not call the adapter, calls = %v", adapter.callList())
	}
	if notify.count() == 0 {
		t.Error("unknown action must post a reply")
	}
}

func TestDispatcherAdapterError(t *testing.T) {
	adapter := &mockAdapter{callErr: errBoom}
	notify := &mockNotifier{}
	d := NewDispatcher(adapter, ModeAuto, notify, nil)

	// An adapter error is reported to the user as a message, not a Go error.
	if err := d.Handle(context.Background(), "U1", "/llama pause"); err != nil {
		t.Fatalf("adapter error must not surface as a Go error, got %v", err)
	}
	if notify.count() == 0 {
		t.Error("adapter error must post a reply")
	}
}

func TestDispatcherAudit(t *testing.T) {
	adapter := &mockAdapter{}
	notify := &mockNotifier{}
	var audit bytes.Buffer
	d := NewDispatcher(adapter, ModeAuto, notify, nil)
	d.audit = &audit

	// A permitted command is logged with user, command and args.
	if err := d.Handle(context.Background(), "U42", "/llama retry 3"); err != nil {
		t.Fatalf("Handle returned %v", err)
	}
	line := audit.String()
	for _, want := range []string{"U42", "retry", "3"} {
		if !strings.Contains(line, want) {
			t.Errorf("audit line %q must contain %q", line, want)
		}
	}
	if !strings.Contains(line, "[slack]") {
		t.Errorf("audit line %q must carry the [slack] prefix", line)
	}

	// A rejected command is logged too (before the allowlist check), so even
	// unauthorized attempts leave a trace.
	audit.Reset()
	d2 := NewDispatcher(adapter, ModeAuto, notify, map[string]bool{"U1": true})
	d2.audit = &audit
	if err := d2.Handle(context.Background(), "U99", "/llama abort"); err != nil {
		t.Fatalf("Handle returned %v", err)
	}
	line = audit.String()
	if !strings.Contains(line, "U99") || !strings.Contains(line, "abort") {
		t.Errorf("rejected command must still be audited, got %q", line)
	}

	// No audit writer installed → no panic, no output anywhere.
	d3 := NewDispatcher(adapter, ModeAuto, notify, nil)
	if err := d3.Handle(context.Background(), "U1", "/llama status"); err != nil {
		t.Fatalf("Handle without audit writer returned %v", err)
	}
}
