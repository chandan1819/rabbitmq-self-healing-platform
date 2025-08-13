#!/bin/bash

# RabbitMQ Anomaly Detection System - Health Check Script
# This script performs comprehensive health checks across all system components

set -e

# Configuration
NAMESPACE="rabbitmq-anomaly-detection"
API_BASE_URL="https://api.rabbitmq-anomaly-detection.local"
TIMEOUT=30

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Logging functions
log_info() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

log_success() {
    echo -e "${GREEN}[SUCCESS]${NC} $1"
}

log_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

log_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# Check if required tools are available
check_prerequisites() {
    log_info "Checking prerequisites..."
    
    if ! command -v kubectl &> /dev/null; then
        log_error "kubectl is not installed or not in PATH"
        exit 1
    fi
    
    if ! command -v curl &> /dev/null; then
        log_error "curl is not installed or not in PATH"
        exit 1
    fi
    
    if ! command -v jq &> /dev/null; then
        log_warning "jq is not installed - JSON parsing will be limited"
    fi
    
    log_success "Prerequisites check passed"
}

# Check Kubernetes cluster connectivity
check_k8s_connectivity() {
    log_info "Checking Kubernetes cluster connectivity..."
    
    if ! kubectl cluster-info &> /dev/null; then
        log_error "Cannot connect to Kubernetes cluster"
        return 1
    fi
    
    if ! kubectl get namespace "$NAMESPACE" &> /dev/null; then
        log_error "Namespace $NAMESPACE does not exist"
        return 1
    fi
    
    log_success "Kubernetes connectivity check passed"
}

# Check pod status
check_pod_status() {
    log_info "Checking pod status..."
    
    local failed_pods=0
    local total_pods=0
    
    # Get all pods in the namespace
    while IFS= read -r line; do
        if [[ $line == *"NAME"* ]]; then
            continue
        fi
        
        total_pods=$((total_pods + 1))
        
        local pod_name=$(echo "$line" | awk '{print $1}')
        local status=$(echo "$line" | awk '{print $3}')
        local ready=$(echo "$line" | awk '{print $2}')
        
        if [[ "$status" != "Running" ]] || [[ "$ready" == *"0/"* ]]; then
            log_error "Pod $pod_name is not healthy: Status=$status, Ready=$ready"
            failed_pods=$((failed_pods + 1))
        else
            log_success "Pod $pod_name is healthy"
        fi
    done < <(kubectl get pods -n "$NAMESPACE" --no-headers)
    
    if [[ $failed_pods -eq 0 ]]; then
        log_success "All $total_pods pods are healthy"
        return 0
    else
        log_error "$failed_pods out of $total_pods pods are unhealthy"
        return 1
    fi
}

# Check service endpoints
check_service_endpoints() {
    log_info "Checking service endpoints..."
    
    local services=("api-gateway" "ml-services" "decision-engine" "action-executor" "data-collection")
    local failed_services=0
    
    for service in "${services[@]}"; do
        if kubectl get service "$service" -n "$NAMESPACE" &> /dev/null; then
            local endpoints=$(kubectl get endpoints "$service" -n "$NAMESPACE" -o jsonpath='{.subsets[*].addresses[*].ip}' 2>/dev/null)
            if [[ -n "$endpoints" ]]; then
                log_success "Service $service has healthy endpoints"
            else
                log_error "Service $service has no healthy endpoints"
                failed_services=$((failed_services + 1))
            fi
        else
            log_error "Service $service does not exist"
            failed_services=$((failed_services + 1))
        fi
    done
    
    if [[ $failed_services -eq 0 ]]; then
        log_success "All services have healthy endpoints"
        return 0
    else
        log_error "$failed_services services have endpoint issues"
        return 1
    fi
}

# Check API health
check_api_health() {
    log_info "Checking API health..."
    
    # Try to get API health endpoint
    local response
    local http_code
    
    if command -v jq &> /dev/null; then
        response=$(curl -s -w "%{http_code}" --connect-timeout "$TIMEOUT" "$API_BASE_URL/api/v1/health" 2>/dev/null)
        http_code="${response: -3}"
        response="${response%???}"
        
        if [[ "$http_code" == "200" ]]; then
            local status=$(echo "$response" | jq -r '.status' 2>/dev/null)
            if [[ "$status" == "healthy" ]]; then
                log_success "API health check passed"
                
                # Check individual service status
                local services=$(echo "$response" | jq -r '.services | to_entries[] | "\(.key):\(.value)"' 2>/dev/null)
                while IFS= read -r service_status; do
                    local service_name=$(echo "$service_status" | cut -d: -f1)
                    local service_health=$(echo "$service_status" | cut -d: -f2)
                    
                    if [[ "$service_health" == "healthy" ]]; then
                        log_success "Service $service_name is healthy"
                    else
                        log_error "Service $service_name is unhealthy: $service_health"
                    fi
                done <<< "$services"
                
                return 0
            else
                log_error "API reports unhealthy status: $status"
                return 1
            fi
        else
            log_error "API health check failed with HTTP code: $http_code"
            return 1
        fi
    else
        # Fallback without jq
        http_code=$(curl -s -w "%{http_code}" --connect-timeout "$TIMEOUT" "$API_BASE_URL/api/v1/health" -o /dev/null 2>/dev/null)
        if [[ "$http_code" == "200" ]]; then
            log_success "API health check passed (basic check)"
            return 0
        else
            log_error "API health check failed with HTTP code: $http_code"
            return 1
        fi
    fi
}

# Check data flow
check_data_flow() {
    log_info "Checking data flow..."
    
    # Check if InfluxDB has recent data
    local influxdb_pod=$(kubectl get pods -n "$NAMESPACE" -l app=influxdb -o jsonpath='{.items[0].metadata.name}' 2>/dev/null)
    
    if [[ -n "$influxdb_pod" ]]; then
        local recent_data_count
        recent_data_count=$(kubectl exec -n "$NAMESPACE" "$influxdb_pod" -- \
            influx -execute "SELECT COUNT(*) FROM metrics WHERE time > now() - 5m" 2>/dev/null | tail -n 1 | awk '{print $2}' || echo "0")
        
        if [[ "$recent_data_count" -gt 0 ]]; then
            log_success "Data flow check passed - $recent_data_count recent data points found"
        else
            log_warning "No recent data found in InfluxDB (last 5 minutes)"
        fi
    else
        log_warning "InfluxDB pod not found - skipping data flow check"
    fi
    
    # Check Kafka topics
    local kafka_pod=$(kubectl get pods -n "$NAMESPACE" -l app=kafka -o jsonpath='{.items[0].metadata.name}' 2>/dev/null)
    
    if [[ -n "$kafka_pod" ]]; then
        local topics
        topics=$(kubectl exec -n "$NAMESPACE" "$kafka_pod" -- \
            kafka-topics.sh --bootstrap-server localhost:9092 --list 2>/dev/null | grep -E "(metrics|logs|anomalies)" || echo "")
        
        if [[ -n "$topics" ]]; then
            log_success "Kafka topics found: $(echo "$topics" | tr '\n' ' ')"
        else
            log_warning "No expected Kafka topics found"
        fi
    else
        log_warning "Kafka pod not found - skipping topic check"
    fi
}

# Check resource usage
check_resource_usage() {
    log_info "Checking resource usage..."
    
    # Check node resources
    log_info "Node resource usage:"
    kubectl top nodes 2>/dev/null || log_warning "Cannot get node resource usage (metrics-server may not be available)"
    
    # Check pod resources
    log_info "Pod resource usage:"
    kubectl top pods -n "$NAMESPACE" 2>/dev/null || log_warning "Cannot get pod resource usage (metrics-server may not be available)"
    
    # Check for resource constraints
    local constrained_pods
    constrained_pods=$(kubectl get pods -n "$NAMESPACE" -o jsonpath='{range .items[*]}{.metadata.name}{"\t"}{.status.containerStatuses[0].restartCount}{"\t"}{.status.containerStatuses[0].state.waiting.reason}{"\n"}{end}' 2>/dev/null | awk '$3=="CrashLoopBackOff" || $3=="OOMKilled" || $2>5 {print $1}')
    
    if [[ -n "$constrained_pods" ]]; then
        log_warning "Pods with potential resource issues:"
        echo "$constrained_pods"
    fi
}

# Check recent events
check_recent_events() {
    log_info "Checking recent events..."
    
    local warning_events
    warning_events=$(kubectl get events -n "$NAMESPACE" --field-selector type=Warning --sort-by='.lastTimestamp' 2>/dev/null | tail -n 10)
    
    if [[ -n "$warning_events" ]] && [[ "$warning_events" != *"No resources found"* ]]; then
        log_warning "Recent warning events found:"
        echo "$warning_events"
    else
        log_success "No recent warning events"
    fi
}

# Generate health report
generate_health_report() {
    local timestamp=$(date -u +"%Y-%m-%d %H:%M:%S UTC")
    local report_file="/tmp/health-check-report-$(date +%Y%m%d-%H%M%S).txt"
    
    log_info "Generating health report..."
    
    {
        echo "RabbitMQ Anomaly Detection System - Health Check Report"
        echo "Generated: $timestamp"
        echo "======================================================="
        echo ""
        
        echo "SYSTEM OVERVIEW"
        echo "---------------"
        kubectl get pods -n "$NAMESPACE" -o wide 2>/dev/null || echo "Error getting pod information"
        echo ""
        
        echo "SERVICE STATUS"
        echo "--------------"
        kubectl get services -n "$NAMESPACE" 2>/dev/null || echo "Error getting service information"
        echo ""
        
        echo "RECENT EVENTS"
        echo "-------------"
        kubectl get events -n "$NAMESPACE" --sort-by='.lastTimestamp' 2>/dev/null | tail -n 20 || echo "Error getting events"
        echo ""
        
        echo "RESOURCE USAGE"
        echo "--------------"
        kubectl top pods -n "$NAMESPACE" 2>/dev/null || echo "Resource usage information not available"
        echo ""
        
    } > "$report_file"
    
    log_success "Health report generated: $report_file"
}

# Main health check function
main() {
    echo "======================================================="
    echo "RabbitMQ Anomaly Detection System - Health Check"
    echo "Started: $(date -u +"%Y-%m-%d %H:%M:%S UTC")"
    echo "======================================================="
    echo ""
    
    local overall_status=0
    
    # Run all checks
    check_prerequisites || overall_status=1
    echo ""
    
    check_k8s_connectivity || overall_status=1
    echo ""
    
    check_pod_status || overall_status=1
    echo ""
    
    check_service_endpoints || overall_status=1
    echo ""
    
    check_api_health || overall_status=1
    echo ""
    
    check_data_flow
    echo ""
    
    check_resource_usage
    echo ""
    
    check_recent_events
    echo ""
    
    # Generate report if requested
    if [[ "${1:-}" == "--report" ]]; then
        generate_health_report
        echo ""
    fi
    
    # Final status
    echo "======================================================="
    if [[ $overall_status -eq 0 ]]; then
        log_success "Overall system health: HEALTHY"
        echo "All critical checks passed successfully."
    else
        log_error "Overall system health: DEGRADED"
        echo "One or more critical checks failed. Please review the output above."
    fi
    echo "Completed: $(date -u +"%Y-%m-%d %H:%M:%S UTC")"
    echo "======================================================="
    
    exit $overall_status
}

# Handle command line arguments
case "${1:-}" in
    --help|-h)
        echo "Usage: $0 [--report] [--help]"
        echo ""
        echo "Options:"
        echo "  --report    Generate detailed health report file"
        echo "  --help      Show this help message"
        echo ""
        echo "This script performs comprehensive health checks on the"
        echo "RabbitMQ Anomaly Detection System components."
        exit 0
        ;;
    *)
        main "$@"
        ;;
esac