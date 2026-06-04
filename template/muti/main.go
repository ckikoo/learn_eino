package main

import (
	"context"
	"fmt"
	"io"
	"os"

	"github.com/cloudwego/eino-ext/components/model/openai"
	"github.com/cloudwego/eino/components/prompt"
	"github.com/cloudwego/eino/schema"
	"github.com/joho/godotenv"
)

func init() {
	godotenv.Load()
}

func main() {

	ctx := context.Background()

	template := prompt.FromMessages(
		schema.FString,
		schema.SystemMessage("你是一个 {role}, 你的专长是 {expertise}"),
		schema.UserMessage("我的问题是： {question}"),

		schema.AssistantMessage("我理解了，请问你需要我从哪个方面来回答？", nil),

		schema.UserMessage("请详细说明"),
	)

	variables := map[string]any{
		"role":      "一位经验丰富的架构师",
		"expertise": "微服务架构",
		"question":  "如何设计一个高可用的分布式架构？",
	}

	messages, err := template.Format(ctx, variables)
	if err != nil {
		panic(err)
	}
	chatModel, err := openai.NewChatModel(ctx, &openai.ChatModelConfig{
		Model:   "gpt-5.5",
		APIKey:  os.Getenv("APIKey"),
		BaseURL: os.Getenv("BaseURL"),
	})
	if err != nil {
		panic(err)
	}

	rp, err := chatModel.Stream(ctx, messages)
	if err != nil {
		panic(err)
	}

	for {
		chunk, err := rp.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			panic(err)
		}
		fmt.Printf("%v", chunk.Content)
	}

}
