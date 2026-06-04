package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/cloudwego/eino/compose"
)

func main() {
	ctx := context.Background()

	branchCondition := func(ctx context.Context, input map[string]any) (string, error) {
		language := input["language"].(string)
		language = strings.ToLower(language)

		fmt.Println("检测到语言", language)

		if language == "go" || language == "golang" {
			return "go_branch", nil
		} else if language == "python" {
			return "python_branch", nil
		}
		return "default", nil
	}

	goBranch := compose.InvokableLambda(func(ctx context.Context, input map[string]any) (map[string]any, error) {

		fmt.Println("执行 go 分支")
		input["advice"] = "推荐使用eino框架 开发"
		input["featurs"] = []string{"高性能", "并发支持", "类型安全"}
		return input, nil
	})

	pyBranch := compose.InvokableLambda(func(ctx context.Context, input map[string]any) (map[string]any, error) {

		fmt.Println("执行 py 分支")
		input["advice"] = "推荐使用langchain  开发, 生态丰富"
		input["featurs"] = []string{"生态丰富", "易上手"}
		return input, nil
	})

	defaultBranch := compose.InvokableLambda(func(ctx context.Context, input map[string]any) (map[string]any, error) {

		fmt.Println("执行 default 分支")
		input["advice"] = "建议参考下 该语言的ai 开发库"
		input["featurs"] = []string{"todo"}
		return input, nil
	})

	chain := compose.NewChain[map[string]any, string]()

	chain.AppendLambda(compose.InvokableLambda(func(ctx context.Context, input map[string]any) (map[string]any, error) {
		fmt.Println("载入数据，开始处理")
		return input, nil
	})).AppendBranch(
		compose.NewChainBranch(branchCondition).
			AddLambda("go_branch", goBranch).
			AddLambda("python_branch", pyBranch).
			AddLambda("default", defaultBranch),
	).AppendLambda(compose.InvokableLambda(func(ctx context.Context, input map[string]any) (string, error) {
		return input["task"].(string), nil
	}))

	runnable, err := chain.Compile(ctx)
	if err != nil {
		panic("compile error" + err.Error())
	}

	testCases := []map[string]any{
		{"language": "Go", "task": "开发ai"},
		{"language": "Python", "task": "机器学习"},
		{"language": "o", "task": "b"},
	}

	for _, testCase := range testCases {
		result, err := runnable.Invoke(ctx, testCase)
		if err != nil {
			panic("runnable invoke error" + err.Error())
		}

		fmt.Printf("result: %v\n", result)
	}

}
