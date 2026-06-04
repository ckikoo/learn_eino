package main

import (
	"context"
	"fmt"

	"github.com/cloudwego/eino-ext/components/model/openai"
	"github.com/cloudwego/eino/schema"
)

func main() {
	ctx := context.Background()

	chatModel, err := openai.NewChatModel(ctx, &openai.ChatModelConfig{
		Model:  "gpt-5.5",
		APIKey: "sk-",
	})

	if err != nil {
		panic(err)
	}

	message := []*schema.Message{
		schema.SystemMessage("You are a helpful assistant."),
		schema.UserMessage("你好，请介绍下一个Eino 框架"),
	}

	response, err := chatModel.Generate(ctx, message)
	if err != nil {
		panic(err)
	}

	fmt.Println(response.Content)
	fmt.Printf("%+v\n", response.ResponseMeta.Usage)

}
