#!/bin/bash

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Configuration
NAMESPACE="rabbitmq-anomaly-detection"
TIMEOUT=300

echo -e "${GREEN}Starting deployment of RabbitMQ Anomaly Detection System${NC}"

# Function to check if kubectl is available
check_kubectl() {
    if ! command -v kubectl &> /dev/null; then
        echo -e "${RED}kubectl is not installed or not in PATH${NC}"
        exit 1
    fi
}

# Function to check if cluster is accessible
check_cluster() {
    if ! kubectl cluster-info &> /dev/null; then
        echo -e "${RED}Cannot connect to Kubernetes cluster${NC}"
        exit 1
    fi
    echo -e "${GREEN}✓ Connected to Kubernetes cluster${NC}"
}

# Function to create namespace
create_namespace() {
    echo -e "${YELLOW}Creating namespace...${NC}"
    kubectl apply -f k8s/namespace.yaml
    echo -e "${GREEN}✓ Namespace created${NC}"
}

# Function to deploy secrets
deploy_secrets() {
    echo -e "${YELLOW}Deploying secrets...${NC}"
    kubectl apply -f k8s/secrets/
    echo -e "${GREEN}✓ Secrets deployed${NC}"
}

# Function to deploy configmaps
deploy_configmaps() {
    echo -e "${YELLOW}Deploying configmaps...${NC}"
    kubectl apply -f k8s/configmaps/
    echo -e "${GREEN}✓ ConfigMaps deployed${NC}"
}

# Function to deploy applications
deploy_applications() {
    echo -e "${YELLOW}Deploying applications...${NC}"
    kubectl apply -f k8s/deployments/
    echo -e "${GREEN}✓ Applications deployed${NC}"
}

# Function to wait for deployments
wait_for_deployments() {
    echo -e "${YELLOW}Waiting for deployments to be ready...${NC}"
    
    deployments=(
        "data-collection"
        "ml-services"
        "decision-engine"
        "action-executor"
        "alert-manager"
        "api-gateway"
        "web-dashboard"
        "data-storage"
        "stream-processor"
        "data-quality"
    )
    
    for deployment in "${deployments[@]}"; do
        echo -e "${YELLOW}Waiting for $deployment...${NC}"
        kubectl wait --for=condition=available --timeout=${TIMEOUT}s deployment/$deployment -n $NAMESPACE
        echo -e "${GREEN}✓ $deployment is ready${NC}"
    done
}

# Function to check health endpoints
check_health() {
    echo -e "${YELLOW}Checking service health...${NC}"
    
    # Port forward to check health endpoints
    services=(
        "data-collection:8080"
        "decision-engine:8080"
        "action-executor:8080"
        "alert-manager:8080"
        "api-gateway:8080"
        "data-storage:8080"
        "stream-processor:8080"
        "data-quality:8080"
        "ml-services:5001"
    )
    
    for service in "${services[@]}"; do
        service_name=$(echo $service | cut -d: -f1)
        port=$(echo $service | cut -d: -f2)
        
        echo -e "${YELLOW}Checking $service_name health...${NC}"
        
        # Start port-forward in background
        kubectl port-forward -n $NAMESPACE service/$service_name $port:$port &
        pf_pid=$!
        
        # Wait a moment for port-forward to establish
        sleep 2
        
        # Check health endpoint
        if curl -f -s http://localhost:$port/health > /dev/null; then
            echo -e "${GREEN}✓ $service_name is healthy${NC}"
        else
            echo -e "${RED}✗ $service_name health check failed${NC}"
        fi
        
        # Kill port-forward
        kill $pf_pid 2>/dev/null || true
        sleep 1
    done
}

# Function to display deployment status
show_status() {
    echo -e "${GREEN}Deployment Status:${NC}"
    kubectl get pods -n $NAMESPACE
    echo ""
    kubectl get services -n $NAMESPACE
}

# Main deployment flow
main() {
    check_kubectl
    check_cluster
    create_namespace
    deploy_secrets
    deploy_configmaps
    deploy_applications
    wait_for_deployments
    check_health
    show_status
    
    echo -e "${GREEN}🎉 Deployment completed successfully!${NC}"
    echo -e "${YELLOW}Access the web dashboard at: http://$(kubectl get service web-dashboard -n $NAMESPACE -o jsonpath='{.status.loadBalancer.ingress[0].ip}')${NC}"
    echo -e "${YELLOW}API Gateway available at: http://$(kubectl get service api-gateway -n $NAMESPACE -o jsonpath='{.status.loadBalancer.ingress[0].ip}')${NC}"
}

# Run main function
main "$@"