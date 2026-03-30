package chat

import (
	"context"
	"fmt"
	"ragent/internal/infra/model"
)

/*
	统一模型接口和参数
*/

type ChatRequest struct {
	Messages    []ChatMessage
	Temperature *float64
	TopP        *float64
	TopK        *int
	MaxTokens   *int
	Thinking    *bool
}

type ChatResponse struct {
	Model   string   `json:"model"`
	ID      string   `json:"id"`
	Object  string   `json:"object"`
	Created int64    `json:"created"`
	Choices []Choice `json:"choices"`
	Usage   Usage    `json:"usage"`
}

type Choice struct {
	Message      Message `json:"message"`
	Index        int     `json:"index"`
	Delta        Message `json:"delta"`
	FinishReason string  `json:"finish_reason"`
}

type Message struct {
	Role      string  `json:"role"`
	Content   *string `json:"content"`
	Reasoning *string `json:"reasoning_content"`
}

type Usage struct {
	TotalTokens        int                `json:"total_tokens"`
	CompletionTokens   int                `json:"completion_tokens"`
	PromptTokens       int                `json:"prompt_tokens"`
	PromptTokenDetails PromptTokenDetails `json:"prompt_tokens_details"`
}

type PromptTokenDetails struct {
	CachedTokens int `json:"cached_tokens"`
}

type StreamCallback interface {
	OnThinking(content string)
	OnContent(content string)
	OnComplete()
	OnError(err error)
}

/*
	提供模型供应商统一访问接口
*/

type ChatClient interface {
	// 获取模型服务商名字
	ProviderName() Provider

	// 同步聊天方法
	Chat(ctx context.Context, req *ChatRequest) (*ChatResponse, error)

	// 流式聊天方法
	StreamChat(ctx context.Context, req *ChatRequest, cb StreamCallback) error
}

func NewChatClient(provider Provider, modelTarget *model.ModelTarget) (ChatClient, error) {
	switch provider {
	case ProviderBaiLian:
		return NewBaiLianChatClient(modelTarget)
	default:
		return nil, fmt.Errorf("unsupported provider: %s", provider)
	}
}
