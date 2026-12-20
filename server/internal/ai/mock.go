package ai

import (
	"context"
	"crypto/sha256"
	"strings"
)

const mockVectorDim = 8

// MockProvider trả dữ liệu cố định, không gọi mạng, dùng cho test/compile.
type MockProvider struct{}

func NewMockProvider() *MockProvider { return &MockProvider{} }

func (m *MockProvider) Generate(ctx context.Context, req GenerateRequest) (GenerateResponse, error) {
	if err := ctx.Err(); err != nil {
		return GenerateResponse{}, err
	}
	text := "Phản hồi mô phỏng từ MockProvider cho Hỏi SutraApp giai đoạn 2."
	inputTokens := len([]rune(req.System))
	for _, msg := range req.Messages {
		inputTokens += len([]rune(msg.Content))
	}
	return GenerateResponse{
		Text:      text,
		Citations: []Citation{},
		Usage: Usage{
			InputTokens:  inputTokens,
			OutputTokens: len(strings.Fields(text)),
		},
		Model: "mock-generate-v1",
	}, nil
}

func (m *MockProvider) Embed(ctx context.Context, req EmbedRequest) (EmbedResponse, error) {
	if err := ctx.Err(); err != nil {
		return EmbedResponse{}, err
	}
	model := req.Model
	if model == "" {
		model = "mock-embed-v1"
	}
	vectors := make([][]float32, len(req.Inputs))
	for i, input := range req.Inputs {
		sum := sha256.Sum256([]byte(input))
		vec := make([]float32, mockVectorDim)
		for j := 0; j < mockVectorDim; j++ {
			vec[j] = (float32(sum[j]) - 127.5) / 127.5
		}
		vectors[i] = vec
	}
	return EmbedResponse{
		Vectors: vectors,
		Model:   model,
		Usage:   Usage{InputTokens: len(req.Inputs)},
	}, nil
}

var _ AIProvider = (*MockProvider)(nil)
