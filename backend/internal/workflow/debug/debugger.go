// Package debug provides workflow debugging functionality
package debug

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Debugger provides workflow debugging capabilities
type Debugger struct {
	breakpoints    map[string]*Breakpoint
	watches        map[string]*Watch
	executionState *ExecutionState
	mu             sync.RWMutex
	eventCh        chan *DebugEvent
	listeners      []DebugEventListener
}

// Breakpoint represents a breakpoint in the workflow
type Breakpoint struct {
	ID          string                 `json:"id"`
	NodeID      string                 `json:"node_id"`
	WorkflowID  string                 `json:"workflow_id"`
	Condition   string                 `json:"condition,omitempty"` // Optional condition expression
	HitCount    int                    `json:"hit_count"`
	HitLimit    int                    `json:"hit_limit,omitempty"` // 0 = unlimited
	Enabled     bool                   `json:"enabled"`
	CreatedAt   time.Time              `json:"created_at"`
	LastHitAt   *time.Time             `json:"last_hit_at,omitempty"`
}

// Watch represents a variable watch
type Watch struct {
	ID         string `json:"id"`
	Expression string `json:"expression"` // Variable path or expression to watch
	NodeID     string `json:"node_id,omitempty"` // Optional: watch specific to a node
	CreatedAt  time.Time `json:"created_at"`
}

// ExecutionState tracks the current execution state
type ExecutionState struct {
	ExecutionID   string                 `json:"execution_id"`
	WorkflowID    string                 `json:"workflow_id"`
	CurrentNodeID string                 `json:"current_node_id"`
	Status        ExecutionStatus        `json:"status"`
	Variables     map[string]interface{} `json:"variables"`
	CallStack     []StackFrame           `json:"call_stack"`
	StartedAt     time.Time              `json:"started_at"`
	LastStepAt    *time.Time             `json:"last_step_at,omitempty"`
}

// StackFrame represents a call stack frame
type StackFrame struct {
	NodeID     string `json:"node_id"`
	NodeType   string `json:"node_type"`
	NodeName   string `json:"node_name"`
	InputVars  map[string]interface{} `json:"input_vars"`
	OutputVars map[string]interface{} `json:"output_vars,omitempty"`
	Timestamp  time.Time              `json:"timestamp"`
}

// ExecutionStatus represents execution status
type ExecutionStatus string

const (
	ExecutionStatusRunning    ExecutionStatus = "running"
	ExecutionStatusPaused     ExecutionStatus = "paused"
	ExecutionStatusStepping   ExecutionStatus = "stepping"
	ExecutionStatusCompleted  ExecutionStatus = "completed"
	ExecutionStatusFailed     ExecutionStatus = "failed"
	ExecutionStatusCancelled  ExecutionStatus = "cancelled"
)

// DebugEvent represents a debugging event
type DebugEvent struct {
	Type      DebugEventType         `json:"type"`
	Timestamp time.Time              `json:"timestamp"`
	ExecutionID string               `json:"execution_id"`
	NodeID    string                 `json:"node_id,omitempty"`
	Data      map[string]interface{} `json:"data,omitempty"`
	Message   string                 `json:"message,omitempty"`
}

// DebugEventType represents debug event types
type DebugEventType string

const (
	DebugEventBreakpointHit DebugEventType = "breakpoint_hit"
	DebugEventStep          DebugEventType = "step"
	DebugEventContinue      DebugEventType = "continue"
	DebugEventPause         DebugEventType = "pause"
	DebugEventComplete      DebugEventType = "complete"
	DebugEventError         DebugEventType = "error"
	DebugEventVariableChange DebugEventType = "variable_change"
)

// DebugEventListener is called when a debug event occurs
type DebugEventListener func(event *DebugEvent)

// NewDebugger creates a new debugger
func NewDebugger() *Debugger {
	return &Debugger{
		breakpoints: make(map[string]*Breakpoint),
		watches:     make(map[string]*Watch),
		eventCh:     make(chan *DebugEvent, 100),
		listeners:   make([]DebugEventListener, 0),
	}
}

// AddBreakpoint adds a breakpoint
func (d *Debugger) AddBreakpoint(bp *Breakpoint) error {
	if bp.NodeID == "" {
		return fmt.Errorf("node ID is required")
	}

	d.mu.Lock()
	defer d.mu.Unlock()

	if bp.ID == "" {
		bp.ID = fmt.Sprintf("bp_%d", time.Now().UnixNano())
	}
	if bp.HitLimit == 0 {
		bp.HitLimit = 0 // Unlimited
	}
	bp.Enabled = true
	bp.CreatedAt = time.Now()

	d.breakpoints[bp.ID] = bp
	return nil
}

// RemoveBreakpoint removes a breakpoint
func (d *Debugger) RemoveBreakpoint(id string) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	if _, exists := d.breakpoints[id]; !exists {
		return fmt.Errorf("breakpoint not found: %s", id)
	}

	delete(d.breakpoints, id)
	return nil
}

// EnableBreakpoint enables a breakpoint
func (d *Debugger) EnableBreakpoint(id string) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	bp, exists := d.breakpoints[id]
	if !exists {
		return fmt.Errorf("breakpoint not found: %s", id)
	}

	bp.Enabled = true
	return nil
}

// DisableBreakpoint disables a breakpoint
func (d *Debugger) DisableBreakpoint(id string) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	bp, exists := d.breakpoints[id]
	if !exists {
		return fmt.Errorf("breakpoint not found: %s", id)
	}

	bp.Enabled = false
	return nil
}

// GetBreakpoint gets a breakpoint by ID
func (d *Debugger) GetBreakpoint(id string) (*Breakpoint, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	bp, exists := d.breakpoints[id]
	if !exists {
		return nil, fmt.Errorf("breakpoint not found: %s", id)
	}

	return bp, nil
}

// ListBreakpoints lists all breakpoints
func (d *Debugger) ListBreakpoints() []*Breakpoint {
	d.mu.RLock()
	defer d.mu.RUnlock()

	bps := make([]*Breakpoint, 0, len(d.breakpoints))
	for _, bp := range d.breakpoints {
		bps = append(bps, bp)
	}
	return bps
}

// AddWatch adds a variable watch
func (d *Debugger) AddWatch(watch *Watch) error {
	if watch.Expression == "" {
		return fmt.Errorf("expression is required")
	}

	d.mu.Lock()
	defer d.mu.Unlock()

	if watch.ID == "" {
		watch.ID = fmt.Sprintf("watch_%d", time.Now().UnixNano())
	}
	watch.CreatedAt = time.Now()

	d.watches[watch.ID] = watch
	return nil
}

// RemoveWatch removes a watch
func (d *Debugger) RemoveWatch(id string) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	if _, exists := d.watches[id]; !exists {
		return fmt.Errorf("watch not found: %s", id)
	}

	delete(d.watches, id)
	return nil
}

// ListWatches lists all watches
func (d *Debugger) ListWatches() []*Watch {
	d.mu.RLock()
	defer d.mu.RUnlock()

	watches := make([]*Watch, 0, len(d.watches))
	for _, w := range d.watches {
		watches = append(watches, w)
	}
	return watches
}

// StartExecution starts debugging an execution
func (d *Debugger) StartExecution(executionID, workflowID string) {
	d.mu.Lock()
	defer d.mu.Unlock()

	d.executionState = &ExecutionState{
		ExecutionID:   executionID,
		WorkflowID:    workflowID,
		Status:        ExecutionStatusRunning,
		Variables:     make(map[string]interface{}),
		CallStack:     make([]StackFrame, 0),
		StartedAt:     time.Now(),
	}

	d.emitEvent(&DebugEvent{
		Type:        DebugEventContinue,
		Timestamp:   time.Now(),
		ExecutionID: executionID,
		Message:     "Execution started",
	})
}

// StepInto steps into the next node
func (d *Debugger) StepInto() error {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.executionState == nil {
		return fmt.Errorf("no active execution")
	}

	d.executionState.Status = ExecutionStatusStepping
	d.emitEvent(&DebugEvent{
		Type:        DebugEventStep,
		Timestamp:   time.Now(),
		ExecutionID: d.executionState.ExecutionID,
		Message:     "Step into",
	})

	return nil
}

// StepOver steps over the current node
func (d *Debugger) StepOver() error {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.executionState == nil {
		return fmt.Errorf("no active execution")
	}

	d.executionState.Status = ExecutionStatusStepping
	d.emitEvent(&DebugEvent{
		Type:        DebugEventStep,
		Timestamp:   time.Now(),
		ExecutionID: d.executionState.ExecutionID,
		Message:     "Step over",
	})

	return nil
}

// Continue continues execution until next breakpoint
func (d *Debugger) Continue() error {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.executionState == nil {
		return fmt.Errorf("no active execution")
	}

	d.executionState.Status = ExecutionStatusRunning
	d.emitEvent(&DebugEvent{
		Type:        DebugEventContinue,
		Timestamp:   time.Now(),
		ExecutionID: d.executionState.ExecutionID,
		Message:     "Continuing execution",
	})

	return nil
}

// Pause pauses execution
func (d *Debugger) Pause() error {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.executionState == nil {
		return fmt.Errorf("no active execution")
	}

	d.executionState.Status = ExecutionStatusPaused
	d.emitEvent(&DebugEvent{
		Type:        DebugEventPause,
		Timestamp:   time.Now(),
		ExecutionID: d.executionState.ExecutionID,
		Message:     "Execution paused",
	})

	return nil
}

// Stop stops debugging
func (d *Debugger) Stop() error {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.executionState == nil {
		return nil
	}

	d.executionState.Status = ExecutionStatusCancelled
	d.emitEvent(&DebugEvent{
		Type:        DebugEventComplete,
		Timestamp:   time.Now(),
		ExecutionID: d.executionState.ExecutionID,
		Message:     "Execution stopped",
	})

	d.executionState = nil
	return nil
}

// CheckBreakpoint checks if a breakpoint should trigger
func (d *Debugger) CheckBreakpoint(nodeID string, variables map[string]interface{}) (bool, *Breakpoint) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	for _, bp := range d.breakpoints {
		if !bp.Enabled {
			continue
		}
		if bp.NodeID != nodeID {
			continue
		}

		// Check hit limit
		if bp.HitLimit > 0 && bp.HitCount >= bp.HitLimit {
			continue
		}

		// Check condition expression if set
		if bp.Condition != "" {
			if !evaluateBreakpointCondition(bp.Condition, variables) {
				continue
			}
		}

		return true, bp
	}

	return false, nil
}

// HitBreakpoint marks a breakpoint as hit
func (d *Debugger) HitBreakpoint(bp *Breakpoint) {
	d.mu.Lock()
	defer d.mu.Unlock()

	bp.HitCount++
	bp.LastHitAt = &[]time.Time{time.Now()}[0]

	if d.executionState != nil {
		d.executionState.Status = ExecutionStatusPaused
		d.executionState.CurrentNodeID = bp.NodeID
	}

	d.emitEvent(&DebugEvent{
		Type:        DebugEventBreakpointHit,
		Timestamp:   time.Now(),
		ExecutionID: d.executionState.ExecutionID,
		NodeID:      bp.NodeID,
		Data: map[string]interface{}{
			"breakpoint_id": bp.ID,
			"hit_count":     bp.HitCount,
		},
		Message: fmt.Sprintf("Breakpoint hit at node %s", bp.NodeID),
	})
}

// UpdateVariables updates execution variables
func (d *Debugger) UpdateVariables(variables map[string]interface{}) {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.executionState == nil {
		return
	}

	// Check for changes in watched variables
	for _, watch := range d.watches {
		oldVal, oldExists := d.executionState.Variables[watch.Expression]
		newVal, newExists := variables[watch.Expression]

		if oldExists != newExists || oldVal != newVal {
			d.emitEvent(&DebugEvent{
				Type:        DebugEventVariableChange,
				Timestamp:   time.Now(),
				ExecutionID: d.executionState.ExecutionID,
				Data: map[string]interface{}{
					"watch_id":   watch.ID,
					"expression": watch.Expression,
					"old_value":  oldVal,
					"new_value":  newVal,
				},
			})
		}
	}

	d.executionState.Variables = variables
}

// PushStackFrame pushes a new frame onto the call stack
func (d *Debugger) PushStackFrame(frame *StackFrame) {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.executionState == nil {
		return
	}

	frame.Timestamp = time.Now()
	d.executionState.CallStack = append(d.executionState.CallStack, *frame)
	d.executionState.CurrentNodeID = frame.NodeID
	d.executionState.LastStepAt = &frame.Timestamp
}

// PopStackFrame pops the top frame from the call stack
func (d *Debugger) PopStackFrame() *StackFrame {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.executionState == nil || len(d.executionState.CallStack) == 0 {
		return nil
	}

	frame := d.executionState.CallStack[len(d.executionState.CallStack)-1]
	d.executionState.CallStack = d.executionState.CallStack[:len(d.executionState.CallStack)-1]

	if len(d.executionState.CallStack) > 0 {
		d.executionState.CurrentNodeID = d.executionState.CallStack[len(d.executionState.CallStack)-1].NodeID
	}

	return &frame
}

// GetExecutionState returns the current execution state
func (d *Debugger) GetExecutionState() *ExecutionState {
	d.mu.RLock()
	defer d.mu.RUnlock()

	if d.executionState == nil {
		return nil
	}

	// Return a copy
	state := *d.executionState
	return &state
}

// AddEventListener adds a debug event listener
func (d *Debugger) AddEventListener(listener DebugEventListener) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.listeners = append(d.listeners, listener)
}

// RemoveEventListener removes a debug event listener
func (d *Debugger) RemoveEventListener(listener DebugEventListener) {
	d.mu.Lock()
	defer d.mu.Unlock()

	for i, l := range d.listeners {
		if fmt.Sprintf("%p", l) == fmt.Sprintf("%p", listener) {
			d.listeners = append(d.listeners[:i], d.listeners[i+1:]...)
			break
		}
	}
}

// emitEvent emits a debug event to all listeners
func (d *Debugger) emitEvent(event *DebugEvent) {
	// Send to channel
	select {
	case d.eventCh <- event:
	default:
		// Channel full, drop event
	}

	// Call listeners
	for _, listener := range d.listeners {
		go listener(event)
	}
}

// GetEventChannel returns the event channel
func (d *Debugger) GetEventChannel() <-chan *DebugEvent {
	return d.eventCh
}

// EvaluateExpression evaluates a variable expression
func (d *Debugger) EvaluateExpression(expression string, variables map[string]interface{}) (interface{}, error) {
	expression = strings.TrimSpace(expression)
	if expression == "" {
		return expression, nil
	}

	// Simple variable access: {{variable.path}}
	if len(expression) > 4 && expression[:2] == "{{" && expression[len(expression)-2:] == "}}" {
		path := expression[2 : len(expression)-2]
		parts := strings.Split(path, ".")

		var val interface{} = variables
		for _, part := range parts {
			if val == nil {
				return nil, fmt.Errorf("cannot access %s on nil", part)
			}
			switch v := val.(type) {
			case map[string]interface{}:
				val = v[part]
			default:
				return nil, fmt.Errorf("cannot access property %s", part)
			}
		}
		return val, nil
	}

	// If expression contains comparison or logical operators, evaluate as a condition.
	lower := strings.ToLower(expression)
	if strings.Contains(lower, "==") || strings.Contains(lower, "!=") ||
		strings.Contains(lower, ">=") || strings.Contains(lower, "<=") ||
		strings.Contains(lower, ">") || strings.Contains(lower, "<") ||
		strings.Contains(lower, "&&") || strings.Contains(lower, "||") {
		return evaluateBreakpointCondition(expression, variables), nil
	}

	// Resolve embedded templates and return the resolved string.
	resolved := resolveConditionVars(expression, variables)
	if resolved != expression {
		return resolved, nil
	}

	return expression, nil
}

// evaluateBreakpointCondition evaluates a simple condition expression against variables.
func evaluateBreakpointCondition(condition string, variables map[string]interface{}) bool {
	condition = strings.TrimSpace(condition)
	if condition == "" {
		return true
	}

	// Resolve simple {{var}} references
	resolved := resolveConditionVars(condition, variables)
	resolved = strings.TrimSpace(strings.ToLower(resolved))

	// Boolean/numeric literals
	switch resolved {
	case "true", "1", "yes":
		return true
	case "false", "0", "no", "", "null", "undefined":
		return false
	}

	// Logical OR
	if strings.Contains(resolved, "||") {
		parts := strings.Split(resolved, "||")
		for _, p := range parts {
			if evaluateBreakpointCondition(strings.TrimSpace(p), variables) {
				return true
			}
		}
		return false
	}

	// Logical AND
	if strings.Contains(resolved, "&&") {
		parts := strings.Split(resolved, "&&")
		for _, p := range parts {
			if !evaluateBreakpointCondition(strings.TrimSpace(p), variables) {
				return false
			}
		}
		return true
	}

	// Comparison operators (check longer operators first)
	for _, op := range []string{"!=", "==", ">=", "<=", ">", "<"} {
		if strings.Contains(resolved, op) {
			parts := strings.SplitN(resolved, op, 2)
			if len(parts) == 2 {
				left := strings.TrimSpace(parts[0])
				right := strings.TrimSpace(parts[1])
				return compareConditionValues(left, right, op)
			}
		}
	}

	// Fallback: truthy check
	return resolved != "" && resolved != "false" && resolved != "0" && resolved != "null" && resolved != "undefined"
}

// resolveConditionVars replaces {{var}} references with variable values.
func resolveConditionVars(expr string, variables map[string]interface{}) string {
	for {
		start := strings.Index(expr, "{{")
		if start == -1 {
			break
		}
		end := strings.Index(expr[start:], "}}")
		if end == -1 {
			break
		}
		end += start
		path := strings.TrimSpace(expr[start+2 : end])
		parts := strings.Split(path, ".")
		var val interface{} = variables
		for _, part := range parts {
			if val == nil {
				val = nil
				break
			}
			switch v := val.(type) {
			case map[string]interface{}:
				val = v[part]
			default:
				val = nil
			}
		}
		expr = expr[:start] + fmt.Sprintf("%v", val) + expr[end+2:]
	}
	return expr
}

// compareConditionValues compares two values using the given operator.
func compareConditionValues(left, right, op string) bool {
	if lNum, lErr := strconv.ParseFloat(left, 64); lErr == nil {
		if rNum, rErr := strconv.ParseFloat(right, 64); rErr == nil {
			switch op {
			case "==":
				return lNum == rNum
			case "!=":
				return lNum != rNum
			case ">":
				return lNum > rNum
			case "<":
				return lNum < rNum
			case ">=":
				return lNum >= rNum
			case "<=":
				return lNum <= rNum
			}
		}
	}

	switch op {
	case "==":
		return left == right
	case "!=":
		return left != right
	case ">":
		return left > right
	case "<":
		return left < right
	case ">=":
		return left >= right
	case "<=":
		return left <= right
	}
	return false
}
