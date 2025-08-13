package recommendation

import "time"

// GetDefaultRules returns the default set of recommendation rules
func GetDefaultRules() []RecommendationRule {
	return []RecommendationRule{
		// Queue Depth Spike Rules
		{
			AnomalyType: "queue_depth_spike",
			Severity:    "critical",
			Conditions: map[string]interface{}{
				"confidence_threshold": 0.9,
			},
			ActionType:     ActionTypeRebalance,
			Priority:       RecommendationPriorityCritical,
			RiskLevel:      RiskLevelMedium,
			ExpectedImpact: ImpactLevelHigh,
			Template: RecommendationTemplate{
				Title:             "Critical Queue Depth Spike - Immediate Rebalancing Required",
				Description:       "Queue depth has spiked to critical levels on {affected_components}. Immediate queue rebalancing is recommended to prevent message loss and maintain system stability.",
				RiskDescription:   "Medium risk - Queue rebalancing may cause temporary message processing delays but will prevent system overload",
				ImpactDescription: "High positive impact - Will restore normal message processing and prevent potential data loss",
				EstimatedDuration: 10 * time.Minute,
				Steps: []ActionStep{
					{
						StepNumber:  1,
						Description: "Identify overloaded queues on {affected_components}",
						Command:     "rabbitmqctl list_queues name messages consumers",
						Expected:    "List of queues with message counts and consumer counts",
					},
					{
						StepNumber:  2,
						Description: "Pause consumers on overloaded queues temporarily",
						Command:     "rabbitmqctl set_policy pause-consumers \".*\" '{\"max-length\":0}' --apply-to queues",
						Expected:    "Consumers paused successfully",
						Warning:     "This will temporarily stop message processing",
					},
					{
						StepNumber:  3,
						Description: "Redistribute messages to healthy nodes",
						Command:     "rabbitmqctl move_messages source_queue target_queue 1000",
						Expected:    "Messages moved successfully",
					},
					{
						StepNumber:  4,
						Description: "Resume consumers and monitor queue depths",
						Command:     "rabbitmqctl clear_policy pause-consumers",
						Expected:    "Normal message processing resumed",
					},
				},
				Prerequisites: []string{
					"RabbitMQ admin access",
					"Cluster health verification",
					"Backup of current queue states",
				},
				RollbackProcedure: []ActionStep{
					{
						StepNumber:  1,
						Description: "Restore original queue configuration",
						Command:     "rabbitmqctl clear_policy pause-consumers",
					},
					{
						StepNumber:  2,
						Description: "Verify all consumers are active",
						Command:     "rabbitmqctl list_consumers",
					},
				},
			},
		},
		
		// Memory Leak Rules
		{
			AnomalyType: "memory_leak",
			Severity:    "high",
			Conditions: map[string]interface{}{
				"confidence_threshold": 0.85,
			},
			ActionType:     ActionTypeRestart,
			Priority:       RecommendationPriorityHigh,
			RiskLevel:      RiskLevelHigh,
			ExpectedImpact: ImpactLevelHigh,
			Template: RecommendationTemplate{
				Title:             "Memory Leak Detected - Node Restart Recommended",
				Description:       "A memory leak has been detected on {affected_components}. A controlled node restart is recommended to prevent system instability.",
				RiskDescription:   "High risk - Node restart will cause temporary service interruption but prevents complete system failure",
				ImpactDescription: "High positive impact - Will resolve memory issues and restore system stability",
				EstimatedDuration: 15 * time.Minute,
				Steps: []ActionStep{
					{
						StepNumber:  1,
						Description: "Verify cluster has sufficient healthy nodes for failover",
						Command:     "rabbitmqctl cluster_status",
						Expected:    "At least 2 healthy nodes available",
						Warning:     "Do not proceed if cluster has insufficient healthy nodes",
					},
					{
						StepNumber:  2,
						Description: "Drain connections from affected node",
						Command:     "rabbitmqctl close_all_connections \"Planned maintenance\"",
						Expected:    "All connections closed gracefully",
					},
					{
						StepNumber:  3,
						Description: "Stop RabbitMQ service on affected node",
						Command:     "systemctl stop rabbitmq-server",
						Expected:    "Service stopped successfully",
					},
					{
						StepNumber:  4,
						Description: "Wait for cluster to stabilize and redistribute load",
						Expected:    "Cluster status shows remaining nodes healthy",
					},
					{
						StepNumber:  5,
						Description: "Start RabbitMQ service on affected node",
						Command:     "systemctl start rabbitmq-server",
						Expected:    "Service started and rejoined cluster",
					},
					{
						StepNumber:  6,
						Description: "Verify node health and memory usage",
						Command:     "rabbitmqctl node_health_check",
						Expected:    "Node health check passes, memory usage normalized",
					},
				},
				Prerequisites: []string{
					"Cluster has multiple healthy nodes",
					"Maintenance window scheduled",
					"Monitoring alerts configured",
				},
				RollbackProcedure: []ActionStep{
					{
						StepNumber:  1,
						Description: "If restart fails, isolate the problematic node",
						Command:     "rabbitmqctl stop_app",
					},
					{
						StepNumber:  2,
						Description: "Remove node from cluster if necessary",
						Command:     "rabbitmqctl forget_cluster_node rabbit@problematic-node",
					},
				},
			},
		},
		
		// Connection Spike Rules
		{
			AnomalyType: "connection_spike",
			Severity:    "medium",
			Conditions: map[string]interface{}{
				"confidence_threshold": 0.8,
			},
			ActionType:     ActionTypeConfiguration,
			Priority:       RecommendationPriorityMedium,
			RiskLevel:      RiskLevelLow,
			ExpectedImpact: ImpactLevelMedium,
			Template: RecommendationTemplate{
				Title:             "Connection Spike - Configuration Adjustment Recommended",
				Description:       "An unusual spike in connections has been detected. Adjusting connection limits and implementing connection pooling is recommended.",
				RiskDescription:   "Low risk - Configuration changes can be applied without service interruption",
				ImpactDescription: "Medium positive impact - Will improve connection management and prevent future spikes",
				EstimatedDuration: 5 * time.Minute,
				Steps: []ActionStep{
					{
						StepNumber:  1,
						Description: "Review current connection limits",
						Command:     "rabbitmqctl environment | grep connection",
						Expected:    "Current connection configuration displayed",
					},
					{
						StepNumber:  2,
						Description: "Increase connection limits temporarily",
						Command:     "rabbitmqctl eval 'application:set_env(rabbit, connection_max, 2000).'",
						Expected:    "Connection limit increased",
					},
					{
						StepNumber:  3,
						Description: "Monitor connection patterns",
						Command:     "rabbitmqctl list_connections",
						Expected:    "Connection list shows stabilized patterns",
					},
					{
						StepNumber:  4,
						Description: "Implement connection pooling recommendations",
						Description: "Review client applications for connection pooling implementation",
					},
				},
				Prerequisites: []string{
					"Admin access to RabbitMQ configuration",
					"Ability to contact application teams",
				},
				RollbackProcedure: []ActionStep{
					{
						StepNumber:  1,
						Description: "Restore original connection limits",
						Command:     "rabbitmqctl eval 'application:set_env(rabbit, connection_max, 1000).'",
					},
				},
			},
		},
		
		// Disk Space Rules
		{
			AnomalyType: "disk_space_low",
			Severity:    "high",
			Conditions: map[string]interface{}{
				"confidence_threshold": 0.9,
			},
			ActionType:     ActionTypeCleanup,
			Priority:       RecommendationPriorityHigh,
			RiskLevel:      RiskLevelMedium,
			ExpectedImpact: ImpactLevelHigh,
			Template: RecommendationTemplate{
				Title:             "Low Disk Space - Immediate Cleanup Required",
				Description:       "Disk space is critically low on {affected_components}. Immediate cleanup of old logs and temporary files is required.",
				RiskDescription:   "Medium risk - File cleanup may affect log retention but prevents system shutdown",
				ImpactDescription: "High positive impact - Will free up disk space and prevent service interruption",
				EstimatedDuration: 20 * time.Minute,
				Steps: []ActionStep{
					{
						StepNumber:  1,
						Description: "Check current disk usage",
						Command:     "df -h",
						Expected:    "Disk usage information displayed",
					},
					{
						StepNumber:  2,
						Description: "Clean up old RabbitMQ logs",
						Command:     "find /var/log/rabbitmq -name '*.log.*' -mtime +7 -delete",
						Expected:    "Old log files removed",
					},
					{
						StepNumber:  3,
						Description: "Clean up temporary files",
						Command:     "find /tmp -name 'rabbit*' -mtime +1 -delete",
						Expected:    "Temporary files cleaned up",
					},
					{
						StepNumber:  4,
						Description: "Rotate current logs",
						Command:     "logrotate -f /etc/logrotate.d/rabbitmq-server",
						Expected:    "Logs rotated successfully",
					},
					{
						StepNumber:  5,
						Description: "Verify disk space improvement",
						Command:     "df -h",
						Expected:    "Disk usage reduced to acceptable levels",
					},
				},
				Prerequisites: []string{
					"Root or sudo access",
					"Backup of critical logs if needed",
				},
				RollbackProcedure: []ActionStep{
					{
						StepNumber:  1,
						Description: "Restore logs from backup if critical data was removed",
					},
				},
			},
		},
		
		// Performance Degradation Rules
		{
			AnomalyType: "performance_degradation",
			Severity:    "medium",
			Conditions: map[string]interface{}{
				"confidence_threshold": 0.75,
			},
			ActionType:     ActionTypeMonitoring,
			Priority:       RecommendationPriorityMedium,
			RiskLevel:      RiskLevelLow,
			ExpectedImpact: ImpactLevelMedium,
			Template: RecommendationTemplate{
				Title:             "Performance Degradation - Enhanced Monitoring Recommended",
				Description:       "Performance degradation has been detected. Enhanced monitoring and investigation is recommended to identify the root cause.",
				RiskDescription:   "Low risk - Monitoring activities do not affect system operation",
				ImpactDescription: "Medium positive impact - Will help identify and resolve performance issues",
				EstimatedDuration: 30 * time.Minute,
				Steps: []ActionStep{
					{
						StepNumber:  1,
						Description: "Enable detailed performance metrics collection",
						Command:     "rabbitmq-plugins enable rabbitmq_management",
						Expected:    "Management plugin enabled",
					},
					{
						StepNumber:  2,
						Description: "Collect baseline performance metrics",
						Command:     "curl -u admin:password http://localhost:15672/api/overview",
						Expected:    "Performance metrics collected",
					},
					{
						StepNumber:  3,
						Description: "Analyze queue performance patterns",
						Command:     "rabbitmqctl list_queues name messages_ready messages_unacknowledged",
						Expected:    "Queue performance data collected",
					},
					{
						StepNumber:  4,
						Description: "Review system resource utilization",
						Command:     "top -p $(pgrep beam.smp)",
						Expected:    "Resource utilization data collected",
					},
					{
						StepNumber:  5,
						Description: "Generate performance report",
						Description: "Compile findings into actionable performance improvement recommendations",
					},
				},
				Prerequisites: []string{
					"Access to RabbitMQ management interface",
					"System monitoring tools available",
				},
				RollbackProcedure: []ActionStep{},
			},
		},
	}
}