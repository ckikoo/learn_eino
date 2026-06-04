package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/cloudwego/eino-ext/components/model/openai"
	"github.com/cloudwego/eino/components/prompt"
	"github.com/cloudwego/eino/schema"
	"github.com/joho/godotenv"
)

func init() {
	// 加载 .env 文件中的环境变量
	_ = godotenv.Load()
}

type PromptTemplate struct{}

func (p *PromptTemplate) Translator(sourceLang string, targetLang string) prompt.ChatTemplate {
	return prompt.FromMessages(
		schema.FString,
		schema.SystemMessage(fmt.Sprintf(`你是一个专业的翻译助手，请将%s翻译成%s。

要求：
1. 翻译结果必须准确，不能有任何错误。
2. 翻译结果必须流畅自然，符合目标语言的表达习惯。
3. 翻译结果必须保留原文的意思和风格。`, sourceLang, targetLang)),
		schema.UserMessage("{text}"),
	)
}

func (p *PromptTemplate) CodeReview(language string) prompt.ChatTemplate {
	return prompt.FromMessages(
		schema.FString,
		schema.SystemMessage(fmt.Sprintf(`你是一个资深的%s代码审查专家，请审查用户提供的代码，并从以下几个方面给出修改建议：

1. 潜在的 bug 或问题
2. 代码的可读性和维护性
3. 代码的性能和效率
4. 给出修正后的代码示例`, language)),
		schema.UserMessage("{text}"),
	)
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	p := &PromptTemplate{}

	chatModel, err := openai.NewChatModel(ctx, &openai.ChatModelConfig{
		Model:   mustEnv("Model"),
		APIKey:  mustEnv("APIKey"),
		BaseURL: os.Getenv("BaseURL"),
	})
	if err != nil {
		panic(fmt.Errorf("创建 ChatModel 失败: %w", err))
	}

	codeToReview := `package main

import (
	"context"
	"fmt"
	"io"
	"os"

	"github.com/cloudwego/eino-ext/components/model/openai"
	"github.com/cloudwego/eino/components/prompt"
	"github.com/cloudwego/eino/schema"
	"github.com/joho/godotenv"
)

func init() {
	// 加载 .env 文件中的环境变量
	_ = godotenv.Load()
}

type UserProfile struct {
	Name      string
	Age       int
	Interests []string
	VipLevel  int
}

func main() {
	ctx := context.Background()

	template := prompt.FromMessages(
		schema.FString,
		schema.SystemMessage("你是一个智能推荐助手"),
		schema.UserMessage("用户信息:\nName: {user.Name}\nAge: {user.Age}\nInterests: {user.Interests}\nVipLevel: {user.VipLevel}\n\n请根据以上的信息推荐合适的内容"),
	)

	user := UserProfile{
		Name:      "张三",
		Age:       30,
		Interests: []string{"技术", "阅读", "旅行"},
		VipLevel:  5,
	}

	variables := map[string]any{
		"user": user,
	}

	templateMessage, err := template.Format(ctx, variables)
	if err != nil {
		panic(err)
	}

	chatModel, err := openai.NewChatModel(ctx, &openai.ChatModelConfig{
		Model:   os.Getenv("Model"),
		APIKey:  os.Getenv("APIKey"),
		BaseURL: os.Getenv("BaseURL"),
	})
	if err != nil {
		panic(err)
	}

	response, err := chatModel.Stream(ctx, templateMessage)
	if err != nil {
		panic(err)
	}
	defer response.Close()

	var usage *schema.TokenUsage

	for {
		chunk, err := response.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			panic(err)
		}

		fmt.Print(chunk.Content)

		if chunk.ResponseMeta != nil && chunk.ResponseMeta.Usage != nil {
			usage = chunk.ResponseMeta.Usage
		}
	}

	fmt.Println()

	if usage != nil {
		fmt.Printf("PromptTokens: %d\n", usage.PromptTokens)
		fmt.Printf("CompletionTokens: %d\n", usage.CompletionTokens)
		fmt.Printf("TotalTokens: %d\n", usage.TotalTokens)
	} else {
		fmt.Println("未返回 token usage，可能是模型服务/代理不支持 stream usage。")
	}
}
`

	codeReviewTemplate := p.CodeReview("Golang")

	codeReviewMessages, err := codeReviewTemplate.Format(ctx, map[string]any{
		"text": codeToReview,
	})
	if err != nil {
		panic(fmt.Errorf("格式化 CodeReview 模板失败: %w", err))
	}

	res, err := chatModel.Generate(ctx, codeReviewMessages)
	if err != nil {
		panic(fmt.Errorf("代码审查调用失败: %w", err))
	}

	fmt.Println(res.Content)
}

func mustEnv(key string) string {
	value := os.Getenv(key)
	if value == "" {
		panic(fmt.Sprintf("环境变量 %s 不能为空", key))
	}
	return value
}
