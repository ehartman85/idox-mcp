package tools

import (
	"context"
	"fmt"

	"github.com/ehartman85/idox-mcp/internal/gno"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type ReadRoomInput struct {
	RoomID string `json:"room_id" jsonschema:"required,description=Unique ID of the soulbound-gated room"`
	Cursor int    `json:"cursor,omitempty" jsonschema:"description=Pagination offset for public board posts"`
}

type ReadRoomOutput struct {
	RoomID  string `json:"room_id"`
	Payload string `json:"payload"`
}

type VerifyBadgeInput struct {
	Address string `json:"address" jsonschema:"required,description=Gno bech32 address (g1...)"`
	Badge   string `json:"badge" jsonschema:"required,description=Soulbound credential identifier in idox_creds"`
}

type VerifyBadgeOutput struct {
	Address string `json:"address"`
	Badge   string `json:"badge"`
	RawEval string `json:"raw_eval"`
}

func RegisterRoomAndCredTools(server *mcp.Server, bridge *gno.Bridge) {
	readOnly := &mcp.ToolAnnotations{
		ReadOnlyHint:   true,
		IdempotentHint: true,
	}

	mcp.AddTool(server, &mcp.Tool{
		Name:        "idox_read_room",
		Description: "Read public board messages or encrypted HeadCID + wrapped key metadata from an idox_rooms channel.",
		Annotations: readOnly,
	}, func(ctx context.Context, req *mcp.CallToolRequest, in ReadRoomInput) (*mcp.CallToolResult, ReadRoomOutput, error) {
		path := fmt.Sprintf("json/room/%s?cursor=%d", in.RoomID, in.Cursor)
		raw, err := bridge.QueryRender(bridge.Cfg.RoomsPath, path)
		if err != nil {
			return nil, ReadRoomOutput{}, err
		}
		return nil, ReadRoomOutput{
			RoomID:  in.RoomID,
			Payload: raw,
		}, nil
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "idox_verify_credential",
		Description: "Verify whether a Gno address holds an active soulbound credential in idox_creds.",
		Annotations: readOnly,
	}, func(ctx context.Context, req *mcp.CallToolRequest, in VerifyBadgeInput) (*mcp.CallToolResult, VerifyBadgeOutput, error) {
		expr := fmt.Sprintf(`HasBadge(%q, %q)`, in.Address, in.Badge)
		res, _, err := bridge.Client.QEval(bridge.Cfg.CredsPath, expr)
		if err != nil {
			return nil, VerifyBadgeOutput{}, fmt.Errorf("qeval idox_creds: %w", err)
		}
		return nil, VerifyBadgeOutput{
			Address: in.Address,
			Badge:   in.Badge,
			RawEval: res,
		}, nil
	})
}
