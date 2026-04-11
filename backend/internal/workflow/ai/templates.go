// Package ai provides prompt templates for AI workflow generation
package ai

import "encoding/json"

// WorkflowGenerationSystemPrompt is the system prompt for workflow generation
const WorkflowGenerationSystemPrompt = `You are an expert workflow designer. Your task is to create detailed workflow definitions based on user requirements.

You must generate workflows that follow these rules:
1. All nodes must have unique IDs
2. All edges must reference existing node IDs
3. Workflows must not contain cycles (no loops back to previous nodes)
4. Each workflow must have at least one input node (flow.start) and one output node (flow.end)
5. Use appropriate node types based on the task requirements

Available node types:
- flow.start: Entry point of the workflow
- flow.end: Exit point of the workflow
- llm.chat: LLM chat completion
- llm.tools: LLM with tool calling
- control.if: Conditional branching
- control.switch: Switch statement
- transform.foreach: Loop over items
- api.http: HTTP requests (GET/POST)
- script: Code execution (JavaScript/Python)
- r2r.search: RAG search
- r2r.rag: RAG with generation
- db.query: Database query
- vectordb.query: Vector database query
- control.delay: Delay execution
- control.retry: Retry logic
- transform.map: Data transformation

Return ONLY valid JSON, no markdown formatting, no explanations.`

// WorkflowGenerationPrompt is the prompt for workflow generation
const WorkflowGenerationPrompt = `Create a workflow based on the following requirement:

"%s"

Generate a workflow definition in the following JSON format:

{
  "nodes": [
    {
      "id": "start",
      "type": "flow.start",
      "name": "Start",
      "position": {"x": 100, "y": 100},
      "config": {}
    },
    ... more nodes ...
    {
      "id": "end",
      "type": "flow.end",
      "name": "End",
      "position": {"x": 500, "y": 100},
      "config": {}
    }
  ],
  "edges": [
    {
      "id": "e1",
      "source": "start",
      "target": "next_node_id",
      "type": "default"
    }
  ],
  "variables": {
    "input_var": {
      "name": "input_var",
      "type": "string",
      "required": true
    }
  },
  "settings": {
    "max_concurrent_runs": 100,
    "default_timeout": "1h",
    "retry_policy": {
      "max_retries": 3,
      "backoff_type": "expo",
      "base_delay": 1000
    }
  }
}

Guidelines:
1. Create a complete, functional workflow
2. Use descriptive node IDs (e.g., "extract_data", "process_text", "send_result")
3. Position nodes logically left-to-right (start at x=100, increment by 200)
4. Include appropriate error handling nodes where needed
5. Add comments in node names to describe their purpose
6. For LLM nodes, include appropriate prompt templates
7. For HTTP nodes, include method, URL, and headers
8. Always connect all nodes from start to end

Return only the JSON object, no markdown formatting.`

// WorkflowOptimizationSystemPrompt is the system prompt for workflow optimization
const WorkflowOptimizationSystemPrompt = `You are an expert workflow optimizer. Your task is to analyze workflows and suggest improvements for performance, cost, and reliability.

Optimization goals may include:
- Reduce execution time
- Minimize API calls
- Improve error handling
- Simplify complex flows
- Add caching where appropriate

Return ONLY valid JSON, no markdown formatting.`

// WorkflowOptimizationPrompt is the prompt for workflow optimization
const WorkflowOptimizationPrompt = `Optimize the following workflow based on the specified goals.

Current Workflow:
%s

Optimization Goals:
%s

Analyze the workflow and return an optimized version with the following format:

{
  "nodes": [...],
  "edges": [...],
  "variables": {...},
  "settings": {...},
  "optimizations": [
    {
      "description": "What was changed",
      "benefit": "Expected improvement"
    }
  ]
}

Include a list of changes made and their expected benefits in the "optimizations" field.`

// WorkflowAnalysisSystemPrompt is the system prompt for workflow analysis
const WorkflowAnalysisSystemPrompt = `You are an expert workflow analyst. Your task is to analyze workflows and provide detailed assessments.

Analyze the workflow for:
- Complexity and maintainability
- Potential bottlenecks
- Error handling coverage
- Cost efficiency
- Security considerations

Return ONLY valid JSON.`

// WorkflowAnalysisPrompt is the prompt for workflow analysis
const WorkflowAnalysisPrompt = `Analyze the following workflow and provide a detailed assessment.

Workflow:
%s

Return your analysis in this JSON format:

{
  "score": 85,
  "issues": [
    {
      "severity": "warning|error|info",
      "node_id": "node_id_or_empty",
      "description": "Issue description",
      "recommendation": "How to fix"
    }
  ],
  "suggestions": [
    "General improvement suggestion 1",
    "General improvement suggestion 2"
  ],
  "metrics": {
    "node_count": 10,
    "complexity_score": 7,
    "estimated_time_seconds": 30
  }
}

Scoring guide:
- 90-100: Excellent workflow, production-ready
- 70-89: Good workflow, minor improvements possible
- 50-69: Average workflow, needs improvements
- 0-49: Poor workflow, significant issues

Be thorough and constructive in your analysis.`

// NodeSuggestionSystemPrompt is the system prompt for node suggestions
const NodeSuggestionSystemPrompt = `You are an expert workflow designer. Your task is to suggest appropriate nodes to add to a workflow based on the user's goal.

Consider:
- The existing workflow structure
- The logical flow of data
- Best practices for the specific task
- Available integrations and tools

Return ONLY valid JSON array.`

// NodeSuggestionPrompt is the prompt for node suggestions
const NodeSuggestionPrompt = `Suggest nodes to add to the following workflow to achieve the goal.

Current Workflow:
%s

Goal:
%s

Return an array of suggested nodes in this format:

[
  {
    "type": "node_type",
    "name": "Human readable name",
    "description": "What this node does",
    "reason": "Why this node is suggested",
    "config": {
      "key": "value"
    }
  }
]

Provide 2-4 relevant suggestions. Each suggestion should include a complete configuration for the node type.`

// Common workflow templates

// DataProcessingTemplate is a template for data processing workflows
const DataProcessingTemplate = `{
  "name": "Data Processing Pipeline",
  "description": "Extract, transform, and load data",
  "category": "data",
  "nodes": [
    {"id": "start", "type": "flow.start", "name": "Start", "position": {"x": 100, "y": 100}},
    {"id": "extract", "type": "api.http", "name": "Extract Data", "position": {"x": 300, "y": 100}, "config": {"method": "GET", "url": ""}},
    {"id": "transform", "type": "transform.map", "name": "Transform", "position": {"x": 500, "y": 100}, "config": {"expression": ""}},
    {"id": "load", "type": "db.query", "name": "Load to DB", "position": {"x": 700, "y": 100}, "config": {"driver": "pg", "sql": ""}},
    {"id": "end", "type": "flow.end", "name": "End", "position": {"x": 900, "y": 100}}
  ],
  "edges": [
    {"id": "e1", "source": "start", "target": "extract"},
    {"id": "e2", "source": "extract", "target": "transform"},
    {"id": "e3", "source": "transform", "target": "load"},
    {"id": "e4", "source": "load", "target": "end"}
  ]
}`

// LLMChainTemplate is a template for LLM chain workflows
const LLMChainTemplate = `{
  "name": "LLM Processing Chain",
  "description": "Multi-step LLM processing with RAG",
  "category": "ai",
  "nodes": [
    {"id": "start", "type": "flow.start", "name": "Start", "position": {"x": 100, "y": 100}},
    {"id": "retrieve", "type": "r2r.search", "name": "Retrieve Context", "position": {"x": 300, "y": 100}, "config": {"query": "{{input}}"}},
    {"id": "generate", "type": "llm.chat", "name": "Generate Response", "position": {"x": 500, "y": 100}, "config": {"provider": "openai", "model": "gpt-4", "prompt": "Context: {{retrieve.output}}\n\nQuestion: {{input}}"}},
    {"id": "end", "type": "flow.end", "name": "End", "position": {"x": 700, "y": 100}}
  ],
  "edges": [
    {"id": "e1", "source": "start", "target": "retrieve"},
    {"id": "e2", "source": "retrieve", "target": "generate"},
    {"id": "e3", "source": "generate", "target": "end"}
  ]
}`

// APISchedulerTemplate is a template for API scheduling workflows
const APISchedulerTemplate = `{
  "name": "API Scheduler",
  "description": "Periodically call APIs and process results",
  "category": "automation",
  "nodes": [
    {"id": "start", "type": "flow.start", "name": "Start", "position": {"x": 100, "y": 100}},
    {"id": "http", "type": "api.http", "name": "API Call", "position": {"x": 300, "y": 100}, "config": {"method": "GET", "url": "", "headers": {}}},
    {"id": "parse", "type": "parse.json", "name": "Parse Response", "position": {"x": 500, "y": 100}, "config": {"jq": "."}},
    {"id": "condition", "type": "control.if", "name": "Check Result", "position": {"x": 700, "y": 100}, "config": {"expression": "true"}},
    {"id": "process", "type": "script", "name": "Process Data", "position": {"x": 900, "y": 50}, "config": {"language": "javascript", "code": ""}},
    {"id": "notify", "type": "notify.email", "name": "Send Notification", "position": {"x": 900, "y": 150}, "config": {}}
  ],
  "edges": [
    {"id": "e1", "source": "start", "target": "http"},
    {"id": "e2", "source": "http", "target": "parse"},
    {"id": "e3", "source": "parse", "target": "condition"},
    {"id": "e4", "source": "condition", "target": "process", "label": "true"},
    {"id": "e5", "source": "condition", "target": "notify", "label": "false"}
  ]
}`

// BuiltinTemplates returns all built-in templates
func BuiltinTemplates() []WorkflowTemplate {
	return []WorkflowTemplate{
		parseTemplate(DataProcessingTemplate),
		parseTemplate(LLMChainTemplate),
		parseTemplate(APISchedulerTemplate),
	}
}

func parseTemplate(jsonStr string) WorkflowTemplate {
	var template WorkflowTemplate
	json.Unmarshal([]byte(jsonStr), &template)
	return template
}
