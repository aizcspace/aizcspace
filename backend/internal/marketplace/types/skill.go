// Package types provides marketplace type definitions for different resource types
package types

import (
	"encoding/json"
)

// SkillLanguage represents programming languages for skills
type SkillLanguage string

const (
	// SkillLanguagePython
	SkillLanguagePython SkillLanguage = "python"
	// SkillLanguageJavaScript
	SkillLanguageJavaScript SkillLanguage = "javascript"
	// SkillLanguageTypeScript
	SkillLanguageTypeScript SkillLanguage = "typescript"
	// SkillLanguageGo
	SkillLanguageGo SkillLanguage = "go"
	// SkillLanguageRust
	SkillLanguageRust SkillLanguage = "rust"
	// SkillLanguageJava
	SkillLanguageJava SkillLanguage = "java"
	// SkillLanguageCSharp
	SkillLanguageCSharp SkillLanguage = "csharp"
	// SkillLanguageCPlusPlus
	SkillLanguageCPlusPlus SkillLanguage = "cpp"
	// SkillLanguageRuby
	SkillLanguageRuby SkillLanguage = "ruby"
	// SkillLanguagePHP
	SkillLanguagePHP SkillLanguage = "php"
	// SkillLanguageSwift
	SkillLanguageSwift SkillLanguage = "swift"
	// SkillLanguageKotlin
	SkillLanguageKotlin SkillLanguage = "kotlin"
)

// SkillType represents skill types
type SkillType string

const (
	// SkillTypeFunction - Function/Method
	SkillTypeFunction SkillType = "function"
	// SkillTypeClass - Class/Module
	SkillTypeClass SkillType = "class"
	// SkillTypeScript - Standalone Script
	SkillTypeScript SkillType = "script"
	// SkillTypeLibrary - Library/Package
	SkillTypeLibrary SkillType = "library"
	// SkillTypeSnippet - Code Snippet
	SkillTypeSnippet SkillType = "snippet"
)

// SkillMetadata represents skill specific metadata
type SkillMetadata struct {
	Name         string            `json:"name"`
	Type         SkillType         `json:"type"`
	Language     SkillLanguage     `json:"language"`
	Version      string            `json:"version"`
	Description  string            `json:"description"`
	EntryPoint   string            `json:"entry_point"`
	Dependencies []Dependency      `json:"dependencies"`
	Parameters   []SkillParameter  `json:"parameters"`
	Returns      SkillReturn       `json:"returns"`
	Examples     []SkillExample    `json:"examples"`
	Tests        []SkillTest       `json:"tests,omitempty"`
	Documentation string           `json:"documentation,omitempty"`
	Repository   string            `json:"repository,omitempty"`
	License      string            `json:"license,omitempty"`
}

// Dependency represents a skill dependency
type Dependency struct {
	Name        string `json:"name"`
	Version     string `json:"version"`
	Description string `json:"description,omitempty"`
	Required    bool   `json:"required"`
}

// SkillParameter represents a skill parameter
type SkillParameter struct {
	Name        string      `json:"name"`
	Type        string      `json:"type"`
	Description string      `json:"description"`
	Required    bool        `json:"required"`
	Default     interface{} `json:"default,omitempty"`
}

// SkillReturn represents skill return type
type SkillReturn struct {
	Type        string `json:"type"`
	Description string `json:"description"`
}

// SkillExample represents a skill usage example
type SkillExample struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Input       map[string]interface{} `json:"input"`
	Output      interface{}            `json:"output"`
	Code        string                 `json:"code"`
}

// SkillTest represents a skill test case
type SkillTest struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Input       map[string]interface{} `json:"input"`
	Expected    interface{}            `json:"expected"`
	Setup       string                 `json:"setup,omitempty"`
	Teardown    string                 `json:"teardown,omitempty"`
}

// ToJSON converts SkillMetadata to JSON
func (m *SkillMetadata) ToJSON() json.RawMessage {
	data, _ := json.Marshal(m)
	return data
}

// SkillMetadataFromJSON parses JSON to SkillMetadata
func SkillMetadataFromJSON(data json.RawMessage) (*SkillMetadata, error) {
	var metadata SkillMetadata
	if err := json.Unmarshal(data, &metadata); err != nil {
		return nil, err
	}
	return &metadata, nil
}
