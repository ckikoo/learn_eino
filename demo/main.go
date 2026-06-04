package main

import (
	"context"
	"eino/common"
	"fmt"
	"log"
	"strings"
	"sync"

	"github.com/cloudwego/eino/adk"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/components/tool/utils"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
)

var _ compose.CheckPointStore = (*memoryStore)(nil)

type memoryStore struct {
	mu   sync.RWMutex
	data map[string][]byte
}

func newMemoryStore() *memoryStore {
	return &memoryStore{
		data: make(map[string][]byte),
	}
}
func (m *memoryStore) Get(ctx context.Context, checkPointID string) ([]byte, bool, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	data, ok := m.data[checkPointID]
	return data, ok, nil

}
func (m *memoryStore) Set(ctx context.Context, checkPointID string, checkPoint []byte) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.data[checkPointID] = checkPoint
	return nil
}

func main() {
	ctx := context.Background()

	chatModel := common.NewClient(ctx)
	bookSearchTool := utils.NewTool(&schema.ToolInfo{
		Name: "search_books",
		Desc: "搜索书籍信息",
		ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{
			"keyword": {
				Desc:     "搜索关键词",
				Required: true,
				Type:     schema.String,
			},
		}),
	}, func(ctx context.Context, input map[string]any) (string, error) {
		keyword := input["keyword"].(string)

		books := map[string][]string{
			"go":     {"<go 编程设计>", "<go 并发实战>", "go 编程高级指南"},
			"python": {"<python 核心编程>", "<python 编程：从入门到实践>"},
		}

		if result, ok := books[keyword]; ok {
			return strings.Join(result, ","), nil
		}

		return "未找到" + keyword + "相关的书籍", nil
	})

	// 3. 创建工具：询问澄清
	askTool := utils.NewTool(
		&schema.ToolInfo{
			Name: "ask_for_clarification",
			Desc: "询问用户以获取更多信息",
			ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{
				"question": {
					Desc:     "要询问用户的问题",
					Required: true,
					Type:     schema.String,
				},
			}),
		},
		func(ctx context.Context, params map[string]any) (string, error) {
			question := params["question"].(string)
			return fmt.Sprintf("用户需要澄清：%s", question), nil
		},
	)
	// 4. 创建 Agent
	agent, err := adk.NewChatModelAgent(ctx, &adk.ChatModelAgentConfig{
		Name:        "BookRecommender",
		Description: "书籍推荐智能体，能够搜索书籍并询问用户偏好",
		Instruction: `你是一个书籍推荐专家。你可以：
1. 使用 search_books 工具搜索书籍
2. 使用 ask_for_clarification 工具询问用户的偏好
3. 根据搜索结果和用户偏好推荐合适的书籍`,
		Model: chatModel,
		ToolsConfig: adk.ToolsConfig{
			ToolsNodeConfig: compose.ToolsNodeConfig{
				Tools: []tool.BaseTool{bookSearchTool, askTool},
			},
		},
		Exit:          adk.ExitTool{},
		MaxIterations: 10,
	})

	if err != nil {
		log.Fatalf("创建 NewChatModelAgent 失败: %v", err)
	}

	strore := newMemoryStore()

	runner := adk.NewRunner(ctx, adk.RunnerConfig{
		Agent:           agent,
		EnableStreaming: false,
		CheckPointStore: strore,
	})

	checkPointID := "book_recomendation_001"
	query := "我想学习go 语言"

	iter := runner.Run(ctx, []adk.Message{
		schema.UserMessage(query),
	}, adk.WithCheckPointID(checkPointID))

	for {
		event, ok := iter.Next()
		if !ok {
			// 迭代器已关闭，退出循环
			break
		}
		if event.Err != nil {
			log.Fatalf("Agent 执行错误: %v", event.Err)
		}

		if event.Output != nil && event.Output.MessageOutput != nil {
			msg := event.Output.MessageOutput.Message
			if msg != nil {
				// 检查是否有工具调用
				if len(msg.ToolCalls) > 0 {
					for _, tc := range msg.ToolCalls {
						fmt.Printf("调用工具: %s\n", tc.Function.Name)
					}
				} else if msg.Content != "" {
					fmt.Printf("助手: %s\n", msg.Content)
				}
			}
		}
	}
	// resume, iter := runner.Resume(ctx, checkPointID)
}
