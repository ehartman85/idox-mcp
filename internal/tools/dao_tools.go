package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/ehartman85/idox-mcp/internal/gno"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const defaultDAORealm = "gno.land/r/edwin/dao_station"

func resolveDAORealm(override string) string {
	if override != "" {
		return override
	}
	return defaultDAORealm
}

type DAOPathInput struct {
	RealmPath string `json:"realm_path,omitempty" jsonschema:"Optional Gno realm path built on p/edwin/dao (defaults to gno.land/r/edwin/dao_station)"`
}

type GetProposalInput struct {
	RealmPath  string `json:"realm_path,omitempty" jsonschema:"Optional Gno realm path built on p/edwin/dao"`
	ProposalID uint64 `json:"proposal_id" jsonschema:"Numeric ID of the DAO proposal"`
}

type BuildProposalTxInput struct {
	RealmPath      string `json:"realm_path,omitempty" jsonschema:"Optional Gno realm path"`
	Caller         string `json:"caller" jsonschema:"Gno address of the proposer"`
	Title          string `json:"title" jsonschema:"Proposal title"`
	DescriptionCID string `json:"description_cid" jsonschema:"IPFS CID of the proposal spec"`
	ActionType     string `json:"action_type" jsonschema:"Action type e.g. FUND_VAULT, TREASURY_SPEND, or SIGNAL"`
	ActionPayload  string `json:"action_payload" jsonschema:"Action payload e.g. ugnot integer amount"`
	RoomRef        string `json:"room_ref,omitempty" jsonschema:"Optional linked idox_rooms room ID"`
}

type BuildVoteTxInput struct {
	RealmPath  string `json:"realm_path,omitempty" jsonschema:"Optional Gno realm path"`
	Caller     string `json:"caller" jsonschema:"Gno address of the voter"`
	ProposalID uint64 `json:"proposal_id" jsonschema:"Numeric ID of the DAO proposal"`
	Choice     uint8  `json:"choice" jsonschema:"Vote choice: 1 (YES), 2 (NO), or 3 (ABSTAIN)"`
}

func RegisterDAOTools(server *mcp.Server, bridge *gno.Bridge) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        "idox_list_proposals",
		Description: "List all proposals from any Gno realm built on gno.land/p/edwin/dao.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in DAOPathInput) (*mcp.CallToolResult, map[string]any, error) {
		rp := resolveDAORealm(in.RealmPath)
		res, err := bridge.QueryRender(rp, "json/proposals")
		if err != nil {
			return nil, nil, err
		}
		return nil, map[string]any{"realm_path": rp, "proposals_json": res}, nil
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "idox_get_proposal",
		Description: "Fetch a single DAO proposal's status, vote tallies, timelock, and linked room_ref.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in GetProposalInput) (*mcp.CallToolResult, map[string]any, error) {
		rp := resolveDAORealm(in.RealmPath)
		res, err := bridge.QueryRender(rp, fmt.Sprintf("json/proposal/%d", in.ProposalID))
		if err != nil {
			return nil, nil, err
		}
		return nil, map[string]any{"realm_path": rp, "proposal_json": res}, nil
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "idox_get_dao_guard",
		Description: "Fetch live p/edwin/guard treasury firewall limits and spend totals for a DAO station.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in DAOPathInput) (*mcp.CallToolResult, map[string]any, error) {
		rp := resolveDAORealm(in.RealmPath)
		res, err := bridge.QueryRender(rp, "json/guard")
		if err != nil {
			return nil, nil, err
		}
		return nil, map[string]any{"realm_path": rp, "guard_json": res}, nil
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "idox_build_proposal_tx",
		Description: "Build an unsigned Gno MsgCall payload for CreateProposal (never signs or broadcasts).",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in BuildProposalTxInput) (*mcp.CallToolResult, map[string]any, error) {
		rp := resolveDAORealm(in.RealmPath)
		msg := map[string]any{
			"type":     "/vm.m_call",
			"caller":   in.Caller,
			"pkg_path": rp,
			"func":     "CreateProposal",
			"args":     []string{in.Title, in.DescriptionCID, in.ActionType, in.ActionPayload, in.RoomRef},
			"chain_id": bridge.Cfg.ChainID,
		}
		raw, _ := json.MarshalIndent(msg, "", "  ")
		return nil, map[string]any{"unsigned_tx": string(raw)}, nil
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "idox_build_vote_tx",
		Description: "Build an unsigned Gno MsgCall payload for Vote (1=YES, 2=NO, 3=ABSTAIN).",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in BuildVoteTxInput) (*mcp.CallToolResult, map[string]any, error) {
		rp := resolveDAORealm(in.RealmPath)
		msg := map[string]any{
			"type":     "/vm.m_call",
			"caller":   in.Caller,
			"pkg_path": rp,
			"func":     "Vote",
			"args":     []string{fmt.Sprintf("%d", in.ProposalID), fmt.Sprintf("%d", in.Choice)},
			"chain_id": bridge.Cfg.ChainID,
		}
		raw, _ := json.MarshalIndent(msg, "", "  ")
		return nil, map[string]any{"unsigned_tx": string(raw)}, nil
	})
}
