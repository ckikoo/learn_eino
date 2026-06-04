package main

import (
	"context"
	"eino/common"
	"encoding/json"
	"fmt"
	"math"
	"time"

	"github.com/cloudwego/eino/adk"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/components/tool/utils"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
	"github.com/joho/godotenv"
)

func init() {
	_ = godotenv.Load()
}

func main() {
	ctx := context.Background()

	chatModel := common.NewClient(ctx)

	timeTool := utils.NewTool(&schema.ToolInfo{
		Name:        "get_current_time",
		Desc:        "获取当前本地时间。当用户询问现在几点、今天日期、当前时间时使用。",
		ParamsOneOf: nil,
	}, func(ctx context.Context, input map[string]any) (string, error) {
		now := time.Now().Format("2006-01-02 15:04:05")
		return fmt.Sprintf("当前时间是：%s", now), nil
	})

	calcTool := utils.NewTool(&schema.ToolInfo{
		Name: "calculate",
		Desc: "执行简单四则运算。支持 add/sub/mul/div/pow。",
		ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{
			"a": {
				Type:     schema.Number,
				Desc:     "第一个数字",
				Required: true,
			},
			"b": {
				Type:     schema.Number,
				Desc:     "第二个数字",
				Required: true,
			},
			"op": {
				Type:     schema.String,
				Desc:     "运算类型：add 加法，sub 减法，mul 乘法，div 除法，pow 幂运算",
				Enum:     []string{"add", "sub", "mul", "div", "pow"},
				Required: true,
			},
		}),
	}, func(ctx context.Context, input map[string]any) (string, error) {
		a, ok := toFloat64(input["a"])
		if !ok {
			return "", fmt.Errorf("参数 a 不是数字")
		}

		b, ok := toFloat64(input["b"])
		if !ok {
			return "", fmt.Errorf("参数 b 不是数字")
		}

		op, _ := input["op"].(string)

		var result float64
		switch op {
		case "add":
			result = a + b
		case "sub":
			result = a - b
		case "mul":
			result = a * b
		case "div":
			if b == 0 {
				return "", fmt.Errorf("除数不能为 0")
			}
			result = a / b
		case "pow":
			result = math.Pow(a, b)
		default:
			return "", fmt.Errorf("不支持的运算类型：%s", op)
		}

		return fmt.Sprintf("计算结果：%v", result), nil
	})

	agent, err := adk.NewChatModelAgent(ctx, &adk.ChatModelAgentConfig{
		Name:        "simple_tool_agent",
		Description: "一个可以查询当前时间并进行简单计算的 Agent",
		Instruction: "你是一个简洁的助手。遇到时间问题使用 get_current_time，遇到计算问题使用 calculate。",
		Model:       chatModel,
		ToolsConfig: adk.ToolsConfig{
			ToolsNodeConfig: compose.ToolsNodeConfig{
				Tools: []tool.BaseTool{
					timeTool,
					calcTool,
				},
			},
		},
	})
	if err != nil {
		panic(err)
	}

	runner := adk.NewRunner(ctx, adk.RunnerConfig{
		Agent:           agent,
		EnableStreaming: false,
	})
	var finalAnswer string
	iter := runner.Query(ctx, "现在几点？顺便帮我算一下 12.5 乘以 8")
	for {
		event, ok := iter.Next()
		if !ok {
			break
		}

		msg, _, err := adk.GetMessage(event)
		if err != nil || msg == nil || msg.Content == "" {
			continue
		}

		if msg.Role == schema.Assistant {
			finalAnswer = msg.Content
		}
	}

	fmt.Printf("finalAnswer: %v\n", finalAnswer)
}

func toFloat64(v any) (float64, bool) {
	switch n := v.(type) {
	case float64:
		return n, true
	case float32:
		return float64(n), true
	case int:
		return float64(n), true
	case int64:
		return float64(n), true
	case json.Number:
		f, err := n.Float64()
		return f, err == nil
	default:
		return 0, false
	}
}
