package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"os"

	"github.com/ehartman85/idox-mcp/internal/gno"
	"github.com/ehartman85/idox-mcp/internal/tools"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func main() {
	rpcURL := flag.String("rpc", envOr("GNO_RPC_URL", "https://rpc.onyx.testnets.gno.land:443"), "Gno RPC endpoint")
	chainID := flag.String("chain-id", envOr("GNO_CHAIN_ID", "onyx-1"), "Gno chain ID")
	transport := flag.String("transport", "stdio", "MCP transport: stdio or http")
	httpAddr := flag.String("addr", ":8090", "HTTP listen address when --transport=http")
	idoxPath := flag.String("idox-realm", envOr("IDOX_REALM_PATH", "gno.land/r/edwin/idox"), "idox realm path")
	credsPath := flag.String("creds-realm", envOr("IDOX_CREDS_PATH", "gno.land/r/edwin/idox_creds"), "idox_creds realm path")
	roomsPath := flag.String("rooms-realm", envOr("IDOX_ROOMS_PATH", "gno.land/r/edwin/idox_rooms"), "idox_rooms realm path")
	flag.Parse()

	bridge, err := gno.NewBridge(gno.RealmConfig{
		RPCURL:    *rpcURL,
		ChainID:   *chainID,
		IdoxPath:  *idoxPath,
		CredsPath: *credsPath,
		RoomsPath: *roomsPath,
	})
	if err != nil {
		log.Fatal(err)
	}

	server := mcp.NewServer(&mcp.Implementation{
		Name:    "idox-mcp",
		Version: "0.1.0",
	}, &mcp.ServerOptions{
		SupportedProtocolVersions: []string{"2026-07-28", "2025-11-25"},
	})

	tools.RegisterRoomAndCredTools(server, bridge)
        tools.RegisterIdoxTools(server, bridge)
	tools.RegisterDAOTools(server, bridge)
	tools.RegisterSyncTools(server, bridge)

	switch *transport {
	case "stdio":
		t := &mcp.StdioTransport{MaxLineLength: 1024 * 1024}
		if err := server.Run(context.Background(), t); err != nil {
			log.Fatal(err)
		}
	case "http":
		handler := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server {
			return server
		}, nil)
		log.Printf("idox-mcp listening on %s/mcp", *httpAddr)
		log.Fatal(http.ListenAndServe(*httpAddr, handler))
	default:
		log.Fatalf("unsupported transport: %s", *transport)
	}
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
