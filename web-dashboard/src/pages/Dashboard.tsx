import React, { useEffect, useState } from 'react';
import ClusterHealthCard from '../components/ClusterHealthCard';
import AnomalyTimelineChart from '../components/AnomalyTimelineChart';
import { apiService } from '../services/apiService';

interface DashboardStats {
  anomalyStats: any;
  actionStats: any;
}

const Dashboard: React.FC = () => {
  const [stats, setStats] = useState<DashboardStats | null>(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    fetchDashboardStats();
    const interval = setInterval(fetchDashboardStats, 60000); // Refresh every minute
    return () => clearInterval(interval);
  }, []);

  const fetchDashboardStats = async () => {
    try {
      const [anomalyResponse, actionResponse] = await Promise.all([
        apiService.getAnomalyStats('24h'),
        apiService.getActionStats('24h'),
      ]);

      setStats({
        anomalyStats: anomalyResponse.success ? anomalyResponse.data : null,
        actionStats: actionResponse.success ? actionResponse.data : null,
      });
    } catch (error) {
      console.error('Error fetching dashboard stats:', error);
    } finally {
      setLoading(false);
    }
  };

  return (
    <div>
      <h1 style={{ marginBottom: '30px', color: '#333' }}>Dashboard</h1>
      
      <div className="grid grid-2">
        <ClusterHealthCard />
        
        <div className="card">
          <div className="card-header">
            <h2 className="card-title">System Overview</h2>
          </div>
          
          {loading ? (
            <div className="loading">Loading stats...</div>
          ) : (
            <div className="grid grid-2">
              <div>
                <h3 style={{ marginBottom: '15px', fontSize: '1.1rem' }}>Anomalies (24h)</h3>
                {stats?.anomalyStats ? (
                  <div>
                    <div className="grid grid-2" style={{ marginBottom: '15px' }}>
                      <div>
                        <div className="metric-value" style={{ fontSize: '1.5rem' }}>
                          {stats.anomalyStats.total_anomalies}
                        </div>
                        <div className="metric-label">Total</div>
                      </div>
                      <div>
                        <div className="metric-value" style={{ fontSize: '1.5rem' }}>
                          {(stats.anomalyStats.resolution_rate * 100).toFixed(0)}%
                        </div>
                        <div className="metric-label">Resolution Rate</div>
                      </div>
                    </div>
                    <div>
                      <h4 style={{ fontSize: '0.875rem', marginBottom: '8px', color: '#666' }}>By Severity:</h4>
                      {Object.entries(stats.anomalyStats.by_severity).map(([severity, count]: [string, any]) => (
                        <div key={severity} style={{ display: 'flex', justifyContent: 'space-between', marginBottom: '4px' }}>
                          <span className={`severity-${severity}`} style={{ padding: '2px 8px', borderRadius: '12px', fontSize: '0.75rem' }}>
                            {severity}
                          </span>
                          <span>{count}</span>
                        </div>
                      ))}
                    </div>
                  </div>
                ) : (
                  <div>No data available</div>
                )}
              </div>
              
              <div>
                <h3 style={{ marginBottom: '15px', fontSize: '1.1rem' }}>Actions (24h)</h3>
                {stats?.actionStats ? (
                  <div>
                    <div className="grid grid-2" style={{ marginBottom: '15px' }}>
                      <div>
                        <div className="metric-value" style={{ fontSize: '1.5rem' }}>
                          {stats.actionStats.total_actions}
                        </div>
                        <div className="metric-label">Total</div>
                      </div>
                      <div>
                        <div className="metric-value" style={{ fontSize: '1.5rem' }}>
                          {(stats.actionStats.success_rate * 100).toFixed(0)}%
                        </div>
                        <div className="metric-label">Success Rate</div>
                      </div>
                    </div>
                    <div>
                      <h4 style={{ fontSize: '0.875rem', marginBottom: '8px', color: '#666' }}>By Type:</h4>
                      {Object.entries(stats.actionStats.by_type).map(([type, count]: [string, any]) => (
                        <div key={type} style={{ display: 'flex', justifyContent: 'space-between', marginBottom: '4px', fontSize: '0.875rem' }}>
                          <span>{type.replace('_', ' ')}</span>
                          <span>{count}</span>
                        </div>
                      ))}
                    </div>
                  </div>
                ) : (
                  <div>No data available</div>
                )}
              </div>
            </div>
          )}
        </div>
      </div>

      <div style={{ marginTop: '20px' }}>
        <AnomalyTimelineChart />
      </div>
    </div>
  );
};

export default Dashboard;