#!/bin/bash
# run.sh — Starts both services. Run AFTER setup.sh
# Usage: ./run.sh

set -e
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

# Load env for payment service and start it
echo "[...] Starting Payment Service on port 8081..."
cd "${SCRIPT_DIR}/payment-service"
export $(cat .env | xargs)
./bin/payment-service &
PAYMENT_PID=$!
echo "[OK] Payment Service started (PID: ${PAYMENT_PID})"

# Wait a moment for payment service to be ready
sleep 1

# Load env for order service and start it
echo "[...] Starting Order Service on port 8080..."
cd "${SCRIPT_DIR}/order-service"
export $(cat .env | xargs)
./bin/order-service &
ORDER_PID=$!
echo "[OK] Order Service started (PID: ${ORDER_PID})"

echo ""
echo "============================================"
echo "  Both services are running!"
echo "  Order Service:   http://localhost:8080"
echo "  Payment Service: http://localhost:8081"
echo ""
echo "  Press Ctrl+C to stop both services"
echo "============================================"

# Stop both services on Ctrl+C
trap "echo 'Stopping...'; kill ${PAYMENT_PID} ${ORDER_PID} 2>/dev/null; exit 0" SIGINT SIGTERM
wait
