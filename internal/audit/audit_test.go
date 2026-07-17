package audit

import (
	"strings"
	"testing"
)

func TestNew(t *testing.T) {
	logger := New()
	if logger == nil {
		t.Fatal("New() returned nil")
	}
	if logger.Count() != 0 {
		t.Errorf("expected 0 entries, got %d", logger.Count())
	}
}

func TestLogEvent(t *testing.T) {
	logger := New()

	event := AuditEvent{
		EventType: EventCommandExecution,
		AgentID:   "test-agent",
		Action:    "ls -la",
		Result:    ResultSuccess,
		Details: map[string]interface{}{
			"output": "test output",
		},
	}

	if err := logger.Log(event); err != nil {
		t.Fatalf("Log() error = %v", err)
	}

	if logger.Count() != 1 {
		t.Errorf("expected 1 entry, got %d", logger.Count())
	}
}

func TestLogCommand(t *testing.T) {
	tests := []struct {
		name    string
		success bool
	}{
		{"success case", true},
		{"failure case", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			logger := New()
			err := logger.LogCommand("agent-1", "echo test", tt.success, "output")
			if err != nil {
				t.Fatalf("LogCommand() error = %v", err)
			}

			entries := logger.Entries()
			if len(entries) != 1 {
				t.Fatalf("expected 1 entry, got %d", len(entries))
			}

			entry := entries[0]
			if entry.EventType != EventCommandExecution {
				t.Errorf("expected EventCommandExecution, got %s", entry.EventType)
			}
			if entry.AgentID != "agent-1" {
				t.Errorf("expected agent-1, got %s", entry.AgentID)
			}
			if entry.Action != "echo test" {
				t.Errorf("expected 'echo test', got %s", entry.Action)
			}
			if tt.success && entry.Result != ResultSuccess {
				t.Errorf("expected ResultSuccess, got %s", entry.Result)
			}
			if !tt.success && entry.Result != ResultFailure {
				t.Errorf("expected ResultFailure, got %s", entry.Result)
			}
			if entry.Timestamp == "" {
				t.Error("expected non-empty timestamp")
			}
		})
	}
}

func TestLogPermission(t *testing.T) {
	logger := New()
	err := logger.LogPermission("agent-1", "file_write", "allow")
	if err != nil {
		t.Fatalf("LogPermission() error = %v", err)
	}

	entries := logger.Entries()
	if len(entries) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(entries))
	}

	entry := entries[0]
	if entry.EventType != EventPermissionCheck {
		t.Errorf("expected EventPermissionCheck, got %s", entry.EventType)
	}
	if entry.Details["decision"] != "allow" {
		t.Errorf("expected decision 'allow', got %v", entry.Details["decision"])
	}
}

func TestLogError(t *testing.T) {
	logger := New()
	testErr := &testError{msg: "test error"}
	err := logger.LogError("agent-1", "command", testErr)
	if err != nil {
		t.Fatalf("LogError() error = %v", err)
	}

	entries := logger.Entries()
	if len(entries) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(entries))
	}

	entry := entries[0]
	if entry.EventType != EventError {
		t.Errorf("expected EventError, got %s", entry.EventType)
	}
	if entry.Result != ResultFailure {
		t.Errorf("expected ResultFailure, got %s", entry.Result)
	}
	if entry.Details["error"] != "test error" {
		t.Errorf("expected error 'test error', got %v", entry.Details["error"])
	}
}

type testError struct {
	msg string
}

func (e *testError) Error() string {
	return e.msg
}

func TestFilter(t *testing.T) {
	logger := New()

	// Add multiple events
	logger.Log(AuditEvent{EventType: EventCommandExecution, AgentID: "agent-1", Action: "cmd1", Result: ResultSuccess})
	logger.Log(AuditEvent{EventType: EventPermissionCheck, AgentID: "agent-1", Action: "cmd2", Result: ResultSuccess})
	logger.Log(AuditEvent{EventType: EventCommandExecution, AgentID: "agent-2", Action: "cmd3", Result: ResultFailure})
	logger.Log(AuditEvent{EventType: EventCommandExecution, AgentID: "agent-1", Action: "cmd4", Result: ResultFailure})

	tests := []struct {
		name      string
		agentID   string
		eventType EventType
		result    Result
		expected  int
	}{
		{"filter by agent-1", "agent-1", "", "", 3},
		{"filter by agent-2", "agent-2", "", "", 1},
		{"filter by EventCommandExecution", "", EventCommandExecution, "", 3},
		{"filter by ResultFailure", "", "", ResultFailure, 2},
		{"filter by agent-1 and EventCommandExecution", "agent-1", EventCommandExecution, "", 2},
		{"filter by agent-1 and ResultFailure", "agent-1", "", ResultFailure, 1},
		{"no filter", "", "", "", 4},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			filtered := logger.Filter(tt.agentID, tt.eventType, tt.result)
			if len(filtered) != tt.expected {
				t.Errorf("expected %d entries, got %d", tt.expected, len(filtered))
			}
		})
	}
}

func TestExportJSON(t *testing.T) {
	logger := New()
	logger.Log(AuditEvent{
		EventType: EventCommandExecution,
		AgentID:   "agent-1",
		Action:    "ls",
		Result:    ResultSuccess,
	})

	data, err := logger.ExportJSON()
	if err != nil {
		t.Fatalf("ExportJSON() error = %v", err)
	}

	json := string(data)
	if !strings.Contains(json, "event_type") {
		t.Error("expected JSON to contain 'event_type'")
	}
	if !strings.Contains(json, "agent_id") {
		t.Error("expected JSON to contain 'agent_id'")
	}
	if !strings.Contains(json, "agent-1") {
		t.Error("expected JSON to contain 'agent-1'")
	}
}

func TestClose(t *testing.T) {
	logger := New()
	if err := logger.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}
}

func TestTimestampFormat(t *testing.T) {
	logger := New()
	logger.Log(AuditEvent{
		EventType: EventCommandExecution,
		AgentID:   "agent-1",
		Action:    "test",
		Result:    ResultSuccess,
	})

	entries := logger.Entries()
	if len(entries) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(entries))
	}

	// Check ISO8601/RFC3339 format
	ts := entries[0].Timestamp
	if len(ts) != 20 || ts[4] != '-' || ts[10] != 'T' {
		t.Errorf("timestamp %s is not in RFC3339 format", ts)
	}
}
