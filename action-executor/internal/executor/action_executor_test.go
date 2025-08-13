package executor

import (
	"testing"
	"time"

	"action-executor/internal/rabbitmq"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// MockAdminClient is a mock implementation of the RabbitMQ admin client
type MockAdminClient struct {
	mock.Mock
}

func (m *MockAdminClient) GetClusterInfo() (*ClusterInfo, error) {
	args := m.Called()
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*ClusterInfo), args.Error(1)
}

func (m *MockAdminClient) GetNodeInfo(nodeName string) (*NodeInfo, error) {
	args := m.Called(nodeName)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*NodeInfo), args.Error(1)
}

func (m *MockAdminClient) GetQueues() ([]QueueInfo, error) {
	args := m.Called()
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]QueueInfo), args.Error(1)
}

func (m *MockAdminClient) RestartNode(nodeName string, drainTimeout time.Duration) error {
	args := m.Called(nodeName, drainTimeout)
	return args.Error(0)
}

func (m *MockAdminClient) RebalanceQueues(sourceNode string, targetNodes []string, queuePattern string) error {
	args := m.Called(sourceNode, targetNodes, queuePattern)
	return args.Error(0)
}

func (m *MockAdminClient) HealPartition(timeout time.Duration) error {
	args := m.Called(timeout)
	return args.Error(0)
}

func (m *MockAdminClient) ScaleResources(nodeName string, resourceType string, newLimit int64) error {
	args := m.Called(nodeName, resourceType, newLimit)
	return args.Error(0)
}

func TestActionExecutor_ExecuteNodeRestart(t *testing.T) {
	logger := logrus.New()
	logger.SetLevel(logrus.WarnLevel)

	tests := []struct {
		name     string
		request  *ActionRequest
		setup    func(*MockAdminClient)
		validate func(t *testing.T, result *ActionResult)
	}{
		{
			name: "successful node restart",
			request: &ActionRequest{
				ID:          "test_restart_1",
				Type:        ActionNodeRestart,
				TargetNodes: []string{"rabbit@node1"},
				Parameters: map[string]interface{}{
					"drain_timeout": "30s",
				},
				Timeout: 5 * time.Minute,
				DryRun:  false,
			},
			setup: func(mockClient *MockAdminClient) {
				// Mock cluster info for pre-validation
				mockClient.On("GetClusterInfo").Return(&ClusterInfo{
					Name:         "test-cluster",
					RunningNodes: []string{"rabbit@node1", "rabbit@node2"},
					Partitions:   []string{},
					AlarmNodes:   []string{},
				}, nil)

				// Mock node info for pre-validation
				mockClient.On("GetNodeInfo", "rabbit@node1").Return(&NodeInfo{
					Name:    "rabbit@node1",
					Running: true,
				}, nil).Times(3) // pre-validation, rollback info, post-restart check

				// Mock restart operation
				mockClient.On("RestartNode", "rabbit@node1", 30*time.Second).Return(nil)

				// Mock post-validation cluster info
				mockClient.On("GetClusterInfo").Return(&ClusterInfo{
					Name:         "test-cluster",
					RunningNodes: []string{"rabbit@node1", "rabbit@node2"},
					Partitions:   []string{},
					AlarmNodes:   []string{},
				}, nil)
			},
			validate: func(t *testing.T, result *ActionResult) {
				assert.Equal(t, StatusCompleted, result.Status)
				assert.True(t, result.Success)
				assert.Contains(t, result.Details, "node_rabbit@node1_restart")
				assert.Equal(t, "completed", result.Details["node_rabbit@node1_restart"])
				assert.NotNil(t, result.RollbackInfo)
				assert.True(t, result.RollbackInfo.Required)
				assert.Greater(t, len(result.ValidationSteps), 0)
			},
		},
		{
			name: "dry run node restart",
			request: &ActionRequest{
				ID:          "test_restart_dry",
				Type:        ActionNodeRestart,
				TargetNodes: []string{"rabbit@node1"},
				Parameters:  map[string]interface{}{},
				Timeout:     5 * time.Minute,
				DryRun:      true,
			},
			setup: func(mockClient *MockAdminClient) {
				// Mock cluster info for pre-validation
				mockClient.On("GetClusterInfo").Return(&ClusterInfo{
					Name:         "test-cluster",
					RunningNodes: []string{"rabbit@node1"},
					Partitions:   []string{},
					AlarmNodes:   []string{},
				}, nil)

				// Mock node info for pre-validation
				mockClient.On("GetNodeInfo", "rabbit@node1").Return(&NodeInfo{
					Name:    "rabbit@node1",
					Running: true,
				}, nil).Times(2) // pre-validation and rollback info

				// Mock post-validation cluster info
				mockClient.On("GetClusterInfo").Return(&ClusterInfo{
					Name:         "test-cluster",
					RunningNodes: []string{"rabbit@node1"},
					Partitions:   []string{},
					AlarmNodes:   []string{},
				}, nil)
			},
			validate: func(t *testing.T, result *ActionResult) {
				assert.Equal(t, StatusCompleted, result.Status)
				assert.True(t, result.Success)
				assert.Contains(t, result.Details, "node_rabbit@node1_restart")
				assert.Equal(t, "dry_run_simulated", result.Details["node_rabbit@node1_restart"])
			},
		},
		{
			name: "node restart with no target nodes",
			request: &ActionRequest{
				ID:          "test_restart_no_nodes",
				Type:        ActionNodeRestart,
				TargetNodes: []string{},
				Parameters:  map[string]interface{}{},
				Timeout:     5 * time.Minute,
				DryRun:      false,
			},
			setup: func(mockClient *MockAdminClient) {
				// Mock cluster info for pre-validation
				mockClient.On("GetClusterInfo").Return(&ClusterInfo{
					Name:         "test-cluster",
					RunningNodes: []string{"rabbit@node1"},
					Partitions:   []string{},
					AlarmNodes:   []string{},
				}, nil)
			},
			validate: func(t *testing.T, result *ActionResult) {
				assert.Equal(t, StatusFailed, result.Status)
				assert.False(t, result.Success)
				assert.Contains(t, result.Message, "no target nodes specified")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockClient := new(MockAdminClient)
			tt.setup(mockClient)

			executor := NewActionExecutor(mockClient, logger)
			result := executor.ExecuteAction(tt.request)

			tt.validate(t, result)
			mockClient.AssertExpectations(t)
		})
	}
}

func TestActionExecutor_ExecuteQueueRebalance(t *testing.T) {
	logger := logrus.New()
	logger.SetLevel(logrus.WarnLevel)

	tests := []struct {
		name     string
		request  *ActionRequest
		setup    func(*MockAdminClient)
		validate func(t *testing.T, result *ActionResult)
	}{
		{
			name: "successful queue rebalance",
			request: &ActionRequest{
				ID:          "test_rebalance_1",
				Type:        ActionQueueRebalance,
				TargetNodes: []string{"rabbit@node2", "rabbit@node3"},
				Parameters: map[string]interface{}{
					"source_node":    "rabbit@node1",
					"queue_pattern":  "*",
				},
				Timeout: 5 * time.Minute,
				DryRun:  false,
			},
			setup: func(mockClient *MockAdminClient) {
				// Mock cluster info for pre-validation
				mockClient.On("GetClusterInfo").Return(&ClusterInfo{
					Name:         "test-cluster",
					RunningNodes: []string{"rabbit@node1", "rabbit@node2", "rabbit@node3"},
					Partitions:   []string{},
					AlarmNodes:   []string{},
				}, nil)

				// Mock node info for pre-validation
				mockClient.On("GetNodeInfo", "rabbit@node2").Return(&NodeInfo{
					Name:    "rabbit@node2",
					Running: true,
				}, nil)
				mockClient.On("GetNodeInfo", "rabbit@node3").Return(&NodeInfo{
					Name:    "rabbit@node3",
					Running: true,
				}, nil)

				// Mock getting queues for rollback info
				mockClient.On("GetQueues").Return([]QueueInfo{
					{Name: "queue1", Node: "rabbit@node1"},
					{Name: "queue2", Node: "rabbit@node1"},
				}, nil)

				// Mock rebalance operation
				mockClient.On("RebalanceQueues", "rabbit@node1", []string{"rabbit@node2", "rabbit@node3"}, "*").Return(nil)

				// Mock post-validation cluster info
				mockClient.On("GetClusterInfo").Return(&ClusterInfo{
					Name:         "test-cluster",
					RunningNodes: []string{"rabbit@node1", "rabbit@node2", "rabbit@node3"},
					Partitions:   []string{},
					AlarmNodes:   []string{},
				}, nil)
			},
			validate: func(t *testing.T, result *ActionResult) {
				assert.Equal(t, StatusCompleted, result.Status)
				assert.True(t, result.Success)
				assert.Equal(t, "completed", result.Details["queue_rebalance"])
				assert.Equal(t, "rabbit@node1", result.Details["source_node"])
				assert.NotNil(t, result.RollbackInfo)
				assert.True(t, result.RollbackInfo.Required)
				assert.True(t, result.RollbackInfo.AutoRollback)
			},
		},
		{
			name: "queue rebalance missing source node",
			request: &ActionRequest{
				ID:          "test_rebalance_no_source",
				Type:        ActionQueueRebalance,
				TargetNodes: []string{"rabbit@node2"},
				Parameters:  map[string]interface{}{},
				Timeout:     5 * time.Minute,
				DryRun:      false,
			},
			setup: func(mockClient *MockAdminClient) {
				// Mock cluster info for pre-validation
				mockClient.On("GetClusterInfo").Return(&ClusterInfo{
					Name:         "test-cluster",
					RunningNodes: []string{"rabbit@node1", "rabbit@node2"},
					Partitions:   []string{},
					AlarmNodes:   []string{},
				}, nil)

				// Mock node info for pre-validation
				mockClient.On("GetNodeInfo", "rabbit@node2").Return(&NodeInfo{
					Name:    "rabbit@node2",
					Running: true,
				}, nil)
			},
			validate: func(t *testing.T, result *ActionResult) {
				assert.Equal(t, StatusFailed, result.Status)
				assert.False(t, result.Success)
				assert.Contains(t, result.Message, "source_node parameter is required")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockClient := new(MockAdminClient)
			tt.setup(mockClient)

			executor := NewActionExecutor(mockClient, logger)
			result := executor.ExecuteAction(tt.request)

			tt.validate(t, result)
			mockClient.AssertExpectations(t)
		})
	}
}

func TestActionExecutor_ExecutePartitionHeal(t *testing.T) {
	logger := logrus.New()
	logger.SetLevel(logrus.WarnLevel)

	tests := []struct {
		name     string
		request  *ActionRequest
		setup    func(*MockAdminClient)
		validate func(t *testing.T, result *ActionResult)
	}{
		{
			name: "successful partition heal",
			request: &ActionRequest{
				ID:          "test_heal_1",
				Type:        ActionPartitionHeal,
				TargetNodes: []string{},
				Parameters: map[string]interface{}{
					"heal_timeout": "60s",
				},
				Timeout: 5 * time.Minute,
				DryRun:  false,
			},
			setup: func(mockClient *MockAdminClient) {
				// Mock cluster info for pre-validation
				mockClient.On("GetClusterInfo").Return(&ClusterInfo{
					Name:         "test-cluster",
					RunningNodes: []string{"rabbit@node1", "rabbit@node2"},
					Partitions:   []string{"rabbit@node3"},
					AlarmNodes:   []string{},
				}, nil).Times(2) // pre-validation and execution

				// Mock heal operation
				mockClient.On("HealPartition", 60*time.Second).Return(nil)

				// Mock post-validation cluster info
				mockClient.On("GetClusterInfo").Return(&ClusterInfo{
					Name:         "test-cluster",
					RunningNodes: []string{"rabbit@node1", "rabbit@node2", "rabbit@node3"},
					Partitions:   []string{},
					AlarmNodes:   []string{},
				}, nil)
			},
			validate: func(t *testing.T, result *ActionResult) {
				assert.Equal(t, StatusCompleted, result.Status)
				assert.True(t, result.Success)
				assert.Equal(t, "completed", result.Details["partition_heal"])
				assert.NotNil(t, result.RollbackInfo)
				assert.False(t, result.RollbackInfo.Required)
			},
		},
		{
			name: "no partitions to heal",
			request: &ActionRequest{
				ID:          "test_heal_no_partitions",
				Type:        ActionPartitionHeal,
				TargetNodes: []string{},
				Parameters:  map[string]interface{}{},
				Timeout:     5 * time.Minute,
				DryRun:      false,
			},
			setup: func(mockClient *MockAdminClient) {
				// Mock cluster info for pre-validation
				mockClient.On("GetClusterInfo").Return(&ClusterInfo{
					Name:         "test-cluster",
					RunningNodes: []string{"rabbit@node1", "rabbit@node2"},
					Partitions:   []string{},
					AlarmNodes:   []string{},
				}, nil).Times(2) // pre-validation and execution

				// Mock post-validation cluster info
				mockClient.On("GetClusterInfo").Return(&ClusterInfo{
					Name:         "test-cluster",
					RunningNodes: []string{"rabbit@node1", "rabbit@node2"},
					Partitions:   []string{},
					AlarmNodes:   []string{},
				}, nil)
			},
			validate: func(t *testing.T, result *ActionResult) {
				assert.Equal(t, StatusCompleted, result.Status)
				assert.True(t, result.Success)
				assert.Equal(t, "no_partitions_found", result.Details["partition_heal"])
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockClient := new(MockAdminClient)
			tt.setup(mockClient)

			executor := NewActionExecutor(mockClient, logger)
			result := executor.ExecuteAction(tt.request)

			tt.validate(t, result)
			mockClient.AssertExpectations(t)
		})
	}
}

func TestActionExecutor_ExecuteResourceScale(t *testing.T) {
	logger := logrus.New()
	logger.SetLevel(logrus.WarnLevel)

	tests := []struct {
		name     string
		request  *ActionRequest
		setup    func(*MockAdminClient)
		validate func(t *testing.T, result *ActionResult)
	}{
		{
			name: "successful resource scaling",
			request: &ActionRequest{
				ID:          "test_scale_1",
				Type:        ActionResourceScale,
				TargetNodes: []string{"rabbit@node1"},
				Parameters: map[string]interface{}{
					"resource_type": "memory_limit",
					"new_limit":     float64(2048),
				},
				Timeout: 5 * time.Minute,
				DryRun:  false,
			},
			setup: func(mockClient *MockAdminClient) {
				// Mock cluster info for pre-validation
				mockClient.On("GetClusterInfo").Return(&ClusterInfo{
					Name:         "test-cluster",
					RunningNodes: []string{"rabbit@node1"},
					Partitions:   []string{},
					AlarmNodes:   []string{},
				}, nil)

				// Mock node info for pre-validation and rollback
				mockClient.On("GetNodeInfo", "rabbit@node1").Return(&NodeInfo{
					Name:        "rabbit@node1",
					Running:     true,
					MemoryLimit: 1024,
				}, nil).Times(2)

				// Mock scale operation
				mockClient.On("ScaleResources", "rabbit@node1", "memory_limit", int64(2048)).Return(nil)

				// Mock post-validation cluster info
				mockClient.On("GetClusterInfo").Return(&ClusterInfo{
					Name:         "test-cluster",
					RunningNodes: []string{"rabbit@node1"},
					Partitions:   []string{},
					AlarmNodes:   []string{},
				}, nil)
			},
			validate: func(t *testing.T, result *ActionResult) {
				assert.Equal(t, StatusCompleted, result.Status)
				assert.True(t, result.Success)
				assert.Contains(t, result.Details, "node_rabbit@node1_scale")
				assert.Equal(t, "completed", result.Details["node_rabbit@node1_scale"])
				assert.NotNil(t, result.RollbackInfo)
				assert.True(t, result.RollbackInfo.Required)
				assert.True(t, result.RollbackInfo.AutoRollback)
			},
		},
		{
			name: "resource scaling missing parameters",
			request: &ActionRequest{
				ID:          "test_scale_missing_params",
				Type:        ActionResourceScale,
				TargetNodes: []string{"rabbit@node1"},
				Parameters:  map[string]interface{}{},
				Timeout:     5 * time.Minute,
				DryRun:      false,
			},
			setup: func(mockClient *MockAdminClient) {
				// Mock cluster info for pre-validation
				mockClient.On("GetClusterInfo").Return(&ClusterInfo{
					Name:         "test-cluster",
					RunningNodes: []string{"rabbit@node1"},
					Partitions:   []string{},
					AlarmNodes:   []string{},
				}, nil)

				// Mock node info for pre-validation
				mockClient.On("GetNodeInfo", "rabbit@node1").Return(&NodeInfo{
					Name:    "rabbit@node1",
					Running: true,
				}, nil)
			},
			validate: func(t *testing.T, result *ActionResult) {
				assert.Equal(t, StatusFailed, result.Status)
				assert.False(t, result.Success)
				assert.Contains(t, result.Message, "resource_type parameter is required")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockClient := new(MockAdminClient)
			tt.setup(mockClient)

			executor := NewActionExecutor(mockClient, logger)
			result := executor.ExecuteAction(tt.request)

			tt.validate(t, result)
			mockClient.AssertExpectations(t)
		})
	}
}

func TestActionExecutor_ValidatePreConditions(t *testing.T) {
	logger := logrus.New()
	logger.SetLevel(logrus.WarnLevel)

	tests := []struct {
		name     string
		request  *ActionRequest
		setup    func(*MockAdminClient)
		wantErr  bool
		validate func(t *testing.T, result *ActionResult, err error)
	}{
		{
			name: "successful pre-condition validation",
			request: &ActionRequest{
				ID:          "test_validation",
				TargetNodes: []string{"rabbit@node1"},
			},
			setup: func(mockClient *MockAdminClient) {
				mockClient.On("GetClusterInfo").Return(&ClusterInfo{
					Name:         "test-cluster",
					RunningNodes: []string{"rabbit@node1"},
				}, nil)
				mockClient.On("GetNodeInfo", "rabbit@node1").Return(&NodeInfo{
					Name:    "rabbit@node1",
					Running: true,
				}, nil)
			},
			wantErr: false,
			validate: func(t *testing.T, result *ActionResult, err error) {
				assert.NoError(t, err)
				assert.Len(t, result.ValidationSteps, 2) // cluster + node validation
				assert.Equal(t, "passed", result.ValidationSteps[0].Status)
				assert.Equal(t, "passed", result.ValidationSteps[1].Status)
			},
		},
		{
			name: "node not running validation failure",
			request: &ActionRequest{
				ID:          "test_validation_fail",
				TargetNodes: []string{"rabbit@node1"},
			},
			setup: func(mockClient *MockAdminClient) {
				mockClient.On("GetClusterInfo").Return(&ClusterInfo{
					Name:         "test-cluster",
					RunningNodes: []string{"rabbit@node1"},
				}, nil)
				mockClient.On("GetNodeInfo", "rabbit@node1").Return(&NodeInfo{
					Name:    "rabbit@node1",
					Running: false,
				}, nil)
			},
			wantErr: true,
			validate: func(t *testing.T, result *ActionResult, err error) {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), "is not running")
				assert.Len(t, result.ValidationSteps, 2)
				assert.Equal(t, "passed", result.ValidationSteps[0].Status)
				assert.Equal(t, "failed", result.ValidationSteps[1].Status)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockClient := new(MockAdminClient)
			tt.setup(mockClient)

			executor := NewActionExecutor(mockClient, logger)
			result := &ActionResult{ValidationSteps: []ValidationStep{}}
			
			err := executor.validatePreConditions(tt.request, result)
			
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
			
			tt.validate(t, result, err)
			mockClient.AssertExpectations(t)
		})
	}
}

func TestActionExecutor_UnsupportedActionType(t *testing.T) {
	logger := logrus.New()
	logger.SetLevel(logrus.WarnLevel)
	
	mockClient := new(MockAdminClient)
	mockClient.On("GetClusterInfo").Return(&ClusterInfo{
		Name:         "test-cluster",
		RunningNodes: []string{"rabbit@node1"},
	}, nil)

	executor := NewActionExecutor(mockClient, logger)
	
	request := &ActionRequest{
		ID:          "test_unsupported",
		Type:        ActionType("unsupported_action"),
		TargetNodes: []string{},
		Parameters:  map[string]interface{}{},
		Timeout:     5 * time.Minute,
		DryRun:      false,
	}

	result := executor.ExecuteAction(request)

	assert.Equal(t, StatusFailed, result.Status)
	assert.False(t, result.Success)
	assert.Contains(t, result.Message, "unsupported action type")
	mockClient.AssertExpectations(t)
}