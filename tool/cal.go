package main

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
)

type CalculatorTool struct{}

func (t *CalculatorTool) Info(ctx context.Context) (*schema.ToolInfo, error) {
	return &schema.ToolInfo{
		Name: "calculator",
		Desc: "执行基本的数学计算，包括加、减、乘、除",
		ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{
			"operator": {
				Type:     "string",
				Desc:     "运算类型：add(加)、sub(减)、multi(乘)、div(除)",
				Required: true,
			},
			"a": {
				Type:     "number",
				Desc:     "第一个数字",
				Required: true,
			},
			"b": {
				Type:     "number",
				Desc:     "第二个数字",
				Required: true,
			},
		}),
	}, nil
}

type CalculatorParams struct {
	Operator string  `json:"operator"`
	A        float64 `json:"a"`
	B        float64 `json:"b"`
}

type CalculatorResult struct {
	Result float64 `json:"result"`
	Error  string  `json:"error,omitempty"`
}

func (t *CalculatorTool) InvokableRun(
	ctx context.Context,
	argumentsInJSON string,
	opts ...tool.Option,
) (string, error) {
	var params CalculatorParams

	if err := json.Unmarshal([]byte(argumentsInJSON), &params); err != nil {
		return "", fmt.Errorf("参数解析失败: %w", err)
	}

	operator := strings.ToLower(strings.TrimSpace(params.Operator))

	var result CalculatorResult

	switch operator {
	case "add", "+":
		result.Result = params.A + params.B

	case "sub", "-":
		result.Result = params.A - params.B

	case "multi", "mul", "multiply", "*":
		result.Result = params.A * params.B

	case "div", "divide", "/":
		if params.B == 0 {
			result.Error = "除数不能为 0"
			return marshalResult(result)
		}
		result.Result = params.A / params.B

	default:
		result.Error = fmt.Sprintf("不支持的运算类型: %s，可用类型为 add、sub、multi、div", params.Operator)
		return marshalResult(result)
	}

	return marshalResult(result)
}

func marshalResult(result CalculatorResult) (string, error) {
	data, err := json.Marshal(result)
	if err != nil {
		return "", fmt.Errorf("结果序列化失败: %w", err)
	}

	return string(data), nil
}

func main() {
	ctx := context.Background()

	calculator := &CalculatorTool{}

	args := `{
		"operator": "add",
		"a": 10,
		"b": 20
	}`

	result, err := calculator.InvokableRun(ctx, args)
	if err != nil {
		panic(err)
	}

	fmt.Println(result)
}
