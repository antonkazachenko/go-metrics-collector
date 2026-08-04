#!/usr/bin/env bash
set -e

METRICSTEST=${METRICSTEST:-./metricstest}

echo "== Building server =="
go build -o cmd/server/server ./cmd/server

echo "== Building agent =="
go build -o cmd/agent/agent ./cmd/agent

echo "== Iteration 1 =="
$METRICSTEST -test.v -test.run="^TestIteration1$" \
  -binary-path=cmd/server/server

echo "== Iteration 2 (A+B) =="
$METRICSTEST -test.v -test.run="^TestIteration2[AB]$" \
  -source-path=. \
  -agent-binary-path=cmd/agent/agent

echo "== Iteration 3 (A+B) =="
$METRICSTEST -test.v -test.run="^TestIteration3[AB]$" \
  -source-path=. \
  -agent-binary-path=cmd/agent/agent \
  -binary-path=cmd/server/server

echo "== Iteration 4 =="
SERVER_PORT=$(shuf -i 20000-40000 -n 1)
$METRICSTEST -test.v -test.run="^TestIteration4$" \
  -agent-binary-path=cmd/agent/agent \
  -binary-path=cmd/server/server \
  -server-port=$SERVER_PORT \
  -source-path=.

echo "== Iteration 5 =="
SERVER_PORT=$(shuf -i 20000-40000 -n 1)
$METRICSTEST -test.v -test.run="^TestIteration5$" \
  -agent-binary-path=cmd/agent/agent \
  -binary-path=cmd/server/server \
  -server-port=$SERVER_PORT \
  -source-path=.

echo "== All iterations done =="