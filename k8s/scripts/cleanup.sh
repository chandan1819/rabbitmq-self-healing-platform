#!/bin/bash

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

NAMESPACE="rabbitmq-anomaly-detection"

echo -e "${YELLOW}Cleaning up RabbitMQ Anomaly Detection System${NC}"

# Function to confirm cleanup
confirm_cleanup() {
    echo -e "${RED}This will delete all resources in namespace: $NAMESPACE${NC}"
    read -p "Are you sure you want to continue? (y/N): " -n 1 -r
    echo
    if [[ ! $REPLY =~ ^[Yy]$ ]]; then
        echo -e "${YELLOW}Cleanup cancelled${NC}"
        exit 0
    fi
}

# Function to delete resources
cleanup_resources() {
    echo -e "${YELLOW}Deleting deployments...${NC}"
    kubectl delete -f k8s/deployments/ --ignore-not-found=true
    
    echo -e "${YELLOW}Deleting configmaps...${NC}"
    kubectl delete -f k8s/configmaps/ --ignore-not-found=true
    
    echo -e "${YELLOW}Deleting secrets...${NC}"
    kubectl delete -f k8s/secrets/ --ignore-not-found=true
    
    echo -e "${YELLOW}Deleting namespace...${NC}"
    kubectl delete -f k8s/namespace.yaml --ignore-not-found=true
    
    echo -e "${GREEN}✓ Cleanup completed${NC}"
}

# Function to wait for cleanup completion
wait_for_cleanup() {
    echo -e "${YELLOW}Waiting for resources to be fully deleted...${NC}"
    
    # Wait for namespace to be deleted
    while kubectl get namespace $NAMESPACE &> /dev/null; do
        echo -e "${YELLOW}Waiting for namespace deletion...${NC}"
        sleep 5
    done
    
    echo -e "${GREEN}✓ All resources deleted${NC}"
}

# Main cleanup flow
main() {
    confirm_cleanup
    cleanup_resources
    wait_for_cleanup
    
    echo -e "${GREEN}🎉 Cleanup completed successfully!${NC}"
}

# Run main function
main "$@"