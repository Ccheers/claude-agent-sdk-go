package shared

// System message subtypes that report the state of the session itself, as
// opposed to a task's lifecycle (see task.go).
const (
	// SystemSubtypeCompactBoundary marks the point where the conversation was
	// compacted: the messages before it were replaced by a summary.
	SystemSubtypeCompactBoundary = "compact_boundary"
	// SystemSubtypeStatus reports what the session is busy with, such as
	// compacting, and how a compaction ended.
	SystemSubtypeStatus = "status"
	// SystemSubtypeBackgroundTasksChanged carries the full set of live
	// background tasks whenever that set changes.
	SystemSubtypeBackgroundTasksChanged = "background_tasks_changed"
	// SystemSubtypeAPIRetry reports an API request that failed and will be
	// retried after a delay.
	SystemSubtypeAPIRetry = "api_retry"
)

// CompactTrigger says what started a compaction.
type CompactTrigger string

// CompactTrigger values.
const (
	// CompactTriggerManual is a compaction the user asked for (/compact).
	CompactTriggerManual CompactTrigger = "manual"
	// CompactTriggerAuto is a compaction the CLI started because the context
	// window filled up.
	CompactTriggerAuto CompactTrigger = "auto"
)

// SessionStatus is what a status message says the session is busy with.
type SessionStatus string

// SessionStatus values.
const (
	// SessionStatusNone is the status of a message whose status is null:
	// the activity an earlier status message reported has ended.
	SessionStatusNone SessionStatus = ""
	// SessionStatusCompacting means the conversation is being compacted.
	SessionStatusCompacting SessionStatus = "compacting"
	// SessionStatusRequesting means a request to the API is in flight.
	SessionStatusRequesting SessionStatus = "requesting"
)

// CompactResult is how a compaction ended, reported by a status message.
type CompactResult string

// CompactResult values.
const (
	CompactResultSuccess CompactResult = "success"
	CompactResultFailed  CompactResult = "failed"
)

// CompactBoundaryMessage is the typed form of a compact_boundary system
// message. Its fields come from the message's compact_metadata object.
// The embedded SystemMessage keeps the subtype and the raw payload, and
// json.Marshal of a pointer writes that raw payload. The parser always returns
// *SystemMessage, so get this type with AsCompactBoundary, not a type switch.
type CompactBoundaryMessage struct {
	SystemMessage
	// Trigger says what started the compaction.
	Trigger CompactTrigger
	// PreTokens is the size of the context before the compaction.
	PreTokens int
	// PostTokens is the size of the context after it. Nil when not reported.
	PostTokens *int
	// DurationMs is how long the compaction took. Nil when not reported.
	DurationMs *int
	UUID       string
	SessionID  string
}

// StatusMessage is the typed form of a status system message. A compaction
// is reported as one message with Status compacting, then one with Status
// none and a CompactResult.
// The embedded SystemMessage keeps the subtype and the raw payload, and
// json.Marshal of a pointer writes that raw payload. The parser always returns
// *SystemMessage, so get this type with AsStatus, not a type switch.
type StatusMessage struct {
	SystemMessage
	// Status is what the session is busy with; SessionStatusNone when the
	// message's status is null.
	Status SessionStatus
	// PermissionMode is the session's permission mode, when the message
	// carries one (permissionMode).
	PermissionMode *string
	// CompactResult is how a compaction ended; empty on every other message.
	CompactResult CompactResult
	// CompactError says why a compaction failed.
	CompactError *string
	UUID         string
	SessionID    string
}

// BackgroundTask is one live background task of a
// BackgroundTasksChangedMessage.
type BackgroundTask struct {
	// TaskID is the ID StopTask takes.
	TaskID string
	// TaskType is the kind of task, such as local_bash or local_agent.
	TaskType    string
	Description string
	// Ambient marks a task that runs without the user having asked for it.
	Ambient bool
}

// BackgroundTasksChangedMessage is the typed form of a
// background_tasks_changed system message. Tasks is every live background
// task after the change: replace the set you hold with it instead of pairing
// task_started and task_notification messages. The CLI sends nothing at
// startup, so start from an empty set for each CLI process.
// The embedded SystemMessage keeps the subtype and the raw payload, and
// json.Marshal of a pointer writes that raw payload. The parser always returns
// *SystemMessage, so get this type with AsBackgroundTasksChanged, not a type
// switch.
type BackgroundTasksChangedMessage struct {
	SystemMessage
	// Tasks is never nil: an empty list means no background task is live.
	Tasks     []BackgroundTask
	UUID      string
	SessionID string
}

// APIRetryMessage is the typed form of an api_retry system message, sent when
// an API request failed with a retryable error and will be sent again. The
// turn's result arrives only after the last attempt, so a host that cannot
// recover from the error (for example ErrorStatus 401 or 403) can interrupt
// the turn on this message instead of waiting.
// The embedded SystemMessage keeps the subtype and the raw payload, and
// json.Marshal of a pointer writes that raw payload. The parser always returns
// *SystemMessage, so get this type with AsAPIRetry, not a type switch.
type APIRetryMessage struct {
	SystemMessage
	// Attempt is the number of the retry about to run, counted from 1.
	Attempt int
	// MaxRetries is how many retries the CLI makes before it gives up.
	MaxRetries int
	// RetryDelayMs is how long the CLI waits before the retry.
	RetryDelayMs int
	// ErrorStatus is the HTTP status of the failed request. Nil for an error
	// without an HTTP response, such as a timeout.
	ErrorStatus *int
	// Error is the kind of error. The CLI can send values beyond the
	// AssistantMessageError constants.
	Error     AssistantMessageError
	UUID      string
	SessionID string
}

// AsCompactBoundary returns the typed form of a compact_boundary message. ok
// is false only for any other subtype: every field is read leniently.
func (m *SystemMessage) AsCompactBoundary() (msg *CompactBoundaryMessage, ok bool) {
	if m == nil || m.Subtype != SystemSubtypeCompactBoundary {
		return nil, false
	}
	meta, _ := m.Data["compact_metadata"].(map[string]any)
	trigger, _ := meta["trigger"].(string)
	return &CompactBoundaryMessage{
		SystemMessage: *m,
		Trigger:       CompactTrigger(trigger),
		PreTokens:     intFrom(meta["pre_tokens"]),
		PostTokens:    optIntFrom(meta["post_tokens"]),
		DurationMs:    optIntFrom(meta["duration_ms"]),
		UUID:          stringFrom(m.Data["uuid"]),
		SessionID:     stringFrom(m.Data["session_id"]),
	}, true
}

// AsStatus returns the typed form of a status message. ok is false only for
// any other subtype: every field is read leniently.
func (m *SystemMessage) AsStatus() (msg *StatusMessage, ok bool) {
	if m == nil || m.Subtype != SystemSubtypeStatus {
		return nil, false
	}
	return &StatusMessage{
		SystemMessage:  *m,
		Status:         SessionStatus(stringFrom(m.Data["status"])),
		PermissionMode: optStringFrom(m.Data["permissionMode"]),
		CompactResult:  CompactResult(stringFrom(m.Data["compact_result"])),
		CompactError:   optStringFrom(m.Data["compact_error"]),
		UUID:           stringFrom(m.Data["uuid"]),
		SessionID:      stringFrom(m.Data["session_id"]),
	}, true
}

// AsBackgroundTasksChanged returns the typed form of a
// background_tasks_changed message. ok is false only for any other subtype:
// every field is read leniently, and an entry that is not an object is skipped.
func (m *SystemMessage) AsBackgroundTasksChanged() (msg *BackgroundTasksChangedMessage, ok bool) {
	if m == nil || m.Subtype != SystemSubtypeBackgroundTasksChanged {
		return nil, false
	}
	raw, _ := m.Data["tasks"].([]any)
	tasks := make([]BackgroundTask, 0, len(raw))
	for _, entry := range raw {
		task, ok := entry.(map[string]any)
		if !ok {
			continue
		}
		ambient, _ := task["ambient"].(bool)
		tasks = append(tasks, BackgroundTask{
			TaskID:      stringFrom(task["task_id"]),
			TaskType:    stringFrom(task["task_type"]),
			Description: stringFrom(task["description"]),
			Ambient:     ambient,
		})
	}
	return &BackgroundTasksChangedMessage{
		SystemMessage: *m,
		Tasks:         tasks,
		UUID:          stringFrom(m.Data["uuid"]),
		SessionID:     stringFrom(m.Data["session_id"]),
	}, true
}

// AsAPIRetry returns the typed form of an api_retry message. ok is false only
// for any other subtype: every field is read leniently.
func (m *SystemMessage) AsAPIRetry() (msg *APIRetryMessage, ok bool) {
	if m == nil || m.Subtype != SystemSubtypeAPIRetry {
		return nil, false
	}
	return &APIRetryMessage{
		SystemMessage: *m,
		Attempt:       intFrom(m.Data["attempt"]),
		MaxRetries:    intFrom(m.Data["max_retries"]),
		RetryDelayMs:  intFrom(m.Data["retry_delay_ms"]),
		ErrorStatus:   optIntFrom(m.Data["error_status"]),
		Error:         AssistantMessageError(stringFrom(m.Data["error"])),
		UUID:          stringFrom(m.Data["uuid"]),
		SessionID:     stringFrom(m.Data["session_id"]),
	}, true
}

// stringFrom returns v when it is a string, else "".
func stringFrom(v any) string {
	s, _ := v.(string)
	return s
}

// optStringFrom returns a pointer to v when it is a string, else nil.
func optStringFrom(v any) *string {
	if s, ok := v.(string); ok {
		return &s
	}
	return nil
}

// optIntFrom returns a pointer to v as an int when it is a JSON number, else nil.
func optIntFrom(v any) *int {
	if f, ok := v.(float64); ok {
		i := int(f)
		return &i
	}
	return nil
}
