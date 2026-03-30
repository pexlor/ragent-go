package embedding

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"ragent/internal/framework/log"
	"ragent/internal/infra/model"
)

type BaiLianEmbeddingClient struct {
	logger      log.Logger
	httpClient  *http.Client
	modelTarget *model.ModelTarget
}

func NewBaiLianEmbeddingClient(modelTarget *model.ModelTarget) (*BaiLianEmbeddingClient, error) {
	return &BaiLianEmbeddingClient{
		httpClient:  &http.Client{},
		modelTarget: modelTarget,
	}, nil
}

func (em *BaiLianEmbeddingClient) Provider() string {
	return "bailian"
}

/*
curl --location 'https://dashscope.aliyuncs.com/compatible-mode/v1/embeddings' \
--header "Authorization: Bearer $DASHSCOPE_API_KEY" \
--header 'Content-Type: application/json' \

	--data '{
	    "model": "text-embedding-v4",
	    "input": "衣服的质量杠杠的"
	}'
*/

func (em *BaiLianEmbeddingClient) Embed(ctx context.Context, text string) ([]float64, error) {
	body := EmbeddingRequest{
		Model: em.modelTarget.Model,
		Input: text,
	}
	data, err := json.Marshal(body)
	if err != nil {
		em.logger.Error(ctx, "Failed to marshal request body: %v\n", log.Error(err))
		return nil, err
	}
	httpReq, err := http.NewRequestWithContext(
		ctx,
		"POST",
		em.modelTarget.BaseURL,
		bytes.NewBuffer(data),
	)
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+em.modelTarget.APIKey)

	resp, err := em.httpClient.Do(httpReq)
	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("request failed: %d, %s", resp.StatusCode, string(b))
	}
	var result EmbeddingResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	if len(result.Data) == 0 {
		return nil, fmt.Errorf("empty embedding result")
	}

	vec := result.Data[0].Embedding

	return vec, nil
}

// 这边阿里百炼提供了一个批处理接口但是是异步的
// 目前用字符串列表的形式
func (em *BaiLianEmbeddingClient) EmbedBatch(ctx context.Context, text []string) ([][]float64, error) {
	body := EmbeddingRequest{
		Model: em.modelTarget.Model,
		Input: text,
	}
	data, err := json.Marshal(body)
	if err != nil {
		fmt.Printf("Failed to marshal request body: %v\n", err)
		return nil, err
	}
	httpReq, err := http.NewRequestWithContext(
		ctx,
		"POST",
		em.modelTarget.BaseURL,
		bytes.NewBuffer(data),
	)
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+em.modelTarget.APIKey)

	resp, err := em.httpClient.Do(httpReq)
	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("request failed: %d, %s", resp.StatusCode, string(b))
	}
	var result EmbeddingResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	if len(result.Data) == 0 {
		return nil, fmt.Errorf("empty embedding result")
	}

	allVec := make([][]float64, len(text))
	for _, data := range result.Data {
		allVec = append(allVec, data.Embedding)
	}
	return allVec, nil
}
