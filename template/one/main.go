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

func main() {

	ctx := context.Background()

	template := prompt.FromMessages(
		schema.FString,
		schema.SystemMessage("你是一个 {role}"),
		schema.UserMessage("{question}"),
	)

	varibales := map[string]any{
		"role":     "有用的助手",
		"question": "你好，请介绍下一个 go aigc  视频生成，并且给出一些示例代码。 以及相关的提示词优化原理。",
	}

	templateMessage, err := template.Format(ctx, varibales)
	if err != nil {
		panic(err)
	}

	fmt.Printf("templateMessage: %v\n", templateMessage)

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
