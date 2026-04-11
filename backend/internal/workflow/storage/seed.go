// Package storage provides seed data for workflow templates and initial data
package storage

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"
)

// SeedData contains all seed data for the workflow module
type SeedData struct {
	Templates []WorkflowTemplate
}

// GetBuiltinTemplates returns the built-in workflow templates
func GetBuiltinTemplates() []WorkflowTemplate {
	now := time.Now()

	templates := []WorkflowTemplate{
		// 1. AI Chat Workflow
		{
			Name:        "AI Chat Assistant",
			Description: "A simple workflow that takes user input and generates AI responses using LLM",
			Category:    string(WorkflowCategoryAI),
			Icon:        "message-square",
			IsBuiltin:   true,
			IsPublic:    true,
			Tags:        JSONBArray{{"name": "ai"}, {"name": "chat"}, {"name": "llm"}},
			Nodes: JSONBArray{
				{
					"id":       "start",
					"type":     "start",
					"name":     "Start",
					"position": map[string]float64{"x": 100, "y": 100},
					"outputs":  []map[string]interface{}{{"name": "default", "type": "string"}},
				},
				{
					"id":       "input",
					"type":     "input",
					"name":     "User Input",
					"position": map[string]float64{"x": 300, "y": 100},
					"config": map[string]interface{}{
						"prompt": "Enter your message:",
					},
					"inputs":  []map[string]interface{}{{"name": "trigger", "type": "trigger"}},
					"outputs": []map[string]interface{}{{"name": "text", "type": "string"}},
				},
				{
					"id":       "llm",
					"type":     "llm",
					"name":     "AI Response",
					"position": map[string]float64{"x": 500, "y": 100},
					"config": map[string]interface{}{
						"model":           "gpt-4",
						"temperature":     0.7,
						"maxTokens":       2000,
						"systemPrompt":    "You are a helpful AI assistant.",
						"userPrompt":      "{{input.text}}",
						"responseFormat":  "text",
					},
					"inputs":  []map[string]interface{}{{"name": "prompt", "type": "string"}},
					"outputs": []map[string]interface{}{{"name": "response", "type": "string"}},
				},
				{
					"id":       "output",
					"type":     "output",
					"name":     "Display Response",
					"position": map[string]float64{"x": 700, "y": 100},
					"config": map[string]interface{}{
						"format": "{{llm.response}}",
					},
					"inputs": []map[string]interface{}{{"name": "content", "type": "string"}},
				},
				{
					"id":       "end",
					"type":     "end",
					"name":     "End",
					"position": map[string]float64{"x": 900, "y": 100},
					"inputs":   []map[string]interface{}{{"name": "result", "type": "any"}},
				},
			},
			Edges: JSONBArray{
				{"id": "e1", "source": "start", "target": "input", "sourceHandle": "default", "targetHandle": "trigger"},
				{"id": "e2", "source": "input", "target": "llm", "sourceHandle": "text", "targetHandle": "prompt"},
				{"id": "e3", "source": "llm", "target": "output", "sourceHandle": "response", "targetHandle": "content"},
				{"id": "e4", "source": "output", "target": "end", "sourceHandle": "default", "targetHandle": "result"},
			},
			Variables: JSONB{
				"input_text": map[string]interface{}{
					"type":         "string",
					"description":  "User input message",
					"required":     true,
					"defaultValue": "",
				},
			},
			UsageCount: 0,
			Rating:     4.5,
			CreatedAt:  now,
			UpdatedAt:  now,
		},

		// 2. Data Processing Pipeline
		{
			Name:        "Data Processing Pipeline",
			Description: "Process and transform data through multiple stages with conditional logic",
			Category:    string(WorkflowCategoryData),
			Icon:        "database",
			IsBuiltin:   true,
			IsPublic:    true,
			Tags:        JSONBArray{{"name": "data"}, {"name": "etl"}, {"name": "pipeline"}},
			Nodes: JSONBArray{
				{
					"id":       "start",
					"type":     "start",
					"name":     "Start",
					"position": map[string]float64{"x": 100, "y": 100},
				},
				{
					"id":       "input",
					"type":     "input",
					"name":     "Data Input",
					"position": map[string]float64{"x": 250, "y": 100},
					"config": map[string]interface{}{
						"type": "json",
					},
				},
				{
					"id":       "validate",
					"type":     "code",
					"name":     "Validate Data",
					"position": map[string]float64{"x": 400, "y": 100},
					"config": map[string]interface{}{
						"language": "javascript",
						"code":     "return { valid: Array.isArray(input.data), data: input.data };",
					},
				},
				{
					"id":       "condition",
					"type":     "condition",
					"name":     "Is Valid?",
					"position": map[string]float64{"x": 550, "y": 100},
					"config": map[string]interface{}{
						"conditions": []map[string]interface{}{
							{"id": "true", "expression": "{{validate.valid}} == true"},
							{"id": "false", "expression": "{{validate.valid}} == false"},
						},
					},
				},
				{
					"id":       "transform",
					"type":     "transform",
					"name":     "Transform Data",
					"position": map[string]float64{"x": 700, "y": 50},
					"config": map[string]interface{}{
						"mapping": map[string]string{
							"output": "{{validate.data | map: 'name' | join: ', '}}",
						},
					},
				},
				{
					"id":       "error",
					"type":     "output",
					"name":     "Error Output",
					"position": map[string]float64{"x": 700, "y": 150},
					"config": map[string]interface{}{
						"format": "Invalid data format provided",
					},
				},
				{
					"id":       "output",
					"type":     "output",
					"name":     "Result Output",
					"position": map[string]float64{"x": 850, "y": 50},
				},
				{
					"id":       "end",
					"type":     "end",
					"name":     "End",
					"position": map[string]float64{"x": 1000, "y": 100},
				},
			},
			Edges: JSONBArray{
				{"id": "e1", "source": "start", "target": "input"},
				{"id": "e2", "source": "input", "target": "validate"},
				{"id": "e3", "source": "validate", "target": "condition"},
				{"id": "e4", "source": "condition", "target": "transform", "condition": "true"},
				{"id": "e5", "source": "condition", "target": "error", "condition": "false"},
				{"id": "e6", "source": "transform", "target": "output"},
				{"id": "e7", "source": "output", "target": "end"},
				{"id": "e8", "source": "error", "target": "end"},
			},
			Variables: JSONB{
				"data": map[string]interface{}{
					"type":         "object",
					"description":  "Input data to process",
					"required":     true,
					"defaultValue": nil,
				},
			},
			UsageCount: 0,
			Rating:     4.2,
			CreatedAt:  now,
			UpdatedAt:  now,
		},

		// 3. RAG Knowledge Base Query
		{
			Name:        "RAG Knowledge Query",
			Description: "Query knowledge base using RAG (Retrieval Augmented Generation) for accurate answers",
			Category:    string(WorkflowCategoryAI),
			Icon:        "book-open",
			IsBuiltin:   true,
			IsPublic:    true,
			Tags:        JSONBArray{{"name": "ai"}, {"name": "rag"}, {"name": "knowledge"}, {"name": "search"}},
			Nodes: JSONBArray{
				{
					"id":       "start",
					"type":     "start",
					"name":     "Start",
					"position": map[string]float64{"x": 100, "y": 100},
				},
				{
					"id":       "input",
					"type":     "input",
					"name":     "Query",
					"position": map[string]float64{"x": 250, "y": 100},
					"config": map[string]interface{}{
						"prompt": "What would you like to know?",
					},
				},
				{
					"id":       "rag",
					"type":     "rag",
					"name":     "Knowledge Retrieval",
					"position": map[string]float64{"x": 450, "y": 100},
					"config": map[string]interface{}{
						"knowledgeBaseId": "default",
						"topK":            5,
						"minScore":        0.7,
						"query":           "{{input.text}}",
					},
				},
				{
					"id":       "llm",
					"type":     "llm",
					"name":     "Generate Answer",
					"position": map[string]float64{"x": 650, "y": 100},
					"config": map[string]interface{}{
						"model":       "gpt-4",
						"temperature": 0.3,
						"systemPrompt": `You are a helpful assistant. Use the provided context to answer the user's question.
If the context doesn't contain the answer, say so honestly.

Context:
{{rag.context}}`,
						"userPrompt": "Question: {{input.text}}",
					},
				},
				{
					"id":       "output",
					"type":     "output",
					"name":     "Answer",
					"position": map[string]float64{"x": 850, "y": 100},
				},
				{
					"id":       "end",
					"type":     "end",
					"name":     "End",
					"position": map[string]float64{"x": 1000, "y": 100},
				},
			},
			Edges: JSONBArray{
				{"id": "e1", "source": "start", "target": "input"},
				{"id": "e2", "source": "input", "target": "rag"},
				{"id": "e3", "source": "rag", "target": "llm"},
				{"id": "e4", "source": "llm", "target": "output"},
				{"id": "e5", "source": "output", "target": "end"},
			},
			Variables: JSONB{
				"query": map[string]interface{}{
					"type":         "string",
					"description":  "The question to ask the knowledge base",
					"required":     true,
					"defaultValue": "",
				},
				"knowledge_base_id": map[string]interface{}{
					"type":         "string",
					"description":  "ID of the knowledge base to query",
					"required":     false,
					"defaultValue": "default",
				},
			},
			UsageCount: 0,
			Rating:     4.8,
			CreatedAt:  now,
			UpdatedAt:  now,
		},

		// 4. HTTP API Integration
		{
			Name:        "API Integration Workflow",
			Description: "Make HTTP requests to external APIs with authentication and error handling",
			Category:    string(WorkflowCategoryIntegration),
			Icon:        "globe",
			IsBuiltin:   true,
			IsPublic:    true,
			Tags:        JSONBArray{{"name": "api"}, {"name": "http"}, {"name": "integration"}, {"name": "webhook"}},
			Nodes: JSONBArray{
				{
					"id":       "start",
					"type":     "start",
					"name":     "Start",
					"position": map[string]float64{"x": 100, "y": 100},
				},
				{
					"id":       "input",
					"type":     "input",
					"name":     "API Parameters",
					"position": map[string]float64{"x": 250, "y": 100},
					"config": map[string]interface{}{
						"schema": map[string]interface{}{
							"endpoint": map[string]string{"type": "string"},
							"method":   map[string]string{"type": "string"},
							"headers":  map[string]string{"type": "object"},
							"body":     map[string]string{"type": "object"},
						},
					},
				},
				{
					"id":       "http",
					"type":     "http",
					"name":     "HTTP Request",
					"position": map[string]float64{"x": 450, "y": 100},
					"config": map[string]interface{}{
						"url":     "{{input.endpoint}}",
						"method":  "{{input.method}}",
						"headers": "{{input.headers}}",
						"body":    "{{input.body}}",
						"timeout": 30000,
					},
				},
				{
					"id":       "condition",
					"type":     "condition",
					"name":     "Success?",
					"position": map[string]float64{"x": 600, "y": 100},
					"config": map[string]interface{}{
						"conditions": []map[string]interface{}{
							{"id": "success", "expression": "{{http.statusCode}} >= 200 && {{http.statusCode}} < 300"},
							{"id": "error", "expression": "{{http.statusCode}} >= 400"},
						},
					},
				},
				{
					"id":       "parse",
					"type":     "transform",
					"name":     "Parse Response",
					"position": map[string]float64{"x": 750, "y": 50},
					"config": map[string]interface{}{
						"mapping": map[string]string{
							"data":   "{{http.body}}",
							"status": "{{http.statusCode}}",
						},
					},
				},
				{
					"id":       "error_handler",
					"type":     "code",
					"name":     "Handle Error",
					"position": map[string]float64{"x": 750, "y": 150},
					"config": map[string]interface{}{
						"language": "javascript",
						"code":     "return { error: http.body, status: http.statusCode };",
					},
				},
				{
					"id":       "success_output",
					"type":     "output",
					"name":     "Success Output",
					"position": map[string]float64{"x": 900, "y": 50},
				},
				{
					"id":       "error_output",
					"type":     "output",
					"name":     "Error Output",
					"position": map[string]float64{"x": 900, "y": 150},
				},
				{
					"id":       "end",
					"type":     "end",
					"name":     "End",
					"position": map[string]float64{"x": 1050, "y": 100},
				},
			},
			Edges: JSONBArray{
				{"id": "e1", "source": "start", "target": "input"},
				{"id": "e2", "source": "input", "target": "http"},
				{"id": "e3", "source": "http", "target": "condition"},
				{"id": "e4", "source": "condition", "target": "parse", "condition": "success"},
				{"id": "e5", "source": "condition", "target": "error_handler", "condition": "error"},
				{"id": "e6", "source": "parse", "target": "success_output"},
				{"id": "e7", "source": "error_handler", "target": "error_output"},
				{"id": "e8", "source": "success_output", "target": "end"},
				{"id": "e9", "source": "error_output", "target": "end"},
			},
			Variables: JSONB{
				"endpoint": map[string]interface{}{
					"type":         "string",
					"description":  "API endpoint URL",
					"required":     true,
					"defaultValue": "",
				},
				"method": map[string]interface{}{
					"type":         "string",
					"description":  "HTTP method",
					"required":     false,
					"defaultValue": "GET",
				},
			},
			UsageCount: 0,
			Rating:     4.0,
			CreatedAt:  now,
			UpdatedAt:  now,
		},

		// 5. Email Notification
		{
			Name:        "Email Notification",
			Description: "Send automated emails with customizable templates",
			Category:    string(WorkflowCategoryAutomation),
			Icon:        "mail",
			IsBuiltin:   true,
			IsPublic:    true,
			Tags:        JSONBArray{{"name": "automation"}, {"name": "email"}, {"name": "notification"}},
			Nodes: JSONBArray{
				{
					"id":       "start",
					"type":     "start",
					"name":     "Start",
					"position": map[string]float64{"x": 100, "y": 100},
				},
				{
					"id":       "input",
					"type":     "input",
					"name":     "Email Details",
					"position": map[string]float64{"x": 250, "y": 100},
					"config": map[string]interface{}{
						"schema": map[string]interface{}{
							"to":      map[string]string{"type": "string"},
							"subject": map[string]string{"type": "string"},
							"body":    map[string]string{"type": "string"},
						},
					},
				},
				{
					"id":       "email",
					"type":     "email",
					"name":     "Send Email",
					"position": map[string]float64{"x": 450, "y": 100},
					"config": map[string]interface{}{
						"to":      "{{input.to}}",
						"subject": "{{input.subject}}",
						"body":    "{{input.body}}",
						"html":    true,
					},
				},
				{
					"id":       "notification",
					"type":     "notification",
					"name":     "Push Notification",
					"position": map[string]float64{"x": 450, "y": 200},
					"config": map[string]interface{}{
						"title":   "Email Sent",
						"message": "Email to {{input.to}} has been sent successfully",
						"type":    "success",
					},
				},
				{
					"id":       "output",
					"type":     "output",
					"name":     "Result",
					"position": map[string]float64{"x": 650, "y": 150},
				},
				{
					"id":       "end",
					"type":     "end",
					"name":     "End",
					"position": map[string]float64{"x": 800, "y": 150},
				},
			},
			Edges: JSONBArray{
				{"id": "e1", "source": "start", "target": "input"},
				{"id": "e2", "source": "input", "target": "email"},
				{"id": "e3", "source": "email", "target": "notification"},
				{"id": "e4", "source": "email", "target": "output"},
				{"id": "e5", "source": "notification", "target": "output"},
				{"id": "e6", "source": "output", "target": "end"},
			},
			Variables: JSONB{
				"to": map[string]interface{}{
					"type":         "string",
					"description":  "Recipient email address",
					"required":     true,
					"defaultValue": "",
				},
				"subject": map[string]interface{}{
					"type":         "string",
					"description":  "Email subject",
					"required":     true,
					"defaultValue": "",
				},
				"body": map[string]interface{}{
					"type":         "string",
					"description":  "Email body content",
					"required":     true,
					"defaultValue": "",
				},
			},
			UsageCount: 0,
			Rating:     4.3,
			CreatedAt:  now,
			UpdatedAt:  now,
		},

		// 6. Loop Processing
		{
			Name:        "Batch Processing Loop",
			Description: "Process items in a collection using a loop with parallel execution support",
			Category:    string(WorkflowCategoryAutomation),
			Icon:        "repeat",
			IsBuiltin:   true,
			IsPublic:    true,
			Tags:        JSONBArray{{"name": "automation"}, {"name": "loop"}, {"name": "batch"}, {"name": "parallel"}},
			Nodes: JSONBArray{
				{
					"id":       "start",
					"type":     "start",
					"name":     "Start",
					"position": map[string]float64{"x": 100, "y": 100},
				},
				{
					"id":       "input",
					"type":     "input",
					"name":     "Items to Process",
					"position": map[string]float64{"x": 250, "y": 100},
					"config": map[string]interface{}{
						"type": "array",
					},
				},
				{
					"id":       "loop",
					"type":     "loop",
					"name":     "Process Each Item",
					"position": map[string]float64{"x": 450, "y": 100},
					"config": map[string]interface{}{
						"items":     "{{input.items}}",
						"itemName":  "item",
						"parallel":  true,
						"maxParallel": 5,
					},
				},
				{
					"id":       "process",
					"type":     "code",
					"name":     "Process Item",
					"position": map[string]float64{"x": 650, "y": 100},
					"config": map[string]interface{}{
						"language": "javascript",
						"code": `
// Process each item
const result = {
  id: item.id,
  processed: true,
  timestamp: new Date().toISOString(),
  value: item.value * 2
};
return result;
`,
					},
				},
				{
					"id":       "collect",
					"type":     "transform",
					"name":     "Collect Results",
					"position": map[string]float64{"x": 850, "y": 100},
					"config": map[string]interface{}{
						"mapping": map[string]string{
							"results": "{{loop.results}}",
							"count":   "{{loop.results | length}}",
						},
					},
				},
				{
					"id":       "output",
					"type":     "output",
					"name":     "Results",
					"position": map[string]float64{"x": 1000, "y": 100},
				},
				{
					"id":       "end",
					"type":     "end",
					"name":     "End",
					"position": map[string]float64{"x": 1150, "y": 100},
				},
			},
			Edges: JSONBArray{
				{"id": "e1", "source": "start", "target": "input"},
				{"id": "e2", "source": "input", "target": "loop"},
				{"id": "e3", "source": "loop", "target": "process"},
				{"id": "e4", "source": "process", "target": "collect"},
				{"id": "e5", "source": "collect", "target": "output"},
				{"id": "e6", "source": "output", "target": "end"},
			},
			Variables: JSONB{
				"items": map[string]interface{}{
					"type":         "array",
					"description":  "Array of items to process",
					"required":     true,
					"defaultValue": []interface{}{},
				},
			},
			UsageCount: 0,
			Rating:     4.1,
			CreatedAt:  now,
			UpdatedAt:  now,
		},

		// 7. Conditional Branching
		{
			Name:        "Smart Routing",
			Description: "Route data through different paths based on multiple conditions",
			Category:    string(WorkflowCategoryBusiness),
			Icon:        "git-branch",
			IsBuiltin:   true,
			IsPublic:    true,
			Tags:        JSONBArray{{"name": "business"}, {"name": "routing"}, {"name": "conditional"}, {"name": "logic"}},
			Nodes: JSONBArray{
				{
					"id":       "start",
					"type":     "start",
					"name":     "Start",
					"position": map[string]float64{"x": 100, "y": 200},
				},
				{
					"id":       "input",
					"type":     "input",
					"name":     "Customer Data",
					"position": map[string]float64{"x": 250, "y": 200},
				},
				{
					"id":       "condition",
					"type":     "condition",
					"name":     "Route Decision",
					"position": map[string]float64{"x": 450, "y": 200},
					"config": map[string]interface{}{
						"conditions": []map[string]interface{}{
							{"id": "premium", "expression": "{{input.tier}} == 'premium'"},
							{"id": "standard", "expression": "{{input.tier}} == 'standard'"},
							{"id": "basic", "expression": "{{input.tier}} == 'basic'"},
						},
					},
				},
				{
					"id":       "premium_path",
					"type":     "code",
					"name":     "Premium Processing",
					"position": map[string]float64{"x": 650, "y": 50},
					"config": map[string]interface{}{
						"language": "javascript",
						"code":     "return { tier: 'premium', priority: 'high', sla: '1h' };",
					},
				},
				{
					"id":       "standard_path",
					"type":     "code",
					"name":     "Standard Processing",
					"position": map[string]float64{"x": 650, "y": 200},
					"config": map[string]interface{}{
						"language": "javascript",
						"code":     "return { tier: 'standard', priority: 'medium', sla: '24h' };",
					},
				},
				{
					"id":       "basic_path",
					"type":     "code",
					"name":     "Basic Processing",
					"position": map[string]float64{"x": 650, "y": 350},
					"config": map[string]interface{}{
						"language": "javascript",
						"code":     "return { tier: 'basic', priority: 'low', sla: '72h' };",
					},
				},
				{
					"id":       "merge",
					"type":     "transform",
					"name":     "Merge Results",
					"position": map[string]float64{"x": 850, "y": 200},
				},
				{
					"id":       "output",
					"type":     "output",
					"name":     "Routing Result",
					"position": map[string]float64{"x": 1000, "y": 200},
				},
				{
					"id":       "end",
					"type":     "end",
					"name":     "End",
					"position": map[string]float64{"x": 1150, "y": 200},
				},
			},
			Edges: JSONBArray{
				{"id": "e1", "source": "start", "target": "input"},
				{"id": "e2", "source": "input", "target": "condition"},
				{"id": "e3", "source": "condition", "target": "premium_path", "condition": "premium"},
				{"id": "e4", "source": "condition", "target": "standard_path", "condition": "standard"},
				{"id": "e5", "source": "condition", "target": "basic_path", "condition": "basic"},
				{"id": "e6", "source": "premium_path", "target": "merge"},
				{"id": "e7", "source": "standard_path", "target": "merge"},
				{"id": "e8", "source": "basic_path", "target": "merge"},
				{"id": "e9", "source": "merge", "target": "output"},
				{"id": "e10", "source": "output", "target": "end"},
			},
			Variables: JSONB{
				"tier": map[string]interface{}{
					"type":         "string",
					"description":  "Customer tier level",
					"required":     true,
					"defaultValue": "basic",
				},
			},
			UsageCount: 0,
			Rating:     4.4,
			CreatedAt:  now,
			UpdatedAt:  now,
		},

		// 8. MCP Tool Integration
		{
			Name:        "MCP Tool Chain",
			Description: "Chain multiple MCP (Model Context Protocol) tools together for complex tasks",
			Category:    string(WorkflowCategoryAI),
			Icon:        "tool",
			IsBuiltin:   true,
			IsPublic:    true,
			Tags:        JSONBArray{{"name": "ai"}, {"name": "mcp"}, {"name": "tools"}, {"name": "chain"}},
			Nodes: JSONBArray{
				{
					"id":       "start",
					"type":     "start",
					"name":     "Start",
					"position": map[string]float64{"x": 100, "y": 100},
				},
				{
					"id":       "input",
					"type":     "input",
					"name":     "Task Description",
					"position": map[string]float64{"x": 250, "y": 100},
				},
				{
					"id":       "search",
					"type":     "mcp",
					"name":     "Search Tool",
					"position": map[string]float64{"x": 450, "y": 100},
					"config": map[string]interface{}{
						"server":    "search-server",
						"tool":      "web_search",
						"arguments": map[string]string{"query": "{{input.text}}"},
					},
				},
				{
					"id":       "summarize",
					"type":     "llm",
					"name":     "Summarize Results",
					"position": map[string]float64{"x": 650, "y": 100},
					"config": map[string]interface{}{
						"model":       "gpt-4",
						"temperature": 0.5,
						"systemPrompt": "Summarize the search results concisely.",
						"userPrompt":   "Search results: {{search.results}}",
					},
				},
				{
					"id":       "save",
					"type":     "mcp",
					"name":     "Save to Knowledge Base",
					"position": map[string]float64{"x": 850, "y": 100},
					"config": map[string]interface{}{
						"server":    "knowledge-server",
						"tool":      "add_document",
						"arguments": map[string]string{
							"title":   "Research: {{input.text}}",
							"content": "{{summarize.response}}",
						},
					},
				},
				{
					"id":       "output",
					"type":     "output",
					"name":     "Final Result",
					"position": map[string]float64{"x": 1000, "y": 100},
				},
				{
					"id":       "end",
					"type":     "end",
					"name":     "End",
					"position": map[string]float64{"x": 1150, "y": 100},
				},
			},
			Edges: JSONBArray{
				{"id": "e1", "source": "start", "target": "input"},
				{"id": "e2", "source": "input", "target": "search"},
				{"id": "e3", "source": "search", "target": "summarize"},
				{"id": "e4", "source": "summarize", "target": "save"},
				{"id": "e5", "source": "save", "target": "output"},
				{"id": "e6", "source": "output", "target": "end"},
			},
			Variables: JSONB{
				"text": map[string]interface{}{
					"type":         "string",
					"description":  "Task or query to process",
					"required":     true,
					"defaultValue": "",
				},
			},
			UsageCount: 0,
			Rating:     4.6,
			CreatedAt:  now,
			UpdatedAt:  now,
		},

		// 9. Delay and Schedule
		{
			Name:        "Timed Workflow",
			Description: "Demonstrates delay nodes and time-based execution control",
			Category:    string(WorkflowCategoryAutomation),
			Icon:        "clock",
			IsBuiltin:   true,
			IsPublic:    true,
			Tags:        JSONBArray{{"name": "automation"}, {"name": "delay"}, {"name": "time"}, {"name": "schedule"}},
			Nodes: JSONBArray{
				{
					"id":       "start",
					"type":     "start",
					"name":     "Start",
					"position": map[string]float64{"x": 100, "y": 100},
				},
				{
					"id":       "input",
					"type":     "input",
					"name":     "Configuration",
					"position": map[string]float64{"x": 250, "y": 100},
				},
				{
					"id":       "delay1",
					"type":     "delay",
					"name":     "Initial Delay",
					"position": map[string]float64{"x": 400, "y": 100},
					"config": map[string]interface{}{
						"duration": 5000, // 5 seconds
					},
				},
				{
					"id":       "process",
					"type":     "code",
					"name":     "Process Task",
					"position": map[string]float64{"x": 550, "y": 100},
					"config": map[string]interface{}{
						"language": "javascript",
						"code":     "return { status: 'processed', timestamp: Date.now() };",
					},
				},
				{
					"id":       "delay2",
					"type":     "delay",
					"name":     "Cool Down",
					"position": map[string]float64{"x": 700, "y": 100},
					"config": map[string]interface{}{
						"duration": 3000, // 3 seconds
					},
				},
				{
					"id":       "notify",
					"type":     "notification",
					"name":     "Send Notification",
					"position": map[string]float64{"x": 850, "y": 100},
					"config": map[string]interface{}{
						"title":   "Task Complete",
						"message": "Processing finished after delays",
						"type":    "info",
					},
				},
				{
					"id":       "end",
					"type":     "end",
					"name":     "End",
					"position": map[string]float64{"x": 1000, "y": 100},
				},
			},
			Edges: JSONBArray{
				{"id": "e1", "source": "start", "target": "input"},
				{"id": "e2", "source": "input", "target": "delay1"},
				{"id": "e3", "source": "delay1", "target": "process"},
				{"id": "e4", "source": "process", "target": "delay2"},
				{"id": "e5", "source": "delay2", "target": "notify"},
				{"id": "e6", "source": "notify", "target": "end"},
			},
			Variables: JSONB{
				"task": map[string]interface{}{
					"type":         "string",
					"description":  "Task identifier",
					"required":     false,
					"defaultValue": "default-task",
				},
			},
			UsageCount: 0,
			Rating:     3.9,
			CreatedAt:  now,
			UpdatedAt:  now,
		},

		// 10. Webhook Trigger
		{
			Name:        "Webhook Handler",
			Description: "Process incoming webhook data with validation and response",
			Category:    string(WorkflowCategoryIntegration),
			Icon:        "webhook",
			IsBuiltin:   true,
			IsPublic:    true,
			Tags:        JSONBArray{{"name": "integration"}, {"name": "webhook"}, {"name": "api"}, {"name": "http"}},
			Nodes: JSONBArray{
				{
					"id":       "start",
					"type":     "start",
					"name":     "Start",
					"position": map[string]float64{"x": 100, "y": 100},
				},
				{
					"id":       "webhook",
					"type":     "webhook",
					"name":     "Receive Webhook",
					"position": map[string]float64{"x": 250, "y": 100},
					"config": map[string]interface{}{
						"method":     "POST",
						"authType":   "secret",
						"secretHeader": "X-Webhook-Secret",
					},
				},
				{
					"id":       "validate",
					"type":     "code",
					"name":     "Validate Payload",
					"position": map[string]float64{"x": 450, "y": 100},
					"config": map[string]interface{}{
						"language": "javascript",
						"code": `
// Validate webhook payload
if (!webhook.body.event) {
  throw new Error('Missing event field');
}
return { valid: true, event: webhook.body.event };
`,
					},
				},
				{
					"id":       "process",
					"type":     "transform",
					"name":     "Process Event",
					"position": map[string]float64{"x": 650, "y": 100},
					"config": map[string]interface{}{
						"mapping": map[string]string{
							"event":   "{{validate.event}}",
							"payload": "{{webhook.body}}",
							"receivedAt": "{{webhook.timestamp}}",
						},
					},
				},
				{
					"id":       "response",
					"type":     "output",
					"name":     "Send Response",
					"position": map[string]float64{"x": 850, "y": 100},
					"config": map[string]interface{}{
						"format": "{{process | to_json}}",
					},
				},
				{
					"id":       "end",
					"type":     "end",
					"name":     "End",
					"position": map[string]float64{"x": 1000, "y": 100},
				},
			},
			Edges: JSONBArray{
				{"id": "e1", "source": "start", "target": "webhook"},
				{"id": "e2", "source": "webhook", "target": "validate"},
				{"id": "e3", "source": "validate", "target": "process"},
				{"id": "e4", "source": "process", "target": "response"},
				{"id": "e5", "source": "response", "target": "end"},
			},
			Variables: JSONB{
				"secret": map[string]interface{}{
					"type":         "string",
					"description":  "Webhook secret for validation",
					"required":     true,
					"defaultValue": "",
				},
			},
			UsageCount: 0,
			Rating:     4.2,
			CreatedAt:  now,
			UpdatedAt:  now,
		},
	}

	return templates
}

// SeedTemplates inserts built-in templates into the database
func SeedTemplates(db *gorm.DB) error {
	templates := GetBuiltinTemplates()

	for _, template := range templates {
		// Check if template already exists
		var existing WorkflowTemplate
		result := db.Where("name = ? AND is_builtin = ?", template.Name, true).First(&existing)

		if result.Error != nil {
			if errors.Is(result.Error, gorm.ErrRecordNotFound) {
				// Create new template
				if err := db.Create(&template).Error; err != nil {
					return fmt.Errorf("failed to create template %s: %w", template.Name, err)
				}
			} else {
				return fmt.Errorf("failed to check template %s: %w", template.Name, result.Error)
			}
		} else {
			// Update existing template
			existing.Description = template.Description
			existing.Category = template.Category
			existing.Nodes = template.Nodes
			existing.Edges = template.Edges
			existing.Variables = template.Variables
			existing.Icon = template.Icon
			existing.Tags = template.Tags
			existing.UpdatedAt = time.Now()

			if err := db.Save(&existing).Error; err != nil {
				return fmt.Errorf("failed to update template %s: %w", template.Name, err)
			}
		}
	}

	return nil
}

// SeedAll runs all seed operations
func SeedAll(db *gorm.DB) error {
	return db.Transaction(func(tx *gorm.DB) error {
		if err := SeedTemplates(tx); err != nil {
			return err
		}
		return nil
	})
}

// GetTemplateCategories returns all available template categories
func GetTemplateCategories() []map[string]string {
	return []map[string]string{
		{"id": string(WorkflowCategoryAI), "name": "AI & Machine Learning", "icon": "brain"},
		{"id": string(WorkflowCategoryAutomation), "name": "Automation", "icon": "zap"},
		{"id": string(WorkflowCategoryData), "name": "Data Processing", "icon": "database"},
		{"id": string(WorkflowCategoryIntegration), "name": "Integrations", "icon": "plug"},
		{"id": string(WorkflowCategoryMarketing), "name": "Marketing", "icon": "megaphone"},
		{"id": string(WorkflowCategoryDev), "name": "Development", "icon": "code"},
		{"id": string(WorkflowCategoryBusiness), "name": "Business Logic", "icon": "briefcase"},
	}
}

// GetNodeTypeDefinitions returns definitions for all available node types
func GetNodeTypeDefinitions() []map[string]interface{} {
	return []map[string]interface{}{
		{
			"type":        NodeTypeStart,
			"name":        "Start",
			"category":    "flow",
			"description": "Entry point of the workflow",
			"icon":        "play",
			"inputs":      []map[string]interface{}{},
			"outputs":     []map[string]interface{}{{"name": "default", "type": "trigger"}},
		},
		{
			"type":        NodeTypeEnd,
			"name":        "End",
			"category":    "flow",
			"description": "Exit point of the workflow",
			"icon":        "square",
			"inputs":      []map[string]interface{}{{"name": "result", "type": "any"}},
			"outputs":     []map[string]interface{}{},
		},
		{
			"type":        NodeTypeLLM,
			"name":        "LLM",
			"category":    "ai",
			"description": "Call a language model",
			"icon":        "message-circle",
			"inputs":      []map[string]interface{}{{"name": "prompt", "type": "string"}},
			"outputs":     []map[string]interface{}{{"name": "response", "type": "string"}},
		},
		{
			"type":        NodeTypeCondition,
			"name":        "Condition",
			"category":    "logic",
			"description": "Branch based on conditions",
			"icon":        "git-branch",
			"inputs":      []map[string]interface{}{{"name": "input", "type": "any"}},
			"outputs":     []map[string]interface{}{{"name": "true", "type": "boolean"}, {"name": "false", "type": "boolean"}},
		},
		{
			"type":        NodeTypeLoop,
			"name":        "Loop",
			"category":    "logic",
			"description": "Iterate over a collection",
			"icon":        "repeat",
			"inputs":      []map[string]interface{}{{"name": "items", "type": "array"}},
			"outputs":     []map[string]interface{}{{"name": "results", "type": "array"}},
		},
		{
			"type":        NodeTypeHTTP,
			"name":        "HTTP Request",
			"category":    "integration",
			"description": "Make HTTP requests",
			"icon":        "globe",
			"inputs":      []map[string]interface{}{{"name": "payload", "type": "any"}},
			"outputs":     []map[string]interface{}{{"name": "response", "type": "object"}, {"name": "statusCode", "type": "number"}},
		},
		{
			"type":        NodeTypeCode,
			"name":        "Code",
			"category":    "logic",
			"description": "Execute custom code",
			"icon":        "code",
			"inputs":      []map[string]interface{}{{"name": "input", "type": "any"}},
			"outputs":     []map[string]interface{}{{"name": "output", "type": "any"}},
		},
		{
			"type":        NodeTypeRAG,
			"name":        "RAG",
			"category":    "ai",
			"description": "Retrieval augmented generation",
			"icon":        "book-open",
			"inputs":      []map[string]interface{}{{"name": "query", "type": "string"}},
			"outputs":     []map[string]interface{}{{"name": "response", "type": "string"}, {"name": "context", "type": "string"}},
		},
		{
			"type":        NodeTypeMCP,
			"name":        "MCP Tool",
			"category":    "ai",
			"description": "Call an MCP tool",
			"icon":        "tool",
			"inputs":      []map[string]interface{}{{"name": "arguments", "type": "object"}},
			"outputs":     []map[string]interface{}{{"name": "result", "type": "any"}},
		},
		{
			"type":        NodeTypeInput,
			"name":        "Input",
			"category":    "io",
			"description": "Collect user input",
			"icon":        "edit",
			"inputs":      []map[string]interface{}{{"name": "trigger", "type": "trigger"}},
			"outputs":     []map[string]interface{}{{"name": "value", "type": "any"}},
		},
		{
			"type":        NodeTypeOutput,
			"name":        "Output",
			"category":    "io",
			"description": "Display output",
			"icon":        "monitor",
			"inputs":      []map[string]interface{}{{"name": "content", "type": "any"}},
			"outputs":     []map[string]interface{}{{"name": "default", "type": "any"}},
		},
		{
			"type":        NodeTypeTransform,
			"name":        "Transform",
			"category":    "data",
			"description": "Transform data",
			"icon":        "shuffle",
			"inputs":      []map[string]interface{}{{"name": "input", "type": "any"}},
			"outputs":     []map[string]interface{}{{"name": "output", "type": "any"}},
		},
		{
			"type":        NodeTypeDelay,
			"name":        "Delay",
			"category":    "flow",
			"description": "Pause execution",
			"icon":        "clock",
			"inputs":      []map[string]interface{}{{"name": "input", "type": "any"}},
			"outputs":     []map[string]interface{}{{"name": "output", "type": "any"}},
		},
		{
			"type":        NodeTypeParallel,
			"name":        "Parallel",
			"category":    "flow",
			"description": "Execute branches in parallel",
			"icon":        "layers",
			"inputs":      []map[string]interface{}{{"name": "input", "type": "any"}},
			"outputs":     []map[string]interface{}{{"name": "results", "type": "array"}},
		},
		{
			"type":        NodeTypeSubflow,
			"name":        "Subflow",
			"category":    "flow",
			"description": "Call another workflow",
			"icon":        "git-merge",
			"inputs":      []map[string]interface{}{{"name": "input", "type": "any"}},
			"outputs":     []map[string]interface{}{{"name": "output", "type": "any"}},
		},
		{
			"type":        NodeTypeWebhook,
			"name":        "Webhook",
			"category":    "integration",
			"description": "Receive webhook data",
			"icon":        "webhook",
			"inputs":      []map[string]interface{}{{"name": "trigger", "type": "trigger"}},
			"outputs":     []map[string]interface{}{{"name": "payload", "type": "object"}, {"name": "headers", "type": "object"}},
		},
		{
			"type":        NodeTypeEmail,
			"name":        "Email",
			"category":    "integration",
			"description": "Send email",
			"icon":        "mail",
			"inputs":      []map[string]interface{}{{"name": "content", "type": "any"}},
			"outputs":     []map[string]interface{}{{"name": "status", "type": "string"}},
		},
		{
			"type":        NodeTypeNotification,
			"name":        "Notification",
			"category":    "integration",
			"description": "Send notification",
			"icon":        "bell",
			"inputs":      []map[string]interface{}{{"name": "message", "type": "string"}},
			"outputs":     []map[string]interface{}{{"name": "status", "type": "string"}},
		},
	}
}

// Helper function to check if error is record not found
func errorsIs(err, target error) bool {
	return err == target
}

// Helper to convert interface{} to JSONB
func toJSONB(v interface{}) JSONB {
	data, _ := json.Marshal(v)
	var result JSONB
	json.Unmarshal(data, &result)
	return result
}

// Helper to convert interface{} to JSONBArray
func toJSONBArray(v interface{}) JSONBArray {
	data, _ := json.Marshal(v)
	var result JSONBArray
	json.Unmarshal(data, &result)
	return result
}
