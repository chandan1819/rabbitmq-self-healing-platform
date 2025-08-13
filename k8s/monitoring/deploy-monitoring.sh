#!/bin/bash

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

NAMESPACE="rabbitmq-anomaly-detection"

echo -e "${GREEN}Deploying Monitoring Stack for RabbitMQ Anomaly Detection System${NC}"

# Function to check if kubectl is available
check_kubectl() {
    if ! command -v kubectl &> /dev/null; then
        echo -e "${RED}kubectl is not installed or not in PATH${NC}"
        exit 1
    fi
}

# Function to check if namespace exists
check_namespace() {
    if ! kubectl get namespace $NAMESPACE &> /dev/null; then
        echo -e "${RED}Namespace $NAMESPACE does not exist. Please deploy the main application first.${NC}"
        exit 1
    fi
    echo -e "${GREEN}✓ Namespace $NAMESPACE exists${NC}"
}

# Function to deploy Prometheus
deploy_prometheus() {
    echo -e "${YELLOW}Deploying Prometheus...${NC}"
    
    # Deploy Prometheus configuration
    kubectl apply -f prometheus-config.yaml
    kubectl apply -f prometheus-rules.yaml
    
    # Deploy Prometheus
    kubectl apply -f prometheus-deployment.yaml
    
    echo -e "${GREEN}✓ Prometheus deployed${NC}"
}

# Function to deploy Grafana
deploy_grafana() {
    echo -e "${YELLOW}Deploying Grafana...${NC}"
    
    # Deploy Grafana configuration and dashboards
    kubectl apply -f grafana-config.yaml
    kubectl apply -f grafana-dashboards.yaml
    
    # Deploy Grafana
    kubectl apply -f grafana-deployment.yaml
    
    echo -e "${GREEN}✓ Grafana deployed${NC}"
}

# Function to deploy AlertManager
deploy_alertmanager() {
    echo -e "${YELLOW}Deploying AlertManager...${NC}"
    
    # Deploy AlertManager configuration
    kubectl apply -f alertmanager-config.yaml
    
    # Deploy AlertManager
    kubectl apply -f alertmanager-deployment.yaml
    
    echo -e "${GREEN}✓ AlertManager deployed${NC}"
}

# Function to wait for deployments
wait_for_deployments() {
    echo -e "${YELLOW}Waiting for monitoring deployments to be ready...${NC}"
    
    deployments=("prometheus" "grafana" "alertmanager")
    
    for deployment in "${deployments[@]}"; do
        echo -e "${YELLOW}Waiting for $deployment...${NC}"
        kubectl wait --for=condition=available --timeout=300s deployment/$deployment -n $NAMESPACE
        echo -e "${GREEN}✓ $deployment is ready${NC}"
    done
}

# Function to configure Prometheus to use AlertManager
configure_prometheus_alertmanager() {
    echo -e "${YELLOW}Configuring Prometheus to use AlertManager...${NC}"
    
    # Update Prometheus config to include AlertManager
    kubectl patch configmap prometheus-config -n $NAMESPACE --patch '
    data:
      prometheus.yml: |
        global:
          scrape_interval: 15s
          evaluation_interval: 15s
          external_labels:
            cluster: "rabbitmq-anomaly-detection"
            
        alerting:
          alertmanagers:
          - static_configs:
            - targets:
              - alertmanager:9093
              
        rule_files:
          - "/etc/prometheus/rules/*.yml"
          
        scrape_configs:
          # ... (existing scrape configs from prometheus-config.yaml)
    '
    
    # Restart Prometheus to pick up new config
    kubectl rollout restart deployment/prometheus -n $NAMESPACE
    
    echo -e "${GREEN}✓ Prometheus configured to use AlertManager${NC}"
}

# Function to check monitoring stack health
check_monitoring_health() {
    echo -e "${YELLOW}Checking monitoring stack health...${NC}"
    
    # Check Prometheus
    echo -e "${YELLOW}Checking Prometheus...${NC}"
    kubectl port-forward -n $NAMESPACE service/prometheus 9090:9090 &
    pf_pid_prom=$!
    sleep 3
    
    if curl -f -s http://localhost:9090/-/healthy > /dev/null; then
        echo -e "${GREEN}✓ Prometheus is healthy${NC}"
    else
        echo -e "${RED}✗ Prometheus health check failed${NC}"
    fi
    
    kill $pf_pid_prom 2>/dev/null || true
    
    # Check Grafana
    echo -e "${YELLOW}Checking Grafana...${NC}"
    kubectl port-forward -n $NAMESPACE service/grafana 3000:3000 &
    pf_pid_graf=$!
    sleep 3
    
    if curl -f -s http://localhost:3000/api/health > /dev/null; then
        echo -e "${GREEN}✓ Grafana is healthy${NC}"
    else
        echo -e "${RED}✗ Grafana health check failed${NC}"
    fi
    
    kill $pf_pid_graf 2>/dev/null || true
    
    # Check AlertManager
    echo -e "${YELLOW}Checking AlertManager...${NC}"
    kubectl port-forward -n $NAMESPACE service/alertmanager 9093:9093 &
    pf_pid_alert=$!
    sleep 3
    
    if curl -f -s http://localhost:9093/-/healthy > /dev/null; then
        echo -e "${GREEN}✓ AlertManager is healthy${NC}"
    else
        echo -e "${RED}✗ AlertManager health check failed${NC}"
    fi
    
    kill $pf_pid_alert 2>/dev/null || true
    
    sleep 2
}

# Function to display access information
show_access_info() {
    echo -e "${GREEN}Monitoring Stack Deployment Complete!${NC}"
    echo -e "${YELLOW}Access Information:${NC}"
    echo ""
    
    # Get external IPs if available
    grafana_ip=$(kubectl get service grafana -n $NAMESPACE -o jsonpath='{.status.loadBalancer.ingress[0].ip}' 2>/dev/null || echo "")
    
    if [[ -n "$grafana_ip" ]]; then
        echo -e "${GREEN}Grafana Dashboard: http://$grafana_ip:3000${NC}"
    else
        echo -e "${GREEN}Grafana Dashboard: kubectl port-forward -n $NAMESPACE service/grafana 3000:3000${NC}"
        echo -e "${GREEN}Then access: http://localhost:3000${NC}"
    fi
    
    echo -e "${GREEN}Grafana Credentials: admin / admin123${NC}"
    echo ""
    echo -e "${GREEN}Prometheus: kubectl port-forward -n $NAMESPACE service/prometheus 9090:9090${NC}"
    echo -e "${GREEN}Then access: http://localhost:9090${NC}"
    echo ""
    echo -e "${GREEN}AlertManager: kubectl port-forward -n $NAMESPACE service/alertmanager 9093:9093${NC}"
    echo -e "${GREEN}Then access: http://localhost:9093${NC}"
    echo ""
    echo -e "${YELLOW}Available Dashboards:${NC}"
    echo -e "  • System Overview - Overall system health and performance"
    echo -e "  • ML Services Performance - Machine learning metrics and model performance"
    echo -e "  • Business KPIs - MTTR, accuracy, false positives, automation success"
    echo ""
    echo -e "${YELLOW}Note: Update AlertManager configuration with your actual Slack webhook URLs and email settings${NC}"
}

# Main deployment flow
main() {
    check_kubectl
    check_namespace
    deploy_prometheus
    deploy_grafana
    deploy_alertmanager
    wait_for_deployments
    configure_prometheus_alertmanager
    check_monitoring_health
    show_access_info
}

# Run main function
main "$@"