#!/usr/bin/env bash

# Kill all existing raft-node processes
pkill -f ./bin/raft-node

# Compile
go build -o ./bin/raft-node

# Make sure the output directory exists
mkdir -p proto

# Generate the code
protoc --go_out=. --go_opt=paths=source_relative \
    --go-grpc_out=. --go-grpc_opt=paths=source_relative \
    proto/raft.proto

# Launch 3 raft-nodes in the background
# Node 1
./bin/raft-node --id=1 --port=8001 --peers=8002,8003 > ./logs/node1.log 2>&1 & PID1=$!
echo "Node 1 started (PID: $PID1)"

# Node 2
./bin/raft-node --id=2 --port=8002 --peers=8001,8003 > ./logs/node2.log 2>&1 & PID2=$!
echo "Node 2 started (PID: $PID2)"

# Node 3
./bin/raft-node --id=3 --port=8003 --peers=8001,8002 > ./logs/node3.log 2>&1 & PID3=$!
echo "Node 3 started (PID: $PID3)"

echo "Cluster started. Tail the logs with: tail -f logs/node*.log"