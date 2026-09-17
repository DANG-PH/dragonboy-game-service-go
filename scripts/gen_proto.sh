#!/bin/bash
# Chạy từ ROOT của project: bash scripts/gen_proto.sh
# Yêu cầu:
#   protoc           (apt install protobuf-compiler)
#   protoc-gen-go    (go install google.golang.org/protobuf/cmd/protoc-gen-go@latest)

set -e

PROTO_DIR="./proto"
OUT_DIR="./internal/protocol/pb"

mkdir -p "$OUT_DIR"

protoc \
  --proto_path="$PROTO_DIR" \
  --go_out="$OUT_DIR" \
  --go_opt=paths=source_relative \
  "$PROTO_DIR/game.proto"

echo "✓ Generated: $OUT_DIR/game.pb.go"