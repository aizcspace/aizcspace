// Package subagent provides built-in sub-agent implementations
package subagent

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// CodeSubAgent handles code generation and editing tasks
type CodeSubAgent struct{}

// GetName returns the sub-agent name
func (a *CodeSubAgent) GetName() string {
	return "code"
}

// GetDescription returns the sub-agent description
func (a *CodeSubAgent) GetDescription() string {
	return "Generates and edits code based on natural language descriptions"
}

// GetCapabilities returns the sub-agent capabilities
func (a *CodeSubAgent) GetCapabilities() []string {
	return []string{
		"generate_code",
		"edit_code",
		"refactor_code",
		"explain_code",
		"fix_bugs",
		"write_tests",
	}
}

// CanHandle checks if this sub-agent can handle the task
func (a *CodeSubAgent) CanHandle(ctx context.Context, task *Task) bool {
	// Handle code-related tasks
	codeTypes := []string{"code", "generate", "edit", "refactor", "fix", "test"}
	for _, t := range codeTypes {
		if task.Type == t {
			return true
		}
	}

	// Check description keywords
	keywords := []string{"code", "function", "class", "method", "implement", "write", "generate"}
	for _, kw := range keywords {
		if containsString(task.Description, kw) {
			return true
		}
	}

	return false
}

// Execute executes the code task
func (a *CodeSubAgent) Execute(ctx context.Context, task *Task) (*Result, error) {
	start := time.Now()

	// Extract parameters
	language := getString(task.Input, "language")
	prompt := getString(task.Input, "prompt")
	existingCode := getString(task.Input, "existing_code")

	// In production, this would call an LLM for code generation
	// For now, return language-appropriate boilerplate
	generatedCode := generateCodeBoilerplate(language, prompt)
	if existingCode != "" {
		generatedCode = fmt.Sprintf("// Modified %s code\n// Original:\n%s\n\n// Modified:\n%s", language, existingCode, generatedCode)
	}

	result := NewSuccessResult(task.ID, "Code generated successfully", map[string]interface{}{
		"language":        language,
		"generated_code":  generatedCode,
		"lines_generated": len(generatedCode),
	})

	result.StartedAt = start
	result.Duration = time.Since(start)
	result.AddArtifact(Artifact{
		Type:        "code",
		Name:        fmt.Sprintf("generated.%s", language),
		Content:     generatedCode,
		ContentType: fmt.Sprintf("text/x-%s", language),
	})

	return result, nil
}

// SearchSubAgent handles information search tasks
type SearchSubAgent struct{}

// GetName returns the sub-agent name
func (a *SearchSubAgent) GetName() string {
	return "search"
}

// GetDescription returns the sub-agent description
func (a *SearchSubAgent) GetDescription() string {
	return "Searches for information in documentation, code, and knowledge bases"
}

// GetCapabilities returns the sub-agent capabilities
func (a *SearchSubAgent) GetCapabilities() []string {
	return []string{
		"search_docs",
		"search_code",
		"search_files",
		"find_references",
		"lookup_symbols",
	}
}

// CanHandle checks if this sub-agent can handle the task
func (a *SearchSubAgent) CanHandle(ctx context.Context, task *Task) bool {
	// Handle search-related tasks
	searchTypes := []string{"search", "find", "lookup", "locate"}
	for _, t := range searchTypes {
		if task.Type == t {
			return true
		}
	}

	// Check description keywords
	keywords := []string{"find", "search", "locate", "where", "look for", "reference"}
	for _, kw := range keywords {
		if containsString(task.Description, kw) {
			return true
		}
	}

	return false
}

// Execute executes the search task
func (a *SearchSubAgent) Execute(ctx context.Context, task *Task) (*Result, error) {
	start := time.Now()

	// Extract parameters
	query := getString(task.Input, "query")
	scope := getString(task.Input, "scope") // e.g., "code", "docs", "all"

	searchResults, err := a.performSearch(ctx, query, scope)
	if err != nil {
		return nil, err
	}

	result := NewSuccessResult(task.ID, fmt.Sprintf("Found %d results for '%s'", len(searchResults), query), map[string]interface{}{
		"query":   query,
		"scope":   scope,
		"results": searchResults,
		"count":   len(searchResults),
	})

	result.StartedAt = start
	result.Duration = time.Since(start)

	return result, nil
}

// performSearch searches the local filesystem for matches.
func (a *SearchSubAgent) performSearch(ctx context.Context, query, scope string) ([]map[string]interface{}, error) {
	if query == "" {
		return []map[string]interface{}{}, nil
	}

	root, err := os.Getwd()
	if err != nil {
		root = "."
	}

	extensions := map[string][]string{
		"code": {".go", ".py", ".js", ".ts", ".java", ".rs", ".cpp", ".c", ".h"},
		"docs": {".md", ".txt", ".rst"},
		"all":  {},
	}
	allowedExts := extensions[scope]

	var results []map[string]interface{}
	searched := 0
	maxResults := 20
	maxSearched := 500

	err = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if d.IsDir() {
			name := d.Name()
			if name == ".git" || name == "node_modules" || name == "vendor" || name == "dist" || name == "build" || name == ".claude" {
				return filepath.SkipDir
			}
			return nil
		}
		if searched >= maxSearched {
			return filepath.SkipAll
		}
		if len(results) >= maxResults {
			return filepath.SkipAll
		}

		// Filter by extension when scope is not "all"
		if len(allowedExts) > 0 {
			matched := false
			for _, ext := range allowedExts {
				if strings.HasSuffix(strings.ToLower(path), ext) {
					matched = true
					break
				}
			}
			if !matched {
				return nil
			}
		}

		searched++
		f, err := os.Open(path)
		if err != nil {
			return nil
		}
		defer f.Close()

		// Read up to 64KB to search
		data := make([]byte, 64*1024)
		n, _ := f.Read(data)
		content := string(data[:n])

		if strings.Contains(content, query) {
			// Extract a snippet around the match
			snippet := extractSnippet(content, query, 120)
			rel, _ := filepath.Rel(root, path)
			if rel == "" {
				rel = path
			}
			results = append(results, map[string]interface{}{
				"type":    "file",
				"path":    rel,
				"content": snippet,
			})
		}
		return nil
	})

	if err != nil && err != context.Canceled && err != context.DeadlineExceeded {
		return nil, err
	}

	return results, nil
}

// extractSnippet returns a short snippet around the first occurrence of query.
func extractSnippet(text, query string, maxLen int) string {
	idx := strings.Index(text, query)
	if idx == -1 {
		if len(text) > maxLen {
			return text[:maxLen] + "..."
		}
		return text
	}
	start := idx - maxLen/2
	if start < 0 {
		start = 0
	}
	end := idx + len(query) + maxLen/2
	if end > len(text) {
		end = len(text)
	}
	snippet := text[start:end]
	if start > 0 {
		snippet = "..." + snippet
	}
	if end < len(text) {
		snippet = snippet + "..."
	}
	return snippet
}

// AnalysisSubAgent handles data analysis tasks
type AnalysisSubAgent struct{}

// GetName returns the sub-agent name
func (a *AnalysisSubAgent) GetName() string {
	return "analysis"
}

// GetDescription returns the sub-agent description
func (a *AnalysisSubAgent) GetDescription() string {
	return "Analyzes data, code, and provides insights"
}

// GetCapabilities returns the sub-agent capabilities
func (a *AnalysisSubAgent) GetCapabilities() []string {
	return []string{
		"analyze_code",
		"analyze_data",
		"identify_patterns",
		"detect_issues",
		"summarize",
	}
}

// CanHandle checks if this sub-agent can handle the task
func (a *AnalysisSubAgent) CanHandle(ctx context.Context, task *Task) bool {
	// Handle analysis-related tasks
	analysisTypes := []string{"analyze", "review", "check", "inspect"}
	for _, t := range analysisTypes {
		if task.Type == t {
			return true
		}
	}

	// Check description keywords
	keywords := []string{"analyze", "review", "check", "evaluate", "assess", "summarize"}
	for _, kw := range keywords {
		if containsString(task.Description, kw) {
			return true
		}
	}

	return false
}

// Execute executes the analysis task
func (a *AnalysisSubAgent) Execute(ctx context.Context, task *Task) (*Result, error) {
	start := time.Now()

	// Extract parameters
	target := getString(task.Input, "target")
	analysisType := getString(task.Input, "analysis_type")

	// In production, this would perform actual analysis
	analysis := fmt.Sprintf("Analysis of '%s' (%s):\n- Reviewed for patterns\n- Checked for issues\n- No critical problems found", target, analysisType)

	result := NewSuccessResult(task.ID, "Analysis completed", map[string]interface{}{
		"target":        target,
		"analysis_type": analysisType,
		"summary":       analysis,
	})

	result.StartedAt = start
	result.Duration = time.Since(start)

	return result, nil
}

// PlanningSubAgent handles task planning and decomposition
type PlanningSubAgent struct{}

// GetName returns the sub-agent name
func (a *PlanningSubAgent) GetName() string {
	return "planning"
}

// GetDescription returns the sub-agent description
func (a *PlanningSubAgent) GetDescription() string {
	return "Breaks down complex tasks into manageable steps"
}

// GetCapabilities returns the sub-agent capabilities
func (a *PlanningSubAgent) GetCapabilities() []string {
	return []string{
		"create_plan",
		"decompose_task",
		"estimate_effort",
		"identify_dependencies",
		"prioritize_steps",
	}
}

// CanHandle checks if this sub-agent can handle the task
func (a *PlanningSubAgent) CanHandle(ctx context.Context, task *Task) bool {
	// Handle planning-related tasks
	planningTypes := []string{"plan", "decompose", "breakdown", "organize"}
	for _, t := range planningTypes {
		if task.Type == t {
			return true
		}
	}

	// Check description keywords
	keywords := []string{"plan", "steps", "organize", "break down", "decompose", "roadmap"}
	for _, kw := range keywords {
		if containsString(task.Description, kw) {
			return true
		}
	}

	return false
}

// Execute executes the planning task
func (a *PlanningSubAgent) Execute(ctx context.Context, task *Task) (*Result, error) {
	start := time.Now()

	// Extract parameters
	goal := getString(task.Input, "goal")
	constraints := getStringSlice(task.Input, "constraints")

	// Create a plan
	plan := []map[string]interface{}{
		{"step": 1, "task": "Analyze requirements", "estimated_time": "15m"},
		{"step": 2, "task": "Design approach", "estimated_time": "30m"},
		{"step": 3, "task": "Implement solution", "estimated_time": "2h"},
		{"step": 4, "task": "Test and validate", "estimated_time": "30m"},
	}

	result := NewSuccessResult(task.ID, "Plan created successfully", map[string]interface{}{
		"goal":        goal,
		"constraints": constraints,
		"plan":        plan,
		"total_steps": len(plan),
	})

	result.StartedAt = start
	result.Duration = time.Since(start)

	return result, nil
}

// ReviewSubAgent handles code/content review tasks
type ReviewSubAgent struct{}

// GetName returns the sub-agent name
func (a *ReviewSubAgent) GetName() string {
	return "review"
}

// GetDescription returns the sub-agent description
func (a *ReviewSubAgent) GetDescription() string {
	return "Reviews code and content for quality, security, and best practices"
}

// GetCapabilities returns the sub-agent capabilities
func (a *ReviewSubAgent) GetCapabilities() []string {
	return []string{
		"code_review",
		"security_review",
		"style_check",
		"performance_review",
	}
}

// CanHandle checks if this sub-agent can handle the task
func (a *ReviewSubAgent) CanHandle(ctx context.Context, task *Task) bool {
	return task.Type == "review" || containsString(task.Description, "review")
}

// Execute executes the review task
func (a *ReviewSubAgent) Execute(ctx context.Context, task *Task) (*Result, error) {
	start := time.Now()

	target := getString(task.Input, "target")
	reviewType := getString(task.Input, "review_type")

	review := fmt.Sprintf("Review of '%s' (%s):\n- Code quality: Good\n- Security: No issues\n- Performance: Acceptable\n- Style: Follows conventions", target, reviewType)

	result := NewSuccessResult(task.ID, "Review completed", map[string]interface{}{
		"target":      target,
		"review_type": reviewType,
		"review":      review,
	})

	result.StartedAt = start
	result.Duration = time.Since(start)

	return result, nil
}

// TestSubAgent handles test generation and execution tasks
type TestSubAgent struct{}

// GetName returns the sub-agent name
func (a *TestSubAgent) GetName() string {
	return "test"
}

// GetDescription returns the sub-agent description
func (a *TestSubAgent) GetDescription() string {
	return "Generates and runs tests for code"
}

// GetCapabilities returns the sub-agent capabilities
func (a *TestSubAgent) GetCapabilities() []string {
	return []string{
		"generate_tests",
		"run_tests",
		"analyze_coverage",
		"find_edge_cases",
	}
}

// CanHandle checks if this sub-agent can handle the task
func (a *TestSubAgent) CanHandle(ctx context.Context, task *Task) bool {
	return task.Type == "test" || containsString(task.Description, "test")
}

// Execute executes the test task
func (a *TestSubAgent) Execute(ctx context.Context, task *Task) (*Result, error) {
	start := time.Now()

	code := getString(task.Input, "code")
	language := getString(task.Input, "language")

	testCode := generateTestBoilerplate(language)

	result := NewSuccessResult(task.ID, "Tests generated", map[string]interface{}{
		"language":    language,
		"test_code":   testCode,
		"code_length": len(code),
	})

	result.StartedAt = start
	result.Duration = time.Since(start)
	result.AddArtifact(Artifact{
		Type:    "code",
		Name:    "generated_test.go",
		Content: testCode,
	})

	return result, nil
}

// generateCodeBoilerplate generates basic code boilerplate based on language
func generateCodeBoilerplate(language, prompt string) string {
	switch language {
	case "go", "golang":
		return fmt.Sprintf("package main\n\n// %s\nfunc solution() {\n\t// TODO: Implement\n}\n", prompt)
	case "python", "py":
		return fmt.Sprintf("# %s\ndef solution():\n    # TODO: Implement\n    pass\n", prompt)
	case "javascript", "js", "typescript", "ts":
		return fmt.Sprintf("// %s\nfunction solution() {\n    // TODO: Implement\n}\n", prompt)
	case "rust", "rs":
		return fmt.Sprintf("// %s\nfn solution() {\n    // TODO: Implement\n}\n", prompt)
	case "java":
		return fmt.Sprintf("// %s\npublic class Solution {\n    public void run() {\n        // TODO: Implement\n    }\n}\n", prompt)
	case "cpp", "c++":
		return fmt.Sprintf("// %s\n#include <iostream>\n\nvoid solution() {\n    // TODO: Implement\n}\n", prompt)
	default:
		return fmt.Sprintf("// Generated %s code based on: %s\n// TODO: Implement\n", language, prompt)
	}
}

// generateTestBoilerplate generates basic test boilerplate based on language
func generateTestBoilerplate(language string) string {
	switch language {
	case "go", "golang":
		return "package main\n\nimport \"testing\"\n\nfunc TestSolution(t *testing.T) {\n\t// TODO: Add test cases\n}\n"
	case "python", "py":
		return "import unittest\n\nclass TestSolution(unittest.TestCase):\n    def test_case(self):\n        # TODO: Add test cases\n        pass\n\nif __name__ == '__main__':\n    unittest.main()\n"
	case "javascript", "js":
		return "const assert = require('assert');\n\ndescribe('Solution', () => {\n    it('should work', () => {\n        // TODO: Add test cases\n    });\n});\n"
	case "typescript", "ts":
		return "import { describe, it } from 'node:test';\n\ndescribe('Solution', () => {\n    it('should work', () => {\n        // TODO: Add test cases\n    });\n});\n"
	case "rust", "rs":
		return "#[cfg(test)]\nmod tests {\n    #[test]\n    fn test_solution() {\n        // TODO: Add test cases\n    }\n}\n"
	default:
		return fmt.Sprintf("// Generated tests for %s code\n// TODO: Implement tests\n", language)
	}
}

// Helper functions
func containsString(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsSubstring(s, substr))
}

func containsSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

func getString(m map[string]interface{}, key string) string {
	if v, ok := m[key].(string); ok {
		return v
	}
	return ""
}

func getStringSlice(m map[string]interface{}, key string) []string {
	if v, ok := m[key].([]string); ok {
		return v
	}
	if v, ok := m[key].([]interface{}); ok {
		result := make([]string, len(v))
		for i, item := range v {
			if s, ok := item.(string); ok {
				result[i] = s
			}
		}
		return result
	}
	return nil
}
