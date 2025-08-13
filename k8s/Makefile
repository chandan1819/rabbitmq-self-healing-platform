# Makefile for RabbitMQ Anomaly Detection System Kubernetes Deployment

# Configuration
NAMESPACE := rabbitmq-anomaly-detection
KUBECTL := kubectl
TIMEOUT := 300

# Colors
GREEN := \033[0;32m
YELLOW := \033[1;33m
RED := \033[0;31m
NC := \033[0m # No Color

.PHONY: help deploy validate health cleanup status logs port-forward scale backup

# Default target
help: ## Show this help message
	@echo "RabbitMQ Anomaly Detection System - Kubernetes Deployment"
	@echo "========================================================="
	@echo ""
	@echo "Available targets:"
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  $(YELLOW)%-15s$(NC) %s\n", $$1, $$2}' $(MAKEFILE_LIST)

# Deployment targets
deploy: ## Deploy the entire system
	@echo -e "$(GREEN)Deploying RabbitMQ Anomaly Detection System...$(NC)"
	@./scripts/deploy.sh

deploy-namespace: ## Create namespace only
	@echo -e "$(YELLOW)Creating namespace...$(NC)"
	@$(KUBECTL) apply -f namespace.yaml

deploy-secrets: ## Deploy secrets only
	@echo -e "$(YELLOW)Deploying secrets...$(NC)"
	@$(KUBECTL) apply -f secrets/

deploy-configmaps: ## Deploy configmaps only
	@echo -e "$(YELLOW)Deploying configmaps...$(NC)"
	@$(KUBECTL) apply -f configmaps/

deploy-apps: ## Deploy applications only
	@echo -e "$(YELLOW)Deploying applications...$(NC)"
	@$(KUBECTL) apply -f deployments/

# Validation targets
validate: ## Run deployment validation
	@echo -e "$(GREEN)Validating deployment...$(NC)"
	@./scripts/validate.sh

health: ## Check system health
	@echo -e "$(GREEN)Checking system health...$(NC)"
	@./health-checks/system-health.sh

health-service: ## Check specific service health (usage: make health-service SERVICE=ml-services PORT=5001)
	@echo -e "$(GREEN)Checking $(SERVICE) health...$(NC)"
	@./health-checks/service-health.sh $(SERVICE) $(PORT)

# Status and monitoring targets
status: ## Show deployment status
	@echo -e "$(GREEN)Deployment Status:$(NC)"
	@$(KUBECTL) get pods -n $(NAMESPACE)
	@echo ""
	@$(KUBECTL) get services -n $(NAMESPACE)

logs: ## Show logs for all services
	@echo -e "$(GREEN)Recent logs from all services:$(NC)"
	@for pod in $$($(KUBECTL) get pods -n $(NAMESPACE) --no-headers -o custom-columns=":metadata.name"); do \
		echo -e "$(YELLOW)=== $$pod ===$(NC)"; \
		$(KUBECTL) logs $$pod -n $(NAMESPACE) --tail=10 || true; \
		echo ""; \
	done

logs-service: ## Show logs for specific service (usage: make logs-service SERVICE=ml-services)
	@echo -e "$(GREEN)Logs for $(SERVICE):$(NC)"
	@$(KUBECTL) logs -f deployment/$(SERVICE) -n $(NAMESPACE)

events: ## Show recent events
	@echo -e "$(GREEN)Recent events:$(NC)"
	@$(KUBECTL) get events -n $(NAMESPACE) --sort-by='.lastTimestamp' | tail -20

# Port forwarding targets
port-forward-dashboard: ## Port forward web dashboard (localhost:3000)
	@echo -e "$(GREEN)Port forwarding web dashboard to localhost:3000$(NC)"
	@$(KUBECTL) port-forward -n $(NAMESPACE) service/web-dashboard 3000:80

port-forward-api: ## Port forward API gateway (localhost:8080)
	@echo -e "$(GREEN)Port forwarding API gateway to localhost:8080$(NC)"
	@$(KUBECTL) port-forward -n $(NAMESPACE) service/api-gateway 8080:80

port-forward-ml: ## Port forward ML services (localhost:5000)
	@echo -e "$(GREEN)Port forwarding ML services to localhost:5000$(NC)"
	@$(KUBECTL) port-forward -n $(NAMESPACE) service/ml-services 5000:5000

# Scaling targets
scale-ml: ## Scale ML services (usage: make scale-ml REPLICAS=5)
	@echo -e "$(GREEN)Scaling ML services to $(REPLICAS) replicas$(NC)"
	@$(KUBECTL) scale deployment ml-services -n $(NAMESPACE) --replicas=$(REPLICAS)

scale-api: ## Scale API gateway (usage: make scale-api REPLICAS=3)
	@echo -e "$(GREEN)Scaling API gateway to $(REPLICAS) replicas$(NC)"
	@$(KUBECTL) scale deployment api-gateway -n $(NAMESPACE) --replicas=$(REPLICAS)

scale-stream: ## Scale stream processor (usage: make scale-stream REPLICAS=4)
	@echo -e "$(GREEN)Scaling stream processor to $(REPLICAS) replicas$(NC)"
	@$(KUBECTL) scale deployment stream-processor -n $(NAMESPACE) --replicas=$(REPLICAS)

# Autoscaling targets
enable-hpa-ml: ## Enable HPA for ML services
	@echo -e "$(GREEN)Enabling HPA for ML services$(NC)"
	@$(KUBECTL) autoscale deployment ml-services -n $(NAMESPACE) --cpu-percent=70 --min=2 --max=10

enable-hpa-api: ## Enable HPA for API gateway
	@echo -e "$(GREEN)Enabling HPA for API gateway$(NC)"
	@$(KUBECTL) autoscale deployment api-gateway -n $(NAMESPACE) --cpu-percent=60 --min=2 --max=8

disable-hpa: ## Disable all HPA
	@echo -e "$(YELLOW)Disabling all HPA$(NC)"
	@$(KUBECTL) delete hpa --all -n $(NAMESPACE) || true

# Configuration management
update-config: ## Update configmaps
	@echo -e "$(YELLOW)Updating configmaps...$(NC)"
	@$(KUBECTL) apply -f configmaps/
	@echo -e "$(GREEN)Restarting deployments to pick up new config...$(NC)"
	@$(KUBECTL) rollout restart deployment -n $(NAMESPACE)

update-secrets: ## Update secrets
	@echo -e "$(YELLOW)Updating secrets...$(NC)"
	@$(KUBECTL) apply -f secrets/
	@echo -e "$(GREEN)Restarting deployments to pick up new secrets...$(NC)"
	@$(KUBECTL) rollout restart deployment -n $(NAMESPACE)

# Backup and restore
backup: ## Backup all configurations
	@echo -e "$(GREEN)Creating backup...$(NC)"
	@mkdir -p backups
	@$(KUBECTL) get all,configmaps,secrets -n $(NAMESPACE) -o yaml > backups/backup-$$(date +%Y%m%d-%H%M%S).yaml
	@echo -e "$(GREEN)Backup created in backups/ directory$(NC)"

backup-models: ## Backup ML models
	@echo -e "$(GREEN)Backing up ML models...$(NC)"
	@mkdir -p backups
	@pod=$$($(KUBECTL) get pods -n $(NAMESPACE) -l app=ml-services --no-headers -o custom-columns=":metadata.name" | head -1); \
	$(KUBECTL) exec -n $(NAMESPACE) $$pod -- tar -czf /tmp/models-backup.tar.gz /app/models || true; \
	$(KUBECTL) cp $(NAMESPACE)/$$pod:/tmp/models-backup.tar.gz backups/models-backup-$$(date +%Y%m%d-%H%M%S).tar.gz || true
	@echo -e "$(GREEN)Models backup created in backups/ directory$(NC)"

# Troubleshooting
debug-pod: ## Debug specific pod (usage: make debug-pod POD=ml-services-xxx)
	@echo -e "$(GREEN)Debugging pod $(POD)$(NC)"
	@$(KUBECTL) describe pod $(POD) -n $(NAMESPACE)
	@echo ""
	@echo -e "$(YELLOW)Recent logs:$(NC)"
	@$(KUBECTL) logs $(POD) -n $(NAMESPACE) --tail=50

debug-service: ## Debug specific service (usage: make debug-service SERVICE=ml-services)
	@echo -e "$(GREEN)Debugging service $(SERVICE)$(NC)"
	@$(KUBECTL) describe service $(SERVICE) -n $(NAMESPACE)
	@echo ""
	@echo -e "$(YELLOW)Endpoints:$(NC)"
	@$(KUBECTL) get endpoints $(SERVICE) -n $(NAMESPACE)
	@echo ""
	@echo -e "$(YELLOW)Pods:$(NC)"
	@$(KUBECTL) get pods -n $(NAMESPACE) -l app=$(SERVICE)

shell: ## Get shell in specific pod (usage: make shell POD=ml-services-xxx)
	@echo -e "$(GREEN)Opening shell in pod $(POD)$(NC)"
	@$(KUBECTL) exec -it $(POD) -n $(NAMESPACE) -- /bin/sh

# Resource monitoring
top: ## Show resource usage
	@echo -e "$(GREEN)Resource usage:$(NC)"
	@$(KUBECTL) top nodes || echo -e "$(YELLOW)Metrics server not available$(NC)"
	@echo ""
	@$(KUBECTL) top pods -n $(NAMESPACE) || echo -e "$(YELLOW)Metrics server not available$(NC)"

# Restart targets
restart-all: ## Restart all deployments
	@echo -e "$(GREEN)Restarting all deployments...$(NC)"
	@$(KUBECTL) rollout restart deployment -n $(NAMESPACE)

restart-service: ## Restart specific service (usage: make restart-service SERVICE=ml-services)
	@echo -e "$(GREEN)Restarting $(SERVICE)...$(NC)"
	@$(KUBECTL) rollout restart deployment/$(SERVICE) -n $(NAMESPACE)

# Wait targets
wait-ready: ## Wait for all deployments to be ready
	@echo -e "$(GREEN)Waiting for all deployments to be ready...$(NC)"
	@$(KUBECTL) wait --for=condition=available --timeout=$(TIMEOUT)s deployment --all -n $(NAMESPACE)

wait-service: ## Wait for specific service to be ready (usage: make wait-service SERVICE=ml-services)
	@echo -e "$(GREEN)Waiting for $(SERVICE) to be ready...$(NC)"
	@$(KUBECTL) wait --for=condition=available --timeout=$(TIMEOUT)s deployment/$(SERVICE) -n $(NAMESPACE)

# Cleanup targets
cleanup: ## Remove the entire system
	@echo -e "$(RED)Cleaning up RabbitMQ Anomaly Detection System...$(NC)"
	@./scripts/cleanup.sh

cleanup-pods: ## Delete all pods (they will be recreated)
	@echo -e "$(YELLOW)Deleting all pods...$(NC)"
	@$(KUBECTL) delete pods --all -n $(NAMESPACE)

# Development targets
dev-setup: ## Setup development environment
	@echo -e "$(GREEN)Setting up development environment...$(NC)"
	@make deploy-namespace
	@make deploy-secrets
	@make deploy-configmaps

dev-deploy: ## Deploy for development (with port forwards)
	@echo -e "$(GREEN)Deploying for development...$(NC)"
	@make deploy
	@echo -e "$(GREEN)Starting port forwards...$(NC)"
	@make port-forward-dashboard &
	@make port-forward-api &
	@echo -e "$(GREEN)Development environment ready!$(NC)"
	@echo -e "$(YELLOW)Web Dashboard: http://localhost:3000$(NC)"
	@echo -e "$(YELLOW)API Gateway: http://localhost:8080$(NC)"

# Testing targets
test-connectivity: ## Test internal service connectivity
	@echo -e "$(GREEN)Testing internal service connectivity...$(NC)"
	@$(KUBECTL) run connectivity-test --image=curlimages/curl:latest --rm -it --restart=Never -n $(NAMESPACE) -- /bin/sh -c "\
		echo 'Testing service connectivity...'; \
		services='data-collection:8080 decision-engine:8080 action-executor:8080 alert-manager:8080 api-gateway:8080 data-storage:8080 stream-processor:8080 data-quality:8080 ml-services:5001'; \
		for service in \$$services; do \
			service_name=\$$(echo \$$service | cut -d: -f1); \
			port=\$$(echo \$$service | cut -d: -f2); \
			if curl -f -s --max-time 5 http://\$$service_name:\$$port/health > /dev/null; then \
				echo \"✓ \$$service_name:\$$port is accessible\"; \
			else \
				echo \"✗ \$$service_name:\$$port is not accessible\"; \
			fi; \
		done"

# Monitoring targets
deploy-monitoring: ## Deploy monitoring stack (Prometheus, Grafana, AlertManager)
	@echo -e "$(GREEN)Deploying monitoring stack...$(NC)"
	@cd monitoring && ./deploy-monitoring.sh

monitoring-status: ## Show monitoring stack status
	@echo -e "$(GREEN)Monitoring Stack Status:$(NC)"
	@$(KUBECTL) get pods -n $(NAMESPACE) -l component=monitoring
	@echo ""
	@$(KUBECTL) get services -n $(NAMESPACE) -l component=monitoring

port-forward-grafana: ## Port forward Grafana (localhost:3000)
	@echo -e "$(GREEN)Port forwarding Grafana to localhost:3000$(NC)"
	@$(KUBECTL) port-forward -n $(NAMESPACE) service/grafana 3000:3000

port-forward-prometheus: ## Port forward Prometheus (localhost:9090)
	@echo -e "$(GREEN)Port forwarding Prometheus to localhost:9090$(NC)"
	@$(KUBECTL) port-forward -n $(NAMESPACE) service/prometheus 9090:9090

port-forward-alertmanager: ## Port forward AlertManager (localhost:9093)
	@echo -e "$(GREEN)Port forwarding AlertManager to localhost:9093$(NC)"
	@$(KUBECTL) port-forward -n $(NAMESPACE) service/alertmanager 9093:9093

monitoring-logs: ## Show monitoring stack logs
	@echo -e "$(GREEN)Monitoring Stack Logs:$(NC)"
	@for service in prometheus grafana alertmanager; do \
		echo -e "$(YELLOW)=== $$service ===$(NC)"; \
		$(KUBECTL) logs deployment/$$service -n $(NAMESPACE) --tail=10 || true; \
		echo ""; \
	done

cleanup-monitoring: ## Remove monitoring stack
	@echo -e "$(YELLOW)Removing monitoring stack...$(NC)"
	@$(KUBECTL) delete -f monitoring/ --ignore-not-found=true

# Default values for parameterized targets
REPLICAS ?= 3
SERVICE ?= ml-services
POD ?= 
PORT ?= 8080