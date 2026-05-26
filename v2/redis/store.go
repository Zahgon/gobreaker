package redis

import (
	"context"

	"github.com/go-redsync/redsync/v4"
	"github.com/redis/go-redis/v9"
	"github.com/sony/gobreaker/v2"
)

type Store struct {
	ctx    context.Context
	client redis.UniversalClient
	rs     *redsync.Redsync
	mutex  map[string]*redsync.Mutex
}

func NewStore(addr string) gobreaker.SharedDataStore {
	_ = "STUB: not implemented"
	return *new(gobreaker.SharedDataStore)
}

func NewStoreFromClient(client redis.UniversalClient) gobreaker.SharedDataStore {
	_ = "STUB: not implemented"
	return *new(gobreaker.SharedDataStore)
}

func (rs *Store) Lock(name string) error { _ = "STUB: not implemented"; return nil }

func (rs *Store) Unlock(name string) error { _ = "STUB: not implemented"; return nil }

func (rs *Store) GetData(name string) ([]byte, error) { _ = "STUB: not implemented"; return nil, nil }

func (rs *Store) SetData(name string, data []byte) error { _ = "STUB: not implemented"; return nil }

func (rs *Store) Close() { _ = "STUB: not implemented"; return }
