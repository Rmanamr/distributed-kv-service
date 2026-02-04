package main

import (
	"context"
	"log"
	"time"

	kvpb "github.com/Rmanamr/distributed-kv-service/proto"
	"google.golang.org/grpc"
)

func main() {
	// اتصال به سرور gRPC
	conn, err := grpc.Dial(
		"localhost:50051",
		grpc.WithInsecure(),
		grpc.WithBlock(),
	)
	if err != nil {
		log.Fatalf("did not connect: %v", err)
	}
	defer conn.Close()

	client := kvpb.NewKeyValueServiceClient(conn)

	// timeout کلی برای درخواست‌ها
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// ===== PUT =====
	_, err = client.Put(ctx, &kvpb.PutRequest{
		Key:   "name",
		Value: []byte("distributed-kv"),
	})
	if err != nil {
		log.Fatalf("Put failed: %v", err)
	}
	log.Println("✅ Put success")

	// ===== GET =====
	resp, err := client.Get(ctx, &kvpb.GetRequest{
		Key: "name",
	})
	if err != nil {
		log.Fatalf("Get failed: %v", err)
	}

	log.Printf("✅ Get success: value=%s\n", string(resp.Value))
}
