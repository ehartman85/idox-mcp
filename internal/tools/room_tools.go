package tools

import (
	"context"
	"fmt"

	"github.com/ehartman85/idox-mcp/internal/gno"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type ReadRoomInput struct {
	RealmPath string `json:"realm_path,omitempty" jsonschema:"Optional Gno realm path built on p/edwin/rooms (defaults to configured rooms realm)"`
	RoomID    string `json:"room_id" jsonschema:"Unique ID of the room"`
	Cursor    int    `json:"cursor,omitempty" jsonschema:"Pagination offset for public board posts"`
}

type ReadRoomOutput struct {
	RealmPath string `json:"realm_path"`
	RoomID    string `json:"room_id"`
	Payload   string `json:"payload"`
}

func RegisterRoomAndCredTools(server *mcp.Server, bridge *gno.Bridge) {
	readOnly := &mcp.ToolAnnotations{
		ReadOnlyHint:   true,
		IdempotentHint: true,
	}

	mcp.AddTool(server, &mcp.Tool{
		Name:        "idox_read_room",
		Description: "Read public board messages or encrypted HeadCID metadata from any Gno realm built on gno.land/p/edwin/rooms.",
		Annotations: readOnly,
	}, func(ctx context.Context, req *mcp.CallToolRequest, in ReadRoomInput) (*mcp.CallToolResult, ReadRoomOutput, error) {
		realm := in.RealmPath
		if realm == "" {
			realm = bridge.Cfg.RoomsPath
		}
		path := fmt.Sprintf("json/room/%s?cursor=%d", in.RoomID, in.Cursor)
		raw, err := bridge.QueryRender(realm, path)
		if err != nil {
			return nil, ReadRoomOutput{}, err
		}
		return nil, ReadRoomOutput{
			RealmPath: realm,
			RoomID:    in.RoomID,
			Payload:   raw,
		}, nil
	})
}
