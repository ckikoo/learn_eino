package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/cloudwego/eino/components/tool/utils"
	"github.com/cloudwego/eino/schema"
)

type TimeParams struct {
	Format string `json:"format"`
}

type TimeResult struct {
	CurrentTime string `json:"current_time"`
}

func GetCurrentTime(ctx context.Context, parse *TimeParams) (*TimeResult, error) {
	now := time.Now()
	var result string

	switch parse.Format {
	case "date":
		result = now.Format(time.DateOnly)
	case "time":
		result = now.Format(time.TimeOnly)
	default:
		result = now.Format(time.DateTime)
	}

	return &TimeResult{
		CurrentTime: result,
	}, nil
}

func main() {

	ctx := context.Background()

	timeTool := utils.NewTool(&schema.ToolInfo{
		Name: "get_current_time",
		Desc: "获取当前时间戳",
		ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{
			"format": {
				Type:     schema.String,
				Desc:     "时间格式：date(日期), time：(时间), datetime: (日期时间)",
				Required: false,
			},
		}),
	}, GetCurrentTime)

	testFormats := []string{"date", "time", "datetime"}

	for _, format := range testFormats {
		params := TimeParams{Format: format}
		b, _ := json.Marshal(params)

		outJson, err := timeTool.InvokableRun(ctx, string(b))
		if err != nil {
			log.Println("invokableRun err:" + err.Error())
			continue
		}

		fmt.Printf("outJson: %v\n", outJson)
	}

}
