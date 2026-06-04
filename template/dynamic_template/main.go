package main

import (
	"context"
	"fmt"
	"os"

	"github.com/cloudwego/eino-ext/components/model/openai"
	"github.com/cloudwego/eino/components/prompt"
	"github.com/cloudwego/eino/schema"
	"github.com/joho/godotenv"
)

func init() {
	err := godotenv.Load()
	if err != nil {
		panic("Error loading .env file: " + err.Error())
	}
}

type ConversationsStyle string

const (
	StyleProfessional ConversationsStyle = "professional"
	StyleCasual       ConversationsStyle = "casual"
	StyleFriendly     ConversationsStyle = "friendly"
	StyleFormal       ConversationsStyle = "formal"
)

func createDynamicTemplate(style ConversationsStyle, domain string) prompt.ChatTemplate {
	var systemPrompt string
	switch style {
	case StyleProfessional:
		systemPrompt = fmt.Sprintf("你是一个专业的%s，提供详细和准确的建议。", domain)
	case StyleCasual:
		systemPrompt = fmt.Sprintf("你是一个随和的%s，提供轻松和实用的建议。", domain)
	case StyleFriendly:
		systemPrompt = fmt.Sprintf("你是一个友好的%s，提供温暖和支持的建议。", domain)
	case StyleFormal:
		systemPrompt = fmt.Sprintf("你是一个正式的%s，提供严谨和权威的建议。", domain)
	}

	return prompt.FromMessages(
		schema.FString,
		schema.SystemMessage(systemPrompt),
		schema.UserMessage("{query}"),
	)
}

func main() {

	ctx := context.Background()

	chatModel, err := openai.NewChatModel(ctx, &openai.ChatModelConfig{
		Model:   os.Getenv("Model"),
		APIKey:  os.Getenv("APIKey"),
		BaseURL: os.Getenv("BaseURL"),
	})
	if err != nil {
		panic(err)
	}

	template := createDynamicTemplate(StyleProfessional, "医疗专家")
	messages, err := template.Format(ctx, map[string]any{"query": "头痛怎么缓解"})
	if err != nil {
		panic(err)
	}
	resp, err := chatModel.Generate(ctx, messages)
	if err != nil {
		panic(err)
	}

	fmt.Println("Response:", resp.Content)

}
