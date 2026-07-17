package audit

import (
	"encoding/json"
	"fmt"
	"os"
	"sync"
	"time"
)

type EventType string

const (
	EventCommandExecution EventType = "command_execution"
	EventPermissionCheck  EventType = "permission_check"
	EventAgentStart       EventType = "agent_start"
	EventAgentStop        EventType = "agent_stop"
	EventToolCall         EventType = "tool_call"
	EventError            EventType = "error"
)

type Result string

const (
	ResultSuccess Result = "success"
	ResultFailure Result = "failure"
)

// AuditEvent represents the audit event format per contracts.md
type AuditEvent struct {
	EventType EventType              `json:"event_type"`
	Timestamp string                 `json:"timestamp"`
	AgentID   string                 `json:"agent_id"`
	Action    string                 `json:"action"`
	Result    Result                 `json:"result"`
	Details   map[string]interface{} `json:"details,omitempty"`
}

// AuditLogger provides audit logging capabilities
type AuditLogger struct {
	mu      sync.RWMutex
	entries []AuditEvent
	file    *os.File
}

// New creates a new AuditLogger
func New() *AuditLogger {
	return &AuditLogger{
		entries: make([]AuditEvent, 0),
	}
}

// NewWithFile creates an AuditLogger with file persistence
func NewWithFile(path string) (*AuditLogger, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return nil, fmt.Errorf("failed to open audit log file: %w", err)
	}

	return &AuditLogger{
		entries: make([]AuditEvent, 0),
		file:    f,
	}, nil
}

// Log records an audit event
func (a *AuditLogger) Log(event AuditEvent) error {
	a.mu.Lock()
	defer a.mu.Unlock()

	event.Timestamp = time.Now().UTC().Format(time.RFC3339)
	a.entries = append(a.entries, event)

	if a.file != nil {
		data, err := json.Marshal(event)
		if err != nil {
			return fmt.Errorf("failed to marshal audit event: %w", err)
		}
		if _, err := a.file.Write(append(data, '\n')); err != nil {
			return fmt.Errorf("failed to write audit event: %w", err)
		}
	}

	return nil
}

// LogCommand creates an audit event for command execution
func (a *AuditLogger) LogCommand(agentID, command string, success bool, output string) error {
	result := ResultSuccess
	if !success {
		result = ResultFailure
	}

	return a.Log(AuditEvent{
		EventType: EventCommandExecution,
		AgentID:   agentID,
		Action:    command,
		Result:    result,
		Details: map[string]interface{}{
			"output": output,
		},
	})
}

// LogPermission creates an audit event for permission checks
func (a *AuditLogger) LogPermission(agentID, action, decision string) error {
	return a.Log(AuditEvent{
		EventType: EventPermissionCheck,
		AgentID:   agentID,
		Action:    action,
		Result:    ResultSuccess,
		Details: map[string]interface{}{
			"decision": decision,
		},
	})
}

// LogError creates an audit event for errors
func (a *AuditLogger) LogError(agentID, action string, err error) error {
	return a.Log(AuditEvent{
		EventType: EventError,
		AgentID:   agentID,
		Action:    action,
		Result:    ResultFailure,
		Details: map[string]interface{}{
			"error": err.Error(),
		},
	})
}

// Entries returns all audit entries
func (a *AuditLogger) Entries() []AuditEvent {
	a.mu.RLock()
	defer a.mu.RUnlock()

	result := make([]AuditEvent, len(a.entries))
	copy(result, a.entries)
	return result
}

// Filter returns audit entries matching the given criteria
func (a *AuditLogger) Filter(agentID string, eventType EventType, result Result) []AuditEvent {
	a.mu.RLock()
	defer a.mu.RUnlock()

	filtered := make([]AuditEvent, 0)
	for _, e := range a.entries {
		if agentID != "" && e.AgentID != agentID {
			continue
		}
		if eventType != "" && e.EventType != eventType {
			continue
		}
		if result != "" && e.Result != result {
			continue
		}
		filtered = append(filtered, e)
	}
	return filtered
}

// ExportJSON exports all entries as JSON
func (a *AuditLogger) ExportJSON() ([]byte, error) {
	a.mu.RLock()
	defer a.mu.RUnlock()

	return json.MarshalIndent(a.entries, "", "  ")
}

// Close closes the audit log file if open
func (a *AuditLogger) Close() error {
	a.mu.Lock()
	defer a.mu.Unlock()

	if a.file != nil {
		return a.file.Close()
	}
	return nil
}

// Count returns the number of audit entries
func (a *AuditLogger) Count() int {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return len(a.entries)
}
