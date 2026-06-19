#!/bin/bash
cd "$(dirname "$0")/backend"
echo "Starting TenTicket backend on http://localhost:8080"
go run main.go
