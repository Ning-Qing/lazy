package goods

import (
	"context"

	"github.com/Ning-Qing/lazy/model"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type goods struct{}

func Register(server *mcp.Server) {
	g := goods{}
	mcp.AddTool(server, &mcp.Tool{
		Name:         "add_goods",
		Description:  "Add a new goods item",
		// InputSchema:  AddGoodsRequest{},
		// OutputSchema: AddGoodsResponse{},
	}, g.AddGoods)

	mcp.ListToolsRequest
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
