// Package api provides node type definitions for the workflow module
package api

import "encoding/json"

// NodeTypeDefinitions 节点类型定义
// 与前端 nodeCatalog.ts 中的定义对应
var NodeTypeDefinitions = []NodeTypeCategoryResponse{
	{
		Key:         "r2r",
		LabelZh:     "R2R节点",
		LabelEn:     "R2R Nodes",
		Icon:        "task",
		Description: "RAG and retrieval nodes",
		NodeTypes: []NodeTypeResponse{
			{
				Key:         "task",
				Type:        "task",
				LabelZh:     "任务节点",
				LabelEn:     "Task Node",
				Icon:        "task",
				TitleZh:     "通用处理",
				TitleEn:     "General task",
				Category:    "r2r",
				Description: "通用任务处理节点",
				Defaults: map[string]interface{}{
					"shape": "rounded",
				},
			},
			{
				Key:         "r2r.search",
				Type:        "r2r.search",
				LabelZh:     "R2R · 检索",
				LabelEn:     "R2R · Search",
				Icon:        "task",
				TitleZh:     "查询知识库",
				TitleEn:     "Query KB",
				Category:    "r2r",
				Description: "从知识库中检索相关内容",
				Schema: map[string]interface{}{
					"required": []string{"query"},
					"properties": map[string]interface{}{
						"query": map[string]interface{}{
							"type":  "string",
							"title": "Query",
						},
					},
				},
				InputTypes:  []string{"string"},
				OutputTypes: []string{"array"},
			},
			{
				Key:         "r2r.rag",
				Type:        "r2r.rag",
				LabelZh:     "R2R · RAG",
				LabelEn:     "R2R · RAG",
				Icon:        "task",
				TitleZh:     "检索增强生成",
				TitleEn:     "RAG",
				Category:    "r2r",
				Description: "使用RAG技术生成答案",
				Schema: map[string]interface{}{
					"required": []string{"query"},
					"properties": map[string]interface{}{
						"query": map[string]interface{}{
							"type":  "string",
							"title": "Query",
						},
						"include_web_search": map[string]interface{}{
							"type":  "boolean",
							"title": "Web Search",
						},
					},
				},
				InputTypes:  []string{"string"},
				OutputTypes: []string{"string"},
			},
			{
				Key:         "r2r.index",
				Type:        "r2r.index",
				LabelZh:     "R2R · 索引",
				LabelEn:     "R2R · Index",
				Icon:        "task",
				TitleZh:     "构建索引",
				TitleEn:     "Build indices",
				Category:    "r2r",
				Description: "为知识库构建索引",
				Schema: map[string]interface{}{
					"required": []string{"collection"},
					"properties": map[string]interface{}{
						"collection": map[string]interface{}{
							"type":  "string",
							"title": "Collection",
						},
					},
				},
			},
			{
				Key:         "r2r.ingest",
				Type:        "r2r.ingest",
				LabelZh:     "R2R · 摄取",
				LabelEn:     "R2R · Ingest",
				Icon:        "task",
				TitleZh:     "导入文档",
				TitleEn:     "Ingest documents",
				Category:    "r2r",
				Description: "导入文档到知识库",
				Schema: map[string]interface{}{
					"required": []string{"collection"},
					"properties": map[string]interface{}{
						"collection": map[string]interface{}{
							"type":  "string",
							"title": "Collection",
						},
					},
				},
			},
			{
				Key:         "r2r.embedding",
				Type:        "r2r.embedding",
				LabelZh:     "R2R · 嵌入",
				LabelEn:     "R2R · Embedding",
				Icon:        "task",
				TitleZh:     "文本向量化",
				TitleEn:     "Text embedding",
				Category:    "r2r",
				Description: "将文本转换为向量嵌入",
				Schema: map[string]interface{}{
					"properties": map[string]interface{}{
						"embedder": map[string]interface{}{
							"type":  "string",
							"title": "Embedder",
						},
						"batch": map[string]interface{}{
							"type":    "number",
							"title":   "Batch",
							"default": 32,
						},
					},
				},
			},
		},
	},
	{
		Key:         "api",
		LabelZh:     "API节点",
		LabelEn:     "API Nodes",
		Icon:        "api",
		Description: "External API integration nodes",
		NodeTypes: []NodeTypeResponse{
			{
				Key:         "api.http.get",
				Type:        "api.http",
				LabelZh:     "HTTP · GET",
				LabelEn:     "HTTP · GET",
				Icon:        "web",
				TitleZh:     "HTTP 请求 (GET)",
				TitleEn:     "HTTP request (GET)",
				Category:    "api",
				Description: "发送HTTP GET请求",
				Schema: map[string]interface{}{
					"required": []string{"url"},
					"properties": map[string]interface{}{
						"url": map[string]interface{}{
							"type":  "string",
							"title": "URL",
						},
						"headers": map[string]interface{}{
							"type":  "object",
							"title": "Headers",
						},
					},
				},
				Defaults: map[string]interface{}{
					"method": "GET",
				},
				InputTypes:  []string{},
				OutputTypes: []string{"object"},
			},
			{
				Key:         "api.http.post",
				Type:        "api.http",
				LabelZh:     "HTTP · POST",
				LabelEn:     "HTTP · POST",
				Icon:        "web",
				TitleZh:     "HTTP 请求 (POST)",
				TitleEn:     "HTTP request (POST)",
				Category:    "api",
				Description: "发送HTTP POST请求",
				Schema: map[string]interface{}{
					"required": []string{"url"},
					"properties": map[string]interface{}{
						"url": map[string]interface{}{
							"type":  "string",
							"title": "URL",
						},
						"headers": map[string]interface{}{
							"type":  "object",
							"title": "Headers",
						},
						"body": map[string]interface{}{
							"type":  "object",
							"title": "Body",
						},
					},
				},
				Defaults: map[string]interface{}{
					"method": "POST",
				},
				InputTypes:  []string{"object"},
				OutputTypes: []string{"object"},
			},
			{
				Key:         "api.slack.chatPost",
				Type:        "api.slack.chatPost",
				LabelZh:     "Slack · chat.post",
				LabelEn:     "Slack · chat.post",
				Icon:        "api",
				TitleZh:     "发送 Slack 消息",
				TitleEn:     "Send Slack message",
				Category:    "api",
				Description: "发送消息到Slack频道",
				Schema: map[string]interface{}{
					"required": []string{"token", "channel", "text"},
					"properties": map[string]interface{}{
						"token": map[string]interface{}{
							"type":      "string",
							"title":     "Token",
							"ui:secret": true,
						},
						"channel": map[string]interface{}{
							"type":  "string",
							"title": "Channel",
						},
						"text": map[string]interface{}{
							"type":       "string",
							"title":      "Text",
							"ui:widget":  "textarea",
						},
					},
				},
				InputTypes:  []string{"string"},
				OutputTypes: []string{"object"},
			},
			{
				Key:         "api.github.issueCreate",
				Type:        "api.github.issueCreate",
				LabelZh:     "GitHub · issue.create",
				LabelEn:     "GitHub · issue.create",
				Icon:        "api",
				TitleZh:     "创建 GitHub Issue",
				TitleEn:     "Create GitHub Issue",
				Category:    "api",
				Description: "在GitHub仓库创建Issue",
				Schema: map[string]interface{}{
					"required": []string{"repo", "token", "title"},
					"properties": map[string]interface{}{
						"repo": map[string]interface{}{
							"type":  "string",
							"title": "owner/repo",
						},
						"token": map[string]interface{}{
							"type":      "string",
							"title":     "Token",
							"ui:secret": true,
						},
						"title": map[string]interface{}{
							"type":  "string",
							"title": "Title",
						},
						"body": map[string]interface{}{
							"type":       "string",
							"title":      "Body",
							"ui:widget":  "textarea",
						},
						"labels": map[string]interface{}{
							"type":  "array",
							"items": map[string]interface{}{"type": "string"},
							"title": "Labels",
						},
					},
				},
			},
		},
	},
	{
		Key:         "mcp",
		LabelZh:     "MCP节点",
		LabelEn:     "MCP Nodes",
		Icon:        "web",
		Description: "Model Context Protocol nodes",
		NodeTypes: []NodeTypeResponse{
			{
				Key:         "mcp.browser.open",
				Type:        "mcp.browser.open",
				LabelZh:     "browser.open",
				LabelEn:     "browser.open",
				Icon:        "web",
				TitleZh:     "打开浏览器",
				TitleEn:     "Open browser",
				Category:    "mcp",
				Description: "打开浏览器并访问指定URL",
				Schema: map[string]interface{}{
					"required": []string{"url"},
					"properties": map[string]interface{}{
						"url": map[string]interface{}{
							"type":  "string",
							"title": "URL",
						},
						"headless": map[string]interface{}{
							"type":    "boolean",
							"title":   "Headless",
							"default": true,
						},
					},
				},
			},
			{
				Key:         "mcp.repo.clone",
				Type:        "mcp.repo.clone",
				LabelZh:     "repo.clone",
				LabelEn:     "repo.clone",
				Icon:        "web",
				TitleZh:     "克隆仓库",
				TitleEn:     "Clone repo",
				Category:    "mcp",
				Description: "克隆Git仓库到本地",
				Schema: map[string]interface{}{
					"required": []string{"url", "dest"},
					"properties": map[string]interface{}{
						"url": map[string]interface{}{
							"type":  "string",
							"title": "Repo URL",
						},
						"dest": map[string]interface{}{
							"type":  "string",
							"title": "Dest Path",
						},
					},
				},
			},
			{
				Key:         "mcp.shell.exec",
				Type:        "mcp.shell.exec",
				LabelZh:     "shell.exec",
				LabelEn:     "shell.exec",
				Icon:        "web",
				TitleZh:     "命令执行",
				TitleEn:     "Exec shell",
				Category:    "mcp",
				Description: "执行Shell命令",
				Schema: map[string]interface{}{
					"required": []string{"command"},
					"properties": map[string]interface{}{
						"command": map[string]interface{}{
							"type":      "string",
							"title":     "Command",
							"ui:widget": "textarea",
						},
						"cwd": map[string]interface{}{
							"type":  "string",
							"title": "CWD",
						},
						"timeout_ms": map[string]interface{}{
							"type":    "number",
							"title":   "Timeout(ms)",
							"default": 60000,
						},
					},
				},
			},
		},
	},
	{
		Key:         "control",
		LabelZh:     "控制节点",
		LabelEn:     "Control Nodes",
		Icon:        "flow",
		Description: "Flow control nodes",
		NodeTypes: []NodeTypeResponse{
			{
				Key:         "flow.start",
				Type:        "flow",
				LabelZh:     "开始",
				LabelEn:     "Start",
				Icon:        "flow",
				TitleZh:     "流程起点",
				TitleEn:     "Flow start",
				Category:    "control",
				Description: "工作流的起始节点",
				Defaults: map[string]interface{}{
					"shape": "circle",
				},
			},
			{
				Key:         "flow.end",
				Type:        "flow",
				LabelZh:     "结束",
				LabelEn:     "End",
				Icon:        "flow",
				TitleZh:     "流程终点",
				TitleEn:     "Flow end",
				Category:    "control",
				Description: "工作流的结束节点",
				Defaults: map[string]interface{}{
					"shape": "pill",
				},
			},
			{
				Key:         "control.if",
				Type:        "control.if",
				LabelZh:     "If",
				LabelEn:     "If",
				Icon:        "flow",
				TitleZh:     "条件判断",
				TitleEn:     "Conditional",
				Category:    "control",
				Description: "根据条件执行不同分支",
				Schema: map[string]interface{}{
					"required": []string{"expression"},
					"properties": map[string]interface{}{
						"expression": map[string]interface{}{
							"type":      "string",
							"title":     "Expression",
							"ui:widget": "code",
						},
						"mode": map[string]interface{}{
							"type": "string",
							"enum": []string{"js", "jq"},
							"title": "Mode",
						},
					},
				},
			},
			{
				Key:         "control.switch",
				Type:        "control.switch",
				LabelZh:     "Switch",
				LabelEn:     "Switch",
				Icon:        "flow",
				TitleZh:     "分支切换",
				TitleEn:     "Branch switch",
				Category:    "control",
				Description: "多分支条件选择",
			},
			{
				Key:         "control.parallel",
				Type:        "control.parallel",
				LabelZh:     "Parallel",
				LabelEn:     "Parallel",
				Icon:        "flow",
				TitleZh:     "并行",
				TitleEn:     "Parallel",
				Category:    "control",
				Description: "并行执行多个分支",
			},
			{
				Key:         "control.delay",
				Type:        "control.delay",
				LabelZh:     "Delay",
				LabelEn:     "Delay",
				Icon:        "flow",
				TitleZh:     "延时",
				TitleEn:     "Delay",
				Category:    "control",
				Description: "延迟执行",
				Schema: map[string]interface{}{
					"required": []string{"ms"},
					"properties": map[string]interface{}{
						"ms": map[string]interface{}{
							"type":    "number",
							"title":   "Delay(ms)",
							"default": 1000,
						},
					},
				},
			},
			{
				Key:         "control.retry",
				Type:        "control.retry",
				LabelZh:     "Retry",
				LabelEn:     "Retry",
				Icon:        "flow",
				TitleZh:     "重试策略",
				TitleEn:     "Retry policy",
				Category:    "control",
				Description: "配置重试策略",
				Schema: map[string]interface{}{
					"required": []string{"retries"},
					"properties": map[string]interface{}{
						"retries": map[string]interface{}{
							"type":    "number",
							"title":   "Retries",
							"default": 3,
						},
						"backoff": map[string]interface{}{
							"type": "string",
							"oneOf": []map[string]interface{}{
								{"const": "fixed", "title": "fixed"},
								{"const": "expo", "title": "expo"},
							},
							"title": "Backoff",
						},
						"delay_ms": map[string]interface{}{
							"type":    "number",
							"title":   "Base Delay(ms)",
							"default": 1000,
						},
					},
				},
			},
			{
				Key:         "trigger.cron",
				Type:        "trigger.cron",
				LabelZh:     "Cron",
				LabelEn:     "Cron",
				Icon:        "flow",
				TitleZh:     "定时触发",
				TitleEn:     "Scheduled trigger",
				Category:    "control",
				Description: "使用Cron表达式定时触发",
				Schema: map[string]interface{}{
					"required": []string{"expr"},
					"properties": map[string]interface{}{
						"expr": map[string]interface{}{
							"type":  "string",
							"title": "CRON",
						},
					},
				},
			},
			{
				Key:         "trigger.webhook",
				Type:        "trigger.webhook",
				LabelZh:     "Webhook",
				LabelEn:     "Webhook",
				Icon:        "api",
				TitleZh:     "Webhook 触发",
				TitleEn:     "Webhook trigger",
				Category:    "control",
				Description: "通过Webhook触发工作流",
				Schema: map[string]interface{}{
					"required": []string{"path"},
					"properties": map[string]interface{}{
						"path": map[string]interface{}{
							"type":  "string",
							"title": "Path",
						},
					},
				},
			},
		},
	},
	{
		Key:         "common",
		LabelZh:     "通用节点",
		LabelEn:     "Common Nodes",
		Icon:        "task",
		Description: "Common utility nodes",
		NodeTypes: []NodeTypeResponse{
			{
				Key:         "db.query",
				Type:        "db.query",
				LabelZh:     "DB · Query",
				LabelEn:     "DB · Query",
				Icon:        "db",
				TitleZh:     "数据库查询",
				TitleEn:     "DB query",
				Category:    "common",
				Description: "执行数据库查询",
				Schema: map[string]interface{}{
					"required": []string{"driver", "url", "sql"},
					"properties": map[string]interface{}{
						"driver": map[string]interface{}{
							"type": "string",
							"enum": []string{"pg", "mysql", "sqlite"},
							"title": "Driver",
						},
						"url": map[string]interface{}{
							"type":  "string",
							"title": "URL",
						},
						"sql": map[string]interface{}{
							"type":      "string",
							"title":     "SQL",
							"ui:widget": "textarea",
						},
						"params": map[string]interface{}{
							"type":  "array",
							"items": map[string]interface{}{"type": "string"},
							"title": "Params",
						},
					},
				},
			},
			{
				Key:         "storage.s3.upload",
				Type:        "storage.s3.upload",
				LabelZh:     "S3 · Upload",
				LabelEn:     "S3 · Upload",
				Icon:        "db",
				TitleZh:     "上传到 S3",
				TitleEn:     "Upload to S3",
				Category:    "common",
				Description: "上传文件到S3存储",
				Schema: map[string]interface{}{
					"required": []string{"bucket", "key"},
					"properties": map[string]interface{}{
						"bucket": map[string]interface{}{
							"type":  "string",
							"title": "Bucket",
						},
						"key": map[string]interface{}{
							"type":  "string",
							"title": "Key",
						},
						"contentType": map[string]interface{}{
							"type":  "string",
							"title": "Content-Type",
						},
						"body": map[string]interface{}{
							"type":      "string",
							"title":     "Body(Base64)",
							"ui:widget": "textarea",
						},
					},
				},
			},
			{
				Key:         "llm.chat",
				Type:        "llm.chat",
				LabelZh:     "LLM · Chat",
				LabelEn:     "LLM · Chat",
				Icon:        "bot",
				TitleZh:     "大模型对话",
				TitleEn:     "LLM chat",
				Category:    "common",
				Description: "调用大语言模型进行对话",
				Schema: map[string]interface{}{
					"required": []string{"model", "prompt"},
					"properties": map[string]interface{}{
						"provider": map[string]interface{}{
							"type": "string",
							"enum": []string{"openai", "claude", "local"},
							"title": "Provider",
						},
						"model": map[string]interface{}{
							"type":  "string",
							"title": "Model",
						},
						"prompt": map[string]interface{}{
							"type":      "string",
							"title":     "Prompt",
							"ui:widget": "textarea",
						},
						"temperature": map[string]interface{}{
							"type":    "number",
							"title":   "Temperature",
							"default": 0.7,
						},
						"max_tokens": map[string]interface{}{
							"type":    "number",
							"title":   "Max tokens",
							"default": 512,
						},
					},
				},
			},
			{
				Key:         "transform.map",
				Type:        "transform.map",
				LabelZh:     "Map",
				LabelEn:     "Map",
				Icon:        "task",
				TitleZh:     "映射",
				TitleEn:     "Map",
				Category:    "common",
				Description: "数据映射转换",
				Schema: map[string]interface{}{
					"required": []string{"expression"},
					"properties": map[string]interface{}{
						"expression": map[string]interface{}{
							"type":      "string",
							"title":     "JS Expression",
							"ui:widget": "code",
						},
					},
				},
			},
			{
				Key:         "script",
				Type:        "script",
				LabelZh:     "Script",
				LabelEn:     "Script",
				Icon:        "task",
				TitleZh:     "脚本执行",
				TitleEn:     "Script",
				Category:    "common",
				Description: "执行自定义脚本",
			},
			{
				Key:         "var",
				Type:        "var",
				LabelZh:     "Variable",
				LabelEn:     "Variable",
				Icon:        "task",
				TitleZh:     "变量",
				TitleEn:     "Variable",
				Category:    "common",
				Description: "定义变量",
			},
			{
				Key:         "notify.email",
				Type:        "notify.email",
				LabelZh:     "Email · Send",
				LabelEn:     "Email · Send",
				Icon:        "web",
				TitleZh:     "发送邮件",
				TitleEn:     "Send email",
				Category:    "common",
				Description: "发送电子邮件通知",
			},
			{
				Key:         "structure.subflow",
				Type:        "structure.subflow",
				LabelZh:     "Subflow",
				LabelEn:     "Subflow",
				Icon:        "flow",
				TitleZh:     "子流程",
				TitleEn:     "Subflow",
				Category:    "common",
				Description: "嵌套子工作流",
			},
		},
	},
	{
		Key:         "skill",
		LabelZh:     "Skill节点",
		LabelEn:     "Skill Nodes",
		Icon:        "bot",
		Description: "Skill execution nodes",
		NodeTypes: []NodeTypeResponse{
			{
				Key:         "skill.execute",
				Type:        "skill.execute",
				LabelZh:     "Skill · 执行",
				LabelEn:     "Skill · Execute",
				Icon:        "bot",
				TitleZh:     "执行 Skill",
				TitleEn:     "Execute Skill",
				Category:    "skill",
				Description: "执行已注册的Skill",
				Schema: map[string]interface{}{
					"required": []string{"skill_id", "input"},
					"properties": map[string]interface{}{
						"skill_id": map[string]interface{}{
							"type":  "string",
							"title": "Skill ID",
						},
						"input": map[string]interface{}{
							"type":  "object",
							"title": "Input Parameters",
						},
						"timeout_ms": map[string]interface{}{
							"type":    "number",
							"title":   "Timeout(ms)",
							"default": 60000,
						},
					},
				},
			},
		},
	},
}

// GetNodeTypeSchemaByType 根据节点类型获取Schema
func GetNodeTypeSchemaByType(nodeType string) (map[string]interface{}, error) {
	for _, category := range NodeTypeDefinitions {
		for _, node := range category.NodeTypes {
			if node.Type == nodeType {
				schema := map[string]interface{}{
					"type":        node.Type,
					"key":         node.Key,
					"label_zh":    node.LabelZh,
					"label_en":    node.LabelEn,
					"icon":        node.Icon,
					"title_zh":    node.TitleZh,
					"title_en":    node.TitleEn,
					"description": node.Description,
					"category":    node.Category,
				}

				if node.Schema != nil {
					schema["schema"] = node.Schema
				}
				if node.Defaults != nil {
					schema["defaults"] = node.Defaults
				}
				if node.InputTypes != nil {
					schema["input_types"] = node.InputTypes
				}
				if node.OutputTypes != nil {
					schema["output_types"] = node.OutputTypes
				}

				return schema, nil
			}
		}
	}
	return nil, nil
}

// GetAllNodeTypes 获取所有节点类型
func GetAllNodeTypes() []NodeTypeCategoryResponse {
	return NodeTypeDefinitions
}

// GetNodeTypeByKey 根据key获取节点类型
func GetNodeTypeByKey(key string) *NodeTypeResponse {
	for _, category := range NodeTypeDefinitions {
		for _, node := range category.NodeTypes {
			if node.Key == key {
				return &node
			}
		}
	}
	return nil
}

// GetNodeTypesByCategory 根据分类获取节点类型
func GetNodeTypesByCategory(category string) []NodeTypeResponse {
	for _, cat := range NodeTypeDefinitions {
		if cat.Key == category {
			return cat.NodeTypes
		}
	}
	return nil
}

// ValidateNodeType 验证节点类型是否有效
func ValidateNodeType(nodeType string) bool {
	for _, category := range NodeTypeDefinitions {
		for _, node := range category.NodeTypes {
			if node.Type == nodeType {
				return true
			}
		}
	}
	return false
}

// NodeTypeToJSON 将节点类型转换为JSON
func NodeTypeToJSON() (string, error) {
	data, err := json.MarshalIndent(NodeTypeDefinitions, "", "  ")
	if err != nil {
		return "", err
	}
	return string(data), nil
}
