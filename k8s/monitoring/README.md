# Monitoring and Observability

This directory contains the monitoring and observability stack for the RabbitMQ Anomaly Detection System, including Prometheus for metrics collection, Grafana for visualization, and AlertManager for alerting.

## Components

### Prometheus
- **Purpose**: Metrics collection and storage
- **Port**: 9090
- **Configuration**: `prometheus-config.yaml`
- **Rules**: `prometheus-rules.yaml`

### Grafana
- **Purpose**: Metrics visualization and dashboards
- **Port**: 3000
- **Default Credentials**: admin / admin123
- **Dashboards**: System Overview, ML Services, Business KPIs

### AlertManager
- **Purpose**: Alert routing and notification
- **Port**: 9093
- **Configuration**: `alertmanager-config.yaml`

## Quick Start

### Deploy Monitoring Stack

```bash
# Deploy the monitoring stack
./deploy-monitoring.sh
```

### Access Dashboards

```bash
# Access Grafana (if LoadBalancer is available)
# Check external IP: kubectl get service grafana -n rabbitmq-anomaly-detection

# Or use port forwarding
kubectl port-forward -n rabbitmq-anomaly-detection service/grafana 3000:3000

# Access Prometheus
kubectl port-forward -n rabbitmq-anomaly-detection service/prometheus 9090:9090

# Access AlertManager
kubectl port-forward -n rabbitmq-anomaly-detection service/alertmanager 9093:9093
```

## Metrics Overview

### System Metrics
- Service uptime and health
- HTTP request rates and latency
- Resource utilization (CPU, memory)
- Pod restart frequency

### Data Collection Metrics
- Data points collected per source
- Collection errors and latency
- RabbitMQ metrics collection status

### ML Services Metrics
- Anomaly detection rates by type and severity
- ML inference request rates and latency
- Model accuracy and confidence scores
- Feature engineering performance
- Model training timestamps

### Decision Engine Metrics
- Decisions made by type and severity
- Rule evaluation results
- Decision-making latency
- Specific anomaly type counters

### Action Executor Metrics
- Action execution rates and success rates
- Execution duration by action type
- Action cooldown status
- Failure rates by error type

### Business KPI Metrics
- Mean Time To Recovery (MTTR)
- Detection accuracy ratio
- False positive rate
- Automated resolution success rate
- Cluster availability

### Alert Manager Metrics
- Alerts sent by channel and severity
- Notification delivery latency
- Recommendations generated

### Stream Processing Metrics
- Events processed by topic
- Processing latency
- Consumer lag

## Dashboards

### System Overview Dashboard
- Service health status grid
- Anomaly detection rate trends
- ML inference latency percentiles
- Action execution success rates

### ML Services Dashboard
- Model accuracy gauges
- Inference request rates
- Model training status table
- Prediction confidence distribution
- Feature engineering latency

### Business KPIs Dashboard
- MTTR trend and current value
- Detection accuracy percentage
- False positive rate
- Automated resolution success rate
- Anomaly types distribution pie chart

## Alerting Rules

### Anomaly Detection Alerts
- **HighAnomalyDetectionRate**: > 0.1 anomalies/sec for 2 minutes
- **HighMLInferenceLatency**: 95th percentile > 5 seconds
- **ModelAccuracyDegradation**: Accuracy < 90% for 5 minutes

### System Health Alerts
- **ServiceDown**: Service unavailable for 1 minute
- **HighCPUUsage**: CPU > 80% for 5 minutes
- **HighMemoryUsage**: Memory > 85% for 5 minutes
- **PodRestartingFrequently**: Pod restart rate > 0

### Business KPI Alerts
- **MTTRDegradation**: MTTR > 30 minutes
- **DetectionAccuracyLow**: Accuracy < 95%
- **HighFalsePositiveRate**: False positives > 5%
- **LowAutomatedResolutionRate**: Success rate < 80%

### Action Execution Alerts
- **HighActionExecutionFailureRate**: Failure rate > 10%
- **QueueDepthAnomalies**: > 5 anomalies in 10 minutes
- **MemoryPressureAnomalies**: > 3 anomalies in 10 minutes
- **NetworkPartitionDetected**: Any partition detected

## Alert Routing

### Severity-Based Routing
- **Critical**: Email + Slack (#critical-alerts)
- **Warning**: Slack (#rabbitmq-alerts)

### Service-Based Routing
- **ML Services**: Slack (#ml-team)
- **Action Executor**: Slack (#ops-team)
- **KPI Alerts**: Email (management@company.com)

## Configuration

### Update Notification Channels

1. **Slack Integration**:
   ```bash
   # Edit AlertManager config
   kubectl edit configmap alertmanager-config -n rabbitmq-anomaly-detection
   
   # Update Slack webhook URLs in the receivers section
   ```

2. **Email Configuration**:
   ```bash
   # Update SMTP settings in global section
   # Update email addresses in receivers section
   ```

### Custom Metrics

To add custom metrics to your services:

1. **Import the metrics package**:
   ```go
   import "path/to/common/metrics"
   ```

2. **Record metrics in your code**:
   ```go
   // Record HTTP request
   metrics.RecordHTTPRequest("my-service", "GET", "/api/health", "200", duration)
   
   // Record anomaly detection
   metrics.RecordAnomalyDetection("isolation_forest", "queue_depth_spike", "high", 0.95)
   
   // Record action execution
   metrics.RecordActionExecution("queue_rebalance", "success", duration)
   ```

3. **Expose metrics endpoint**:
   ```go
   import (
       "github.com/prometheus/client_golang/prometheus/promhttp"
   )
   
   http.Handle("/metrics", promhttp.Handler())
   ```

### Custom Dashboards

1. **Create dashboard JSON**:
   - Use Grafana UI to create dashboard
   - Export as JSON
   - Add to `grafana-dashboards.yaml` ConfigMap

2. **Update ConfigMap**:
   ```bash
   kubectl apply -f grafana-dashboards.yaml
   kubectl rollout restart deployment/grafana -n rabbitmq-anomaly-detection
   ```

### Custom Alerts

1. **Add alert rules**:
   - Edit `prometheus-rules.yaml`
   - Add new rules to appropriate groups

2. **Apply changes**:
   ```bash
   kubectl apply -f prometheus-rules.yaml
   kubectl rollout restart deployment/prometheus -n rabbitmq-anomaly-detection
   ```

## Troubleshooting

### Prometheus Issues

```bash
# Check Prometheus logs
kubectl logs deployment/prometheus -n rabbitmq-anomaly-detection

# Check configuration
kubectl exec -n rabbitmq-anomaly-detection deployment/prometheus -- promtool check config /etc/prometheus/prometheus.yml

# Check targets
# Access Prometheus UI -> Status -> Targets
```

### Grafana Issues

```bash
# Check Grafana logs
kubectl logs deployment/grafana -n rabbitmq-anomaly-detection

# Reset admin password
kubectl exec -n rabbitmq-anomaly-detection deployment/grafana -- grafana-cli admin reset-admin-password newpassword
```

### AlertManager Issues

```bash
# Check AlertManager logs
kubectl logs deployment/alertmanager -n rabbitmq-anomaly-detection

# Check configuration
kubectl exec -n rabbitmq-anomaly-detection deployment/alertmanager -- amtool check-config /etc/alertmanager/alertmanager.yml

# Test alert routing
kubectl exec -n rabbitmq-anomaly-detection deployment/alertmanager -- amtool config routes test
```

### Missing Metrics

1. **Check service metrics endpoints**:
   ```bash
   kubectl port-forward -n rabbitmq-anomaly-detection service/ml-services 5001:5001
   curl http://localhost:5001/metrics
   ```

2. **Verify Prometheus scraping**:
   - Check Prometheus targets page
   - Look for scraping errors
   - Verify service discovery labels

3. **Check network policies**:
   ```bash
   kubectl get networkpolicies -n rabbitmq-anomaly-detection
   ```

## Performance Tuning

### Prometheus Storage

```yaml
# Increase retention time
args:
- '--storage.tsdb.retention.time=90d'

# Increase storage size
resources:
  requests:
    storage: 100Gi
```

### Grafana Performance

```yaml
# Increase resources for large dashboards
resources:
  requests:
    memory: "512Mi"
    cpu: "300m"
  limits:
    memory: "2Gi"
    cpu: "1000m"
```

### Scraping Optimization

```yaml
# Adjust scrape intervals based on needs
scrape_configs:
- job_name: 'high-frequency'
  scrape_interval: 5s  # For critical metrics
- job_name: 'low-frequency'
  scrape_interval: 60s  # For less critical metrics
```

## Security Considerations

1. **Authentication**: Enable Grafana authentication
2. **Network Policies**: Restrict access to monitoring services
3. **RBAC**: Use least-privilege service accounts
4. **TLS**: Enable TLS for external access
5. **Secrets**: Store sensitive configuration in Kubernetes secrets

## Backup and Recovery

### Prometheus Data

```bash
# Backup Prometheus data
kubectl exec -n rabbitmq-anomaly-detection deployment/prometheus -- tar -czf /tmp/prometheus-backup.tar.gz /prometheus
kubectl cp rabbitmq-anomaly-detection/prometheus-pod:/tmp/prometheus-backup.tar.gz ./prometheus-backup.tar.gz
```

### Grafana Dashboards

```bash
# Export all dashboards
kubectl get configmap grafana-dashboards -n rabbitmq-anomaly-detection -o yaml > grafana-dashboards-backup.yaml
```

### Configuration Backup

```bash
# Backup all monitoring configurations
kubectl get configmaps,secrets -n rabbitmq-anomaly-detection -l component=monitoring -o yaml > monitoring-config-backup.yaml
```