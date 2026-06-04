package main

import (
	"context"
	"eino/common"

	"github.com/cloudwego/eino/components/prompt"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
)

func main() {

	ctx := context.Background()

	chatTemplate := prompt.FromMessages(
		schema.FString,
		schema.SystemMessage("你是我的人工智能助手，协助我完成各种任务。"),
		schema.UserMessage("我的问题是： {input}"),
	)

	model := common.NewClient(ctx)

	chain := compose.NewChain[map[string]any, *schema.Message]()

	chain.
		AppendChatTemplate(chatTemplate).
		AppendChatModel(model)

		//构建编译链
	runable, err := chain.Compile(ctx)
	if err != nil {
		panic("compile chain failed: " + err.Error())
	}

	input := map[string]any{
		"input": "今天天气怎么样？",
	}

	output, err := runable.Invoke(ctx, input)
	if err != nil {
		panic("invoke chain failed: " + err.Error())
	}

	println("AI助手的回答是：", output.Content)
}
