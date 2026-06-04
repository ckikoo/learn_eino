package main

import (
	"context"
	"fmt"
	"math"
	"os"
	"time"

	"github.com/cloudwego/eino-ext/components/embedding/openai"
	"github.com/joho/godotenv"
)

func init() {
	godotenv.Load()
}

func cosineSimilarity(a, b []float64) float64 {
	var dot, normA, normB float64

	for i := range a {
		dot += a[i] * b[i]
		normA += a[i] * a[i]
		normB += b[i] * b[i]
	}

	if normA == 0 || normB == 0 {
		return 0
	}

	return dot / (math.Sqrt(normA) * math.Sqrt(normB))
}

func main() {
	ctx := context.Background()

	format := openai.EmbeddingEncodingFormatFloat

	embedder, err := openai.NewEmbedder(ctx, &openai.EmbeddingConfig{
		APIKey:         os.Getenv("SILICONFLOW_API_KEY"),
		BaseURL:        "https://api.siliconflow.cn/v1",
		Model:          "BAAI/bge-m3",
		EncodingFormat: &format,
		Timeout:        30 * time.Second,
	})
	if err != nil {
		panic(err)
	}

	texts := []string{
		"go 是一个编程语言",
		"python 是一个编程语言",
		"今天天气真好",
	}

	vectors, err := embedder.EmbedStrings(ctx, texts)
	if err != nil {
		panic(err)
	}

	fmt.Println("向量数量:", len(vectors))
	fmt.Println("向量维度:", len(vectors[0]))

	fmt.Printf("%q 和 %q 相似度: %.4f\n",
		texts[0], texts[1], cosineSimilarity(vectors[0], vectors[1]))

	fmt.Printf("%q 和 %q 相似度: %.4f\n",
		texts[0], texts[2], cosineSimilarity(vectors[0], vectors[2]))

	fmt.Printf("%q 和 %q 相似度: %.4f\n",
		texts[1], texts[2], cosineSimilarity(vectors[1], vectors[2]))
}
