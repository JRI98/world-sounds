//go:generate edgeql-go -mixedcaps
package models

import (
	"context"
	"os"

	"github.com/geldata/gel-go"
	"github.com/geldata/gel-go/gelcfg"
	"github.com/geldata/gel-go/geltypes"
)

func NewDBService() (*gel.Client, error) {
	options := gelcfg.Options{
		TLSOptions: gelcfg.TLSOptions{
			SecurityMode: gelcfg.TLSModeInsecure,
		},
	}

	dsn := os.Getenv("GEL_DSN")

	var client *gel.Client
	var err error
	if dsn == "" {
		client, err = gel.CreateClient(options)
	} else {
		client, err = gel.CreateClientDSN(dsn, options)
	}

	if err != nil {
		return nil, err
	}

	return client, nil
}

func GetTx(client *gel.Client, authToken *string) func(ctx context.Context, action geltypes.TxBlock) error {
	if authToken == nil {
		return client.Tx
	}
	return client.WithGlobals(map[string]interface{}{"ext::auth::client_token": *authToken}).Tx
}
