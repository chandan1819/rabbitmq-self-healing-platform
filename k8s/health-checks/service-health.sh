#!/bin/bash

# Health check script for individual services
# Usage: ./service-health.sh <service-name> <port>

set -e

SERVICE_NAME=${1:-"data-collection"}
PORT=${2:-"8080"}
NAMESPACE="rabbitmq-anomaly-detection"
TIMEOUT=10

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo -e "${YELLOW}Checking health of $SERVICE_NAME on port $PORT${NC}"

# Function to check if service exists
check_service_exists() {
    if ! kubectl get service $SERVICE_NAME -n $NAMESPACE &> /dev/null; then
        echo -e "${RED}Service $SERVICE_NAME not found in namespace $NAMESPACE${NC}"
        exit 1
    fi
}

# Function to check pod status
check_pod_status() {
    pods=$(kubectl get pods -n $NAMESPACE -l app=$SERVICE_NAME --no-headers -o custom-columns=":metadata.name")
    
    if [[ -z "$pods" ]]; then
        echo -e "${RED}No pods found for service $SERVICE_NAME${NC}"
        exit 1
    fi
    
    for pod in $pods; do
        status=$(kubectl get pod $pod -n $NAMESPACE -o jsonpath='{.status.phase}')
        ready=$(kubectl get pod $pod -n $NAMESPACE -o jsonpath='{.status.conditions[?(@.type=="Ready")].status}')
        
        if [[ "$status" == "Running" && "$ready" == "True" ]]; then
            echo -e "${GREEN}✓ Pod $pod is running and ready${NC}"
        else
            echo -e "${RED}✗ Pod $pod is not ready (Status: $status, Ready: $ready)${NC}"
            return 1
        fi
    done
}

# Function to check health endpoint
check_health_endpoint() {
    echo -e "${YELLOW}Testing health endpoint...${NC}"
    
    # Start port-forward in background
    kubectl port-forward -n $NAMESPACE service/$SERVICE_NAME $PORT:$PORT &
    pf_pid=$!
    
    # Wait for port-forward to establish
    sleep 3
    
    # Check health endpoint with timeout
    if timeout $TIMEOUT curl -f -s http://localhost:$PORT/health > /dev/null; then
        echo -e "${GREEN}✓ Health endpoint is responding${NC}"
        health_status=0
    else
        echo -e "${RED}✗ Health endpoint is not responding${NC}"
        health_status=1
    fi
    
    # Kill port-forward
    kill $pf_pid 2>/dev/null || true
    sleep 1
    
    return $health_status
}

# Function to check service metrics (if available)
check_service_metrics() {
    echo -e "${YELLOW}Checking service metrics...${NC}"
    
    # Get resource usage if metrics server is available
    if kubectl top pods -n $NAMESPACE -l app=$SERVICE_NAME &> /dev/null; then
        echo -e "${GREEN}Resource usage:${NC}"
        kubectl top pods -n $NAMESPACE -l app=$SERVICE_NAME
    else
        echo -e "${YELLOW}Metrics server not available${NC}"
    fi
}

# Function to check recent logs
check_recent_logs() {
    echo -e "${YELLOW}Checking recent logs for errors...${NC}"
    
    pods=$(kubectl get pods -n $NAMESPACE -l app=$SERVICE_NAME --no-headers -o custom-columns=":metadata.name")
    
    for pod in $pods; do
        error_count=$(kubectl logs $pod -n $NAMESPACE --tail=50 | grep -i error | wc -l)
        
        if [[ $error_count -eq 0 ]]; then
            echo -e "${GREEN}✓ $pod has no recent errors${NC}"
        else
            echo -e "${YELLOW}⚠ $pod has $error_count error(s) in recent logs${NC}"
            echo -e "${YELLOW}Recent errors:${NC}"
            kubectl logs $pod -n $NAMESPACE --tail=50 | grep -i error | tail -3
        fi
    done
}

# Main health check flow
main() {
    check_service_exists
    check_pod_status
    check_health_endpoint
    check_service_metrics
    check_recent_logs
    
    echo -e "${GREEN}Health check completed for $SERVICE_NAME${NC}"
}

# Run main function
main "$@"