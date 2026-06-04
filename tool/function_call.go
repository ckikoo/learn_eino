package main

import (
	"context"
	"eino/common"
	"fmt"
	"log"
	"time"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/components/tool/utils"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
)

func main() {
	ctx := context.Background()
	timeTool := utils.NewTool(&schema.ToolInfo{
		Name:        "get_time",
		Desc:        "获取当前时间",
		ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{}),
	}, func(ctx context.Context, input map[string]any) (string, error) {
		return time.Now().Format(time.DateTime), nil
	})

	calcTool := utils.NewTool(&schema.ToolInfo{
		Name: "calc",
		Desc: "执行数学计算",
		ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{
			"expression": {
				Type:     "string",
				Desc:     "数学表达式，例如：10+20",
				Required: true,
			},
		}),
	}, func(ctx context.Context, params map[string]any) (string, error) {
		fmt.Printf("params: %v\n", params)
		return "30", nil
	})

	chatModel := common.NewClient(ctx)

	toolsNode, err := compose.NewToolNode(ctx, &compose.ToolsNodeConfig{
		Tools: []tool.BaseTool{timeTool, calcTool},
	})

	if err != nil {
		log.Fatal(err)
	}

	timeToolInfo, _ := timeTool.Info(ctx)
	calcToolInfo, _ := calcTool.Info(ctx)

	toolInfos := []*schema.ToolInfo{timeToolInfo, calcToolInfo}

	testCases := []string{
		// "现在几点了",
		"1+20",
	}

	for _, q := range testCases {
		messages := []*schema.Message{
			schema.UserMessage(q),
		}

		resp, err := chatModel.Generate(ctx, messages, model.WithTools(toolInfos))
		if err != nil {
			log.Fatalf("err: %w", err)
		}

		fmt.Printf("resp: %+v\n", resp)

		for _, toolCall := range resp.ToolCalls {
			fmt.Printf("使用工具 ：%s\n", toolCall.Function.Name)
			fmt.Printf("参数 ：%s\n", toolCall.Function.Arguments)

			toolResult, err := toolsNode.Invoke(ctx, resp)
			if err != nil {
				fmt.Printf("实用工具失败 ：%s\n", err.Error())
				continue
			}

			fmt.Printf("结果: %+v\n", toolResult)
		}

	}
}
