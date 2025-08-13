import React, { useEffect, useState } from 'react';
import { apiService } from '../services/apiService';
import { useAuth } from '../contexts/AuthContext';

interface Action {
  action_id: string;
  timestamp: string;
  action_type: string;
  trigger_anomaly_id?: string;
  target_components: string[];
  parameters: Record<string, any>;
  status: string;
  execution_time_ms: number;
  outcome: {
    success: boolean;
    metrics_improvement?: Record<string, number>;
    error_message?: string;
  };
}

const Actions: React.FC = () => {
  const { user } = useAuth();
  const [actions, setActions] = useState<Action[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [showTriggerModal, setShowTriggerModal] = useState(false);
  const [triggerLoading, setTriggerLoading] = useState(false);
  const [triggerError, setTriggerError] = useState<string | null>(null);
  const [triggerSuccess, setTriggerSuccess] = useState<string | null>(null);
  const [filters, setFilters] = useState({
    action_type: '',
    status: '',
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
  const [triggerForm, setTriggerForm] = useState({
    action_type: 'queue_rebalance',
    target_components: '',
    parameters: '{}',
    reason: '',
  });

  useEffect(() => {
    fetchActions();
  }, [filters]);

  const fetchActions = async () => {
    setLoading(true);
    try {
      const response = await apiService.getActions(filters);
      if (response.success) {
        setActions(response.data);
        setPagination(response.pagination);
        setError(null);
      } else {
        setError(response.error || 'Failed to fetch actions');
      }
    } catch (err) {
      setError('Failed to fetch actions');
      console.error('Error fetching actions:', err);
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

  const getStatusBadgeClass = (status: string) => {
    switch (status.toLowerCase()) {
      case 'completed':
        return 'status-badge status-healthy';
      case 'pending':
        return 'status-badge status-warning';
      case 'running':
        return 'status-badge status-warning';
      case 'failed':
        return 'status-badge status-critical';
      default:
        return 'status-badge status-unknown';
    }
  };

  const canTriggerActions = () => {
    return user?.roles.includes('admin') || user?.roles.includes('operator');
  };

  const handleTriggerAction = async (e: React.FormEvent) => {
    e.preventDefault();
    setTriggerLoading(true);
    setTriggerError(null);
    setTriggerSuccess(null);

    try {
      const targetComponents = triggerForm.target_components
        .split(',')
        .map(c => c.trim())
        .filter(c => c.length > 0);

      let parameters = {};
      try {
        parameters = JSON.parse(triggerForm.parameters);
      } catch (err) {
        throw new Error('Invalid JSON in parameters field');
      }

      const response = await apiService.triggerAction({
        action_type: triggerForm.action_type,
        target_components: targetComponents,
        parameters,
        reason: triggerForm.reason,
      });

      if (response.success) {
        setTriggerSuccess('Action triggered successfully!');
        setTriggerForm({
          action_type: 'queue_rebalance',
          target_components: '',
          parameters: '{}',
          reason: '',
        });
        setTimeout(() => {
          setShowTriggerModal(false);
          setTriggerSuccess(null);
          fetchActions(); // Refresh the actions list
        }, 2000);
      } else {
        setTriggerError(response.error || 'Failed to trigger action');
      }
    } catch (err: any) {
      setTriggerError(err.message || 'Failed to trigger action');
    } finally {
      setTriggerLoading(false);
    }
  };

  const formatExecutionTime = (timeMs: number) => {
    if (timeMs < 1000) {
      return `${timeMs}ms`;
    }
    return `${(timeMs / 1000).toFixed(1)}s`;
  };

  return (
    <div>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '30px' }}>
        <h1 style={{ color: '#333' }}>Actions</h1>
        {canTriggerActions() && (
          <button
            className="btn btn-primary"
            onClick={() => setShowTriggerModal(true)}
          >
            Trigger Action
          </button>
        )}
      </div>

      {/* Filters */}
      <div className="card" style={{ marginBottom: '20px' }}>
        <div className="card-header">
          <h2 className="card-title">Filters</h2>
        </div>
        <div className="grid grid-4">
          <div className="form-group">
            <label className="form-label">Action Type</label>
            <select
              className="form-control"
              value={filters.action_type}
              onChange={(e) => handleFilterChange('action_type', e.target.value)}
            >
              <option value="">All Types</option>
              <option value="node_restart">Node Restart</option>
              <option value="queue_rebalance">Queue Rebalance</option>
              <option value="partition_heal">Partition Heal</option>
              <option value="scale_resources">Scale Resources</option>
            </select>
          </div>
          <div className="form-group">
            <label className="form-label">Status</label>
            <select
              className="form-control"
              value={filters.status}
              onChange={(e) => handleFilterChange('status', e.target.value)}
            >
              <option value="">All Statuses</option>
              <option value="pending">Pending</option>
              <option value="running">Running</option>
              <option value="completed">Completed</option>
              <option value="failed">Failed</option>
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

      {/* Actions Table */}
      <div className="card">
        <div className="card-header">
          <h2 className="card-title">Action History</h2>
          <div style={{ fontSize: '0.875rem', color: '#666' }}>
            Showing {actions.length} of {pagination.total} actions
          </div>
        </div>

        {error && (
          <div className="error">Error: {error}</div>
        )}

        {loading ? (
          <div className="loading">Loading actions...</div>
        ) : (
          <>
            <div style={{ overflowX: 'auto' }}>
              <table className="table">
                <thead>
                  <tr>
                    <th>Timestamp</th>
                    <th>Type</th>
                    <th>Status</th>
                    <th>Target Components</th>
                    <th>Execution Time</th>
                    <th>Success</th>
                    <th>Improvements</th>
                  </tr>
                </thead>
                <tbody>
                  {actions.map((action) => (
                    <tr key={action.action_id}>
                      <td>{new Date(action.timestamp).toLocaleString()}</td>
                      <td>
                        <span style={{ 
                          padding: '2px 8px', 
                          backgroundColor: '#e9ecef', 
                          borderRadius: '12px', 
                          fontSize: '0.75rem' 
                        }}>
                          {action.action_type.replace('_', ' ')}
                        </span>
                      </td>
                      <td>
                        <span className={getStatusBadgeClass(action.status)}>
                          {action.status}
                        </span>
                      </td>
                      <td>
                        <div style={{ fontSize: '0.75rem' }}>
                          {action.target_components.map((component, index) => (
                            <div key={index}>{component}</div>
                          ))}
                        </div>
                      </td>
                      <td>{formatExecutionTime(action.execution_time_ms)}</td>
                      <td>
                        {action.outcome.success ? (
                          <span className="status-badge status-healthy">Yes</span>
                        ) : (
                          <span className="status-badge status-critical">No</span>
                        )}
                      </td>
                      <td>
                        {action.outcome.metrics_improvement && Object.keys(action.outcome.metrics_improvement).length > 0 ? (
                          <div style={{ fontSize: '0.75rem' }}>
                            {Object.entries(action.outcome.metrics_improvement).map(([metric, improvement]) => (
                              <div key={metric}>
                                {metric.replace('_', ' ')}: +{improvement}%
                              </div>
                            ))}
                          </div>
                        ) : (
                          <span style={{ color: '#666' }}>-</span>
                        )}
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

      {/* Trigger Action Modal */}
      {showTriggerModal && (
        <div className="modal-overlay" onClick={() => setShowTriggerModal(false)}>
          <div className="modal" onClick={(e) => e.stopPropagation()}>
            <div className="modal-header">
              <h3 className="modal-title">Trigger Action</h3>
              <button className="close-btn" onClick={() => setShowTriggerModal(false)}>×</button>
            </div>
            
            {triggerSuccess && (
              <div className="alert alert-success">
                {triggerSuccess}
              </div>
            )}

            {triggerError && (
              <div className="alert alert-danger">
                {triggerError}
              </div>
            )}

            <form onSubmit={handleTriggerAction}>
              <div className="form-group">
                <label className="form-label">Action Type</label>
                <select
                  className="form-control"
                  value={triggerForm.action_type}
                  onChange={(e) => setTriggerForm(prev => ({ ...prev, action_type: e.target.value }))}
                  required
                >
                  <option value="queue_rebalance">Queue Rebalance</option>
                  <option value="node_restart">Node Restart</option>
                  <option value="partition_heal">Partition Heal</option>
                  <option value="scale_resources">Scale Resources</option>
                </select>
              </div>

              <div className="form-group">
                <label className="form-label">Target Components (comma-separated)</label>
                <input
                  type="text"
                  className="form-control"
                  value={triggerForm.target_components}
                  onChange={(e) => setTriggerForm(prev => ({ ...prev, target_components: e.target.value }))}
                  placeholder="e.g., rabbit@node1, orders.processing"
                  required
                />
              </div>

              <div className="form-group">
                <label className="form-label">Parameters (JSON)</label>
                <textarea
                  className="form-control"
                  value={triggerForm.parameters}
                  onChange={(e) => setTriggerForm(prev => ({ ...prev, parameters: e.target.value }))}
                  placeholder='{"timeout": "5m", "force": false}'
                  rows={3}
                />
              </div>

              <div className="form-group">
                <label className="form-label">Reason</label>
                <textarea
                  className="form-control"
                  value={triggerForm.reason}
                  onChange={(e) => setTriggerForm(prev => ({ ...prev, reason: e.target.value }))}
                  placeholder="Describe why this action is being triggered"
                  rows={2}
                />
              </div>

              <div style={{ display: 'flex', gap: '10px', justifyContent: 'flex-end' }}>
                <button
                  type="button"
                  className="btn btn-secondary"
                  onClick={() => setShowTriggerModal(false)}
                  disabled={triggerLoading}
                >
                  Cancel
                </button>
                <button
                  type="submit"
                  className="btn btn-danger"
                  disabled={triggerLoading}
                >
                  {triggerLoading ? 'Triggering...' : 'Trigger Action'}
                </button>
              </div>
            </form>
          </div>
        </div>
      )}
    </div>
  );
};

export default Actions;