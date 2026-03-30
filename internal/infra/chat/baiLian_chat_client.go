package chat

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"ragent/internal/infra/model"
	"strings"
)

type BaiLianChatClient struct {
	// logger      Logger 添加日志服务
	httpClient  *http.Client
	modelTarget *model.ModelTarget
}

func NewBaiLianChatClient(modelTarget *model.ModelTarget) (*BaiLianChatClient, error) {
	return &BaiLianChatClient{
		httpClient:  &http.Client{},
		modelTarget: modelTarget,
	}, nil
}

func (bl *BaiLianChatClient) ProviderName() Provider {
	return ProviderBaiLian
}

func buildMesages(msgs []ChatMessage) []map[string]interface{} {
	var messages []map[string]interface{}
	for _, msg := range msgs {
		messages = append(messages, map[string]interface{}{
			"role":    msg.Role,
			"content": msg.Content,
		})
	}
	return messages
}

func (bl *BaiLianChatClient) buildRequestBody(req ChatRequest, stream bool) map[string]interface{} {
	body := map[string]interface{}{
		"model":    bl.modelTarget.Model,
		"messages": buildMesages(req.Messages),
	}
	if stream {
		body["stream"] = true
	}
	if req.Temperature != nil {
		body["temperature"] = *req.Temperature
	}
	if req.TopP != nil {
		body["top_p"] = *req.TopP
	}
	if req.TopK != nil {
		body["top_k"] = *req.TopK
	}
	if req.MaxTokens != nil {
		body["max_tokens"] = *req.MaxTokens
	}
	if stream && req.Thinking != nil && *req.Thinking {
		body["enable_thinking"] = true
	}
	return body
}

func (bl *BaiLianChatClient) extractChatContent(resp *http.Response) (*ChatResponse, error) {
	defer resp.Body.Close()

	var chatResponse ChatResponse
	if err := json.NewDecoder(resp.Body).Decode(&chatResponse); err != nil {
		return nil, fmt.Errorf("failed to decode chat response: %w", err)
	}
	return &chatResponse, nil
}

func (bl *BaiLianChatClient) Chat(ctx context.Context, req *ChatRequest) (*ChatResponse, error) {
	// 构建参数
	body := bl.buildRequestBody(*req, false)
	data, err := json.Marshal(body)
	if err != nil {
		fmt.Printf("Failed to marshal request body: %v\n", err)
		return nil, err
	}
	httpReq, err := http.NewRequestWithContext(
		ctx,
		"POST",
		bl.modelTarget.BaseURL,
		bytes.NewBuffer(data),
	)
	if err != nil {
		fmt.Printf("Failed to create HTTP request: %v\n", err)
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+bl.modelTarget.APIKey)
	// 发起请求
	resp, err := bl.httpClient.Do(httpReq)
	if err != nil {
		fmt.Printf("Failed to send HTTP request: %v\n", err)
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		fmt.Printf("Received non-OK HTTP status: %s, body: %s\n", resp.Status, string(bodyBytes))
		return nil, fmt.Errorf("non-OK HTTP status: %s, body: %s", resp.Status, string(bodyBytes))
	}
	// 解析响应
	return bl.extractChatContent(resp)
}

func (bl *BaiLianChatClient) StreamChat(ctx context.Context, req *ChatRequest, cb StreamCallback) error {
	// 构建参数
	body := bl.buildRequestBody(*req, true)
	data, err := json.Marshal(body)
	if err != nil {
		fmt.Printf("Failed to marshal request body: %v\n", err)
		return err
	}
	httpReq, err := http.NewRequestWithContext(
		ctx,
		"POST",
		bl.modelTarget.BaseURL,
		bytes.NewBuffer(data),
	)
	if err != nil {
		fmt.Printf("Failed to create HTTP request: %v\n", err)
		return err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "text/event-stream")
	httpReq.Header.Set("Authorization", "Bearer "+bl.modelTarget.APIKey)
	// 发起请求
	resp, err := bl.httpClient.Do(httpReq)
	if err != nil {
		fmt.Printf("Failed to send HTTP request: %v\n", err)
		return err
	}
	if resp.StatusCode != http.StatusOK {
		defer resp.Body.Close()
		bodyBytes, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("non-OK HTTP status: %s, body: %s", resp.Status, string(bodyBytes))
	}
	// 解析响应
	handleStream(resp, cb)
	return nil
}

func handleStream(resp *http.Response, cb StreamCallback) {
	defer resp.Body.Close()
	reader := bufio.NewReader(resp.Body)
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			if err == io.EOF {
				cb.OnComplete()
				return
			}
			cb.OnError(err)
			return
		}
		// Process the line (this is a simplified example)
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "data:") {
			data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
			parseEvent(data, cb)
		}
	}
}

func parseEvent(data string, cb StreamCallback) {
	if data == "[DONE]" {
		cb.OnComplete()
		return
	}

	var obj ChatResponse
	json.Unmarshal([]byte(data), &obj)

	choices := obj.Choices
	delta := choices[0].Delta
	if delta.Reasoning != nil {
		cb.OnThinking(*delta.Reasoning)
	}

	if delta.Content != nil {
		cb.OnContent(*delta.Content)
	}
}
