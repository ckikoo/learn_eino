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
	// 加载 .env 文件中的环境变量
	godotenv.Load()
}

type UserProfile struct {
	Name      string
	Age       int
	Interests []string
	VipLevel  int
}

func main() {

	ctx := context.Background()

	template := prompt.FromMessages(
		schema.FString,
		schema.SystemMessage("你是一个 智能推荐手"),
		schema.UserMessage(` 用户信息:
Name: {user.Name}
Age: {user.Age}
Interests: {user.Interests}
VipLevel: {user.VipLevel}

请根据以上的信息推荐合适的内容
		`),
	)

	user := UserProfile{
		Name:      "张三",
		Age:       30,
		Interests: []string{"技术", "阅读", "旅行"},
		VipLevel:  5,
	}

	variables := map[string]any{
		"user": user,
	}

	templateMessage, err := template.Format(ctx, variables)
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

	response, err := chatModel.Stream(ctx, templateMessage)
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
