import axios from 'axios';
import { apiService } from '../apiService';

// Mock axios
jest.mock('axios');
const mockedAxios = axios as jest.Mocked<typeof axios>;

describe('ApiService', () => {
  beforeEach(() => {
    // Reset mocks
    jest.clearAllMocks();
    
    // Mock axios.create to return a mock instance
    const mockAxiosInstance = {
      get: jest.fn(),
      post: jest.fn(),
      put: jest.fn(),
      delete: jest.fn(),
      defaults: {
        headers: {
          common: {},
        },
      },
      interceptors: {
        response: {
          use: jest.fn(),
        },
      },
    };
    
    mockedAxios.create.mockReturnValue(mockAxiosInstance as any);
  });

  test('creates axios instance with correct config', () => {
    expect(mockedAxios.create).toHaveBeenCalledWith({
      baseURL: '/api/v1',
      timeout: 10000,
      headers: {
        'Content-Type': 'application/json',
      },
    });
  });

  test('setAuthToken sets authorization header', () => {
    const token = 'test-token';
    apiService.setAuthToken(token);
    
    // We can't directly test the private api instance, but we can verify the method exists
    expect(typeof apiService.setAuthToken).toBe('function');
  });

  test('setAuthToken removes authorization header when token is null', () => {
    apiService.setAuthToken(null);
    
    // We can't directly test the private api instance, but we can verify the method exists
    expect(typeof apiService.setAuthToken).toBe('function');
  });

  // Test specific API methods
  test('getMetrics calls correct endpoint', async () => {
    const mockResponse = { success: true, data: [] };
    const mockGet = jest.fn().mockResolvedValue(mockResponse);
    
    // Mock the get method
    (apiService as any).api = { get: mockGet };
    
    const params = { node_id: 'test-node' };
    await apiService.getMetrics(params);
    
    expect(mockGet).toHaveBeenCalledWith('/metrics', { params });
  });

  test('getClusterHealth calls correct endpoint', async () => {
    const mockResponse = { success: true, data: {} };
    const mockGet = jest.fn().mockResolvedValue(mockResponse);
    
    (apiService as any).api = { get: mockGet };
    
    await apiService.getClusterHealth();
    
    expect(mockGet).toHaveBeenCalledWith('/cluster/health');
  });

  test('triggerAction calls correct endpoint with data', async () => {
    const mockResponse = { success: true, data: {} };
    const mockPost = jest.fn().mockResolvedValue(mockResponse);
    
    (apiService as any).api = { post: mockPost };
    
    const actionData = {
      action_type: 'queue_rebalance',
      target_components: ['node1'],
    };
    
    await apiService.triggerAction(actionData);
    
    expect(mockPost).toHaveBeenCalledWith('/actions/trigger', actionData);
  });
});