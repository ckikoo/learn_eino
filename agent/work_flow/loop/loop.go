// 按照顺序执行agent
package main

import (
	"context"
	"eino/common"
	"fmt"

	"github.com/cloudwego/eino/adk"
	"github.com/joho/godotenv"
)

func init() {
	_ = godotenv.Load()
}

func main() {
	ctx := context.Background()

	chatModel := common.NewClient(ctx)

	mainAgent, err := adk.NewChatModelAgent(ctx, &adk.ChatModelAgentConfig{
		Name:        "MainAgent",
		Description: "负责生成初步解决方案",
		Instruction: `你是一个问题解决专家，根据用户问题申城详细的解决方案，如果解决方案需要改进，请说明需要改进的地方`,
		Model:       chatModel,
		OutputKey:   "solution",
	})

	if err != nil {
		panic(err)
	}

	critiqueAgent, err := adk.NewChatModelAgent(ctx, &adk.ChatModelAgentConfig{
		Name:        "critiqueAgent",
		Description: "负责生成初步解决方案",
		Instruction: `你是一个问题质量审查转接，请审查解决方案的质量，提供改进建议，如果解决方案一斤足够号，请说明"解决方案已完善，无需进一步修改。" 可以使用{solution}来获取当前的解决方案`,
		Model:       chatModel,
		OutputKey:   "critique",
	})

	loopAgent, err := adk.NewLoopAgent(ctx, &adk.LoopAgentConfig{
		Name:          "reflectAgent",
		Description:   "迭代反思智能体。通过多轮迭代优化解决方案",
		SubAgents:     []adk.Agent{mainAgent, critiqueAgent},
		MaxIterations: 5,
	})

	if err != nil {
		panic(err)
	}

	runner := adk.NewRunner(ctx, adk.RunnerConfig{
		Agent:           loopAgent,
		EnableStreaming: false,
	})

	query := "我要做智能客服，支持多轮对话和知识库检索。请先分析需求，再给简短方案。"

	iter := runner.Query(ctx, query)
	iteration := 0

	for {
		event, ok := iter.Next()

		if !ok {
			fmt.Println("执行结束")
			break
		}

		if event == nil {
			continue
		}

		if event.Err != nil {
			panic(event.Err)
		}

		if event.Output.MessageOutput.Message != nil {
			if event.AgentName == "MainAgent" {
				iteration++
				fmt.Printf("迭代%d生成解决方案\n", iteration)
			} else if event.AgentName == "critiqueAgent" {
				fmt.Printf("迭代%d 批判反馈\n", iteration)
			}

			fmt.Printf("【%s】\n %s\n", event.AgentName, event.Output.MessageOutput.Message.Content)
		}

	}
}
