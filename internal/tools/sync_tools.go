package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/ehartman85/idox-mcp/internal/gno"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type EmptyInput struct{}

type BuildTemplateVaultTxInput struct {
	Caller       string `json:"caller" jsonschema:"Gno address of the borrower/sponsor"`
	TemplateID   string `json:"template_id" jsonschema:"Canonical template ID e.g. roof-rehab-v1 or dao-bounty-v1"`
	ProjectTitle string `json:"project_title" jsonschema:"Custom project title"`
	Contractor   string `json:"contractor" jsonschema:"Gno address of the assigned contractor/contributor"`
	TotalUgnot   int64  `json:"total_ugnot" jsonschema:"Total escrow amount in ugnot"`
	AgreementCID string `json:"agreement_cid" jsonschema:"IPFS CID of the hydrated contract agreement"`
}

type BuildUpsertRoleTxInput struct {
	Caller      string `json:"caller" jsonschema:"Admin Gno address"`
	RoleID      string `json:"role_id" jsonschema:"Role slug e.g. grant_applicant or token_auditor"`
	Label       string `json:"label" jsonschema:"Human-readable role label"`
	Description string `json:"description" jsonschema:"Role description"`
	Active      bool   `json:"active" jsonschema:"Whether the role is active for minting"`
}

type BuildToggleVerticalRoleTxInput struct {
	Caller     string `json:"caller" jsonschema:"Admin Gno address"`
	VerticalID string `json:"vertical_id" jsonschema:"Vertical slug: grants, dao_treasury, launchpad, or construction"`
	RoleID     string `json:"role_id" jsonschema:"Role slug to toggle"`
	Enabled    bool   `json:"enabled" jsonschema:"True to enable role in vertical, false to disable"`
}

func RegisterSyncTools(server *mcp.Server, bridge *gno.Bridge) {
	readOnly := &mcp.ToolAnnotations{
		ReadOnlyHint:   true,
		IdempotentHint: true,
	}

	// 1. Read on-chain Role & Vertical Directory from idox_creds
	mcp.AddTool(server, &mcp.Tool{
		Name:        "idox_get_directory",
		Description: "Fetch accepted roles and contract verticals (grants, dao_treasury, launchpad, construction) from idox_creds.",
		Annotations: readOnly,
	}, func(ctx context.Context, req *mcp.CallToolRequest, _ EmptyInput) (*mcp.CallToolResult, map[string]any, error) {
		res, err := bridge.QueryRender(bridge.Cfg.CredsPath, "json/directory")
		if err != nil {
			return nil, nil, err
		}
		return nil, map[string]any{"creds_path": bridge.Cfg.CredsPath, "directory_json": res}, nil
	})

	// 2. List semi-populated contract templates from idox
	mcp.AddTool(server, &mcp.Tool{
		Name:        "idox_list_templates",
		Description: "List semi-populated contract templates and milestone split configurations from the Idox realm.",
		Annotations: readOnly,
	}, func(ctx context.Context, req *mcp.CallToolRequest, _ EmptyInput) (*mcp.CallToolResult, map[string]any, error) {
		res, err := bridge.QueryRender(bridge.Cfg.IdoxPath, "json/templates")
		if err != nil {
			return nil, nil, err
		}
		return nil, map[string]any{"idox_path": bridge.Cfg.IdoxPath, "templates_json": res}, nil
	})

	// 3. List submitted milestones awaiting AI audit (json/pending)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "idox_list_pending_milestones",
		Description: "List all submitted milestones awaiting idox-agent verification via Render(\"json/pending\").",
		Annotations: readOnly,
	}, func(ctx context.Context, req *mcp.CallToolRequest, _ EmptyInput) (*mcp.CallToolResult, map[string]any, error) {
		res, err := bridge.QueryRender(bridge.Cfg.IdoxPath, "json/pending")
		if err != nil {
			return nil, nil, err
		}
		return nil, map[string]any{"idox_path": bridge.Cfg.IdoxPath, "pending_json": res}, nil
	})

	// 4. Build unsigned CreateVaultFromTemplate MsgCall
	mcp.AddTool(server, &mcp.Tool{
		Name:        "idox_build_template_vault_tx",
		Description: "Build an unsigned Gno MsgCall payload for CreateVaultFromTemplate (with send coins attached).",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in BuildTemplateVaultTxInput) (*mcp.CallToolResult, map[string]any, error) {
		msg := map[string]any{
			"type":     "/vm.m_call",
			"caller":   in.Caller,
			"send":     fmt.Sprintf("%dugnot", in.TotalUgnot),
			"pkg_path": bridge.Cfg.IdoxPath,
			"func":     "CreateVaultFromTemplate",
			"args": []string{
				in.TemplateID,
				in.ProjectTitle,
				in.Contractor,
				fmt.Sprintf("%d", in.TotalUgnot),
				in.AgreementCID,
			},
			"chain_id": bridge.Cfg.ChainID,
		}
		raw, _ := json.MarshalIndent(msg, "", "  ")
		return nil, map[string]any{"unsigned_tx": string(raw)}, nil
	})

	// 5. Build unsigned UpsertRole MsgCall for idox_creds directory
	mcp.AddTool(server, &mcp.Tool{
		Name:        "idox_build_upsert_role_tx",
		Description: "Build an unsigned Gno MsgCall payload to add or update a role in the idox_creds directory.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in BuildUpsertRoleTxInput) (*mcp.CallToolResult, map[string]any, error) {
		msg := map[string]any{
			"type":     "/vm.m_call",
			"caller":   in.Caller,
			"pkg_path": bridge.Cfg.CredsPath,
			"func":     "UpsertRole",
			"args":     []string{in.RoleID, in.Label, in.Description, fmt.Sprintf("%v", in.Active)},
			"chain_id": bridge.Cfg.ChainID,
		}
		raw, _ := json.MarshalIndent(msg, "", "  ")
		return nil, map[string]any{"unsigned_tx": string(raw)}, nil
	})

	// 6. Build unsigned ToggleVerticalRole MsgCall for idox_creds directory
	mcp.AddTool(server, &mcp.Tool{
		Name:        "idox_build_toggle_vertical_role_tx",
		Description: "Build an unsigned Gno MsgCall payload to toggle a role on/off for a contract vertical.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in BuildToggleVerticalRoleTxInput) (*mcp.CallToolResult, map[string]any, error) {
		msg := map[string]any{
			"type":     "/vm.m_call",
			"caller":   in.Caller,
			"pkg_path": bridge.Cfg.CredsPath,
			"func":     "ToggleVerticalRole",
			"args":     []string{in.VerticalID, in.RoleID, fmt.Sprintf("%v", in.Enabled)},
			"chain_id": bridge.Cfg.ChainID,
		}
		raw, _ := json.MarshalIndent(msg, "", "  ")
		return nil, map[string]any{"unsigned_tx": string(raw)}, nil
	})
}
