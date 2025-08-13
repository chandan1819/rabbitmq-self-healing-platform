#!/bin/bash

# System validation runner for RabbitMQ anomaly detection system
# This script runs comprehensive end-to-end system validation

set -e

# Configuration
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
VALIDATION_DIR="${SCRIPT_DIR}/validation"
CONFIG_FILE="${VALIDATION_DIR}/validation_config.json"
REPORT_DIR="${SCRIPT_DIR}/reports"
TIMESTAMP=$(date +"%Y%m%d_%H%M%S")

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Function to print colored output
print_status() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

print_success() {
    echo -e "${GREEN}[SUCCESS]${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

print_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# Function to check prerequisites
check_prerequisites() {
    print_status "Checking prerequisites..."
    
    # Check Python 3
    if ! command -v python3 &> /dev/null; then
        print_error "Python 3 is required but not installed"
        exit 1
    fi
    
    # Check Docker
    if ! command -v docker &> /dev/null; then
        print_error "Docker is required but not installed"
        exit 1
    fi
    
    # Check Docker Compose
    if ! command -v docker-compose &> /dev/null; then
        print_error "Docker Compose is required but not installed"
        exit 1
    fi
    
    # Check required Python packages
    python3 -c "import requests, numpy, pytest" 2>/dev/null || {
        print_error "Required Python packages not installed. Run: pip install requests numpy pytest"
        exit 1
    }
    
    print_success "Prerequisites check passed"
}

# Function to setup test environment
setup_environment() {
    print_status "Setting up test environment..."
    
    # Create reports directory
    mkdir -p "${REPORT_DIR}"
    
    # Start Docker Compose services
    cd "${SCRIPT_DIR}"
    if [ -f "docker-compose.test.yml" ]; then
        print_status "Starting Docker Compose test environment..."
        docker-compose -f docker-compose.test.yml up -d
        
        # Wait for services to be ready
        print_status "Waiting for services to be ready..."
        sleep 30
        
        # Check service health
        check_service_health
    else
        print_warning "docker-compose.test.yml not found, assuming services are already running"
    fi
}

# Function to check service health
check_service_health() {
    print_status "Checking service health..."
    
    local services=(
        "http://localhost:15672/api/overview:RabbitMQ Management"
        "http://localhost:8086/health:InfluxDB"
        "http://localhost:8000/health:ML Services"
        "http://localhost:8080/health:Action Executor"
        "http://localhost:3000/health:API Gateway"
    )
    
    local all_healthy=true
    
    for service in "${services[@]}"; do
        IFS=':' read -r url name <<< "$service"
        
        if curl -f -s "$url" > /dev/null 2>&1; then
            print_success "$name is healthy"
        else
            print_warning "$name is not responding"
            all_healthy=false
        fi
    done
    
    if [ "$all_healthy" = false ]; then
        print_warning "Some services are not healthy, but continuing with validation"
    fi
}

# Function to run comprehensive validation
run_validation() {
    print_status "Running comprehensive system validation..."
    
    cd "${VALIDATION_DIR}"
    
    local report_file="${REPORT_DIR}/validation_report_${TIMESTAMP}.json"
    local log_file="${REPORT_DIR}/validation_log_${TIMESTAMP}.log"
    
    # Run the comprehensive validation
    if python3 run_comprehensive_validation.py \
        --config "${CONFIG_FILE}" \
        --output "${report_file}" \
        --verbose 2>&1 | tee "${log_file}"; then
        
        print_success "Comprehensive validation completed successfully"
        print_status "Report saved to: ${report_file}"
        print_status "Log saved to: ${log_file}"
        
        # Extract key metrics from report
        if [ -f "${report_file}" ]; then
            extract_key_metrics "${report_file}"
        fi
        
        return 0
    else
        print_error "Comprehensive validation failed"
        print_status "Check log file: ${log_file}"
        return 1
    fi
}

# Function to extract and display key metrics
extract_key_metrics() {
    local report_file="$1"
    
    print_status "Key Validation Results:"
    echo "=========================="
    
    # Use Python to extract key metrics from JSON report
    python3 -c "
import json
import sys

try:
    with open('$report_file', 'r') as f:
        report = json.load(f)
    
    summary = report.get('summary', {})
    overall_metrics = report.get('overall_metrics', {})
    
    print(f\"Overall Status: {summary.get('overall_status', 'UNKNOWN')}\")
    print(f\"Success Rate: {overall_metrics.get('success_rate', 0):.1%}\")
    print(f\"Detection Accuracy: {overall_metrics.get('detection_accuracy', 0):.1%}\")
    print(f\"MTTR Improvement: {overall_metrics.get('mttr_improvement_percent', 0):.1f}%\")
    print(f\"Avg Detection Latency: {overall_metrics.get('avg_detection_latency_seconds', 0):.1f}s\")
    
    # Requirements compliance
    compliance = summary.get('requirements_compliance', {})
    print(\"\\nRequirements Compliance:\")
    for req, status in compliance.items():
        status_str = '✓ PASS' if status else '✗ FAIL'
        req_name = req.replace('_', ' ').title()
        print(f\"  {req_name}: {status_str}\")
    
    # Recommendations
    recommendations = report.get('recommendations', [])
    if recommendations:
        print(\"\\nRecommendations:\")
        for i, rec in enumerate(recommendations, 1):
            print(f\"  {i}. {rec}\")

except Exception as e:
    print(f\"Error extracting metrics: {e}\")
    sys.exit(1)
"
}

# Function to run performance-specific validation
run_performance_validation() {
    print_status "Running performance validation..."
    
    cd "${VALIDATION_DIR}"
    
    local report_file="${REPORT_DIR}/performance_report_${TIMESTAMP}.json"
    
    if python3 performance_validation.py > "${report_file}" 2>&1; then
        print_success "Performance validation completed"
        print_status "Performance report saved to: ${report_file}"
    else
        print_error "Performance validation failed"
        return 1
    fi
}

# Function to cleanup environment
cleanup_environment() {
    print_status "Cleaning up test environment..."
    
    cd "${SCRIPT_DIR}"
    
    if [ -f "docker-compose.test.yml" ] && [ "$CLEANUP_DOCKER" = "true" ]; then
        print_status "Stopping Docker Compose services..."
        docker-compose -f docker-compose.test.yml down -v
    fi
    
    # Clean up temporary files
    find /tmp -name "validation_data_*" -type f -delete 2>/dev/null || true
    find /tmp -name "perf_test_data_*" -type f -delete 2>/dev/null || true
    
    print_success "Cleanup completed"
}

# Function to display usage
usage() {
    echo "Usage: $0 [OPTIONS]"
    echo ""
    echo "Options:"
    echo "  -h, --help              Show this help message"
    echo "  -c, --config FILE       Use custom configuration file"
    echo "  -o, --output DIR        Output directory for reports (default: ./reports)"
    echo "  -p, --performance-only  Run only performance validation"
    echo "  -s, --skip-setup        Skip environment setup"
    echo "  -n, --no-cleanup        Skip cleanup after validation"
    echo "  -v, --verbose           Enable verbose output"
    echo ""
    echo "Examples:"
    echo "  $0                      Run full validation with default settings"
    echo "  $0 -p                   Run only performance validation"
    echo "  $0 -s -n                Run validation without setup/cleanup"
    echo "  $0 -c custom.json       Use custom configuration file"
}

# Main execution
main() {
    local performance_only=false
    local skip_setup=false
    local cleanup_docker=true
    local verbose=false
    
    # Parse command line arguments
    while [[ $# -gt 0 ]]; do
        case $1 in
            -h|--help)
                usage
                exit 0
                ;;
            -c|--config)
                CONFIG_FILE="$2"
                shift 2
                ;;
            -o|--output)
                REPORT_DIR="$2"
                shift 2
                ;;
            -p|--performance-only)
                performance_only=true
                shift
                ;;
            -s|--skip-setup)
                skip_setup=true
                shift
                ;;
            -n|--no-cleanup)
                cleanup_docker=false
                shift
                ;;
            -v|--verbose)
                verbose=true
                shift
                ;;
            *)
                print_error "Unknown option: $1"
                usage
                exit 1
                ;;
        esac
    done
    
    # Set cleanup flag
    CLEANUP_DOCKER="$cleanup_docker"
    
    # Print banner
    echo "========================================================"
    echo "RabbitMQ Anomaly Detection System Validation"
    echo "========================================================"
    echo "Timestamp: $(date)"
    echo "Config: ${CONFIG_FILE}"
    echo "Reports: ${REPORT_DIR}"
    echo "========================================================"
    
    # Check prerequisites
    check_prerequisites
    
    # Setup environment unless skipped
    if [ "$skip_setup" = false ]; then
        setup_environment
    fi
    
    # Run validation
    local validation_success=true
    
    if [ "$performance_only" = true ]; then
        run_performance_validation || validation_success=false
    else
        run_validation || validation_success=false
    fi
    
    # Cleanup unless skipped
    if [ "$cleanup_docker" = true ]; then
        cleanup_environment
    fi
    
    # Final status
    echo "========================================================"
    if [ "$validation_success" = true ]; then
        print_success "System validation completed successfully!"
        echo "Reports available in: ${REPORT_DIR}"
        exit 0
    else
        print_error "System validation failed!"
        echo "Check reports in: ${REPORT_DIR}"
        exit 1
    fi
}

# Handle script interruption
trap 'print_warning "Validation interrupted by user"; cleanup_environment; exit 1' INT TERM

# Run main function
main "$@"