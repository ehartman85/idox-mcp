package tools

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"

	"github.com/ehartman85/idox-mcp/internal/gno"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const maxEvidenceBytes = 5 * 1024 * 1024 // 5 MB IPFS cap

type VerifyCredInput struct {
	Owner        string `json:"owner" jsonschema:"required,description=Gno address of credential holder"`
	CredType     string `json:"cred_type" jsonschema:"required,description=Credential type e.g. MASTER_ELEC or gc_license"`
	Jurisdiction string `json:"jurisdiction" jsonschema:"required,description=Jurisdiction code e.g. FL or US-FL-ALACHUA"`
}

type GetVaultInput struct {
	VaultID string `json:"vault_id" jsonschema:"required,description=Numeric ID of the Idox escrow vault"`
}

type ValidateEvidenceInput struct {
	FilePath   string `json:"file_path,omitempty" jsonschema:"Local path to evidence file"`
	Base64Data string `json:"base64_data,omitempty" jsonschema:"Base64-encoded evidence payload"`
}

type BuildSubmitTxInput struct {
	Caller       string `json:"caller" jsonschema:"required,description=Gno address of the submitter"`
	VaultID      string `json:"vault_id" jsonschema:"required,description=Numeric ID of the Idox escrow vault"`
	MilestoneIdx int    `json:"milestone_idx" jsonschema:"required,description=Zero-based milestone index"`
	IPFSCID      string `json:"ipfs_cid" jsonschema:"required,description=IPFS CID of the validated evidence bundle"`
}

func RegisterIdoxTools(server *mcp.Server, bridge *gno.Bridge) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        "idox_verify_credential",
		Description: "Verify if a Gno address holds an active soulbound credential in idox_creds.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in VerifyCredInput) (*mcp.CallToolResult, map[string]any, error) {
		expr := fmt.Sprintf(`HasActiveCredential(%q, %q, %q)`, in.Owner, in.CredType, in.Jurisdiction)
		res, err := bridge.QueryEval(bridge.Cfg.CredsPath, expr)
		if err != nil {
			return nil, nil, err
		}
		return nil, map[string]any{"realm": bridge.Cfg.CredsPath, "result": res}, nil
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "idox_get_vault",
		Description: "Fetch live Idox escrow vault state and tranches via Render().",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in GetVaultInput) (*mcp.CallToolResult, map[string]any, error) {
		res, err := bridge.QueryRender(bridge.Cfg.IdoxPath, "vault/"+in.VaultID)
		if err != nil {
			return nil, nil, err
		}
		return nil, map[string]any{"vault_id": in.VaultID, "raw_state": res}, nil
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "idox_check_limits",
		Description: "Fetch Idox realm guardrails (MaxSinglePayout, DailySpendLimit, CooldownBlocks, circuit breaker).",
	}, func(ctx context.Context, req *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, map[string]any, error) {
		res, err := bridge.QueryRender(bridge.Cfg.IdoxPath, "")
		if err != nil {
			return nil, nil, err
		}
		return nil, map[string]any{"realm": bridge.Cfg.IdoxPath, "limits_view": res}, nil
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "idox_validate_evidence_bundle",
		Description: "Validate an evidence bundle against the 5 MB IPFS cap and return its SHA-256 hash.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in ValidateEvidenceInput) (*mcp.CallToolResult, map[string]any, error) {
		var data []byte
		var err error
		if in.FilePath != "" {
			data, err = os.ReadFile(in.FilePath)
		} else if in.Base64Data != "" {
			data, err = base64.StdEncoding.DecodeString(in.Base64Data)
		} else {
			return nil, nil, fmt.Errorf("provide either file_path or base64_data")
		}
		if err != nil {
			return nil, nil, fmt.Errorf("read evidence: %w", err)
		}
		if len(data) > maxEvidenceBytes {
			return nil, nil, fmt.Errorf("evidence bundle exceeds 5 MB cap (%d bytes)", len(data))
		}
		sum := sha256.Sum256(data)
		return nil, map[string]any{
			"valid":      true,
			"size_bytes": len(data),
			"sha256":     hex.EncodeToString(sum[:]),
		}, nil
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "idox_build_submit_tx",
		Description: "Build an unsigned Gno MsgCall payload for SubmitMilestone (never signs or broadcasts).",
	}, func(ctx context.Context, req *mcp.CallToolRequest, in BuildSubmitTxInput) (*mcp.CallToolResult, map[string]any, error) {
		msg := map[string]any{
			"type":     "/vm.m_call",
			"caller":   in.Caller,
			"pkg_path": bridge.Cfg.IdoxPath,
			"func":     "SubmitMilestone",
			"args":     []string{in.VaultID, fmt.Sprintf("%d", in.MilestoneIdx), in.IPFSCID},
			"chain_id": bridge.Cfg.ChainID,
		}
		raw, _ := json.MarshalIndent(msg, "", "  ")
		return nil, map[string]any{"unsigned_tx": string(raw)}, nil
	})
}
