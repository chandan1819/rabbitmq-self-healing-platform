#!/bin/bash

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

NAMESPACE="rabbitmq-anomaly-detection"

echo -e "${GREEN}Validating RabbitMQ Anomaly Detection System Deployment${NC}"

# Function to validate pod status
validate_pods() {
    echo -e "${YELLOW}Validating pod status...${NC}"
    
    # Get all pods in namespace
    pods=$(kubectl get pods -n $NAMESPACE --no-headers -o custom-columns=":metadata.name")
    
    for pod in $pods; do
        status=$(kubectl get pod $pod -n $NAMESPACE -o jsonpath='{.status.phase}')
        ready=$(kubectl get pod $pod -n $NAMESPACE -o jsonpath='{.status.conditions[?(@.type=="Ready")].status}')
        
        if [[ "$status" == "Running" && "$ready" == "True" ]]; then
            echo -e "${GREEN}✓ $pod is running and ready${NC}"
        else
            echo -e "${RED}✗ $pod is not ready (Status: $status, Ready: $ready)${NC}"
            kubectl describe pod $pod -n $NAMESPACE | tail -10
        fi
    done
}

# Function to validate services
validate_services() {
    echo -e "${YELLOW}Validating services...${NC}"
    
    services=$(kubectl get services -n $NAMESPACE --no-headers -o custom-columns=":metadata.name")
    
    for service in $services; do
        endpoints=$(kubectl get endpoints $service -n $NAMESPACE -o jsonpath='{.subsets[*].addresses[*].ip}' | wc -w)
        
        if [[ $endpoints -gt 0 ]]; then
            echo -e "${GREEN}✓ $service has $endpoints endpoint(s)${NC}"
        else
            echo -e "${RED}✗ $service has no endpoints${NC}"
        fi
    done
}

# Function to validate configmaps and secrets
validate_configs() {
    echo -e "${YELLOW}Validating configurations...${NC}"
    
    # Check ConfigMaps
    configmaps=$(kubectl get configmaps -n $NAMESPACE --no-headers -o custom-columns=":metadata.name")
    for cm in $configmaps; do
        if kubectl get configmap $cm -n $NAMESPACE &> /dev/null; then
            echo -e "${GREEN}✓ ConfigMap $cm exists${NC}"
        else
            echo -e "${RED}✗ ConfigMap $cm missing${NC}"
        fi
    done
    
    # Check Secrets
    secrets=$(kubectl get secrets -n $NAMESPACE --no-headers -o custom-columns=":metadata.name")
    for secret in $secrets; do
        if kubectl get secret $secret -n $NAMESPACE &> /dev/null; then
            echo -e "${GREEN}✓ Secret $secret exists${NC}"
        else
            echo -e "${RED}✗ Secret $secret missing${NC}"
        fi
    done
}

# Function to validate resource usage
validate_resources() {
    echo -e "${YELLOW}Validating resource usage...${NC}"
    
    # Check if metrics server is available
    if kubectl top nodes &> /dev/null; then
        echo -e "${GREEN}Resource usage by pods:${NC}"
        kubectl top pods -n $NAMESPACE
    else
        echo -e "${YELLOW}Metrics server not available, skipping resource validation${NC}"
    fi
}

# Function to validate networking
validate_networking() {
    echo -e "${YELLOW}Validating networking...${NC}"
    
    # Check if services are accessible internally
    test_pod="network-test-$(date +%s)"
    
    kubectl run $test_pod -n $NAMESPACE --image=curlimages/curl:latest --rm -it --restart=Never -- /bin/sh -c "
        echo 'Testing internal service connectivity...'
        
        services='data-collection:8080 decision-engine:8080 action-executor:8080 alert-manager:8080 api-gateway:8080 data-storage:8080 stream-processor:8080 data-quality:8080 ml-services:5001'
        
        for service in \$services; do
            service_name=\$(echo \$service | cut -d: -f1)
            port=\$(echo \$service | cut -d: -f2)
            
            if curl -f -s --max-time 5 http://\$service_name:\$port/health > /dev/null; then
                echo \"✓ \$service_name:\$port is accessible\"
            else
                echo \"✗ \$service_name:\$port is not accessible\"
            fi
        done
    " || echo -e "${YELLOW}Network test pod failed to run${NC}"
}

# Function to check logs for errors
validate_logs() {
    echo -e "${YELLOW}Checking recent logs for errors...${NC}"
    
    pods=$(kubectl get pods -n $NAMESPACE --no-headers -o custom-columns=":metadata.name")
    
    for pod in $pods; do
        error_count=$(kubectl logs $pod -n $NAMESPACE --tail=100 | grep -i error | wc -l)
        
        if [[ $error_count -eq 0 ]]; then
            echo -e "${GREEN}✓ $pod has no recent errors${NC}"
        else
            echo -e "${YELLOW}⚠ $pod has $error_count error(s) in recent logs${NC}"
            kubectl logs $pod -n $NAMESPACE --tail=5 | grep -i error || true
        fi
    done
}

# Function to generate validation report
generate_report() {
    echo -e "${GREEN}Generating validation report...${NC}"
    
    report_file="validation-report-$(date +%Y%m%d-%H%M%S).txt"
    
    {
        echo "RabbitMQ Anomaly Detection System Validation Report"
        echo "Generated: $(date)"
        echo "Namespace: $NAMESPACE"
        echo ""
        
        echo "=== Pod Status ==="
        kubectl get pods -n $NAMESPACE
        echo ""
        
        echo "=== Service Status ==="
        kubectl get services -n $NAMESPACE
        echo ""
        
        echo "=== ConfigMaps ==="
        kubectl get configmaps -n $NAMESPACE
        echo ""
        
        echo "=== Secrets ==="
        kubectl get secrets -n $NAMESPACE
        echo ""
        
        echo "=== Events ==="
        kubectl get events -n $NAMESPACE --sort-by='.lastTimestamp' | tail -20
        
    } > $report_file
    
    echo -e "${GREEN}✓ Validation report saved to $report_file${NC}"
}

# Main validation flow
main() {
    validate_pods
    validate_services
    validate_configs
    validate_resources
    validate_networking
    validate_logs
    generate_report
    
    echo -e "${GREEN}🎉 Validation completed!${NC}"
}

# Run main function
main "$@"