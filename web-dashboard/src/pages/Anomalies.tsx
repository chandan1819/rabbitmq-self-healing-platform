import React, { useEffect, useState } from 'react';
import { apiService } from '../services/apiService';

interface Anomaly {
  id: string;
  timestamp: string;
  anomaly_type: string;
  severity: string;
  confidence_score: number;
  affected_components: string[];
  metrics: {
    current_value: number;
    expected_range: number[];
    deviation_score: number;
  };
  context: {
    related_events: string[];
    time_window: string;
  };
}

const Anomalies: React.FC = () => {
  const [anomalies, setAnomalies] = useState<Anomaly[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [selectedAnomaly, setSelectedAnomaly] = useState<Anomaly | null>(null);
  const [filters, setFilters] = useState({
    severity: '',
    anomaly_type: '',
    node_id: '',
    page: 1,
    page_size: 25,
  });
  const [pagination, setPagination] = useState({
    page: 1,
    page_size: 25,
    total: 0,
    total_pages: 0,
  });

  useEffect(() => {
    fetchAnomalies();
  }, [filters]);

  const fetchAnomalies = async () => {
    setLoading(true);
    try {
      const response = await apiService.getAnomalies(filters);
      if (response.success) {
        setAnomalies(response.data);
        setPagination(response.pagination);
        setError(null);
      } else {
        setError(response.error || 'Failed to fetch anomalies');
      }
    } catch (err) {
      setError('Failed to fetch anomalies');
      console.error('Error fetching anomalies:', err);
    } finally {
      setLoading(false);
    }
  };

  const handleFilterChange = (key: string, value: string | number) => {
    setFilters(prev => ({
      ...prev,
      [key]: value,
      page: key !== 'page' ? 1 : value,
    }));
  };

  const getSeverityBadgeClass = (severity: string) => {
    return `status-badge severity-${severity.toLowerCase()}`;
  };

  const handleAnomalyClick = async (anomaly: Anomaly) => {
    try {
      const response = await apiService.getAnomalyById(anomaly.id);
      if (response.success) {
        setSelectedAnomaly(response.data);
      }
    } catch (err) {
      console.error('Error fetching anomaly details:', err);
      setSelectedAnomaly(anomaly); // Fallback to the data we already have
    }
  };

  const closeModal = () => {
    setSelectedAnomaly(null);
  };

  return (
    <div>
      <h1 style={{ marginBottom: '30px', color: '#333' }}>Anomalies</h1>

      {/* Filters */}
      <div className="card" style={{ marginBottom: '20px' }}>
        <div className="card-header">
          <h2 className="card-title">Filters</h2>
        </div>
        <div className="grid grid-4">
          <div className="form-group">
            <label className="form-label">Severity</label>
            <select
              className="form-control"
              value={filters.severity}
              onChange={(e) => handleFilterChange('severity', e.target.value)}
            >
              <option value="">All Severities</option>
              <option value="low">Low</option>
              <option value="medium">Medium</option>
              <option value="high">High</option>
              <option value="critical">Critical</option>
            </select>
          </div>
          <div className="form-group">
            <label className="form-label">Anomaly Type</label>
            <select
              className="form-control"
              value={filters.anomaly_type}
              onChange={(e) => handleFilterChange('anomaly_type', e.target.value)}
            >
              <option value="">All Types</option>
              <option value="queue_depth_spike">Queue Depth Spike</option>
              <option value="memory_pressure">Memory Pressure</option>
              <option value="connection_surge">Connection Surge</option>
              <option value="message_rate_drop">Message Rate Drop</option>
            </select>
          </div>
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
            <label className="form-label">Page Size</label>
            <select
              className="form-control"
              value={filters.page_size}
              onChange={(e) => handleFilterChange('page_size', parseInt(e.target.value))}
            >
              <option value={10}>10</option>
              <option value={25}>25</option>
              <option value={50}>50</option>
            </select>
          </div>
        </div>
      </div>

      {/* Anomalies Table */}
      <div className="card">
        <div className="card-header">
          <h2 className="card-title">Detected Anomalies</h2>
          <div style={{ fontSize: '0.875rem', color: '#666' }}>
            Showing {anomalies.length} of {pagination.total} anomalies
          </div>
        </div>

        {error && (
          <div className="error">Error: {error}</div>
        )}

        {loading ? (
          <div className="loading">Loading anomalies...</div>
        ) : (
          <>
            <div style={{ overflowX: 'auto' }}>
              <table className="table">
                <thead>
                  <tr>
                    <th>Timestamp</th>
                    <th>Type</th>
                    <th>Severity</th>
                    <th>Confidence</th>
                    <th>Affected Components</th>
                    <th>Deviation</th>
                    <th>Actions</th>
                  </tr>
                </thead>
                <tbody>
                  {anomalies.map((anomaly) => (
                    <tr key={anomaly.id}>
                      <td>{new Date(anomaly.timestamp).toLocaleString()}</td>
                      <td>
                        <span style={{ 
                          padding: '2px 8px', 
                          backgroundColor: '#e9ecef', 
                          borderRadius: '12px', 
                          fontSize: '0.75rem' 
                        }}>
                          {anomaly.anomaly_type.replace('_', ' ')}
                        </span>
                      </td>
                      <td>
                        <span className={getSeverityBadgeClass(anomaly.severity)}>
                          {anomaly.severity}
                        </span>
                      </td>
                      <td>{(anomaly.confidence_score * 100).toFixed(1)}%</td>
                      <td>
                        <div style={{ fontSize: '0.75rem' }}>
                          {anomaly.affected_components.map((component, index) => (
                            <div key={index}>{component}</div>
                          ))}
                        </div>
                      </td>
                      <td style={{ fontWeight: '600' }}>
                        {anomaly.metrics.deviation_score.toFixed(2)}σ
                      </td>
                      <td>
                        <button
                          className="btn btn-primary"
                          onClick={() => handleAnomalyClick(anomaly)}
                          style={{ fontSize: '0.75rem', padding: '4px 8px' }}
                        >
                          Details
                        </button>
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

      {/* Anomaly Details Modal */}
      {selectedAnomaly && (
        <div className="modal-overlay" onClick={closeModal}>
          <div className="modal" onClick={(e) => e.stopPropagation()}>
            <div className="modal-header">
              <h3 className="modal-title">Anomaly Details</h3>
              <button className="close-btn" onClick={closeModal}>×</button>
            </div>
            
            <div>
              <div style={{ marginBottom: '20px' }}>
                <h4>Basic Information</h4>
                <div className="grid grid-2" style={{ marginTop: '10px' }}>
                  <div>
                    <strong>ID:</strong> {selectedAnomaly.id}
                  </div>
                  <div>
                    <strong>Timestamp:</strong> {new Date(selectedAnomaly.timestamp).toLocaleString()}
                  </div>
                  <div>
                    <strong>Type:</strong> {selectedAnomaly.anomaly_type.replace('_', ' ')}
                  </div>
                  <div>
                    <strong>Severity:</strong> 
                    <span className={getSeverityBadgeClass(selectedAnomaly.severity)} style={{ marginLeft: '8px' }}>
                      {selectedAnomaly.severity}
                    </span>
                  </div>
                </div>
              </div>

              <div style={{ marginBottom: '20px' }}>
                <h4>Metrics</h4>
                <div className="grid grid-3" style={{ marginTop: '10px' }}>
                  <div>
                    <strong>Current Value:</strong><br />
                    {selectedAnomaly.metrics.current_value.toLocaleString()}
                  </div>
                  <div>
                    <strong>Expected Range:</strong><br />
                    {selectedAnomaly.metrics.expected_range[0].toLocaleString()} - {selectedAnomaly.metrics.expected_range[1].toLocaleString()}
                  </div>
                  <div>
                    <strong>Deviation Score:</strong><br />
                    {selectedAnomaly.metrics.deviation_score.toFixed(2)}σ
                  </div>
                </div>
              </div>

              <div style={{ marginBottom: '20px' }}>
                <h4>Affected Components</h4>
                <div style={{ marginTop: '10px' }}>
                  {selectedAnomaly.affected_components.map((component, index) => (
                    <span key={index} style={{ 
                      display: 'inline-block',
                      padding: '4px 8px', 
                      backgroundColor: '#e9ecef', 
                      borderRadius: '12px', 
                      fontSize: '0.875rem',
                      marginRight: '8px',
                      marginBottom: '4px'
                    }}>
                      {component}
                    </span>
                  ))}
                </div>
              </div>

              <div style={{ marginBottom: '20px' }}>
                <h4>Context</h4>
                <div className="grid grid-2" style={{ marginTop: '10px' }}>
                  <div>
                    <strong>Time Window:</strong> {selectedAnomaly.context.time_window}
                  </div>
                  <div>
                    <strong>Confidence:</strong> {(selectedAnomaly.confidence_score * 100).toFixed(1)}%
                  </div>
                </div>
                {selectedAnomaly.context.related_events.length > 0 && (
                  <div style={{ marginTop: '10px' }}>
                    <strong>Related Events:</strong>
                    <div style={{ marginTop: '5px' }}>
                      {selectedAnomaly.context.related_events.map((event, index) => (
                        <span key={index} style={{ 
                          display: 'inline-block',
                          padding: '2px 6px', 
                          backgroundColor: '#fff3cd', 
                          borderRadius: '8px', 
                          fontSize: '0.75rem',
                          marginRight: '6px',
                          marginBottom: '4px'
                        }}>
                          {event.replace('_', ' ')}
                        </span>
                      ))}
                    </div>
                  </div>
                )}
              </div>
            </div>
          </div>
        </div>
      )}
    </div>
  );
};

export default Anomalies;