/*
*

	任务转移
*/
package main

import (
	"context"
	"eino/common"
	"fmt"
	"log"

	"github.com/cloudwego/eino/adk"
)

func main() {
	ctx := context.Background()

	chatModel := common.NewClient(ctx)

	generalAgent, err := adk.NewChatModelAgent(ctx, &adk.ChatModelAgentConfig{
		Name:        "generalAgent",
		Description: "通用可以处理各种问题，可以抛任务给别人",
		Instruction: `你是一个通用的任务助手，你可以：
		1. 直接回答问题
		2. 将复杂的技术问题转移给 techExpert
		3. 将数学问题转移给 mathExpery`,
		Model: chatModel,
	})
	if err != nil {
		panic(err)
	}

	// Agent 2: 技术专家
	techAgent, err := adk.NewChatModelAgent(ctx, &adk.ChatModelAgentConfig{
		Name:        "techExpert",
		Description: "技术专家，专门处理编程和技术问题",
		Instruction: "你是一个技术专家，请详细解答编程和技术相关的问题。",
		Model:       chatModel,
	})
	if err != nil {
		log.Fatalf("创建 techExpert Agent 失败: %v", err)
	}
	// Agent 3: 数学专家
	mathAgent, err := adk.NewChatModelAgent(ctx, &adk.ChatModelAgentConfig{
		Name:        "mathExpery",
		Description: "数学专家，专门处理数学问题",
		Instruction: "你是一个数学专家，请详细解答数学相关的问题。",
		Model:       chatModel,
	})
	if err != nil {
		log.Fatalf("创建 MathExpert Agent 失败: %v", err)
	}

	generalAgentWithSubs, err := adk.SetSubAgents(ctx, generalAgent, []adk.Agent{mathAgent, techAgent})
	if err != nil {
		log.Fatalf(" SetSubAgents  失败: %v", err)
	}
	runner := adk.NewRunner(ctx, adk.RunnerConfig{
		Agent:           generalAgentWithSubs,
		EnableStreaming: false,
	})

	queries := []string{
		"你好今天天气如何？",
		"go 如何实现并发",
		"如何计算微积分",
	}

	for _, q := range queries {
		iter := runner.Query(ctx, q)
		for {
			event, ok := iter.Next()
			if !ok {
				break
			}

			if event == nil {
				continue
			}

			if event.Err != nil {
				log.Fatalf("%w", err)
			}

			msg, _, _ := adk.GetMessage(event)
			if len(msg.ToolCalls) > 0 {
				for _, tc := range msg.ToolCalls {
					if tc.Function.Name == "transfer_to_agent" {
						fmt.Printf("%v--->%v", event.AgentName, tc.Function.Arguments)
					}
				}
			} else if msg.Content != "" {
				fmt.Printf("【%s】： %s", event.AgentName, msg.Content)
			}

		}
	}

}
