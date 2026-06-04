package main

import (
	"context"
	"eino/common"
	"encoding/json"
	"fmt"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/components/tool/utils"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/flow/agent/react"
	"github.com/cloudwego/eino/schema"
)

// 餐厅数据结构
type Restaurant struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Location string   `json:"location"`
	Cuisine  string   `json:"cuisine"`
	Rating   float64  `json:"rating"`
	Tags     []string `json:"tags"`
}

type Dish struct {
	Name  string  `json:"name"`
	Price float64 `json:"price"`
	Desc  string  `json:"desc"`
	Spicy bool    `json:"spicy"`
}

// 模拟餐厅数据库
var restaurantDB = []Restaurant{
	{
		ID:       "r1",
		Name:     "川香阁",
		Location: "北京",
		Cuisine:  "川菜",
		Rating:   4.8,
		Tags:     []string{"辣", "正宗", "环境好"},
	},
	{
		ID:       "r2",
		Name:     "粤味轩",
		Location: "北京",
		Cuisine:  "粤菜",
		Rating:   4.6,
		Tags:     []string{"清淡", "海鲜", "精致"},
	},
	{
		ID:       "r3",
		Name:     "麻辣香锅",
		Location: "北京",
		Cuisine:  "川菜",
		Rating:   4.5,
		Tags:     []string{"辣", "实惠", "分量足"},
	},
}

var dishDB = map[string][]Dish{
	"r1": {
		{Name: "水煮鱼", Price: 88, Desc: "鲜嫩鱼肉，麻辣鲜香", Spicy: true},
		{Name: "宫保鸡丁", Price: 48, Desc: "经典川菜，香辣可口", Spicy: true},
		{Name: "蒜泥白肉", Price: 38, Desc: "肥而不腻，蒜香浓郁", Spicy: false},
	},
	"r2": {
		{Name: "清蒸鲈鱼", Price: 128, Desc: "鱼肉鲜嫩，原汁原味", Spicy: false},
		{Name: "白切鸡", Price: 68, Desc: "皮爽肉滑，鸡味浓郁", Spicy: false},
		{Name: "广式烧鹅", Price: 98, Desc: "皮脆肉嫩，香味四溢", Spicy: false},
	},
	"r3": {
		{Name: "麻辣香锅", Price: 58, Desc: "自选食材，麻辣鲜香", Spicy: true},
		{Name: "干锅牛蛙", Price: 68, Desc: "肉质细嫩，香辣入味", Spicy: true},
		{Name: "毛血旺", Price: 48, Desc: "麻辣鲜香，食材丰富", Spicy: true},
	},
}

func main() {
	ctx := context.Background()

	chatModel := common.NewClient(ctx)

	restanTool := utils.NewTool(&schema.ToolInfo{
		Name: "query_restan",
		Desc: "根据条件查询餐厅（位置，菜系，是否辣）",
		ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{
			"location": {
				Type:     schema.String,
				Desc:     "城市位置，例如北京、上海",
				Required: false,
			},
			"cuisine": {
				Type:     schema.String,
				Desc:     "菜系，例如：川菜、粤菜",
				Required: false,
			},
			"spicy": {
				Type:     schema.Boolean,
				Desc:     "是否要辣",
				Required: false,
			},
		}),
	}, func(ctx context.Context, input map[string]any) (string, error) {
		fmt.Println("执行餐厅查询工具，参数：", input)

		location, _ := input["location"].(string)
		cuisine, _ := input["cuisine"].(string)

		var spicy *bool
		if v, ok := input["spicy"].(bool); ok {
			spicy = &v
		}

		type RestaurantResult struct {
			Restaurant Restaurant `json:"restaurant"`
			Dishes     []Dish     `json:"dishes"`
		}

		results := make([]RestaurantResult, 0)

		for _, rest := range restaurantDB {
			if location != "" && rest.Location != location {
				continue
			}

			if cuisine != "" && rest.Cuisine != cuisine {
				continue
			}

			dishes := dishDB[rest.ID]

			if spicy != nil {
				hasMatchedDish := false

				for _, dish := range dishes {
					if dish.Spicy == *spicy {
						hasMatchedDish = true
						break
					}
				}

				if !hasMatchedDish {
					continue
				}
			}

			results = append(results, RestaurantResult{
				Restaurant: rest,
				Dishes:     dishes,
			})
		}

		if len(results) == 0 {
			return "没有查询到符合条件的餐厅", nil
		}

		data, err := json.MarshalIndent(results, "", "  ")
		if err != nil {
			return "", err
		}

		return string(data), nil
	})

	dishTool := utils.NewTool(&schema.ToolInfo{
		Name: "query_dishes",
		Desc: "查询指定餐厅的菜品信息（需要传入餐厅ID）",
		ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{
			"restaurant_id": {
				Type:     schema.String,
				Desc:     "餐厅ID",
				Required: true,
			},
		}),
	}, func(ctx context.Context, input map[string]any) (string, error) {
		fmt.Println("执行菜品查询工具，参数：", input)

		restaurantID, _ := input["restaurant_id"].(string)

		if restaurantID == "" {
			return "请提供餐厅ID", nil
		}

		dishes, ok := dishDB[restaurantID]
		if !ok || len(dishes) == 0 {
			return fmt.Sprintf("未查询到餐厅ID为 %s 的菜品信息", restaurantID), nil
		}

		type DishResult struct {
			RestaurantID string `json:"restaurant_id"`
			Restaurant   string `json:"restaurant"`
			Dishes       []Dish `json:"dishes"`
		}

		restaurantName := ""
		for _, rest := range restaurantDB {
			if rest.ID == restaurantID {
				restaurantName = rest.Name
				break
			}
		}

		result := DishResult{
			RestaurantID: restaurantID,
			Restaurant:   restaurantName,
			Dishes:       dishes,
		}

		data, err := json.MarshalIndent(result, "", "  ")
		if err != nil {
			return "", err
		}

		return string(data), nil
	})

	agent, _ := react.NewAgent(ctx, &react.AgentConfig{
		ToolCallingModel: chatModel,
		ToolsConfig: compose.ToolsNodeConfig{
			Tools: []tool.BaseTool{restanTool, dishTool},
		},
	})

	messages := []*schema.Message{
		schema.UserMessage("人在北京，想要吃辣的，麻烦推荐几家餐厅和特色菜"),
	}

	resp, _ := agent.Generate(ctx, messages)

	fmt.Printf("resp.Content: %v\n", resp.Content)
}
