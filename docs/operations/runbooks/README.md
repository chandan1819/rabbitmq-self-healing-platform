# Operational Runbooks - RabbitMQ Anomaly Detection System

## Overview

This collection of runbooks provides step-by-step procedures for operating, troubleshooting, and maintaining the RabbitMQ Anomaly Detection System. Each runbook is designed to be actionable and includes escalation procedures.

## Runbook Index

### System Operations
- [System Health Check](#system-health-check)
- [Service Restart Procedures](#service-restart-procedures)
- [Scaling Operations](#scaling-operations)
- [Configuration Updates](#configuration-updates)

### Troubleshooting
- [High Latency Issues](#high-latency-issues)
- [Data Collection Failures](#data-collection-failures)
- [ML Model Performance Issues](#ml-model-performance-issues)
- [Action Execution Failures](#action-execution-failures)

### Maintenance
- [Model Retraining](#model-retraining)
- [Database Maintenance](#database-maintenance)
- [Log Rotation and Cleanup](#log-rotation-and-cleanup)
- [Security Updates](#security-updates)

### Emergency Procedures
- [System-wide Outage](#system-wide-outage)
- [Data Loss Recovery](#data-loss-recovery)
- [Security Incident Response](#security-incident-response)

---

## System Health Check

### Purpose
Verify overall system health and identify potential issues before they impact operations.

### Frequency
- **Automated**: Every 5 minutes via monitoring
- **Manual**: Daily during business hours
- **On-demand**: Before and after maintenance

### Prerequisites
- Access to Kubernetes cluster
- Grafana dashboard access
- API access credentials

### Procedure

#### 1. Check Overall System Status
```bash
# Check API gateway health
curl -H "Authorization: Bearer $TOKEN" \
  https://api.rabbitmq-anomaly-detection.local/api/v1/health

# Expected response:
# {
#   "status": "healthy",
#   "services": {
#     "data-collection": "healthy",
#     "ml-services": "healthy",
#     "decision-engine": "healthy",
#     "action-executor": "healthy"
#   }
# }
```

#### 2. Verify Kubernetes Pods
```bash
# Check all pods in the namespace
kubectl get pods -n rabbitmq-anomaly-detection

# Check for any pods not in Running state
kubectl get pods -n rabbitmq-anomaly-detection --field-selector=status.phase!=Running

# Check recent events
kubectl get events -n rabbitmq-anomaly-detection --sort-by='.lastTimestamp' | tail -20
```

#### 3. Verify Data Flow
```bash
# Check Kafka topics for recent messages
kubectl exec -n rabbitmq-anomaly-detection kafka-0 -- \
  kafka-console-consumer.sh --bootstrap-server localhost:9092 \
  --topic metrics --from-beginning --max-messages 5

# Check InfluxDB for recent data
kubectl exec -n rabbitmq-anomaly-detection influxdb-0 -- \
  influx -execute "SELECT COUNT(*) FROM metrics WHERE time > now() - 5m"
```

#### 4. Check ML Model Performance
```bash
# Get model performance metrics
curl -H "Authorization: Bearer $TOKEN" \
  https://api.rabbitmq-anomaly-detection.local/api/v1/models/performance

# Check for recent predictions
curl -H "Authorization: Bearer $TOKEN" \
  https://api.rabbitmq-anomaly-detection.local/api/v1/predictions?limit=5
```

### Success Criteria
- All services report "healthy" status
- All pods are in "Running" state
- Data is flowing through the pipeline (< 5 minutes old)
- ML models are generating predictions
- No critical alerts in monitoring

### Escalation
If any check fails:
1. **Minor issues**: Create incident ticket, continue monitoring
2. **Service degradation**: Follow service-specific troubleshooting runbook
3. **Critical failure**: Escalate to on-call engineer immediately

---

## Service Restart Procedures

### Purpose
Safely restart individual services or the entire system with minimal disruption.

### Prerequisites
- Kubernetes cluster access
- Understanding of service dependencies
- Maintenance window (for planned restarts)

### Individual Service Restart

#### 1. Identify Service Dependencies
```bash
# Check service dependencies
kubectl get services -n rabbitmq-anomaly-detection
kubectl describe service <service-name> -n rabbitmq-anomaly-detection
```

#### 2. Graceful Service Restart
```bash
# For stateless services (most services)
kubectl rollout restart deployment/<service-name> -n rabbitmq-anomaly-detection

# Monitor rollout progress
kubectl rollout status deployment/<service-name> -n rabbitmq-anomaly-detection

# For stateful services (databases)
kubectl delete pod <pod-name> -n rabbitmq-anomaly-detection
# Wait for pod to be recreated and ready
kubectl wait --for=condition=ready pod -l app=<service-name> -n rabbitmq-anomaly-detection
```

#### 3. Verify Service Health
```bash
# Check pod status
kubectl get pods -l app=<service-name> -n rabbitmq-anomaly-detection

# Check service logs
kubectl logs -l app=<service-name> -n rabbitmq-anomaly-detection --tail=50

# Test service endpoint
curl -H "Authorization: Bearer $TOKEN" \
  https://api.rabbitmq-anomaly-detection.local/api/v1/health
```

### Full System Restart

#### 1. Pre-restart Checklist
- [ ] Maintenance window scheduled
- [ ] Stakeholders notified
- [ ] Recent backup verified
- [ ] Rollback plan prepared

#### 2. Restart Sequence (Order Matters)
```bash
# 1. Stop data collection to prevent data loss
kubectl scale deployment data-collection --replicas=0 -n rabbitmq-anomaly-detection

# 2. Stop processing services
kubectl scale deployment stream-processor --replicas=0 -n rabbitmq-anomaly-detection
kubectl scale deployment ml-services --replicas=0 -n rabbitmq-anomaly-detection

# 3. Stop decision and action services
kubectl scale deployment decision-engine --replicas=0 -n rabbitmq-anomaly-detection
kubectl scale deployment action-executor --replicas=0 -n rabbitmq-anomaly-detection

# 4. Restart infrastructure services (if needed)
kubectl rollout restart statefulset kafka -n rabbitmq-anomaly-detection
kubectl rollout restart statefulset influxdb -n rabbitmq-anomaly-detection

# 5. Wait for infrastructure to be ready
kubectl wait --for=condition=ready pod -l app=kafka -n rabbitmq-anomaly-detection --timeout=300s
kubectl wait --for=condition=ready pod -l app=influxdb -n rabbitmq-anomaly-detection --timeout=300s

# 6. Start services in reverse order
kubectl scale deployment action-executor --replicas=2 -n rabbitmq-anomaly-detection
kubectl scale deployment decision-engine --replicas=2 -n rabbitmq-anomaly-detection
kubectl scale deployment ml-services --replicas=3 -n rabbitmq-anomaly-detection
kubectl scale deployment stream-processor --replicas=2 -n rabbitmq-anomaly-detection
kubectl scale deployment data-collection --replicas=2 -n rabbitmq-anomaly-detection

# 7. Verify all services are healthy
kubectl get pods -n rabbitmq-anomaly-detection
```

### Post-restart Verification
```bash
# Run health check
./scripts/health-check.sh

# Verify data flow
./scripts/verify-data-flow.sh

# Check for any errors in logs
kubectl logs -l app=data-collection -n rabbitmq-anomaly-detection --since=10m | grep ERROR
```

---

## High Latency Issues

### Purpose
Diagnose and resolve high latency in anomaly detection and action execution.

### Symptoms
- Anomaly detection taking > 30 seconds
- Action execution delays > 2 minutes
- Dashboard showing stale data
- High response times in API calls

### Diagnosis Steps

#### 1. Identify Bottleneck Location
```bash
# Check API response times
curl -w "@curl-format.txt" -H "Authorization: Bearer $TOKEN" \
  https://api.rabbitmq-anomaly-detection.local/api/v1/health

# Check Kafka consumer lag
kubectl exec -n rabbitmq-anomaly-detection kafka-0 -- \
  kafka-consumer-groups.sh --bootstrap-server localhost:9092 \
  --describe --group ml-services-group

# Check database query performance
kubectl exec -n rabbitmq-anomaly-detection influxdb-0 -- \
  influx -execute "SHOW QUERIES"
```

#### 2. Check Resource Utilization
```bash
# Check CPU and memory usage
kubectl top pods -n rabbitmq-anomaly-detection

# Check node resources
kubectl top nodes

# Check for resource constraints
kubectl describe nodes | grep -A 5 "Allocated resources"
```

#### 3. Analyze Service Logs
```bash
# Check for performance-related errors
kubectl logs -l app=ml-services -n rabbitmq-anomaly-detection | grep -i "timeout\|slow\|latency"

# Check garbage collection logs (for Java services)
kubectl logs -l app=decision-engine -n rabbitmq-anomaly-detection | grep -i "gc"
```

### Resolution Steps

#### 1. Scale Up Resources
```bash
# Increase replica count for bottleneck service
kubectl scale deployment ml-services --replicas=5 -n rabbitmq-anomaly-detection

# Increase resource limits
kubectl patch deployment ml-services -n rabbitmq-anomaly-detection -p '
{
  "spec": {
    "template": {
      "spec": {
        "containers": [{
          "name": "ml-services",
          "resources": {
            "limits": {
              "cpu": "2000m",
              "memory": "4Gi"
            }
          }
        }]
      }
    }
  }
}'
```

#### 2. Optimize Database Queries
```bash
# Check slow queries in InfluxDB
kubectl exec -n rabbitmq-anomaly-detection influxdb-0 -- \
  influx -execute "SHOW QUERIES" | grep -v "SHOW QUERIES"

# Add database indexes if needed
kubectl exec -n rabbitmq-anomaly-detection influxdb-0 -- \
  influx -execute "CREATE INDEX idx_node_time ON metrics (node_id, time)"
```

#### 3. Clear Backlogs
```bash
# Check Kafka topic lag
kubectl exec -n rabbitmq-anomaly-detection kafka-0 -- \
  kafka-consumer-groups.sh --bootstrap-server localhost:9092 \
  --describe --group stream-processor-group

# Increase consumer parallelism
kubectl patch deployment stream-processor -n rabbitmq-anomaly-detection -p '
{
  "spec": {
    "replicas": 4
  }
}'
```

### Prevention
- Set up proactive monitoring for latency metrics
- Implement auto-scaling based on queue depth
- Regular performance testing
- Capacity planning reviews

---

## Data Collection Failures

### Purpose
Diagnose and resolve issues with metrics and log collection from RabbitMQ clusters.

### Symptoms
- Missing metrics in dashboard
- Gaps in time-series data
- "No data" alerts from monitoring
- Stale cluster status information

### Diagnosis Steps

#### 1. Check Data Collection Service
```bash
# Check data collection pod status
kubectl get pods -l app=data-collection -n rabbitmq-anomaly-detection

# Check service logs for errors
kubectl logs -l app=data-collection -n rabbitmq-anomaly-detection --tail=100 | grep ERROR

# Check service configuration
kubectl get configmap data-collection-config -n rabbitmq-anomaly-detection -o yaml
```

#### 2. Verify RabbitMQ Connectivity
```bash
# Test RabbitMQ Management API connectivity
kubectl exec -n rabbitmq-anomaly-detection deployment/data-collection -- \
  curl -u admin:password http://rabbitmq-cluster:15672/api/overview

# Check network policies
kubectl get networkpolicies -n rabbitmq-anomaly-detection

# Test DNS resolution
kubectl exec -n rabbitmq-anomaly-detection deployment/data-collection -- \
  nslookup rabbitmq-cluster
```

#### 3. Check Data Pipeline
```bash
# Verify Kafka topic exists and has recent messages
kubectl exec -n rabbitmq-anomaly-detection kafka-0 -- \
  kafka-topics.sh --bootstrap-server localhost:9092 --list | grep metrics

kubectl exec -n rabbitmq-anomaly-detection kafka-0 -- \
  kafka-console-consumer.sh --bootstrap-server localhost:9092 \
  --topic metrics --from-beginning --max-messages 1
```

### Resolution Steps

#### 1. Restart Data Collection Service
```bash
# Restart the data collection deployment
kubectl rollout restart deployment/data-collection -n rabbitmq-anomaly-detection

# Wait for rollout to complete
kubectl rollout status deployment/data-collection -n rabbitmq-anomaly-detection
```

#### 2. Fix Configuration Issues
```bash
# Update RabbitMQ credentials if needed
kubectl create secret generic rabbitmq-credentials \
  --from-literal=username=admin \
  --from-literal=password=newpassword \
  -n rabbitmq-anomaly-detection --dry-run=client -o yaml | kubectl apply -f -

# Update collection intervals if needed
kubectl patch configmap data-collection-config -n rabbitmq-anomaly-detection --patch '
data:
  config.yaml: |
    collection:
      interval: 15s
      timeout: 30s
    rabbitmq:
      management_url: http://rabbitmq-cluster:15672
'
```

#### 3. Recreate Kafka Topics
```bash
# Delete and recreate corrupted topics
kubectl exec -n rabbitmq-anomaly-detection kafka-0 -- \
  kafka-topics.sh --bootstrap-server localhost:9092 --delete --topic metrics

kubectl exec -n rabbitmq-anomaly-detection kafka-0 -- \
  kafka-topics.sh --bootstrap-server localhost:9092 --create --topic metrics \
  --partitions 3 --replication-factor 1
```

### Verification
```bash
# Verify data is flowing
kubectl logs -l app=data-collection -n rabbitmq-anomaly-detection --tail=20

# Check recent data in InfluxDB
kubectl exec -n rabbitmq-anomaly-detection influxdb-0 -- \
  influx -execute "SELECT COUNT(*) FROM metrics WHERE time > now() - 1m"

# Verify dashboard shows recent data
curl -H "Authorization: Bearer $TOKEN" \
  "https://api.rabbitmq-anomaly-detection.local/api/v1/metrics?limit=1"
```

---

## Model Retraining

### Purpose
Perform scheduled or emergency retraining of ML models to maintain accuracy.

### When to Retrain
- **Scheduled**: Weekly automatic retraining
- **Performance degradation**: Accuracy drops below 90%
- **Data drift detected**: Statistical distribution changes
- **New cluster configuration**: Significant infrastructure changes

### Prerequisites
- Sufficient historical data (minimum 30 days)
- Training environment access
- Model registry access
- Backup of current models

### Procedure

#### 1. Pre-training Validation
```bash
# Check data availability
kubectl exec -n rabbitmq-anomaly-detection influxdb-0 -- \
  influx -execute "SELECT COUNT(*) FROM metrics WHERE time > now() - 30d"

# Verify training data quality
python3 scripts/validate-training-data.py --days 30

# Backup current models
kubectl exec -n rabbitmq-anomaly-detection deployment/ml-services -- \
  python3 -c "
from models.base import ModelRegistry
registry = ModelRegistry()
registry.backup_all_models('backup-$(date +%Y%m%d)')
"
```

#### 2. Execute Training Pipeline
```bash
# Trigger training job
kubectl create job model-training-$(date +%Y%m%d) \
  --from=cronjob/model-training -n rabbitmq-anomaly-detection

# Monitor training progress
kubectl logs -f job/model-training-$(date +%Y%m%d) -n rabbitmq-anomaly-detection

# Check training metrics
kubectl exec -n rabbitmq-anomaly-detection deployment/ml-services -- \
  python3 -c "
from training.evaluator import ModelEvaluator
evaluator = ModelEvaluator()
metrics = evaluator.get_latest_training_metrics()
print(f'Accuracy: {metrics.accuracy:.3f}')
print(f'Precision: {metrics.precision:.3f}')
print(f'Recall: {metrics.recall:.3f}')
"
```

#### 3. Model Validation
```bash
# Run validation tests
python3 scripts/validate-model-performance.py --model-version latest

# A/B test new model
kubectl patch deployment ml-services -n rabbitmq-anomaly-detection -p '
{
  "spec": {
    "template": {
      "spec": {
        "containers": [{
          "name": "ml-services",
          "env": [{
            "name": "MODEL_AB_TEST_RATIO",
            "value": "0.1"
          }]
        }]
      }
    }
  }
}'
```

#### 4. Model Deployment
```bash
# Deploy new model if validation passes
kubectl exec -n rabbitmq-anomaly-detection deployment/ml-services -- \
  python3 -c "
from models.base import ModelRegistry
registry = ModelRegistry()
registry.promote_model('latest', 'production')
"

# Update model version in deployment
kubectl patch deployment ml-services -n rabbitmq-anomaly-detection -p '
{
  "spec": {
    "template": {
      "spec": {
        "containers": [{
          "name": "ml-services",
          "env": [{
            "name": "MODEL_VERSION",
            "value": "production"
          }]
        }]
      }
    }
  }
}'

# Restart ML services to load new model
kubectl rollout restart deployment/ml-services -n rabbitmq-anomaly-detection
```

#### 5. Post-deployment Validation
```bash
# Verify new model is loaded
curl -H "Authorization: Bearer $TOKEN" \
  https://api.rabbitmq-anomaly-detection.local/api/v1/models/info

# Monitor prediction accuracy
python3 scripts/monitor-model-performance.py --duration 1h

# Check for any errors
kubectl logs -l app=ml-services -n rabbitmq-anomaly-detection --since=10m | grep ERROR
```

### Rollback Procedure
If new model performs poorly:
```bash
# Rollback to previous model version
kubectl exec -n rabbitmq-anomaly-detection deployment/ml-services -- \
  python3 -c "
from models.base import ModelRegistry
registry = ModelRegistry()
registry.rollback_model('production')
"

# Restart services
kubectl rollout restart deployment/ml-services -n rabbitmq-anomaly-detection
```

---

## Emergency Procedures

### System-wide Outage

#### Immediate Response (0-15 minutes)
1. **Assess Impact**
   ```bash
   # Check all services
   kubectl get pods -n rabbitmq-anomaly-detection
   
   # Check external dependencies
   curl -I https://rabbitmq-cluster:15672/api/overview
   ```

2. **Notify Stakeholders**
   - Send incident notification
   - Update status page
   - Escalate to management if needed

3. **Implement Workarounds**
   ```bash
   # Disable automated actions to prevent further issues
   kubectl scale deployment action-executor --replicas=0 -n rabbitmq-anomaly-detection
   
   # Enable manual monitoring mode
   kubectl patch configmap decision-engine-config -n rabbitmq-anomaly-detection --patch '
   data:
     config.yaml: |
       mode: manual
       auto_actions_enabled: false
   '
   ```

#### Recovery Actions (15-60 minutes)
1. **Identify Root Cause**
   - Check infrastructure logs
   - Review recent changes
   - Analyze monitoring data

2. **Execute Recovery Plan**
   ```bash
   # Restore from backup if needed
   ./scripts/restore-from-backup.sh --backup-date $(date -d "1 day ago" +%Y%m%d)
   
   # Restart services in correct order
   ./scripts/full-system-restart.sh
   ```

3. **Verify Recovery**
   ```bash
   # Run comprehensive health check
   ./scripts/comprehensive-health-check.sh
   
   # Test critical functionality
   ./scripts/test-critical-paths.sh
   ```

### Data Loss Recovery

#### Assessment
```bash
# Check data integrity
kubectl exec -n rabbitmq-anomaly-detection influxdb-0 -- \
  influx -execute "SELECT COUNT(*) FROM metrics WHERE time > now() - 24h"

# Identify missing time ranges
python3 scripts/identify-data-gaps.py --start $(date -d "7 days ago" +%Y-%m-%d)
```

#### Recovery
```bash
# Restore from backup
kubectl exec -n rabbitmq-anomaly-detection influxdb-0 -- \
  influxd restore -portable /backup/influxdb-backup-$(date -d "1 day ago" +%Y%m%d)

# Replay missing data from Kafka
python3 scripts/replay-kafka-data.py --start-time "2024-01-15T10:00:00Z" --end-time "2024-01-15T12:00:00Z"
```

This runbook collection provides comprehensive procedures for operating the RabbitMQ Anomaly Detection System. Each procedure should be tested regularly and updated based on operational experience.