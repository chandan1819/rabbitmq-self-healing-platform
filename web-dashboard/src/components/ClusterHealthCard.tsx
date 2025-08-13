import React, { useEffect, useState } from 'react';
import { apiService } from '../services/apiService';

interface ClusterHealth {
  timestamp: string;
  overall_status: string;
  node_statuses: Record<string, string>;
  active_anomalies: number;
  recent_actions: number;
  metrics: {
    total_queues: number;
    total_connections: number;
    total_messages: number;
    memory_usage: number;
    disk_usage: number;
  };
}

const ClusterHealthCard: React.FC = () => {
  const [health, setHealth] = useState<ClusterHealth | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    fetchClusterHealth();
    const interval = setInterval(fetchClusterHealth, 30000); // Refresh every 30 seconds
    return () => clearInterval(interval);
  }, []);

  const fetchClusterHealth = async () => {
    try {
      const response = await apiService.getClusterHealth();
      if (response.success) {
        setHealth(response.data);
        setError(null);
      } else {
        setError(response.error || 'Failed to fetch cluster health');
      }
    } catch (err) {
      setError('Failed to fetch cluster health');
      console.error('Error fetching cluster health:', err);
    } finally {
      setLoading(false);
    }
  };

  const getStatusBadgeClass = (status: string) => {
    switch (status.toLowerCase()) {
      case 'healthy':
        return 'status-badge status-healthy';
      case 'warning':
        return 'status-badge status-warning';
      case 'critical':
        return 'status-badge status-critical';
      default:
        return 'status-badge status-unknown';
    }
  };

  if (loading) {
    return (
      <div className="card">
        <div className="loading">Loading cluster health...</div>
      </div>
    );
  }

  if (error) {
    return (
      <div className="card">
        <div className="error">Error: {error}</div>
      </div>
    );
  }

  if (!health) {
    return null;
  }

  return (
    <div className="card">
      <div className="card-header">
        <h2 className="card-title">Cluster Health</h2>
        <span className={getStatusBadgeClass(health.overall_status)}>
          {health.overall_status}
        </span>
      </div>

      <div className="grid grid-4">
        <div>
          <div className="metric-value">{health.metrics.total_queues}</div>
          <div className="metric-label">Total Queues</div>
        </div>
        <div>
          <div className="metric-value">{health.metrics.total_connections}</div>
          <div className="metric-label">Connections</div>
        </div>
        <div>
          <div className="metric-value">{health.metrics.total_messages.toLocaleString()}</div>
          <div className="metric-label">Messages</div>
        </div>
        <div>
          <div className="metric-value">{health.active_anomalies}</div>
          <div className="metric-label">Active Anomalies</div>
        </div>
      </div>

      <div style={{ marginTop: '20px' }}>
        <h3 style={{ marginBottom: '10px' }}>Node Status</h3>
        <div className="grid grid-3">
          {Object.entries(health.node_statuses).map(([node, status]) => (
            <div key={node} style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', padding: '8px 0' }}>
              <span>{node}</span>
              <span className={getStatusBadgeClass(status)}>{status}</span>
            </div>
          ))}
        </div>
      </div>

      <div style={{ marginTop: '20px' }}>
        <h3 style={{ marginBottom: '10px' }}>Resource Usage</h3>
        <div className="grid grid-2">
          <div>
            <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: '5px' }}>
              <span>Memory Usage</span>
              <span>{health.metrics.memory_usage.toFixed(1)}%</span>
            </div>
            <div style={{ 
              width: '100%', 
              height: '8px', 
              backgroundColor: '#e0e0e0', 
              borderRadius: '4px',
              overflow: 'hidden'
            }}>
              <div 
                style={{ 
                  width: `${health.metrics.memory_usage}%`, 
                  height: '100%', 
                  backgroundColor: health.metrics.memory_usage > 80 ? '#dc3545' : health.metrics.memory_usage > 60 ? '#ffc107' : '#28a745',
                  transition: 'width 0.3s ease'
                }}
              />
            </div>
          </div>
          <div>
            <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: '5px' }}>
              <span>Disk Usage</span>
              <span>{health.metrics.disk_usage.toFixed(1)}%</span>
            </div>
            <div style={{ 
              width: '100%', 
              height: '8px', 
              backgroundColor: '#e0e0e0', 
              borderRadius: '4px',
              overflow: 'hidden'
            }}>
              <div 
                style={{ 
                  width: `${health.metrics.disk_usage}%`, 
                  height: '100%', 
                  backgroundColor: health.metrics.disk_usage > 80 ? '#dc3545' : health.metrics.disk_usage > 60 ? '#ffc107' : '#28a745',
                  transition: 'width 0.3s ease'
                }}
              />
            </div>
          </div>
        </div>
      </div>

      <div style={{ marginTop: '15px', fontSize: '0.875rem', color: '#666' }}>
        Last updated: {new Date(health.timestamp).toLocaleString()}
      </div>
    </div>
  );
};

export default ClusterHealthCard;