package ingestion

import (
	"context"
	"testing"
	"time"

	"github.com/rabbitmq-anomaly-detection/common/models"
	"github.com/rabbitmq-anomaly-detection/data-storage/internal/influxdb"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// MockInfluxClient is a mock implementation of the InfluxDB client
type MockInfluxClient struct {
	mock.Mock
}

func (m *MockInfluxClient) WriteMetrics(ctx context.Context, metrics []models.Metric) error {
	args := m.Called(ctx, metrics)
	return args.Error(0)
}

func (m *MockInfluxClient) QueryMetrics(ctx context.Context, query string) ([]models.Metric, error) {
	args := m.Called(ctx, query)
	return args.Get(0).([]models.Metric), args.Error(1)
}

func (m *MockInfluxClient) Close() {
	m.Called()
}

func TestNewService(t *testing.T) {
	mockClient := &influxdb.Client{}
	
	tests := []struct {
		name   string
		config Config
		want   Config
	}{
		{
			name: "default config values",
			config: Config{},
			want: Config{
				BatchSize:     100,
				FlushInterval: 10 * time.Second,
				MaxRetries:    3,
				RetryDelay:    time.Second,
			},
		},
		{
			name: "custom config values",
			config: Config{
				BatchSize:     50,
				FlushInterval: 5 * time.Second,
				MaxRetries:    5,
				RetryDelay:    2 * time.Second,
			},
			want: Config{
				BatchSize:     50,
				FlushInterval: 5 * time.Second,
				MaxRetries:    5,
				RetryDelay:    2 * time.Second,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := NewService(mockClient, tt.config)
			
			assert.NotNil(t, service)
			assert.Equal(t, tt.want.BatchSize, service.config.BatchSize)
			assert.Equal(t, tt.want.FlushInterval, service.config.FlushInterval)
			assert.Equal(t, tt.want.MaxRetries, service.config.MaxRetries)
			assert.Equal(t, tt.want.RetryDelay, service.config.RetryDelay)
		})
	}
}

func TestService_ValidateMetric(t *testing.T) {
	service := &Service{}
	
	tests := []struct {
		name    string
		metric  models.Metric
		wantErr bool
	}{
		{
			name: "valid metric",
			metric: models.Metric{
				Name:      "queue_depth",
				NodeID:    "rabbit@node1",
				Timestamp: time.Now(),
			},
			wantErr: false,
		},
		{
			name: "missing name",
			metric: models.Metric{
				NodeID:    "rabbit@node1",
				Timestamp: time.Now(),
			},
			wantErr: true,
		},
		{
			name: "missing node ID",
			metric: models.Metric{
				Name:      "queue_depth",
				Timestamp: time.Now(),
			},
			wantErr: true,
		},
		{
			name: "missing timestamp",
			metric: models.Metric{
				Name:   "queue_depth",
				NodeID: "rabbit@node1",
			},
			wantErr: true,
		},
		{
			name: "timestamp too old",
			metric: models.Metric{
				Name:      "queue_depth",
				NodeID:    "rabbit@node1",
				Timestamp: time.Now().Add(-25 * time.Hour),
			},
			wantErr: true,
		},
		{
			name: "timestamp in future",
			metric: models.Metric{
				Name:      "queue_depth",
				NodeID:    "rabbit@node1",
				Timestamp: time.Now().Add(2 * time.Hour),
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := service.validateMetric(tt.metric)
			
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestService_IngestMetric(t *testing.T) {
	mockClient := &influxdb.Client{}
	service := NewService(mockClient, Config{BatchSize: 2})
	
	metric := models.Metric{
		Name:      "queue_depth",
		NodeID:    "rabbit@node1",
		Timestamp: time.Now(),
		Value:     100,
	}
	
	err := service.IngestMetric(metric)
	assert.NoError(t, err)
	assert.Equal(t, 1, service.GetBufferSize())
}

func TestService_IngestMetrics(t *testing.T) {
	mockClient := &influxdb.Client{}
	service := NewService(mockClient, Config{BatchSize: 2})
	
	metrics := []models.Metric{
		{
			Name:      "queue_depth",
			NodeID:    "rabbit@node1",
			Timestamp: time.Now(),
			Value:     100,
		},
		{
			Name:      "memory_usage",
			NodeID:    "rabbit@node1",
			Timestamp: time.Now(),
			Value:     75.5,
		},
	}
	
	err := service.IngestMetrics(metrics)
	assert.NoError(t, err)
	assert.Equal(t, 2, service.GetBufferSize())
}

func TestService_IngestMetrics_InvalidMetric(t *testing.T) {
	mockClient := &influxdb.Client{}
	service := NewService(mockClient, Config{BatchSize: 10})
	
	metrics := []models.Metric{
		{
			Name:      "queue_depth",
			NodeID:    "rabbit@node1",
			Timestamp: time.Now(),
			Value:     100,
		},
		{
			// Invalid metric - missing name
			NodeID:    "rabbit@node1",
			Timestamp: time.Now(),
			Value:     75.5,
		},
	}
	
	err := service.IngestMetrics(metrics)
	assert.NoError(t, err) // Should not error, just skip invalid metrics
	assert.Equal(t, 1, service.GetBufferSize()) // Only valid metric should be buffered
}

func TestService_StartStop(t *testing.T) {
	mockClient := &influxdb.Client{}
	service := NewService(mockClient, Config{
		BatchSize:     10,
		FlushInterval: 100 * time.Millisecond,
	})
	
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	
	err := service.Start(ctx)
	require.NoError(t, err)
	
	// Give some time for the worker to start
	time.Sleep(50 * time.Millisecond)
	
	err = service.Stop()
	assert.NoError(t, err)
}

func TestService_GetBufferSize(t *testing.T) {
	mockClient := &influxdb.Client{}
	service := NewService(mockClient, Config{BatchSize: 10})
	
	assert.Equal(t, 0, service.GetBufferSize())
	
	metric := models.Metric{
		Name:      "queue_depth",
		NodeID:    "rabbit@node1",
		Timestamp: time.Now(),
		Value:     100,
	}
	
	err := service.IngestMetric(metric)
	require.NoError(t, err)
	
	assert.Equal(t, 1, service.GetBufferSize())
}