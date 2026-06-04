package common

import (
	"context"
	"os"

	"github.com/cloudwego/eino-ext/components/model/openai"
	"github.com/joho/godotenv"
)

func init() {
	godotenv.Load()
}
func NewClient(ctx context.Context) *openai.ChatModel {

	chatModel, err := openai.NewChatModel(ctx, &openai.ChatModelConfig{
		Model:   "gpt-5.5",
		APIKey:  os.Getenv("APIKey"),
		BaseURL: os.Getenv("BaseURL"),
	})
	if err != nil {
		panic(err)
	}
	return chatModel
}
