package main

import (
	"context"
	"eino/common"
	"fmt"

	"github.com/cloudwego/eino/components/prompt"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
)

func main() {
	ctx := context.Background()

	model := common.NewClient(ctx)

	parallel := compose.NewParallel()

	parallel.AddLambda("keywords", compose.InvokableLambda(func(ctx context.Context, input map[string]any) (string, error) {
		fmt.Println("并行1：提取关键词")

		template := prompt.FromMessages(schema.FString,
			schema.SystemMessage("请提取文本中的关键词，并用、分开"),
			schema.UserMessage("{input}"),
		)

		messages, err := template.Format(ctx, input)
		if err != nil {
			return "", err
		}

		resp, err := model.Generate(ctx, messages)
		if err != nil {
			return "", err
		}

		return resp.Content, nil
	}))

	parallel.AddLambda("sentiment", compose.InvokableLambda(func(ctx context.Context, input map[string]any) (string, error) {
		fmt.Println("并行2：情感分析")

		template := prompt.FromMessages(schema.FString,
			schema.SystemMessage("请分析文本的情感倾向（正面/负面）"),
			schema.UserMessage("{input}"),
		)

		messages, err := template.Format(ctx, input)
		if err != nil {
			return "", err
		}

		resp, err := model.Generate(ctx, messages)
		if err != nil {
			return "", err
		}

		return resp.Content, nil
	}))

	parallel.AddLambda("summary", compose.InvokableLambda(func(ctx context.Context, input map[string]any) (string, error) {
		fmt.Println("并行3：摘要")

		template := prompt.FromMessages(schema.FString,
			schema.SystemMessage("请用一句话生成文本内容总结"),
			schema.UserMessage("{input}"),
		)

		messages, err := template.Format(ctx, input)
		if err != nil {
			return "", err
		}

		resp, err := model.Generate(ctx, messages)
		if err != nil {
			return "", err
		}

		return resp.Content, nil
	}))

	chain := compose.NewChain[string, map[string]any]()

	chain.AppendLambda(compose.InvokableLambda(func(ctx context.Context, text string) (map[string]any, error) {
		return map[string]any{
			"input": text,
		}, nil
	})).AppendParallel(parallel).
		AppendLambda(compose.InvokableLambda(func(ctx context.Context, result map[string]any) (map[string]any, error) {
			fmt.Println("==== 所有任务完成====")
			return result, nil
		}))

	runnable, err := chain.Compile(ctx)
	if err != nil {
		panic("compile error" + err.Error())
	}

	str := "最近一家连锁咖啡品牌推出了新的会员系统，用户可以通过消费积分兑换饮品和周边产品。上线第一周，平台注册人数增长明显，不少用户认为活动规则清晰、兑换流程方便，也有人反馈部分门店库存不足，热门商品很快被换完。总体来看，这次会员系统提升了用户参与度，但后续还需要优化库存管理和活动节奏。"
	res, err := runnable.Invoke(ctx, str)
	if err != nil {
		panic("invoke error" + err.Error())
	}

	fmt.Printf("res: %v\n", res)
}
