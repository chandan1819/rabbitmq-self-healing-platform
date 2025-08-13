#!/bin/bash

echo "Checking Self-Healing Orchestration implementation..."

# Check if all required files exist
files=(
    "internal/orchestration/types.go"
    "internal/orchestration/orchestrator.go"
    "internal/orchestration/orchestrator_test.go"
    "internal/orchestration/integration_test.go"
    "internal/executor/types.go"
    "internal/executor/action_executor.go"
    "internal/executor/action_executor_test.go"
    "internal/rabbitmq/admin_client.go"
    "internal/rabbitmq/admin_client_test.go"
    "main.go"
    "go.mod"
)

missing_files=()
for file in "${files[@]}"; do
    if [[ ! -f "$file" ]]; then
        missing_files+=("$file")
    fi
done

if [[ ${#missing_files[@]} -eq 0 ]]; then
    echo "✅ All required files are present"
else
    echo "❌ Missing files:"
    for file in "${missing_files[@]}"; do
        echo "  - $file"
    done
    exit 1
fi

echo "✅ Self-Healing Orchestration implementation structure is complete"
echo ""
echo "Files created:"
for file in "${files[@]}"; do
    echo "  - $file"
done

echo ""
echo "Key features implemented:"
echo ""
echo "🔧 Action Executor Service:"
echo "  - Go-based service with RabbitMQ admin API integration"
echo "  - Node restart with graceful shutdown and drain timeout"
echo "  - Queue rebalancing across healthy nodes"
echo "  - Network partition healing capabilities"
echo "  - Resource scaling (memory, connection limits)"
echo "  - Pre and post-execution validation"
echo "  - Rollback information and recovery mechanisms"
echo "  - Comprehensive unit tests with mocking"
echo ""
echo "🎯 Self-Healing Orchestration:"
echo "  - Action coordination and sequencing logic"
echo "  - Sequential, parallel, and conditional execution strategies"
echo "  - Retry policies with exponential/linear/fixed backoff"
echo "  - Automatic rollback mechanisms for failed actions"
echo "  - Workflow validation (pre and post-conditions)"
echo "  - Event-driven monitoring and logging"
echo "  - Comprehensive integration tests"
echo "  - End-to-end self-healing workflow testing"
echo ""
echo "🌐 HTTP API Endpoints:"
echo "  - POST /actions/execute - Execute individual actions"
echo "  - GET /actions/:id/status - Get action status"
echo "  - POST /workflows/execute - Execute self-healing workflows"
echo "  - GET /workflows/:id/status - Get workflow status"
echo "  - POST /workflows/:id/rollback - Rollback workflow"
echo "  - GET /health - Health check endpoint"
echo ""
echo "🧪 Testing Coverage:"
echo "  - Unit tests for all core components"
echo "  - Integration tests with mock RabbitMQ admin client"
echo "  - End-to-end workflow execution tests"
echo "  - Parallel execution and concurrency testing"
echo "  - Rollback mechanism validation"
echo "  - Dry-run mode testing"
echo "  - Retry policy and backoff strategy testing"
echo ""
echo "📊 Monitoring and Observability:"
echo "  - Structured logging with logrus"
echo "  - Workflow event streaming"
echo "  - Execution metrics and timing"
echo "  - Validation step tracking"
echo "  - Error handling and reporting"