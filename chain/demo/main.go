package main

import (
	"context"
	"eino/common"
	"fmt"
	"os"
	"strings"

	"github.com/cloudwego/eino/components/prompt"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
)

type ArticleRequest struct {
	Topic    string
	KeyWords []string
	Length   int
}

func main() {
	ctx := context.Background()

	chatModel := common.NewClient(ctx)

	// 构建流水线
	chain := compose.NewChain[ArticleRequest, string]()

	chain.AppendLambda(compose.InvokableLambda(func(ctx context.Context, req ArticleRequest) (string, error) {
		// 生成文章大纲
		fmt.Println("======生成文章大纲======")

		templateMsg := prompt.FromMessages(schema.FString,
			schema.SystemMessage("你是一个专业的作家，现在要求根据给的关键词写一篇大纲出来"),
			schema.UserMessage("主题：{topic} \\n 关键词：{keyworld}， 生成一个3-5个点的文章大纲"),
		)

		message, _ := templateMsg.Format(ctx, map[string]any{
			"topic":    req.Topic,
			"keyworld": strings.Join(req.KeyWords, ","),
		})

		resp, err := chatModel.Generate(ctx, message)
		if err != nil {
			return "", err
		}

		return resp.Content, nil
	}))

	chain.AppendLambda(compose.InvokableLambda(func(ctx context.Context, input string) (string, error) {
		fmt.Println("======扩写======")

		templateMsg := prompt.FromMessages(schema.FString,
			schema.SystemMessage("你是一个专业的作家， 请根据大纲进行生成，要求内容充实，逻辑清晰"),
			schema.UserMessage("大纲：\\n {input}\\n\\n, 请扩写到800字"),
		)

		message, _ := templateMsg.Format(ctx, map[string]any{"input": input})

		resp, err := chatModel.Generate(ctx, message)
		if err != nil {
			return "", err
		}

		return resp.Content, nil
	}))

	chain.AppendLambda(compose.InvokableLambda(func(ctx context.Context, input string) (string, error) {
		fmt.Println("======润色======")

		templateMsg := prompt.FromMessages(schema.FString,
			schema.SystemMessage("你是一个专业的作家， 请对这篇文章进行润色，使其更加流畅、生动"),
			schema.UserMessage("文章： {input}， 请对其进行润色优化"),
		)

		message, _ := templateMsg.Format(ctx, map[string]any{"input": input})

		resp, err := chatModel.Generate(ctx, message)
		if err != nil {
			return "", err
		}

		return resp.Content, nil
	}))

	chain.AppendLambda(compose.InvokableLambda(func(ctx context.Context, input string) (string, error) {
		fmt.Println("======格式化======")

		templateMsg := prompt.FromMessages(schema.FString,
			schema.SystemMessage("你是一个专业的作家， 请对这篇文章进行格式化，要求开头空两格，符合作文要求"),
			schema.UserMessage("文章： {input}"),
		)

		message, _ := templateMsg.Format(ctx, map[string]any{"input": input})

		resp, err := chatModel.Generate(ctx, message)
		if err != nil {
			return "", err
		}

		return resp.Content, nil
	}))

	runnable, err := chain.Compile(ctx)
	if err != nil {
		panic("compile err:" + err.Error())
	}

	art := ArticleRequest{
		Topic:    "升",
		KeyWords: []string{"妈妈", "我生病", "没雨伞", "诊所没开，达不到车，背我去医院"},
		Length:   800,
	}

	res, err := runnable.Invoke(ctx, art)
	if err != nil {
		panic("Invoke err:" + err.Error())
	}

	err = os.WriteFile("art.txt", []byte(res), 0644)
	if err != nil {
		panic("WriteFile err:" + err.Error())
	}

}
