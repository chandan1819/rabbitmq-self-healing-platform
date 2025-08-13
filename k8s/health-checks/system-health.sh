#!/bin/bash

# System-wide health check script
# Checks all services in the RabbitMQ Anomaly Detection System

set -e

NAMESPACE="rabbitmq-anomaly-detection"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Service configurations: service_name:port
declare -A SERVICES=(
    ["data-collection"]="8080"
    ["ml-services"]="5001"
    ["decision-engine"]="8080"
    ["action-executor"]="8080"
    ["alert-manager"]="8080"
    ["api-gateway"]="8080"
    ["data-storage"]="8080"
    ["stream-processor"]="8080"
    ["data-quality"]="8080"
)

echo -e "${BLUE}🔍 RabbitMQ Anomaly Detection System Health Check${NC}"
echo -e "${BLUE}================================================${NC}"

# Function to check overall cluster health
check_cluster_health() {
    echo -e "${YELLOW}Checking Kubernetes cluster health...${NC}"
    
    if kubectl cluster-info &> /dev/null; then
        echo -e "${GREEN}✓ Kubernetes cluster is accessible${NC}"
    else
        echo -e "${RED}✗ Cannot connect to Kubernetes cluster${NC}"
        exit 1
    fi
    
    # Check namespace
    if kubectl get namespace $NAMESPACE &> /dev/null; then
        echo -e "${GREEN}✓ Namespace $NAMESPACE exists${NC}"
    else
        echo -e "${RED}✗ Namespace $NAMESPACE not found${NC}"
        exit 1
    fi
}

# Function to check individual service health
check_service_health() {
    local service_name=$1
    local port=$2
    
    echo -e "${YELLOW}Checking $service_name...${NC}"
    
    # Check if service exists
    if ! kubectl get service $service_name -n $NAMESPACE &> /dev/null; then
        echo -e "${RED}✗ Service $service_name not found${NC}"
        return 1
    fi
    
    # Check pod status
    pods=$(kubectl get pods -n $NAMESPACE -l app=$service_name --no-headers -o custom-columns=":metadata.name")
    
    if [[ -z "$pods" ]]; then
        echo -e "${RED}✗ No pods found for $service_name${NC}"
        return 1
    fi
    
    local all_ready=true
    for pod in $pods; do
        status=$(kubectl get pod $pod -n $NAMESPACE -o jsonpath='{.status.phase}')
        ready=$(kubectl get pod $pod -n $NAMESPACE -o jsonpath='{.status.conditions[?(@.type=="Ready")].status}')
        
        if [[ "$status" != "Running" || "$ready" != "True" ]]; then
            echo -e "${RED}✗ Pod $pod is not ready (Status: $status, Ready: $ready)${NC}"
            all_ready=false
        fi
    done
    
    if $all_ready; then
        echo -e "${GREEN}✓ All pods for $service_name are ready${NC}"
    else
        return 1
    fi
    
    # Check health endpoint
    kubectl port-forward -n $NAMESPACE service/$service_name $port:$port &
    pf_pid=$!
    sleep 2
    
    if timeout 5 curl -f -s http://localhost:$port/health > /dev/null 2>&1; then
        echo -e "${GREEN}✓ $service_name health endpoint is responding${NC}"
        health_ok=true
    else
        echo -e "${RED}✗ $service_name health endpoint is not responding${NC}"
        health_ok=false
    fi
    
    kill $pf_pid 2>/dev/null || true
    sleep 1
    
    if $health_ok; then
        return 0
    else
        return 1
    fi
}

# Function to check system resources
check_system_resources() {
    echo -e "${YELLOW}Checking system resources...${NC}"
    
    if kubectl top nodes &> /dev/null; then
        echo -e "${GREEN}Node resource usage:${NC}"
        kubectl top nodes
        echo ""
        
        echo -e "${GREEN}Pod resource usage:${NC}"
        kubectl top pods -n $NAMESPACE
    else
        echo -e "${YELLOW}⚠ Metrics server not available, skipping resource check${NC}"
    fi
}

# Function to check persistent volumes
check_persistent_volumes() {
    echo -e "${YELLOW}Checking persistent volumes...${NC}"
    
    pvcs=$(kubectl get pvc -n $NAMESPACE --no-headers -o custom-columns=":metadata.name" 2>/dev/null || echo "")
    
    if [[ -n "$pvcs" ]]; then
        for pvc in $pvcs; do
            status=$(kubectl get pvc $pvc -n $NAMESPACE -o jsonpath='{.status.phase}')
            if [[ "$status" == "Bound" ]]; then
                echo -e "${GREEN}✓ PVC $pvc is bound${NC}"
            else
                echo -e "${RED}✗ PVC $pvc is not bound (Status: $status)${NC}"
            fi
        done
    else
        echo -e "${YELLOW}No persistent volume claims found${NC}"
    fi
}

# Function to generate health summary
generate_health_summary() {
    local healthy_services=$1
    local total_services=$2
    
    echo -e "${BLUE}================================================${NC}"
    echo -e "${BLUE}Health Check Summary${NC}"
    echo -e "${BLUE}================================================${NC}"
    
    if [[ $healthy_services -eq $total_services ]]; then
        echo -e "${GREEN}🎉 All services are healthy ($healthy_services/$total_services)${NC}"
        echo -e "${GREEN}System is operating normally${NC}"
    else
        echo -e "${YELLOW}⚠ Some services have issues ($healthy_services/$total_services healthy)${NC}"
        echo -e "${YELLOW}Please check the failed services above${NC}"
    fi
    
    echo -e "${BLUE}================================================${NC}"
}

# Main health check flow
main() {
    check_cluster_health
    echo ""
    
    local healthy_services=0
    local total_services=${#SERVICES[@]}
    
    # Check each service
    for service_name in "${!SERVICES[@]}"; do
        port=${SERVICES[$service_name]}
        
        if check_service_health "$service_name" "$port"; then
            ((healthy_services++))
        fi
        echo ""
    done
    
    check_system_resources
    echo ""
    
    check_persistent_volumes
    echo ""
    
    generate_health_summary $healthy_services $total_services
    
    # Exit with error if not all services are healthy
    if [[ $healthy_services -ne $total_services ]]; then
        exit 1
    fi
}

# Run main function
main "$@"