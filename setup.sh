#!/bin/bash
# setup.sh — One-shot setup for Ubuntu (tested on Ubuntu 22.04 / 24.04)
# Run: chmod +x setup.sh && ./setup.sh

set -e  # Exit on any error

echo "============================================"
echo "  AP2 Assignment 1 — Setup Script (Ubuntu)"
echo "============================================"

# ── 1. Install Go ─────────────────────────────────────────────
install_go() {
    if command -v go &>/dev/null; then
        echo "[OK] Go already installed: $(go version)"
        return
    fi
    echo "[...] Installing Go 1.22..."
    GO_VERSION="1.22.5"
    wget -q "https://go.dev/dl/go${GO_VERSION}.linux-amd64.tar.gz" -O /tmp/go.tar.gz
    sudo rm -rf /usr/local/go
    sudo tar -C /usr/local -xzf /tmp/go.tar.gz
    rm /tmp/go.tar.gz

    # Add to PATH permanently
    if ! grep -q '/usr/local/go/bin' ~/.bashrc; then
        echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.bashrc
        echo 'export GOPATH=$HOME/go' >> ~/.bashrc
        echo 'export PATH=$PATH:$GOPATH/bin' >> ~/.bashrc
    fi
    export PATH=$PATH:/usr/local/go/bin
    echo "[OK] Go installed: $(go version)"
}

# ── 2. Install PostgreSQL ──────────────────────────────────────
install_postgres() {
    if command -v psql &>/dev/null; then
        echo "[OK] PostgreSQL already installed"
        return
    fi
    echo "[...] Installing PostgreSQL..."
    sudo apt-get update -q
    sudo apt-get install -y postgresql postgresql-contrib
    sudo systemctl enable postgresql
    sudo systemctl start postgresql
    echo "[OK] PostgreSQL installed and started"
}

# ── 3. Create databases and run migrations ─────────────────────
setup_databases() {
    echo "[...] Setting up databases..."

    DB_PASSWORD="postgres123"

    # Set password for postgres user
    sudo -u postgres psql -c "ALTER USER postgres PASSWORD '${DB_PASSWORD}';" 2>/dev/null || true

    # Create order_db
    sudo -u postgres psql -c "CREATE DATABASE order_db;" 2>/dev/null \
        && echo "[OK] order_db created" \
        || echo "[OK] order_db already exists"

    # Create payment_db
    sudo -u postgres psql -c "CREATE DATABASE payment_db;" 2>/dev/null \
        && echo "[OK] payment_db created" \
        || echo "[OK] payment_db already exists"

    # Run migrations
    PGPASSWORD="${DB_PASSWORD}" psql -h localhost -U postgres -d order_db \
        -f "$(dirname "$0")/order-service/migrations/001_create_orders.sql"
    echo "[OK] Order migration applied"

    PGPASSWORD="${DB_PASSWORD}" psql -h localhost -U postgres -d payment_db \
        -f "$(dirname "$0")/payment-service/migrations/001_create_payments.sql"
    echo "[OK] Payment migration applied"

    # Save DB_PASSWORD to env files
    cat > "$(dirname "$0")/order-service/.env" <<EOF
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=${DB_PASSWORD}
DB_NAME=order_db
PORT=8080
PAYMENT_SERVICE_URL=http://localhost:8081
EOF

    cat > "$(dirname "$0")/payment-service/.env" <<EOF
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=${DB_PASSWORD}
DB_NAME=payment_db
PORT=8081
EOF

    echo "[OK] .env files created (DB_PASSWORD=${DB_PASSWORD})"
}

# ── 4. Download Go dependencies ────────────────────────────────
download_deps() {
    echo "[...] Downloading Go dependencies..."

    cd "$(dirname "$0")/order-service"
    go mod tidy
    echo "[OK] Order service dependencies ready"

    cd "$(dirname "$0")/payment-service"
    go mod tidy
    echo "[OK] Payment service dependencies ready"

    cd "$(dirname "$0")"
}

# ── 5. Build both services ─────────────────────────────────────
build_services() {
    echo "[...] Building services..."
    SCRIPT_DIR="$(dirname "$0")"

    cd "${SCRIPT_DIR}/order-service"
    mkdir -p bin
    go build -o bin/order-service ./cmd/order-service/
    echo "[OK] Order service built → order-service/bin/order-service"

    cd "${SCRIPT_DIR}/payment-service"
    mkdir -p bin
    go build -o bin/payment-service ./cmd/payment-service/
    echo "[OK] Payment service built → payment-service/bin/payment-service"

    cd "${SCRIPT_DIR}"
}

# ── Run all steps ──────────────────────────────────────────────
install_go
install_postgres
setup_databases
download_deps
build_services

echo ""
echo "============================================"
echo "  Setup complete! How to run:"
echo "============================================"
echo ""
echo "  Terminal 1 (Payment Service):"
echo "    cd payment-service"
echo "    source .env && export \$(cat .env | xargs)"
echo "    ./bin/payment-service"
echo ""
echo "  Terminal 2 (Order Service):"
echo "    cd order-service"
echo "    source .env && export \$(cat .env | xargs)"
echo "    ./bin/order-service"
echo ""
echo "  Or use: ./run.sh"
echo ""
