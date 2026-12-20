package ai

import "context"

// Gói này chỉ chuẩn bị interface cho Hỏi SutraApp (giai đoạn 2) theo ADR 0007.
// MVP không đăng ký route, không gọi mạng, không lưu hội thoại.

type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type Citation struct {
	DoanID    string `json:"doanId"`
	Href      string `json:"href"`
	TrichDoan string `json:"trichDoan,omitempty"`
}

type Usage struct {
	InputTokens  int `json:"inputTokens"`
	OutputTokens int `json:"outputTokens"`
}

type GenerateRequest struct {
	System      string        `json:"system"`
	Messages    []ChatMessage `json:"messages"`
	Temperature float64       `json:"temperature"`
	MaxTokens   int           `json:"maxTokens"`
}

type GenerateResponse struct {
	Text      string     `json:"text"`
	Citations []Citation `json:"citations"`
	Usage     Usage      `json:"usage"`
	Model     string     `json:"model"`
}

type EmbedRequest struct {
	Inputs []string `json:"inputs"`
	Model  string   `json:"model"`
}

type EmbedResponse struct {
	Vectors [][]float32 `json:"vectors"`
	Model   string      `json:"model"`
	Usage   Usage       `json:"usage"`
}

// AIProvider là điểm cắm cho Hỏi SutraApp ở giai đoạn 2.
type AIProvider interface {
	Generate(ctx context.Context, req GenerateRequest) (GenerateResponse, error)
	Embed(ctx context.Context, req EmbedRequest) (EmbedResponse, error)
}
