package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/cloudwego/eino/compose"
)

func main() {

	ctx := context.Background()

	chain := compose.NewChain[string, string]()

	chain.
		AppendLambda(compose.InvokableLambda(func(ctx context.Context, input string) (string, error) {
			fmt.Printf("步骤1： 输入== %s ", input)

			result := strings.ToUpper(input)

			fmt.Printf("步骤1： 输出== %s ", result)

			return result, nil
		})).
		AppendLambda(compose.InvokableLambda(func(ctx context.Context, input string) (string, error) {
			fmt.Printf("步骤2： 输出== %s ", input)

			input = "hhhh" + input

			return input, nil
		}))

		//构建编译链
	runable, err := chain.Compile(ctx)
	if err != nil {
		panic("compile chain failed: " + err.Error())
	}

	res, err := runable.Invoke(ctx, "demo")
	if err != nil {
		panic("compile Invoke failed: " + err.Error())
	}
	fmt.Printf("res: %v\n", res)
}
