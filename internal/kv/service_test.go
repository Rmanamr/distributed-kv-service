package kv

import (
	"context"
	"testing"

	kvpb "github.com/Rmanamr/distributed-kv-service/proto"
)

func TestPutAndGet(t *testing.T) {
	svc := NewService()

	ctx := context.Background()

	// PUT
	_, err := svc.Put(ctx, &kvpb.PutRequest{
		Key:   "foo",
		Value: []byte("bar"),
	})
	if err != nil {
		t.Fatalf("Put failed: %v", err)
	}

	// GET
	resp, err := svc.Get(ctx, &kvpb.GetRequest{
		Key: "foo",
	})
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}

	if string(resp.Value) != "bar" {
		t.Fatalf("expected value 'bar', got '%s'", resp.Value)
	}
}
