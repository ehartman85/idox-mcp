package gno

import (
	"fmt"

	"github.com/gnolang/gno/gno.land/pkg/gnoclient"
	rpcclient "github.com/gnolang/gno/tm2/pkg/bft/rpc/client"
)

type RealmConfig struct {
	RPCURL    string
	ChainID   string
	IdoxPath  string
	CredsPath string
	RoomsPath string
}

type Bridge struct {
	Client gnoclient.Client
	Cfg    RealmConfig
}

func NewBridge(cfg RealmConfig) (*Bridge, error) {
	rpc, err := rpcclient.NewHTTPClient(cfg.RPCURL)
	if err != nil {
		return nil, fmt.Errorf("init rpc client: %w", err)
	}
	return &Bridge{
		Client: gnoclient.Client{RPCClient: rpc},
		Cfg:    cfg,
	}, nil
}

func (b *Bridge) QueryRender(realmPath, renderPath string) (string, error) {
	res, _, err := b.Client.Render(realmPath, renderPath)
	if err != nil {
		return "", fmt.Errorf("render %s:%s: %w", realmPath, renderPath, err)
	}
	return res, nil
}

func (b *Bridge) QueryEval(realmPath, expr string) (string, error) {
	res, _, err := b.Client.QEval(realmPath, expr)
	if err != nil {
		return "", fmt.Errorf("qeval %s %s: %w", realmPath, expr, err)
	}
	return res, nil
}
