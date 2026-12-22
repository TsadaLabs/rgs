package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"

	"github.com/TsadaLabs/rgs/internal/delivery"
	"github.com/TsadaLabs/rgs/internal/rounds"
	"github.com/jackc/pgx/v5/pgxpool"
)

func worker(ctx context.Context, pool *pgxpool.Pool) error {
	var b delivery.Bootstrap
	if json.NewDecoder(io.LimitReader(os.Stdin, 65536)).Decode(&b) != nil {
		return errors.New("worker bootstrap required on stdin")
	}
	c, err := b.Client()
	if err != nil {
		return errors.New("invalid worker configuration")
	}
	delivery.Run(ctx, b.Operator, rounds.Engine{DB: pool, Wallet: c})
	return nil
}
