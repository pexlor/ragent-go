package chat

import (
	"context"
	"fmt"
	"ragent/internal/infra/model"
	"testing"
	"time"
)

type testStreamCallback struct {
	contents  []string
	thinkings []string
	completed bool
	err       error
}

func (c *testStreamCallback) OnContent(content string) {
	c.contents = append(c.contents, content)
	fmt.Print(content)
}

func (c *testStreamCallback) OnThinking(thinking string) {
	c.thinkings = append(c.thinkings, thinking)
	fmt.Print(thinking)
}

func (c *testStreamCallback) OnComplete() {
	c.completed = true
	fmt.Println("\n[stream complete]")
}

func (c *testStreamCallback) OnError(err error) {
	c.err = err
	fmt.Printf("\n[stream error] %v\n", err)
}

func TestChat(t *testing.T) {
	cli, err := NewBaiLianChatClient(&model.ModelTarget{
		BaseURL: "https://dashscope.aliyuncs.com/compatible-mode/v1/chat/completions",
		APIKey:  "sk-72683ab6f2174c81bc7d05d13b4c7296",
		Model:   "qwen3.5-plus",
	})
	if err != nil {
		t.Fatalf("failed to create client: %v", err)
	}

	if cli.modelTarget.BaseURL == "" || cli.modelTarget.APIKey == "" || cli.modelTarget.Model == "" {
		t.Skip("skip integration test: BaseURL/APIKey/Model is empty")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	resp, err := cli.Chat(ctx, &ChatRequest{
		Messages: []ChatMessage{
			{
				Role:    "user",
				Content: "你好，介绍一下你自己",
			},
		},
	})
	if err != nil {
		t.Fatalf("chat failed: %v", err)
	}

	if resp == nil {
		t.Fatal("chat response is nil")
	}

	if len(resp.Choices) == 0 {
		t.Fatal("chat response choices is empty")
	}

	fmt.Println(*resp.Choices[0].Message.Content)
}

func TestStreamChat(t *testing.T) {
	cli, err := NewBaiLianChatClient(&model.ModelTarget{
		BaseURL: "https://dashscope.aliyuncs.com/compatible-mode/v1/chat/completions",
		APIKey:  "sk-72683ab6f2174c81bc7d05d13b4c7296",
		Model:   "qwen3.5-plus",
	})
	if err != nil {
		t.Fatalf("failed to create client: %v", err)
	}

	if cli.modelTarget.BaseURL == "" || cli.modelTarget.APIKey == "" || cli.modelTarget.Model == "" {
		t.Skip("skip integration test: BaseURL/APIKey/Model is empty")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Minute)
	defer cancel()

	cb := &testStreamCallback{}
	Thinking := false
	err = cli.StreamChat(ctx, &ChatRequest{
		Messages: []ChatMessage{
			{
				Role:    "user",
				Content: "你好，介绍一下电脑，50字以内",
			},
		},
		Thinking: &Thinking,
	}, cb)
	if err != nil {
		t.Fatalf("stream chat failed: %v", err)
	}

	if cb.err != nil {
		t.Fatalf("stream callback error: %v", cb.err)
	}
}
