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

	analyzerAgent, err := adk.NewChatModelAgent(ctx, &adk.ChatModelAgentConfig{
		Name:        "analyzer",
		Description: "分析用户需求，请分析用户的需求，提取关键信息",
		Instruction: "你是一个需求分析师，请分析用户的需求，提取关键信息",
		Model:       chatModel,
		OutputKey:   "analyzer",
	})

	if err != nil {
		panic(err)
	}

	solutionAgent, err := adk.NewChatModelAgent(ctx, &adk.ChatModelAgentConfig{
		Name:        "solution",
		Description: "根据分析结果生成解决方案",
		Instruction: "你是一个解决方案生成器。请读取变量 {analyzer} 中的需求分析结果，并基于它生成详细解决方案。",
		Model:       chatModel,
		OutputKey:   "solution",
	})

	if err != nil {
		panic(err)
	}

	seqAgent, err := adk.NewSequentialAgent(ctx, &adk.SequentialAgentConfig{
		Name:        "workFlow",
		Description: "需要分析和解决方案生产工作流",
		SubAgents:   []adk.Agent{analyzerAgent, solutionAgent},
	})

	query := "我要做智能客服，支持多轮对话和知识库检索。请先分析需求，再给简短方案。"

	runner := adk.NewRunner(ctx, adk.RunnerConfig{
		Agent:           seqAgent,
		EnableStreaming: true,
	})

	iter := runner.Query(ctx, query)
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

		msg, _, err := adk.GetMessage(event)
		if err != nil {
			fmt.Println("非消息事件:", err)
			continue
		}

		if msg == nil || msg.Content == "" {
			continue
		}

		fmt.Printf("[%s] %s\n", msg.Role, msg.Content)
	}
}
