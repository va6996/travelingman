#!/bin/bash

# Kill any existing travelingman
pkill -9 travelingman 2>/dev/null || true
sleep 2

# Start server
PORT=9001 GRPC_PORT=9002 LOG_LEVEL=info ./travelingman > /tmp/travelingman.log 2>&1 &
SERVER_PID=$!

echo "Server starting with PID $SERVER_PID..."
sleep 5

echo "Making test request with tomorrow's date..."
curl -s -X POST http://localhost:9001/travelingman.v2.TravelServiceV2/Plan \
  -H "Content-Type: application/json" \
  -d '{"query": "flights from NYC to Orlando on February 15 2026"}'

echo ""
echo "Waiting 15 seconds..."
sleep 15

echo ""
echo "=== Checking for date parsing errors ==="
grep -i "date\|error" /tmp/travelingman.log | tail -20

kill $SERVER_PID 2>/dev/null
