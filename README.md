# Distributed KV Service (gRPC)

A simple **in-memory distributed-style Key-Value store** built with **Go** and **gRPC**.
This project is designed as a learning-focused foundation for building **fault-tolerant distributed systems**.

---

## ✨ Features

- ✅ Put / Get key-value pairs
- ✅ Server-streaming Watch API
- ✅ Concurrent-safe in-memory storage
- ✅ gRPC-based API
- ✅ Unit tests
- ✅ Graceful server shutdown

---

## 📁 Project Structure

distributed-kv-service/

├── cmd/

│ ├── server/ # gRPC server entrypoint

│ └── client/ # Simple gRPC client

├── internal/

│ └── kv/ # Core KV service logic

├── proto/

│ ├── kv.proto # gRPC definitions

│ └── kv.pb.go # Generated code

├── go.mod

├── go.sum

└── README.md


---

## 🚀 Getting Started

### 1️⃣ Install dependencies
```bash
go mod tidy


2️⃣ Generate gRPC code
bash
protoc --go_out=. --go-grpc_out=. proto/kv.proto
3️⃣ Run the server
bash
go run ./cmd/server
Server listens on:

text
localhost:50051
🧪 Run Tests
bash
go test ./internal/kv -v
🔌 API Overview
Put (Unary)
Stores a key-value pair.

Get (Unary)
Fetches a value by key.

Watch (Server Streaming)
Streams key-value updates in real time when Put is called.

🛣️ Roadmap
[x] Basic KV operations
[x] Watch streaming API
[ ] Watch unit tests
[ ] Persistence (disk / WAL)
[ ] Replication (Raft)
[ ] Fault tolerance
🧠 Motivation
This project is built to practice:

gRPC services
Concurrency in Go
Streaming RPCs
Distributed systems foundations
📜 License
MIT