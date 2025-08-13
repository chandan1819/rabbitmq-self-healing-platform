# RabbitMQ Anomaly Detection System - Architecture Guide

## Overview

The RabbitMQ Anomaly Detection and Self-Healing System is a comprehensive microservices-based solution designed to monitor, detect, and automatically remediate issues in RabbitMQ clusters. This guide provides detailed architectural insights for developers, operators, and system architects.

## System Architecture

### High-Level Architecture

```mermaid
graph TB
    subgraph "RabbitMQ Cluster"
        RMQ1[RabbitMQ Node 1]
        RMQ2[RabbitMQ Node 2]
        RMQ3[RabbitMQ Node 3]
    end
    
    subgraph "Data Collection Layer"
        MC[Metrics Collector]
        LC[Log Collector]
        API[Management API Client]
    end
    
    subgraph "Data Processing Layer"
        KAFKA[Apache Kafka]
        SP[Stream Processor]
        TSDB[(InfluxDB)]
        DQ[Data Quality Service]
    end
    
    subgraph "ML/AI Layer"
        TD[Training Data Service]
        ML[ML Model Service]
        AD[Anomaly Detector]
        FP[Failure Predictor]
    end
    
    subgraph "Decision & Action Layer"
        DE[Decision Engine]
        AE[Action Executor]
        SH[Self-Healing Orchestrator]
    end
    
    subgraph "Interface Layer"
        API_GW[API Gateway]
        WEB[Web Dashboard]
        ALERT[Alert Manager]
    end
    
    subgraph "Infrastructure"
        K8S[Kubernetes Cluster]
        PROM[Prometheus]
        GRAF[Grafana]
    end
    
    RMQ1 --> MC
    RMQ2 --> MC
    RMQ3 --> MC
    RMQ1 --> LC
    
    MC --> KAFKA
    LC --> KAFKA
    KAFKA --> SP
    SP --> TSDB
    SP --> DQ
    
    TSDB --> TD
    TD --> ML
    ML --> AD
    ML --> FP
    
    AD --> DE
    FP --> DE
    DE --> AE
    AE --> SH
    SH --> RMQ1
    
    DE --> ALERT
    TSDB --> API_GW
    API_GW --> WEB
    
    K8S --> MC
    K8S --> ML
    PROM --> GRAF
```

## Core Components

### 1. Data Collection Layer

#### Metrics Collector Service
- **Technology**: Go microservice with Prometheus client
- **Purpose**: Collects real-time metrics from RabbitMQ Management API
- **Key Features**:
  - 15-second collection intervals for critical metrics
  - Automatic node discovery and health checking
  - Circuit breaker pattern for API failures
  - Metric normalization and enrichment

**Architecture Pattern**: Producer pattern with Kafka integration

```go
type MetricsCollector struct {
    rabbitmqClient *rabbitmq.AdminClient
    kafkaProducer  *kafka.Producer
    circuitBreaker *circuitbreaker.CircuitBreaker
    config         *Config
}

func (mc *MetricsCollector) CollectMetrics() error {
    nodes, err := mc.rabbitmqClient.GetNodes()
    if err != nil {
        return mc.circuitBreaker.Execute(func() error {
            return mc.handleCollectionFailure(err)
        })
    }
    
    for _, node := range nodes {
        metrics := mc.extractNodeMetrics(node)
        mc.kafkaProducer.Produce(metrics)
    }
    
    return nil
}
```

#### Log Collector Service
- **Technology**: Fluentd with custom parsers
- **Purpose**: Real-time log ingestion and parsing
- **Key Features**:
  - inotify-based file monitoring
  - Multi-format log parsing (JSON, plain text)
  - Log enrichment with metadata
  - Error pattern recognition

### 2. Data Processing Layer

#### Stream Processor
- **Technology**: Apache Kafka Streams
- **Purpose**: Real-time data transformation and feature engineering
- **Processing Pipeline**:

```mermaid
graph LR
    A[Raw Metrics] --> B[Validation]
    B --> C[Normalization]
    C --> D[Feature Engineering]
    D --> E[Aggregation]
    E --> F[Anomaly Scoring]
    F --> G[Output Topics]
```

**Key Processing Steps**:
1. **Data Validation**: Schema validation and data quality checks
2. **Normalization**: Unit conversion and standardization
3. **Feature Engineering**: Time-based features, rolling averages, derivatives
4. **Aggregation**: Window-based aggregations (1m, 5m, 15m, 1h)
5. **Real-time Scoring**: Preliminary anomaly scoring

#### Time Series Database (InfluxDB)
- **Purpose**: Long-term storage for metrics and training data
- **Schema Design**:

```sql
-- Metrics measurement
CREATE MEASUREMENT metrics (
    time TIMESTAMP,
    node_id TAG,
    metric_type TAG,
    queue_name TAG,
    cluster TAG,
    value FIELD,
    tags FIELD
)

-- Retention policies
CREATE RETENTION POLICY "realtime" ON "rabbitmq_metrics" DURATION 7d REPLICATION 1 DEFAULT
CREATE RETENTION POLICY "historical" ON "rabbitmq_metrics" DURATION 365d REPLICATION 1
CREATE RETENTION POLICY "aggregated" ON "rabbitmq_metrics" DURATION 1095d REPLICATION 1
```

### 3. ML/AI Layer

#### ML Model Service Architecture
- **Technology**: Python with FastAPI, scikit-learn, TensorFlow
- **Deployment**: Containerized with model versioning
- **Model Types**:

```python
class ModelRegistry:
    def __init__(self):
        self.models = {
            'isolation_forest': IsolationForestDetector(),
            'lstm_predictor': LSTMFailurePredictor(),
            'statistical_detector': StatisticalAnomalyDetector(),
            'ensemble_detector': EnsembleDetector()
        }
    
    def get_model(self, model_type: str, version: str = 'latest'):
        return self.models[model_type].load_version(version)
```

#### Model Training Pipeline
- **Orchestration**: Apache Airflow
- **Training Schedule**: Weekly incremental training
- **Validation**: Cross-validation with temporal splits

```mermaid
graph TD
    A[Data Extraction] --> B[Feature Engineering]
    B --> C[Data Validation]
    C --> D[Model Training]
    D --> E[Model Validation]
    E --> F{Performance Check}
    F -->|Pass| G[Model Deployment]
    F -->|Fail| H[Alert & Rollback]
    G --> I[A/B Testing]
    I --> J[Production Deployment]
```

### 4. Decision & Action Layer

#### Decision Engine
- **Technology**: Rule engine with Python integration
- **Architecture**: Event-driven with rule evaluation pipeline

```python
class DecisionEngine:
    def __init__(self):
        self.rule_evaluator = RuleEvaluator()
        self.action_planner = ActionPlanner()
        self.risk_assessor = RiskAssessor()
    
    def process_anomaly(self, anomaly: Anomaly) -> List[Action]:
        # Evaluate rules
        applicable_rules = self.rule_evaluator.evaluate(anomaly)
        
        # Plan actions
        planned_actions = self.action_planner.plan(applicable_rules)
        
        # Assess risks
        risk_assessment = self.risk_assessor.assess(planned_actions)
        
        # Filter by risk tolerance
        return self.filter_by_risk(planned_actions, risk_assessment)
```

#### Action Executor
- **Technology**: Go microservice with RabbitMQ admin libraries
- **Safety Mechanisms**:
  - Pre-execution validation
  - Rollback procedures
  - Action logging and audit trail
  - Circuit breaker for external calls

### 5. Interface Layer

#### API Gateway
- **Technology**: Kong or Envoy Proxy
- **Features**:
  - Authentication and authorization
  - Rate limiting
  - Request/response transformation
  - Circuit breaking
  - Metrics collection

#### Web Dashboard
- **Technology**: React.js with TypeScript
- **Architecture**: Single Page Application (SPA)
- **Real-time Updates**: WebSocket connections for live data

```typescript
interface DashboardState {
  clusterHealth: ClusterHealth;
  activeAnomalies: Anomaly[];
  recentActions: Action[];
  predictions: Prediction[];
}

class DashboardService {
  private websocket: WebSocket;
  
  constructor() {
    this.websocket = new WebSocket('wss://api.example.com/ws');
    this.websocket.onmessage = this.handleRealtimeUpdate;
  }
  
  private handleRealtimeUpdate = (event: MessageEvent) => {
    const update = JSON.parse(event.data);
    this.updateDashboardState(update);
  };
}
```

## Data Flow Architecture

### Real-time Data Pipeline

```mermaid
sequenceDiagram
    participant RMQ as RabbitMQ Cluster
    participant MC as Metrics Collector
    participant K as Kafka
    participant SP as Stream Processor
    participant ML as ML Service
    participant DE as Decision Engine
    participant AE as Action Executor
    
    RMQ->>MC: Metrics via Management API
    MC->>K: Publish raw metrics
    K->>SP: Stream processing
    SP->>ML: Feature vectors
    ML->>DE: Anomaly scores
    DE->>AE: Action commands
    AE->>RMQ: Execute remediation
```

### Training Data Pipeline

```mermaid
sequenceDiagram
    participant TSDB as InfluxDB
    participant TD as Training Data Service
    participant ML as ML Training Pipeline
    participant MR as Model Registry
    participant MS as ML Service
    
    TSDB->>TD: Historical data extraction
    TD->>ML: Prepared training data
    ML->>ML: Model training & validation
    ML->>MR: Store trained model
    MR->>MS: Deploy new model version
```

## Deployment Architecture

### Kubernetes Deployment

```yaml
# Example deployment structure
apiVersion: apps/v1
kind: Deployment
metadata:
  name: ml-services
spec:
  replicas: 3
  selector:
    matchLabels:
      app: ml-services
  template:
    metadata:
      labels:
        app: ml-services
    spec:
      containers:
      - name: ml-services
        image: ml-services:latest
        resources:
          requests:
            memory: "1Gi"
            cpu: "500m"
          limits:
            memory: "2Gi"
            cpu: "1000m"
        env:
        - name: MODEL_REGISTRY_URL
          value: "http://model-registry:8080"
        livenessProbe:
          httpGet:
            path: /health
            port: 8080
          initialDelaySeconds: 30
          periodSeconds: 10
```

### Service Mesh Integration

The system uses Istio service mesh for:
- Traffic management and load balancing
- Security policies and mTLS
- Observability and distributed tracing
- Circuit breaking and retry policies

```yaml
apiVersion: networking.istio.io/v1alpha3
kind: VirtualService
metadata:
  name: ml-services
spec:
  http:
  - match:
    - uri:
        prefix: /api/v1/predict
    route:
    - destination:
        host: ml-services
        subset: v2
      weight: 90
    - destination:
        host: ml-services
        subset: v1
      weight: 10
    fault:
      delay:
        percentage:
          value: 0.1
        fixedDelay: 5s
```

## Security Architecture

### Authentication and Authorization
- **JWT-based authentication** for API access
- **RBAC (Role-Based Access Control)** for fine-grained permissions
- **Service-to-service authentication** using mTLS
- **API key management** for external integrations

### Data Security
- **Encryption at rest** for sensitive data in databases
- **Encryption in transit** using TLS 1.3
- **Data anonymization** for training datasets
- **Audit logging** for all system actions

### Network Security
- **Network policies** to restrict inter-service communication
- **Ingress controllers** with WAF capabilities
- **VPN access** for administrative operations
- **Zero-trust networking** principles

## Scalability and Performance

### Horizontal Scaling
- **Stateless services** for easy horizontal scaling
- **Auto-scaling** based on CPU, memory, and custom metrics
- **Load balancing** across service instances
- **Database sharding** for high-volume data

### Performance Optimization
- **Caching strategies** using Redis for frequently accessed data
- **Connection pooling** for database connections
- **Batch processing** for non-real-time operations
- **Asynchronous processing** for long-running tasks

### Resource Management
```yaml
# HPA configuration example
apiVersion: autoscaling/v2
kind: HorizontalPodAutoscaler
metadata:
  name: ml-services-hpa
spec:
  scaleTargetRef:
    apiVersion: apps/v1
    kind: Deployment
    name: ml-services
  minReplicas: 2
  maxReplicas: 10
  metrics:
  - type: Resource
    resource:
      name: cpu
      target:
        type: Utilization
        averageUtilization: 70
  - type: Resource
    resource:
      name: memory
      target:
        type: Utilization
        averageUtilization: 80
```

## Monitoring and Observability

### Metrics Collection
- **Prometheus** for metrics collection and alerting
- **Custom metrics** for business KPIs
- **SLI/SLO monitoring** for service reliability
- **Distributed tracing** with Jaeger

### Logging Strategy
- **Structured logging** in JSON format
- **Centralized logging** with ELK stack
- **Log correlation** with trace IDs
- **Log retention policies** based on compliance requirements

### Alerting Framework
```yaml
# Prometheus alerting rule example
groups:
- name: anomaly-detection
  rules:
  - alert: HighAnomalyDetectionLatency
    expr: histogram_quantile(0.95, rate(anomaly_detection_duration_seconds_bucket[5m])) > 30
    for: 2m
    labels:
      severity: warning
    annotations:
      summary: "High anomaly detection latency"
      description: "95th percentile latency is {{ $value }}s"
```

## Disaster Recovery

### Backup Strategy
- **Database backups** with point-in-time recovery
- **Model artifacts backup** to object storage
- **Configuration backups** in version control
- **Cross-region replication** for critical data

### Recovery Procedures
- **RTO (Recovery Time Objective)**: 15 minutes
- **RPO (Recovery Point Objective)**: 5 minutes
- **Automated failover** for critical services
- **Manual failover procedures** for complex scenarios

This architecture guide provides the foundation for understanding, deploying, and maintaining the RabbitMQ Anomaly Detection System. For specific implementation details, refer to the individual service documentation and operational runbooks.