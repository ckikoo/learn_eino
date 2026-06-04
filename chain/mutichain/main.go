package main

import (
	"context"
	"eino/common"
	"fmt"
	"strings"

	"github.com/cloudwego/eino/components/prompt"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
)

func main() {
	ctx := context.Background()

	model := common.NewClient(ctx)

	chain := compose.NewChain[string, string]()
	chain.AppendLambda(compose.InvokableLambda(func(ctx context.Context, rawText string) (string, error) {
		fmt.Println("=====数据清洗====")
		res := strings.TrimSpace(rawText)

		return res, nil
	})).AppendLambda(compose.InvokableLambda(func(ctx context.Context, text string) (map[string]any, error) {
		fmt.Println("=====转为ai 输入====")

		return map[string]any{
			"input": text,
		}, nil
	})).
		// ai 分析
		AppendGraph(func() *compose.Chain[map[string]any, *schema.Message] {
			analysisChan := compose.NewChain[map[string]any, *schema.Message]()

			template := prompt.FromMessages(
				schema.FString,
				schema.SystemMessage("你是一个文本分析专家，请分析下面的关键信息，主题和情感"),
				schema.UserMessage("{input}"),
			)

			analysisChan.AppendChatTemplate(template)
			analysisChan.AppendChatModel(model)

			return analysisChan
		}()).AppendLambda(compose.InvokableLambda(func(ctx context.Context, input *schema.Message) (string, error) {
		return input.Content, nil
	}))

	runable, err := chain.Compile(ctx)
	if err != nil {
		panic("chain compile errro" + err.Error())
	}

	input := "最近公司推出的新产品在市场上反响不错，用户普遍认为功能实用、界面简洁，客服响应速度也比以前更快。不过，也有一部分用户反馈价格偏高，希望后续能推出更灵活的套餐。整体来看，产品口碑积极，核心竞争力正在增强。"

	res, err := runable.Invoke(ctx, input)
	if err != nil {
		panic("invoke error" + err.Error())
	}

	fmt.Printf("res: %v\n", res)
}
