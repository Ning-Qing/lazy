package goods

import (
	"context"

	"github.com/Ning-Qing/lazy/model"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/openai/openai-go/v2"
	"github.com/openai/openai-go/v2/packages/param"
	"github.com/openai/openai-go/v2/shared"
)

type goods struct{}

func Register(server *mcp.Server) {
	g := goods{}
	mcp.AddTool(server, &mcp.Tool{
		Name:        "add_goods",
		Description: "Add a new goods item, return the ID of the newly created goods",
	}, g.AddGoods)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_goods",
		Description: "Get a goods item by ID, return the name and location of the goods",
	}, g.GetGoods)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_goods",
		Description: "List goods items by page and page size, return a list of goods items, each goods item contains id, name and location",
	}, g.ListGoods)
}

func Tools() []openai.ChatCompletionToolUnionParam {
	return []openai.ChatCompletionToolUnionParam{
		{
			OfFunction: &openai.ChatCompletionFunctionToolParam{
				Function: shared.FunctionDefinitionParam{
					Name:        "add_goods",
					Description: param.Opt[string]{Value: "Add a new goods item, return the ID of the newly created goods"},
					Parameters: shared.FunctionParameters{
						"type": "object",
						"properties": map[string]any{
							"name": map[string]any{
								"type":        "string",
								"description": "the name of the goods",
							},
							"location": map[string]any{
								"type":        "string",
								"description": "the location of the goods",
							},
						},
						"required": []string{"name", "location"},
					},
				},
			},
		},
		{
			OfFunction: &openai.ChatCompletionFunctionToolParam{
				Function: shared.FunctionDefinitionParam{
					Name:        "get_goods",
					Description: param.Opt[string]{Value: "Get a goods item by ID, return the name and location of the goods"},
					Parameters: shared.FunctionParameters{
						"type": "object",
						"properties": map[string]any{
							"id": map[string]any{
								"type":        "integer",
								"description": "the ID of the goods",
							},
						},
						"required": []string{"id"},
					},
				},
			},
		},
		{
			OfFunction: &openai.ChatCompletionFunctionToolParam{
				Function: shared.FunctionDefinitionParam{
					Name:        "list_goods",
					Description: param.Opt[string]{Value: "List goods items, return a list of goods items, each goods item contains id, name and location"},
					Parameters: shared.FunctionParameters{
						"type": "object",
						"properties": map[string]any{
							"page": map[string]any{
								"type":        "integer",
								"description": "the page number",
							},
							"page_size": map[string]any{
								"type":        "integer",
								"description": "the page size",
							},
						},
						"required": []string{"page", "page_size"},
					},
				},
			},
		},
	}
}

type AddGoodsRequest struct {
	Name     string `json:"name" jsonschema:"the name of the goods"`
	Location string `json:"location" jsonschema:"the location of the goods"`
}

type AddGoodsResponse struct {
	ID uint `json:"id" jsonschema:"the ID of the newly created goods"`
}

func (g *goods) AddGoods(ctx context.Context, req *mcp.CallToolRequest, args AddGoodsRequest) (*mcp.CallToolResult, AddGoodsResponse, error) {
	var response AddGoodsResponse
	var goods = model.Goods{
		Name:     args.Name,
		Location: args.Location,
	}
	if err := goods.Create(); err != nil {
		return nil, response, err
	}
	response.ID = goods.ID
	return nil, response, nil
}

type GetGoodsRequest struct {
	ID uint `json:"id" jsonschema:"the ID of the goods"`
}

type GetGoodsResponse struct {
	Name     string `json:"name" jsonschema:"the name of the goods"`
	Location string `json:"location" jsonschema:"the location of the goods"`
}

func (g *goods) GetGoods(ctx context.Context, req *mcp.CallToolRequest, args GetGoodsRequest) (*mcp.CallToolResult, GetGoodsResponse, error) {
	var response GetGoodsResponse
	var goods model.Goods
	if err := goods.Get(args.ID); err != nil {
		return nil, response, err
	}
	response.Name = goods.Name
	response.Location = goods.Location
	return nil, response, nil
}

type ListGoodsRequest struct {
	Page     int `json:"page" jsonschema:"the page number"`
	PageSize int `json:"page_size" jsonschema:"the page size"`
}

type ListGoodsResponse struct {
	Goods []model.Goods `json:"goods" jsonschema:"the list of goods"`
	Total int64         `json:"total" jsonschema:"the total number of goods"`
}

func (g *goods) ListGoods(ctx context.Context, req *mcp.CallToolRequest, args ListGoodsRequest) (*mcp.CallToolResult, ListGoodsResponse, error) {
	var response ListGoodsResponse
	var goods model.Goods
	goodsList, count, err := goods.List(args.Page, args.PageSize)
	if err != nil {
		return nil, response, err
	}
	response.Goods = goodsList
	response.Total = count
	return nil, response, nil
}
