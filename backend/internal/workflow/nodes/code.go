// Package nodes provides workflow node executors
package nodes

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/dop251/goja"
	"gaas-platform/backend/internal/workflow/models"
)

// CodeNodeExecutor executes code nodes
type CodeNodeExecutor struct {
	base *models.BaseNodeExecutor
}

// NewCodeNodeExecutor creates a new code node executor
func NewCodeNodeExecutor() *CodeNodeExecutor {
	return &CodeNodeExecutor{
		base: &models.BaseNodeExecutor{},
	}
}

// GetType returns the node type
func (e *CodeNodeExecutor) GetType() models.NodeType {
	return models.NodeTypeCode
}

// Execute executes the code node
func (e *CodeNodeExecutor) Execute(ctx context.Context, execCtx *models.ExecutionContext, node *models.Node, config map[string]interface{}) *models.ExecutionResult {
	start := time.Now()

	// Get language
	language, _ := models.GetConfigString(config, "language", false)
	if language == "" {
		language = "javascript"
	}
	language = strings.ToLower(language)

	// Get code
	code, err := models.GetConfigString(config, "code", true)
	if err != nil {
		return models.NewExecutionFailure(node.ID, "CONFIG_ERROR", err.Error())
	}

	// Resolve variables in code
	if execCtx != nil {
		code = execCtx.ResolveTemplate(code)
	}

	// Get input variables
	inputVars, _ := models.GetConfigObject(config, "input_variables", false)
	if inputVars == nil {
		inputVars = make(map[string]interface{})
	}

	// Merge execution context variables into input variables
	if execCtx != nil {
		for k, v := range execCtx.Variables {
			if _, exists := inputVars[k]; !exists {
				inputVars[k] = v
			}
		}
	}

	// Execute based on language
	var output interface{}
	var execErr error

	switch language {
	case "javascript", "js":
		output, execErr = e.executeJavaScript(code, inputVars)
	case "python", "go", "shell", "bash":
		return models.NewExecutionFailure(node.ID, "NOT_IMPLEMENTED",
			fmt.Sprintf("code execution for %s requires an external runtime environment and is not supported in this version. Use javascript for in-process execution", language))
	default:
		return models.NewExecutionFailure(node.ID, "UNSUPPORTED_LANGUAGE",
			fmt.Sprintf("unsupported language: %s", language))
	}

	if execErr != nil {
		return models.NewExecutionFailure(node.ID, "EXECUTION_ERROR", execErr.Error())
	}

	result := models.NewExecutionResult(map[string]interface{}{
		"language":        language,
		"code":            code,
		"input_variables": inputVars,
		"output":          output,
		"result":          output,
	})
	result.WithDuration(time.Since(start))
	return result
}

// executeJavaScript executes JavaScript code using goja
func (e *CodeNodeExecutor) executeJavaScript(code string, inputVars map[string]interface{}) (interface{}, error) {
	vm := goja.New()

	// Inject input variables as global `inputs` object
	if err := vm.Set("inputs", inputVars); err != nil {
		return nil, fmt.Errorf("failed to set inputs: %w", err)
	}

	// Also inject each input variable as a global variable for convenience
	for k, v := range inputVars {
		if isValidJSIdentifier(k) {
			if err := vm.Set(k, v); err != nil {
				return nil, fmt.Errorf("failed to set variable %s: %w", k, err)
			}
		}
	}

	// Provide a console.log equivalent
	console := vm.NewObject()
	_ = console.Set("log", func(args ...interface{}) {
		// Console logs are swallowed in workflow execution
		// In future, we could capture these to execution logs
	})
	if err := vm.Set("console", console); err != nil {
		return nil, fmt.Errorf("failed to set console: %w", err)
	}

	// Wrap code to capture the last evaluated expression as `__result__`
	// If the code already has a return statement, we treat it as a function body
	wrappedCode := e.wrapJavaScript(code)

	// Run with timeout protection using a goroutine + channel
	type result struct {
		val interface{}
		err error
	}
	resultCh := make(chan result, 1)
	done := make(chan struct{})

	go func() {
		defer close(done)
		defer func() {
			if r := recover(); r != nil {
				resultCh <- result{nil, fmt.Errorf("javascript execution panic: %v", r)}
			}
		}()

		val, err := vm.RunString(wrappedCode)
		if err != nil {
			resultCh <- result{nil, fmt.Errorf("javascript execution error: %w", err)}
			return
		}

		// Try to get __result__ if it was set
		if resultObj := vm.Get("__result__"); resultObj != nil && !goja.IsUndefined(resultObj) && !goja.IsNull(resultObj) {
			resultCh <- result{resultObj.Export(), nil}
			return
		}

		// Otherwise return the last evaluated value
		if val != nil && !goja.IsUndefined(val) && !goja.IsNull(val) {
			resultCh <- result{val.Export(), nil}
			return
		}

		resultCh <- result{nil, nil}
	}()

	select {
	case res := <-resultCh:
		return res.val, res.err
	case <-time.After(5 * time.Second):
		vm.Interrupt("execution timeout")
		<-done // Wait for the goroutine to finish
		return nil, fmt.Errorf("javascript execution timeout (max 5 seconds)")
	}
}

// wrapJavaScript wraps user code to capture the result
func (e *CodeNodeExecutor) wrapJavaScript(code string) string {
	trimmed := strings.TrimSpace(code)

	// If the code already contains `return`, wrap it as a function
	if strings.Contains(trimmed, "return ") {
		return fmt.Sprintf(`(function() {
%s
})();`, trimmed)
	}

	// Otherwise, execute line by line and capture the last expression
	lines := strings.Split(trimmed, "\n")
	var builder strings.Builder
	builder.WriteString("var __result__;\n")

	for i, line := range lines {
		trimmedLine := strings.TrimSpace(line)
		if trimmedLine == "" {
			builder.WriteString(line + "\n")
			continue
		}
		// If this is the last non-empty line and it's an expression, capture it
		if i == len(lines)-1 && !strings.HasSuffix(trimmedLine, ";") && !strings.HasPrefix(trimmedLine, "var ") && !strings.HasPrefix(trimmedLine, "let ") && !strings.HasPrefix(trimmedLine, "const ") {
			builder.WriteString(fmt.Sprintf("__result__ = (%s);\n", trimmedLine))
		} else {
			builder.WriteString(line + "\n")
			// Also try to capture assignments
			if strings.HasPrefix(trimmedLine, "var ") || strings.HasPrefix(trimmedLine, "let ") || strings.HasPrefix(trimmedLine, "const ") {
				// Extract variable name for potential result capture
				// This is a simple heuristic
				parts := strings.Fields(trimmedLine)
				if len(parts) >= 2 {
					varName := strings.TrimSpace(parts[1])
					if idx := strings.Index(varName, "="); idx > 0 {
						varName = strings.TrimSpace(varName[:idx])
					}
					builder.WriteString(fmt.Sprintf("__result__ = %s;\n", varName))
				}
			}
		}
	}

	return builder.String()
}

// isValidJSIdentifier checks if a string is a valid JavaScript identifier
func isValidJSIdentifier(s string) bool {
	if len(s) == 0 {
		return false
	}
	// Must start with letter, underscore, or $
	first := s[0]
	if !((first >= 'a' && first <= 'z') || (first >= 'A' && first <= 'Z') || first == '_' || first == '$') {
		return false
	}
	// Rest can be letters, digits, underscore, or $
	for i := 1; i < len(s); i++ {
		c := s[i]
		if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_' || c == '$') {
			return false
		}
	}
	// Check against reserved words
	reserved := map[string]bool{
		"break": true, "case": true, "catch": true, "class": true, "const": true,
		"continue": true, "debugger": true, "default": true, "delete": true, "do": true,
		"else": true, "export": true, "extends": true, "finally": true, "for": true,
		"function": true, "if": true, "import": true, "in": true, "instanceof": true,
		"new": true, "return": true, "super": true, "switch": true, "this": true,
		"throw": true, "try": true, "typeof": true, "var": true, "void": true,
		"while": true, "with": true, "yield": true, "let": true, "static": true,
		"await": true, "enum": true, "implements": true, "interface": true,
		"package": true, "private": true, "protected": true, "public": true,
	}
	return !reserved[s]
}

// ValidateConfig validates the node configuration
func (e *CodeNodeExecutor) ValidateConfig(config map[string]interface{}) error {
	if _, err := models.GetConfigString(config, "code", true); err != nil {
		return err
	}

	language, _ := models.GetConfigString(config, "language", false)
	if language != "" {
		supportedLanguages := []string{"javascript", "python", "go", "shell", "bash"}
		found := false
		for _, l := range supportedLanguages {
			if strings.ToLower(language) == l {
				found = true
				break
			}
		}
		if !found {
			return fmt.Errorf("unsupported language: %s", language)
		}
	}

	return nil
}

// GetInputSchema returns the input schema
func (e *CodeNodeExecutor) GetInputSchema() *models.JSONSchema {
	return models.NewObjectSchema(
		"Code Input",
		"Input for code execution node",
		[]string{"code"},
		map[string]*models.JSONSchema{
			"language":        models.NewStringSchema("Language", "Programming language (javascript, python, go, shell)", false),
			"code":            models.NewStringSchema("Code", "Code to execute", true),
			"input_variables": models.NewObjectSchema("Input Variables", "Variables to pass to the code", []string{}, nil),
			"timeout":         models.NewNumberSchema("Timeout", "Execution timeout in seconds", nil, nil),
		},
	)
}

// GetOutputSchema returns the output schema
func (e *CodeNodeExecutor) GetOutputSchema() *models.JSONSchema {
	return models.NewObjectSchema(
		"Code Output",
		"Code execution result",
		[]string{},
		map[string]*models.JSONSchema{
			"language": models.NewStringSchema("Language", "Programming language used", false),
			"output":   models.NewStringSchema("Output", "Execution output", false),
			"error":    models.NewStringSchema("Error", "Error message if execution failed", false),
			"result":   models.NewObjectSchema("Result", "Execution result object", []string{}, nil),
		},
	)
}

// IsAsync returns whether this executor runs asynchronously
func (e *CodeNodeExecutor) IsAsync() bool {
	return true
}

// SupportsStreaming returns whether this executor supports streaming
func (e *CodeNodeExecutor) SupportsStreaming() bool {
	return false
}
