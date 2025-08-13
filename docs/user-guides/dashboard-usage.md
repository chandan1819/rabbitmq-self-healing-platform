# Web Dashboard User Guide

## Overview

The RabbitMQ Anomaly Detection System Web Dashboard provides a comprehensive interface for monitoring cluster health, viewing anomalies, managing actions, and interpreting system recommendations. This guide covers all dashboard features and common usage scenarios.

## Getting Started

### Accessing the Dashboard

1. Navigate to: `https://dashboard.rabbitmq-anomaly-detection.local`
2. Log in with your credentials
3. You'll be redirected to the main dashboard

### Dashboard Layout

The dashboard consists of several main sections:
- **Navigation Bar**: Access different views and user settings
- **Cluster Overview**: High-level cluster health and status
- **Anomaly Timeline**: Real-time anomaly detection results
- **Action Center**: Recent and pending automated actions
- **Metrics Panels**: Detailed performance metrics

## Main Dashboard

### Cluster Health Overview

The cluster health card displays:
- **Overall Status**: Green (Healthy), Yellow (Warning), Red (Critical)
- **Node Count**: Total nodes and their status
- **Queue Statistics**: Total queues, messages, and throughput
- **Resource Usage**: Memory, CPU, and disk utilization

**Interpreting Status Colors:**
- 🟢 **Green**: All systems operating normally
- 🟡 **Yellow**: Minor issues detected, monitoring required
- 🔴 **Red**: Critical issues requiring immediate attention

### Real-time Metrics

The metrics section shows:
- **Message Rates**: Messages per second (publish/consume)
- **Queue Depths**: Current queue lengths across the cluster
- **Connection Counts**: Active client connections
- **Memory Usage**: Per-node memory consumption
- **Disk I/O**: Read/write operations per second

**Time Range Selection:**
- Use the time picker in the top-right to adjust the view
- Available ranges: 15m, 1h, 6h, 24h, 7d
- Custom ranges can be selected using the date picker

### Anomaly Timeline

The anomaly timeline displays:
- **Anomaly Events**: Chronological list of detected anomalies
- **Severity Indicators**: Color-coded severity levels
- **Affected Components**: Which nodes/queues are impacted
- **Confidence Scores**: ML model confidence in the detection

**Anomaly Severity Levels:**
- 🔴 **Critical**: Immediate action required (>90% confidence)
- 🟠 **High**: Action recommended within 1 hour (>80% confidence)
- 🟡 **Medium**: Monitor closely (>70% confidence)
- 🔵 **Low**: Informational (>60% confidence)

## Anomalies Page

### Viewing Anomalies

Navigate to **Anomalies** in the main menu to see:
- **Active Anomalies**: Currently ongoing issues
- **Resolved Anomalies**: Previously detected and resolved issues
- **Acknowledged Anomalies**: Issues marked as known/under investigation

### Anomaly Details

Click on any anomaly to view detailed information:

#### Basic Information
- **Anomaly ID**: Unique identifier for tracking
- **Detection Time**: When the anomaly was first detected
- **Duration**: How long the anomaly has been active
- **Type**: Classification of the anomaly (e.g., "queue_depth_spike")

#### Affected Components
- **Nodes**: Which RabbitMQ nodes are impacted
- **Queues**: Specific queues showing anomalous behavior
- **Metrics**: Which metrics triggered the detection

#### Statistical Analysis
- **Current Value**: The metric value that triggered detection
- **Expected Range**: Normal operating range for this metric
- **Deviation Score**: How far outside normal the value is
- **Confidence Score**: ML model confidence (0.0 to 1.0)

#### Context Information
- **Related Events**: Other anomalies or events occurring simultaneously
- **Historical Patterns**: Similar anomalies in the past
- **Seasonal Factors**: Time-based patterns that might explain the anomaly

### Managing Anomalies

#### Acknowledging Anomalies
1. Click the **Acknowledge** button on an anomaly
2. Add a comment explaining the acknowledgment
3. The anomaly will be marked as "acknowledged" and stop generating alerts

#### Filtering and Searching
- **Severity Filter**: Show only anomalies of specific severity levels
- **Status Filter**: Filter by active, resolved, or acknowledged
- **Time Range**: Limit results to specific time periods
- **Component Filter**: Show anomalies affecting specific nodes or queues
- **Search**: Free-text search across anomaly descriptions

## Actions Page

### Viewing Actions

The Actions page shows:
- **Recent Actions**: Last 50 automated actions taken
- **Pending Actions**: Actions queued for execution
- **Failed Actions**: Actions that encountered errors
- **Manual Actions**: Actions triggered by users

### Action Details

Each action entry displays:
- **Action Type**: Type of remediation performed
- **Trigger**: Which anomaly caused the action
- **Target**: Components affected by the action
- **Status**: Current execution status
- **Duration**: How long the action took to complete
- **Outcome**: Success/failure and impact metrics

### Action Types

#### Node Restart
- **Purpose**: Restart unresponsive or problematic nodes
- **Duration**: Typically 2-5 minutes
- **Impact**: Temporary connection disruption for that node
- **Success Criteria**: Node returns to healthy state

#### Queue Rebalancing
- **Purpose**: Redistribute messages across healthy nodes
- **Duration**: 30 seconds to 2 minutes
- **Impact**: Minimal, messages continue processing
- **Success Criteria**: Even distribution achieved

#### Partition Healing
- **Purpose**: Reconnect nodes after network partition
- **Duration**: 10-60 seconds
- **Impact**: Brief message delivery delays
- **Success Criteria**: All nodes can communicate

#### Resource Scaling
- **Purpose**: Adjust memory or connection limits
- **Duration**: Immediate configuration change
- **Impact**: None if scaling up, brief pause if scaling down
- **Success Criteria**: Resource utilization returns to normal

### Manual Action Execution

To manually trigger an action:
1. Click **Execute Action** button
2. Select action type from dropdown
3. Choose target components (nodes/queues)
4. Set parameters if required
5. Add reason for manual execution
6. Click **Execute** to confirm

**Safety Checks:**
- System validates action parameters
- Checks for conflicting ongoing actions
- Requires confirmation for high-impact actions
- Logs all manual actions for audit

## Metrics Page

### Detailed Metrics View

The Metrics page provides in-depth analysis:
- **Node-level Metrics**: Per-node performance data
- **Queue-level Metrics**: Individual queue statistics
- **Cluster-level Metrics**: Aggregated cluster performance
- **Custom Dashboards**: User-created metric combinations

### Metric Categories

#### Performance Metrics
- **Throughput**: Messages per second (publish/consume rates)
- **Latency**: Message processing delays
- **Queue Depth**: Number of messages waiting in queues
- **Connection Metrics**: Active connections and connection rates

#### Resource Metrics
- **Memory Usage**: RAM consumption per node
- **CPU Utilization**: Processing load per node
- **Disk I/O**: Read/write operations and queue persistence
- **Network I/O**: Data transfer rates between nodes

#### Health Metrics
- **Node Status**: Up/down status and health scores
- **Cluster Connectivity**: Inter-node communication health
- **Error Rates**: Failed operations and error frequencies
- **Availability**: Uptime and service availability percentages

### Creating Custom Views

1. Click **Create Custom Dashboard**
2. Select metrics to include
3. Choose visualization type (line chart, bar chart, heatmap)
4. Set time ranges and refresh intervals
5. Save with a descriptive name
6. Share with team members if needed

### Exporting Data

To export metrics data:
1. Select desired time range
2. Choose metrics to export
3. Select format (CSV, JSON, Excel)
4. Click **Export** button
5. Download will begin automatically

## Alert Interpretation

### Understanding Alert Notifications

Alerts are sent via configured channels (email, Slack, PagerDuty) and include:

#### Alert Structure
```
[CRITICAL] RabbitMQ Anomaly Detected
Cluster: production-cluster
Time: 2024-01-15 10:30:45 UTC
Anomaly: queue_depth_spike
Affected: rabbit@node1, orders.processing
Confidence: 92%
Current Value: 5,000 messages
Expected Range: 800-1,500 messages
Recommended Action: queue_rebalance
```

#### Alert Severity Mapping
- **CRITICAL**: Immediate response required (< 15 minutes)
- **HIGH**: Response required within 1 hour
- **MEDIUM**: Response required within 4 hours
- **LOW**: Informational, no immediate action needed

### Alert Response Procedures

#### For Critical Alerts
1. **Immediate Assessment** (0-5 minutes)
   - Check dashboard for current status
   - Verify alert is not a false positive
   - Assess business impact

2. **Initial Response** (5-15 minutes)
   - Acknowledge alert to stop notifications
   - Check if automated action was taken
   - Escalate if automated action failed

3. **Investigation** (15-60 minutes)
   - Review anomaly details and context
   - Check related metrics and logs
   - Determine root cause

4. **Resolution** (varies)
   - Execute manual remediation if needed
   - Monitor for resolution
   - Document findings and actions taken

#### For High/Medium Alerts
1. **Assessment** (within 1-4 hours)
   - Review alert details in dashboard
   - Check for patterns or trends
   - Assess potential impact

2. **Planning** (as needed)
   - Schedule maintenance if required
   - Prepare remediation steps
   - Coordinate with team members

3. **Action** (scheduled)
   - Execute planned remediation
   - Monitor results
   - Update documentation

### Common Alert Scenarios

#### Queue Depth Spike
**Symptoms**: Sudden increase in queue message count
**Likely Causes**: Consumer failure, processing bottleneck, traffic spike
**Recommended Actions**: Check consumers, scale processing, rebalance queues

#### Memory Pressure
**Symptoms**: High memory usage on one or more nodes
**Likely Causes**: Memory leak, large messages, insufficient resources
**Recommended Actions**: Restart affected node, increase memory limits, investigate memory usage

#### Connection Storm
**Symptoms**: Rapid increase in client connections
**Likely Causes**: Application restart, connection pooling issues, DDoS
**Recommended Actions**: Check connection limits, investigate client behavior, implement rate limiting

#### Partition Event
**Symptoms**: Nodes unable to communicate with each other
**Likely Causes**: Network issues, firewall changes, node failures
**Recommended Actions**: Check network connectivity, restart affected nodes, verify cluster configuration

## Best Practices

### Daily Monitoring Routine
1. **Morning Check** (5 minutes)
   - Review overnight alerts
   - Check cluster health status
   - Verify all nodes are operational

2. **Midday Review** (10 minutes)
   - Check anomaly trends
   - Review automated actions taken
   - Monitor resource utilization

3. **End-of-day Summary** (10 minutes)
   - Review daily anomaly summary
   - Check for any unresolved issues
   - Plan any needed maintenance

### Dashboard Customization
- **Create Role-based Views**: Different dashboards for different team roles
- **Set Appropriate Refresh Rates**: Balance real-time data with performance
- **Use Meaningful Names**: Clear, descriptive names for custom dashboards
- **Regular Cleanup**: Remove unused custom views and exports

### Alert Management
- **Tune Alert Thresholds**: Adjust based on your cluster's normal behavior
- **Use Alert Grouping**: Group related alerts to reduce noise
- **Document Response Procedures**: Maintain runbooks for common scenarios
- **Regular Review**: Periodically review alert effectiveness and accuracy

### Performance Optimization
- **Limit Time Ranges**: Use appropriate time ranges for better performance
- **Selective Metrics**: Only display metrics relevant to your monitoring needs
- **Browser Performance**: Use modern browsers and close unused tabs
- **Network Considerations**: Dashboard performance depends on network latency

## Troubleshooting

### Dashboard Not Loading
1. Check network connectivity
2. Verify authentication credentials
3. Clear browser cache and cookies
4. Try different browser or incognito mode
5. Contact system administrator if issues persist

### Missing Data
1. Check time range selection
2. Verify data collection services are running
3. Check for network issues between dashboard and API
4. Review system logs for errors

### Slow Performance
1. Reduce time range for queries
2. Limit number of metrics displayed
3. Check browser performance and memory usage
4. Verify dashboard server resources

### Incorrect Alerts
1. Review alert thresholds and configuration
2. Check for recent system changes
3. Verify anomaly detection model performance
4. Consider retraining models if patterns have changed

For additional support, contact the system administrator or refer to the operational runbooks.