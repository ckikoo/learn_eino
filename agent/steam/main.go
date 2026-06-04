package main

import (
	"context"
	"eino/common"
	"fmt"
	"io"

	"github.com/cloudwego/eino/adk"
)

func main() {
	ctx := context.Background()

	chatModel := common.NewClient(ctx)

	agent, err := adk.NewChatModelAgent(ctx, &adk.ChatModelAgentConfig{
		Name:        "streamAssistant",
		Description: "支持流式输出的助手",
		Instruction: "你是一个有好的助手",
		Model:       chatModel,
	})
	if err != nil {
		panic(err)
	}

	runner := adk.NewRunner(ctx, adk.RunnerConfig{
		Agent:           agent,
		EnableStreaming: true,
	})

	query := "你好讲解下golang"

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
		// if event.Output.MessageOutput.IsStreaming {
		// 	fmt.Println("======")
		// 	// GetMessage 函数从 AgentEvent 中提取消息。对于流式输出，它会复制流并将其连接成单个消息。
		// 	msg, _, _ := adk.GetMessage(event)
		// 	fmt.Printf("msg.Content: %v\n", msg.Content)
		// }

		if event.Output != nil && event.Output.MessageOutput.IsStreaming {
			msg := event.Output.MessageOutput.MessageStream
			defer msg.Close()
			for {
				content, err := msg.Recv()
				if err == io.EOF {
					break
				}

				if err != nil {
					panic(err)
				}
				if content.Content == "" {
					continue
				}

				fmt.Printf("%v", content.Content)

			}

		}

	}
}
