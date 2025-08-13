import React, { useEffect, useState } from 'react';
import {
  Chart as ChartJS,
  CategoryScale,
  LinearScale,
  PointElement,
  LineElement,
  Title,
  Tooltip,
  Legend,
  TimeScale,
} from 'chart.js';
import { Line } from 'react-chartjs-2';
import 'chartjs-adapter-date-fns';
import { apiService } from '../services/apiService';

ChartJS.register(
  CategoryScale,
  LinearScale,
  PointElement,
  LineElement,
  Title,
  Tooltip,
  Legend,
  TimeScale
);

interface Anomaly {
  id: string;
  timestamp: string;
  anomaly_type: string;
  severity: string;
  confidence_score: number;
}

const AnomalyTimelineChart: React.FC = () => {
  const [anomalies, setAnomalies] = useState<Anomaly[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    fetchAnomalies();
    const interval = setInterval(fetchAnomalies, 60000); // Refresh every minute
    return () => clearInterval(interval);
  }, []);

  const fetchAnomalies = async () => {
    try {
      const endTime = new Date();
      const startTime = new Date(endTime.getTime() - 24 * 60 * 60 * 1000); // Last 24 hours

      const response = await apiService.getAnomalies({
        start_time: startTime.toISOString(),
        end_time: endTime.toISOString(),
        page_size: 100,
      });

      if (response.success) {
        setAnomalies(response.data);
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

  const getSeverityColor = (severity: string) => {
    switch (severity.toLowerCase()) {
      case 'critical':
        return '#dc3545';
      case 'high':
        return '#fd7e14';
      case 'medium':
        return '#ffc107';
      case 'low':
        return '#20c997';
      default:
        return '#6c757d';
    }
  };

  const getSeverityValue = (severity: string) => {
    switch (severity.toLowerCase()) {
      case 'critical':
        return 4;
      case 'high':
        return 3;
      case 'medium':
        return 2;
      case 'low':
        return 1;
      default:
        return 0;
    }
  };

  const chartData = {
    datasets: [
      {
        label: 'Anomalies',
        data: anomalies.map(anomaly => ({
          x: new Date(anomaly.timestamp),
          y: getSeverityValue(anomaly.severity),
        })),
        backgroundColor: anomalies.map(anomaly => getSeverityColor(anomaly.severity)),
        borderColor: anomalies.map(anomaly => getSeverityColor(anomaly.severity)),
        pointRadius: 6,
        pointHoverRadius: 8,
        showLine: false,
      },
    ],
  };

  const options = {
    responsive: true,
    plugins: {
      legend: {
        display: false,
      },
      title: {
        display: true,
        text: 'Anomaly Timeline (Last 24 Hours)',
      },
      tooltip: {
        callbacks: {
          title: (context: any) => {
            const anomaly = anomalies[context[0].dataIndex];
            return new Date(anomaly.timestamp).toLocaleString();
          },
          label: (context: any) => {
            const anomaly = anomalies[context.dataIndex];
            return [
              `Type: ${anomaly.anomaly_type}`,
              `Severity: ${anomaly.severity}`,
              `Confidence: ${(anomaly.confidence_score * 100).toFixed(1)}%`,
            ];
          },
        },
      },
    },
    scales: {
      x: {
        type: 'time' as const,
        time: {
          displayFormats: {
            hour: 'HH:mm',
            day: 'MMM dd',
          },
        },
        title: {
          display: true,
          text: 'Time',
        },
      },
      y: {
        min: 0,
        max: 5,
        ticks: {
          stepSize: 1,
          callback: (value: any) => {
            const labels = ['', 'Low', 'Medium', 'High', 'Critical'];
            return labels[value] || '';
          },
        },
        title: {
          display: true,
          text: 'Severity',
        },
      },
    },
    interaction: {
      intersect: false,
      mode: 'point' as const,
    },
  };

  if (loading) {
    return (
      <div className="card">
        <div className="loading">Loading anomaly timeline...</div>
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

  return (
    <div className="card">
      <div className="card-header">
        <h2 className="card-title">Anomaly Timeline</h2>
        <div style={{ fontSize: '0.875rem', color: '#666' }}>
          {anomalies.length} anomalies in the last 24 hours
        </div>
      </div>
      <div style={{ height: '400px' }}>
        <Line data={chartData} options={options} />
      </div>
    </div>
  );
};

export default AnomalyTimelineChart;