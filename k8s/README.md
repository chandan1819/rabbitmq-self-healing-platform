# Kubernetes Deployment for RabbitMQ Anomaly Detection System

This directory contains Kubernetes manifests and deployment scripts for the RabbitMQ Anomaly Detection and Self-Healing System.

## Architecture Overview

The system is deployed as a microservices architecture with the following components:

### Data Layer
- **data-collection**: Collects metrics and logs from RabbitMQ cluster
- **data-storage**: Manages data ingestion to InfluxDB
- **stream-processor**: Real-time data processing with Kafka Streams
- **data-quality**: Data validation and quality monitoring

### ML/AI Layer
- **ml-services**: Machine learning models for anomaly detection and failure prediction

### Decision & Action Layer
- **decision-engine**: Rule-based decision making for anomaly response
- **action-executor**: Executes remediation actions on RabbitMQ cluster

### Interface Layer
- **api-gateway**: REST API gateway for external integrations
- **web-dashboard**: React-based web interface
- **alert-manager**: Notification and alerting service

## Directory Structure

```
k8s/
├── namespace.yaml                 # Namespace definition
├── configmaps/                   # Configuration files
│   ├── data-collection-config.yaml
│   ├── ml-services-config.yaml
│   ├── decision-engine-config.yaml
│   └── decision-rules.yaml
├── secrets/                      # Sensitive configuration
│   ├── rabbitmq-credentials.yaml
│   └── notification-secrets.yaml
├── deployments/                  # Application deployments
│   ├── data-collection.yaml
│   ├── ml-services.yaml
│   ├── decision-engine.yaml
│   ├── action-executor.yaml
│   ├── alert-manager.yaml
│   ├── api-gateway.yaml
│   ├── web-dashboard.yaml
│   ├── data-storage.yaml
│   ├── stream-processor.yaml
│   └── data-quality.yaml
├── scripts/                      # Deployment automation
│   ├── deploy.sh
│   ├── validate.sh
│   └── cleanup.sh
├── health-checks/               # Health monitoring
│   ├── service-health.sh
│   └── system-health.sh
└── README.md
```

## Prerequisites

1. **Kubernetes Cluster**: Running Kubernetes cluster (v1.20+)
2. **kubectl**: Configured to access your cluster
3. **Container Images**: All service images built and available
4. **External Dependencies**:
   - RabbitMQ cluster (with Management API enabled)
   - InfluxDB for time-series data storage
   - Kafka for message streaming
   - Load balancer for external access (cloud provider or ingress controller)

## Quick Start

### 1. Deploy the System

```bash
# Make scripts executable
chmod +x k8s/scripts/*.sh
chmod +x k8s/health-checks/*.sh

# Deploy all components
./k8s/scripts/deploy.sh
```

### 2. Validate Deployment

```bash
# Run comprehensive validation
./k8s/scripts/validate.sh

# Check system health
./k8s/health-checks/system-health.sh
```

### 3. Access the System

```bash
# Get external IPs
kubectl get services -n rabbitmq-anomaly-detection

# Access web dashboard
kubectl port-forward -n rabbitmq-anomaly-detection service/web-dashboard 3000:80

# Access API gateway
kubectl port-forward -n rabbitmq-anomaly-detection service/api-gateway 8080:80
```

## Configuration

### Secrets Configuration

Before deployment, update the secrets with your actual values:

```bash
# Edit RabbitMQ credentials
kubectl edit secret rabbitmq-credentials -n rabbitmq-anomaly-detection

# Edit notification secrets
kubectl edit secret notification-secrets -n rabbitmq-anomaly-detection
```

Required secret values (base64 encoded):
- `rabbitmq-credentials`: RabbitMQ admin username/password
- `notification-secrets`: Slack webhook URL, email SMTP settings

### ConfigMaps

Update ConfigMaps to match your environment:

1. **data-collection-config**: RabbitMQ cluster endpoints
2. **ml-services-config**: Model parameters and data sources
3. **decision-engine-config**: Decision thresholds and rules
4. **decision-rules**: Anomaly response rules

## Scaling

### Horizontal Pod Autoscaling

```bash
# Enable HPA for ML services (CPU-based)
kubectl autoscale deployment ml-services -n rabbitmq-anomaly-detection --cpu-percent=70 --min=2 --max=10

# Enable HPA for API gateway (CPU-based)
kubectl autoscale deployment api-gateway -n rabbitmq-anomaly-detection --cpu-percent=60 --min=2 --max=8
```

### Manual Scaling

```bash
# Scale ML services
kubectl scale deployment ml-services -n rabbitmq-anomaly-detection --replicas=5

# Scale stream processor
kubectl scale deployment stream-processor -n rabbitmq-anomaly-detection --replicas=4
```

## Monitoring and Health Checks

### System Health Check

```bash
# Check all services
./k8s/health-checks/system-health.sh

# Check specific service
./k8s/health-checks/service-health.sh ml-services 5001
```

### Manual Health Checks

```bash
# Check pod status
kubectl get pods -n rabbitmq-anomaly-detection

# Check service endpoints
kubectl get endpoints -n rabbitmq-anomaly-detection

# View logs
kubectl logs -f deployment/ml-services -n rabbitmq-anomaly-detection

# Check resource usage
kubectl top pods -n rabbitmq-anomaly-detection
```

## Troubleshooting

### Common Issues

1. **Pods not starting**:
   ```bash
   kubectl describe pod <pod-name> -n rabbitmq-anomaly-detection
   kubectl logs <pod-name> -n rabbitmq-anomaly-detection
   ```

2. **Service not accessible**:
   ```bash
   kubectl get endpoints <service-name> -n rabbitmq-anomaly-detection
   kubectl port-forward service/<service-name> <local-port>:<service-port> -n rabbitmq-anomaly-detection
   ```

3. **Configuration issues**:
   ```bash
   kubectl get configmap <configmap-name> -n rabbitmq-anomaly-detection -o yaml
   kubectl get secret <secret-name> -n rabbitmq-anomaly-detection -o yaml
   ```

### Debug Mode

Enable debug logging by updating ConfigMaps:

```yaml
# Add to relevant ConfigMap
data:
  config.yaml: |
    logging:
      level: "debug"
      format: "json"
```

## Backup and Recovery

### Configuration Backup

```bash
# Backup all configurations
kubectl get all,configmaps,secrets -n rabbitmq-anomaly-detection -o yaml > backup-$(date +%Y%m%d).yaml
```

### Model Backup

```bash
# Backup ML models (if using persistent volumes)
kubectl exec -n rabbitmq-anomaly-detection deployment/ml-services -- tar -czf /tmp/models-backup.tar.gz /app/models
kubectl cp rabbitmq-anomaly-detection/<pod-name>:/tmp/models-backup.tar.gz ./models-backup.tar.gz
```

## Security Considerations

1. **Network Policies**: Implement network policies to restrict inter-pod communication
2. **RBAC**: Use Role-Based Access Control for service accounts
3. **Pod Security**: Enable Pod Security Standards
4. **Secrets Management**: Use external secret management (e.g., HashiCorp Vault)
5. **Image Security**: Scan container images for vulnerabilities

### Example Network Policy

```yaml
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: ml-services-netpol
  namespace: rabbitmq-anomaly-detection
spec:
  podSelector:
    matchLabels:
      app: ml-services
  policyTypes:
  - Ingress
  - Egress
  ingress:
  - from:
    - podSelector:
        matchLabels:
          app: decision-engine
    ports:
    - protocol: TCP
      port: 5000
```

## Performance Tuning

### Resource Requests and Limits

Adjust resource requests and limits based on your workload:

```yaml
resources:
  requests:
    memory: "1Gi"
    cpu: "500m"
  limits:
    memory: "4Gi"
    cpu: "2000m"
```

### JVM Tuning (for Go services)

```yaml
env:
- name: GOGC
  value: "100"
- name: GOMAXPROCS
  value: "2"
```

### Python Tuning (for ML services)

```yaml
env:
- name: PYTHONUNBUFFERED
  value: "1"
- name: OMP_NUM_THREADS
  value: "4"
```

## Cleanup

To remove the entire system:

```bash
./k8s/scripts/cleanup.sh
```

## Support

For issues and questions:
1. Check the troubleshooting section above
2. Review pod logs and events
3. Run validation scripts
4. Check system health status

## Version Compatibility

- Kubernetes: 1.20+
- Docker: 20.10+
- kubectl: 1.20+