package main

import (
	"context"
	"fmt"
	"io"

	"github.com/cloudwego/eino-ext/components/model/openai"
	"github.com/cloudwego/eino/schema"
)

func main() {
	ctx := context.Background()

	chatModel, err := openai.NewChatModel(ctx, &openai.ChatModelConfig{
		Model:   "gpt-5.5",
		APIKey:  "sk-",
		BaseURL: "",
	})
	if err != nil {
		panic(err)
	}

	message := []*schema.Message{
		schema.SystemMessage("You are a helpful assistant."),
		schema.UserMessage("你好，请介绍下一个 Eino 框架"),
	}

	response, err := chatModel.Stream(ctx, message)
	if err != nil {
		panic(err)
	}
	defer response.Close()

	var usage *schema.TokenUsage

	for {
		chunk, err := response.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			panic(err)
		}

		fmt.Print(chunk.Content)

		if chunk.ResponseMeta != nil && chunk.ResponseMeta.Usage != nil {
			usage = chunk.ResponseMeta.Usage
		}
	}

	fmt.Println()

	if usage != nil {
		fmt.Printf("PromptTokens: %d\n", usage.PromptTokens)
		fmt.Printf("CompletionTokens: %d\n", usage.CompletionTokens)
		fmt.Printf("TotalTokens: %d\n", usage.TotalTokens)
	} else {
		fmt.Println("未返回 token usage，可能是模型服务/代理不支持 stream usage。")
	}
}
