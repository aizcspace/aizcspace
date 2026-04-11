package content

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"gaas-platform/backend/internal/marketing/types"
)

// LLMClient LLM客户端接口
type LLMClient interface {
	ChatCompletion(ctx context.Context, messages []Message, model string) (*ChatResponse, error)
}

// Message 聊天消息
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// ChatResponse 聊天响应
type ChatResponse struct {
	Content string `json:"content"`
	Tokens  int    `json:"tokens"`
}

// ImageGenerator 图片生成器接口
type ImageGenerator interface {
	Generate(ctx context.Context, prompt string, width, height int) (*ImageResponse, error)
}

// ImageResponse 图片响应
type ImageResponse struct {
	ImageURL string `json:"image_url"`
}

// Generator AI内容生成器
type Generator struct {
	llmClient   LLMClient
	imageGen    ImageGenerator
	logger      *slog.Logger
}

// NewGenerator 创建新的内容生成器
func NewGenerator(llmClient LLMClient, imageGen ImageGenerator, logger *slog.Logger) *Generator {
	if logger == nil {
		logger = slog.Default()
	}
	return &Generator{
		llmClient: llmClient,
		imageGen:  imageGen,
		logger:    logger,
	}
}

// GenerateCopy 生成营销文案
func (g *Generator) GenerateCopy(ctx context.Context, req *types.GenerateCopyRequest) (*types.GenerateCopyResponse, error) {
	g.logger.Info("generating marketing copy", "product", req.ProductName, "type", req.ProductType)

	// 构建提示词
	prompt := g.buildCopyPrompt(req)

	messages := []Message{
		{
			Role:    "system",
			Content: "You are a professional marketing copywriter with expertise in creating compelling, conversion-focused marketing content.",
		},
		{
			Role:    "user",
			Content: prompt,
		},
	}

	// 调用LLM
	resp, err := g.llmClient.ChatCompletion(ctx, messages, "gpt-4")
	if err != nil {
		g.logger.Error("failed to generate copy", "error", err)
		return nil, fmt.Errorf("failed to generate copy: %w", err)
	}

	return &types.GenerateCopyResponse{
		Content: resp.Content,
		Tokens:  resp.Tokens,
	}, nil
}

// buildCopyPrompt 构建文案生成提示词
func (g *Generator) buildCopyPrompt(req *types.GenerateCopyRequest) string {
	tone := req.Tone
	if tone == "" {
		tone = "professional"
	}

	maxWords := req.MaxWords
	if maxWords == 0 {
		maxWords = 200
	}

	prompt := fmt.Sprintf(`Create compelling marketing copy for the following product:

Product Name: %s
Product Type: %s
Target Audience: %s
Marketing Goal: %s
Tone: %s
Maximum Words: %d`,
		req.ProductName, req.ProductType, req.TargetAudience, req.Goal, tone, maxWords)

	if len(req.Keywords) > 0 {
		keywordsJSON, _ := json.Marshal(req.Keywords)
		prompt += fmt.Sprintf("\nKeywords to include: %s", string(keywordsJSON))
	}

	prompt += `

Requirements:
1. Hook the reader in the first sentence
2. Highlight key benefits, not just features
3. Use emotional triggers and persuasive language
4. Include a clear call-to-action (CTA)
5. Keep it concise and impactful
6. Match the specified tone throughout
7. Stay within the word limit

Generate the marketing copy now:`

	return prompt
}

// GeneratePoster 生成营销海报
func (g *Generator) GeneratePoster(ctx context.Context, req *types.GeneratePosterRequest) (*types.GeneratePosterResponse, error) {
	g.logger.Info("generating marketing poster", "product", req.ProductName)

	// 1. 生成海报文案
	copyReq := &types.GenerateCopyRequest{
		ProductName:    req.ProductName,
		ProductType:    req.ProductType,
		TargetAudience: req.TargetAudience,
		Goal:           "attract attention and drive engagement",
		Tone:           "bold",
		MaxWords:       50,
	}

	copyResp, err := g.GenerateCopy(ctx, copyReq)
	if err != nil {
		return nil, err
	}

	// 2. 生成海报图片
	style := req.Style
	if style == "" {
		style = "modern and professional"
	}

	imagePrompt := fmt.Sprintf("Marketing poster for %s, %s style, high quality, professional design, eye-catching, suitable for social media advertising",
		req.ProductName, style)

	imageResp, err := g.imageGen.Generate(ctx, imagePrompt, 1024, 1024)
	if err != nil {
		g.logger.Error("failed to generate poster image", "error", err)
		// 如果图片生成失败，仍然返回文案
		return &types.GeneratePosterResponse{
			PosterURL: "",
			Copy:      copyResp.Content,
		}, nil
	}

	return &types.GeneratePosterResponse{
		PosterURL: imageResp.ImageURL,
		Copy:      copyResp.Content,
	}, nil
}

// GenerateEmail 生成营销邮件
func (g *Generator) GenerateEmail(ctx context.Context, req *types.GenerateCopyRequest) (*types.GenerateCopyResponse, error) {
	g.logger.Info("generating marketing email", "product", req.ProductName)

	prompt := fmt.Sprintf(`Write a marketing email for the following product:

Product Name: %s
Product Type: %s
Target Audience: %s
Goal: %s
Tone: %s

Structure:
1. Subject line (compelling, under 50 characters)
2. Preheader text (under 100 characters)
3. Opening hook
4. Value proposition
5. Social proof or benefits
6. Call-to-action
7. P.S. line (optional but recommended)

Requirements:
- Personal and engaging tone
- Mobile-friendly formatting
- Clear CTA button text
- Urgency or scarcity elements where appropriate`,
		req.ProductName, req.ProductType, req.TargetAudience, req.Goal, req.Tone)

	messages := []Message{
		{
			Role:    "system",
			Content: "You are an expert email marketing copywriter specializing in high-conversion email campaigns.",
		},
		{
			Role:    "user",
			Content: prompt,
		},
	}

	resp, err := g.llmClient.ChatCompletion(ctx, messages, "gpt-4")
	if err != nil {
		return nil, fmt.Errorf("failed to generate email: %w", err)
	}

	return &types.GenerateCopyResponse{
		Content: resp.Content,
		Tokens:  resp.Tokens,
	}, nil
}

// GenerateSocialPost 生成社交媒体帖子
func (g *Generator) GenerateSocialPost(ctx context.Context, platform types.SocialPlatform, req *types.GenerateCopyRequest) (*types.GenerateCopyResponse, error) {
	g.logger.Info("generating social post", "product", req.ProductName, "platform", platform)

	var platformSpecific string
	switch platform {
	case types.PlatformTwitter:
		platformSpecific = "- Maximum 280 characters\n- Use relevant hashtags (2-3 max)\n- Engaging and concise"
	case types.PlatformLinkedIn:
		platformSpecific = "- Professional tone\n- Can be longer form (up to 3000 characters)\n- Focus on business value\n- Use 3-5 relevant hashtags"
	case types.PlatformDiscord:
		platformSpecific = "- Community-focused\n- Conversational tone\n- Can include emojis\n- Keep it brief and engaging"
	case types.PlatformTelegram:
		platformSpecific = "- Direct and informative\n- Can use formatting (bold, italic)\n- Include links if relevant\n- Clear CTA"
	default:
		platformSpecific = "- Platform-appropriate tone\n- Engaging and shareable\n- Clear call-to-action"
	}

	prompt := fmt.Sprintf(`Create a %s post for the following product:

Product Name: %s
Product Type: %s
Target Audience: %s
Goal: %s
Tone: %s

Platform-Specific Guidelines:
%s

Generate the post now:`,
		platform, req.ProductName, req.ProductType, req.TargetAudience, req.Goal, req.Tone, platformSpecific)

	messages := []Message{
		{
			Role:    "system",
			Content: fmt.Sprintf("You are a social media expert specializing in %s content creation.", platform),
		},
		{
			Role:    "user",
			Content: prompt,
		},
	}

	resp, err := g.llmClient.ChatCompletion(ctx, messages, "gpt-4")
	if err != nil {
		return nil, fmt.Errorf("failed to generate social post: %w", err)
	}

	return &types.GenerateCopyResponse{
		Content: resp.Content,
		Tokens:  resp.Tokens,
	}, nil
}

// EnhanceCopy 优化现有文案
func (g *Generator) EnhanceCopy(ctx context.Context, originalCopy string, enhancementType string) (*types.GenerateCopyResponse, error) {
	g.logger.Info("enhancing copy", "type", enhancementType)

	var instruction string
	switch enhancementType {
	case "more_persuasive":
		instruction = "Make this copy more persuasive and compelling while maintaining the core message."
	case "shorter":
		instruction = "Make this copy more concise and impactful while keeping the key points."
	case "more_professional":
		instruction = "Rewrite this copy with a more professional and formal tone."
	case "more_casual":
		instruction = "Rewrite this copy with a more casual and friendly tone."
	case "add_urgency":
		instruction = "Add urgency and scarcity elements to this copy without being aggressive."
	default:
		instruction = "Improve this marketing copy to make it more effective and engaging."
	}

	prompt := fmt.Sprintf(`%s

Original Copy:
%s

Enhanced Version:`, instruction, originalCopy)

	messages := []Message{
		{
			Role:    "system",
			Content: "You are a professional copy editor specializing in marketing content optimization.",
		},
		{
			Role:    "user",
			Content: prompt,
		},
	}

	resp, err := g.llmClient.ChatCompletion(ctx, messages, "gpt-4")
	if err != nil {
		return nil, fmt.Errorf("failed to enhance copy: %w", err)
	}

	return &types.GenerateCopyResponse{
		Content: resp.Content,
		Tokens:  resp.Tokens,
	}, nil
}
