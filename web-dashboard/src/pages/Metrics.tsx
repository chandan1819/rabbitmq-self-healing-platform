import React, { useEffect, useState } from 'react';
import { apiService } from '../services/apiService';

interface Metric {
  timestamp: string;
  node_id: string;
  metric_type: string;
  queue_name?: string;
  value: number;
  tags: Record<string, string>;
}

const Metrics: React.FC = () => {
  const [metrics, setMetrics] = useState<Metric[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [filters, setFilters] = useState({
    node_id: '',
    metric_type: '',
    queue_name: '',
    page: 1,
    page_size: 50,
  });
  const [pagination, setPagination] = useState({
    page: 1,
    page_size: 50,
    total: 0,
    total_pages: 0,
  });

  useEffect(() => {
    fetchMetrics();
  }, [filters]);

  const fetchMetrics = async () => {
    setLoading(true);
    try {
      const response = await apiService.getMetrics(filters);
      if (response.success) {
        setMetrics(response.data);
        setPagination(response.pagination);
        setError(null);
      } else {
        setError(response.error || 'Failed to fetch metrics');
      }
    } catch (err) {
      setError('Failed to fetch metrics');
      console.error('Error fetching metrics:', err);
    } finally {
      setLoading(false);
    }
  };

  const handleFilterChange = (key: string, value: string | number) => {
    setFilters(prev => ({
      ...prev,
      [key]: value,
      page: key !== 'page' ? 1 : value, // Reset to page 1 when changing filters
    }));
  };

  const formatValue = (value: number, metricType: string) => {
    if (metricType.includes('rate')) {
      return `${value.toFixed(2)}/s`;
    }
    if (metricType.includes('usage') || metricType.includes('percent')) {
      return `${value.toFixed(1)}%`;
    }
    if (metricType.includes('memory') || metricType.includes('disk')) {
      return `${value.toFixed(1)} MB`;
    }
    return value.toLocaleString();
  };

  const getMetricTypeColor = (metricType: string) => {
    switch (metricType) {
      case 'queue_depth':
        return '#007bff';
      case 'message_rate':
        return '#28a745';
      case 'memory_usage':
        return '#ffc107';
      case 'connection_count':
        return '#17a2b8';
      default:
        return '#6c757d';
    }
  };

  return (
    <div>
      <h1 style={{ marginBottom: '30px', color: '#333' }}>Metrics</h1>

      {/* Filters */}
      <div className="card" style={{ marginBottom: '20px' }}>
        <div className="card-header">
          <h2 className="card-title">Filters</h2>
        </div>
        <div className="grid grid-4">
          <div className="form-group">
            <label className="form-label">Node ID</label>
            <select
              className="form-control"
              value={filters.node_id}
              onChange={(e) => handleFilterChange('node_id', e.target.value)}
            >
              <option value="">All Nodes</option>
              <option value="rabbit@node1">rabbit@node1</option>
              <option value="rabbit@node2">rabbit@node2</option>
              <option value="rabbit@node3">rabbit@node3</option>
            </select>
          </div>
          <div className="form-group">
            <label className="form-label">Metric Type</label>
            <select
              className="form-control"
              value={filters.metric_type}
              onChange={(e) => handleFilterChange('metric_type', e.target.value)}
            >
              <option value="">All Types</option>
              <option value="queue_depth">Queue Depth</option>
              <option value="message_rate">Message Rate</option>
              <option value="memory_usage">Memory Usage</option>
              <option value="connection_count">Connection Count</option>
            </select>
          </div>
          <div className="form-group">
            <label className="form-label">Queue Name</label>
            <input
              type="text"
              className="form-control"
              value={filters.queue_name}
              onChange={(e) => handleFilterChange('queue_name', e.target.value)}
              placeholder="Filter by queue name"
            />
          </div>
          <div className="form-group">
            <label className="form-label">Page Size</label>
            <select
              className="form-control"
              value={filters.page_size}
              onChange={(e) => handleFilterChange('page_size', parseInt(e.target.value))}
            >
              <option value={25}>25</option>
              <option value={50}>50</option>
              <option value={100}>100</option>
            </select>
          </div>
        </div>
      </div>

      {/* Metrics Table */}
      <div className="card">
        <div className="card-header">
          <h2 className="card-title">Metrics Data</h2>
          <div style={{ fontSize: '0.875rem', color: '#666' }}>
            Showing {metrics.length} of {pagination.total} metrics
          </div>
        </div>

        {error && (
          <div className="error">Error: {error}</div>
        )}

        {loading ? (
          <div className="loading">Loading metrics...</div>
        ) : (
          <>
            <div style={{ overflowX: 'auto' }}>
              <table className="table">
                <thead>
                  <tr>
                    <th>Timestamp</th>
                    <th>Node</th>
                    <th>Type</th>
                    <th>Queue</th>
                    <th>Value</th>
                    <th>Tags</th>
                  </tr>
                </thead>
                <tbody>
                  {metrics.map((metric, index) => (
                    <tr key={index}>
                      <td>{new Date(metric.timestamp).toLocaleString()}</td>
                      <td>
                        <span style={{ 
                          padding: '2px 8px', 
                          backgroundColor: '#e9ecef', 
                          borderRadius: '12px', 
                          fontSize: '0.75rem' 
                        }}>
                          {metric.node_id}
                        </span>
                      </td>
                      <td>
                        <span style={{ 
                          padding: '2px 8px', 
                          backgroundColor: getMetricTypeColor(metric.metric_type), 
                          color: 'white',
                          borderRadius: '12px', 
                          fontSize: '0.75rem' 
                        }}>
                          {metric.metric_type.replace('_', ' ')}
                        </span>
                      </td>
                      <td>{metric.queue_name || '-'}</td>
                      <td style={{ fontWeight: '600' }}>
                        {formatValue(metric.value, metric.metric_type)}
                      </td>
                      <td>
                        <div style={{ fontSize: '0.75rem', color: '#666' }}>
                          {Object.entries(metric.tags).map(([key, value]) => (
                            <div key={key}>{key}: {value}</div>
                          ))}
                        </div>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>

            {/* Pagination */}
            {pagination.total_pages > 1 && (
              <div style={{ 
                display: 'flex', 
                justifyContent: 'space-between', 
                alignItems: 'center', 
                marginTop: '20px',
                padding: '15px 0',
                borderTop: '1px solid #eee'
              }}>
                <div style={{ fontSize: '0.875rem', color: '#666' }}>
                  Page {pagination.page} of {pagination.total_pages}
                </div>
                <div style={{ display: 'flex', gap: '10px' }}>
                  <button
                    className="btn btn-secondary"
                    disabled={pagination.page <= 1}
                    onClick={() => handleFilterChange('page', pagination.page - 1)}
                  >
                    Previous
                  </button>
                  <button
                    className="btn btn-secondary"
                    disabled={pagination.page >= pagination.total_pages}
                    onClick={() => handleFilterChange('page', pagination.page + 1)}
                  >
                    Next
                  </button>
                </div>
              </div>
            )}
          </>
        )}
      </div>
    </div>
  );
};

export default Metrics;