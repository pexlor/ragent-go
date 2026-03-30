package embedding

import "context"

type EmbeddingRequest struct {
	Model string      `json:"model"`
	Input interface{} `json:"input"` // 支持 string 或 []string
}

type EmbeddingResponse struct {
	Data []struct {
		Embedding []float64 `json:"embedding"`
		Index     int       `json:"index"`
		Object    string    `json:"object"`
	} `json:"data"`
}

type EmbeddingClient interface {
	Provider() string
	Embed(ctx context.Context, text string) []float64
	EmbedBatch(ctx context.Context, texts []string) [][]float64
}
