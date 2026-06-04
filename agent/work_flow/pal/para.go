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

	techAgent, err := adk.NewChatModelAgent(ctx, &adk.ChatModelAgentConfig{
		Name:        "techAgent",
		Description: "负责技术调研",
		Instruction: "你是一个技术研究员， 请调研相关的技术方案",
		Model:       chatModel,
		OutputKey:   "tech_research",
	})

	if err != nil {
		panic(err)
	}

	markAgent, err := adk.NewChatModelAgent(ctx, &adk.ChatModelAgentConfig{
		Name:        "markAgent",
		Description: "负责市场分析",
		Instruction: "你是一个市场分析师，请分析市场趋势和竞争对手",
		Model:       chatModel,
		OutputKey:   "mark_research",
	})

	riskAgent, err := adk.NewChatModelAgent(ctx, &adk.ChatModelAgentConfig{
		Name:        "riskAgent",
		Description: "负责风险评估",
		Instruction: "你是一个风险评估专家，请评估项目的潜在风险",
		Model:       chatModel,
		OutputKey:   "risk_research",
	})

	paraAgent, err := adk.NewParallelAgent(ctx, &adk.ParallelAgentConfig{
		Name:        "collectAgent",
		Description: "并发收集信息",
		SubAgents:   []adk.Agent{techAgent, markAgent, riskAgent},
	})

	runner := adk.NewRunner(ctx, adk.RunnerConfig{
		Agent:           paraAgent,
		EnableStreaming: false,
	})

	query := "请帮我分析下开发 ai代码 助手 项目的可行性"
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

		msg, _, _ := adk.GetMessage(event)

		fmt.Printf("[%s]: %s\n", event.AgentName, msg.Content)

	}
}
