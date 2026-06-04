package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/cloudwego/eino-ext/components/embedding/openai"
	"github.com/cloudwego/eino-ext/components/indexer/es8"
	retrieveres8 "github.com/cloudwego/eino-ext/components/retriever/es8"
	"github.com/cloudwego/eino-ext/components/retriever/es8/search_mode"
	"github.com/cloudwego/eino/schema"
	"github.com/elastic/go-elasticsearch/v8"
	"github.com/elastic/go-elasticsearch/v8/typedapi/types"
	"github.com/joho/godotenv"
)

func init() {
	godotenv.Load()
}

const (
	indexName          = "eino_example"
	fieldContent       = "content"
	fieldContentVector = "content_vector"
	fieldExtraLocation = "location"
	docExtraLocation   = "location"
)

func Generator() {
	ctx := context.Background()

	client, err := elasticsearch.NewClient(elasticsearch.Config{
		Addresses: []string{"http://172.18.0.1:9200"},
	})

	if err != nil {
		panic("err" + err.Error())
	}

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

	indexer, err := es8.NewIndexer(ctx, &es8.IndexerConfig{
		Client:    client,
		Index:     indexName,
		Embedding: embedder,
		DocumentToFields: func(ctx context.Context, doc *schema.Document) (map[string]es8.FieldValue, error) {
			fields := make(map[string]es8.FieldValue)
			fields[fieldContent] = es8.FieldValue{
				Value:    doc.Content,
				EmbedKey: fieldContentVector,
			}
			for k, v := range doc.MetaData {
				fields[k] = es8.FieldValue{
					Value: v,
				}
			}
			return fields, nil
		},
	})

	if err != nil {
		panic(err)
	}

	docs := []*schema.Document{
		{
			Content: "Go 语言是golang 开发的一门编程语言， 具有并发编程的优势",
			MetaData: map[string]any{
				"source": "go_intro",
				"type":   "programming",
			},
		},
		{
			Content: "Python 是一门易于学习的编程语言， 广泛应用于数据科学和机器学习",
			MetaData: map[string]any{
				"source": "python_intro",
				"type":   "programming",
			},
		},
		{
			Content: "北京是中国的首都，拥有丰富的历史文化和现代化建筑",
			MetaData: map[string]any{
				"source": "beijing_intro",
				"type":   "history",
			},
		},
	}

	//索引文档
	indexedIDs, err := indexer.Store(ctx, docs)
	if err != nil {
		panic("err")
	}
	fmt.Printf("indexedIDs: %v\n", indexedIDs)
	for i, id := range indexedIDs {
		fmt.Sprintf("文档 %d : ID = %s", i+1, id)
	}
}

func main() {
	ctx := context.Background()

	client, err := elasticsearch.NewClient(elasticsearch.Config{
		Addresses: []string{"http://172.18.0.1:9200"},
	})

	if err != nil {
		panic("err" + err.Error())
	}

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

	retrievr, err := retrieveres8.NewRetriever(ctx, &retrieveres8.RetrieverConfig{
		Client: client,
		Index:  indexName,
		TopK:   5,
		SearchMode: search_mode.SearchModeApproximate(&search_mode.ApproximateConfig{
			QueryFieldName:  fieldContent,
			VectorFieldName: fieldContentVector,
			K:               intPtr(5),
			NumCandidates:   intPtr(10),
			Hybrid:          true,
			RRF:             false,
		}),
		ResultParser: func(ctx context.Context, hit types.Hit) (doc *schema.Document, err error) {
			doc = &schema.Document{
				ID:       *hit.Id_,
				Content:  "",
				MetaData: map[string]any{},
			}

			var src map[string]any
			if err = json.Unmarshal(hit.Source_, &src); err != nil {
				return nil, err
			}

			for field, val := range src {
				switch field {
				case fieldContent:
					doc.Content = val.(string)
				case fieldContentVector:
					var v []float64
					for _, item := range val.([]interface{}) {
						v = append(v, item.(float64))
					}

					doc.WithDenseVector(v)
				case fieldExtraLocation:
					doc.MetaData[docExtraLocation] = val.(string)
				default:
					doc.MetaData[field] = val
				}
			}

			if hit.Score_ != nil {
				doc.WithScore(float64(*hit.Score_))
			}
			return doc, nil
		},
		Embedding: embedder,
	})

	if err != nil {
		panic(err)
	}

	query := "编程语言"
	docs, err := retrievr.Retrieve(ctx, query)
	if err != nil {
		panic("检索失败" + err.Error())
	}

	for _, doc := range docs {
		fmt.Printf("doc.Score(): %v\n", doc.Score())
	}

}

func intPtr(num int) *int {
	v := (num)
	return &v
}
