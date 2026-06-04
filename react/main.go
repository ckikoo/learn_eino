package main

import (
	"context"
	"eino/common"
	"fmt"
	"time"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/components/tool/utils"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/flow/agent/react"
	"github.com/cloudwego/eino/schema"
)

func main() {
	ctx := context.Background()

	chatModel := common.NewClient(ctx)

	timeTool := utils.NewTool(&schema.ToolInfo{
		Name:        "get_current_time",
		Desc:        "获取当前时间",
		ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{}),
	}, func(ctx context.Context, input map[string]any) (string, error) {

		str := time.Now().Format(time.DateTime)
		return str, nil
	})

	calcTool := utils.NewTool(&schema.ToolInfo{
		Name: "calc",
		Desc: "简单计算器",
		ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{
			"express": {
				Type:     schema.String,
				Desc:     "简单的加减乘除 列如： 1+2",
				Required: true,
			},
		}),
	}, func(ctx context.Context, input map[string]any) (string, error) {
		expr := input["express"].(string)

		fmt.Printf("expr: %v\n", expr)

		return "15", nil
	})

	agent, err := react.NewAgent(ctx, &react.AgentConfig{
		ToolCallingModel: chatModel,
		ToolsConfig: compose.ToolsNodeConfig{
			Tools: []tool.BaseTool{timeTool, calcTool},
		},
	})

	if err != nil {
		panic("build Node err:" + err.Error())
	}

	testCases := []string{
		"当前时间",
		"5+10是多少",
	}

	for _, testCase := range testCases {
		messages := []*schema.Message{
			schema.UserMessage(testCase),
		}

		resp, err := agent.Generate(ctx, messages)
		if err != nil {
			panic("Generate err:" + err.Error())
		}

		fmt.Printf("resp.Content: %v\n", resp.Content)
	}
}
