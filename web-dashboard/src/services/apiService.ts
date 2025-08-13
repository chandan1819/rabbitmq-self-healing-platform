import axios, { AxiosInstance, AxiosResponse } from 'axios';

interface APIResponse<T = any> {
  success: boolean;
  data?: T;
  error?: string;
  message?: string;
}

interface PaginatedResponse<T = any> extends APIResponse<T> {
  pagination: {
    page: number;
    page_size: number;
    total: number;
    total_pages: number;
  };
}

class ApiService {
  private api: AxiosInstance;

  constructor() {
    this.api = axios.create({
      baseURL: '/api/v1',
      timeout: 10000,
      headers: {
        'Content-Type': 'application/json',
      },
    });

    // Response interceptor to handle errors
    this.api.interceptors.response.use(
      (response: AxiosResponse) => response.data,
      (error) => {
        if (error.response?.status === 401) {
          // Token expired or invalid, redirect to login
          localStorage.removeItem('auth_token');
          window.location.href = '/login';
        }
        return Promise.reject(error);
      }
    );
  }

  setAuthToken(token: string | null) {
    if (token) {
      this.api.defaults.headers.common['Authorization'] = `Bearer ${token}`;
    } else {
      delete this.api.defaults.headers.common['Authorization'];
    }
  }

  async get<T = any>(url: string, params?: any): Promise<APIResponse<T>> {
    return this.api.get(url, { params });
  }

  async post<T = any>(url: string, data?: any): Promise<APIResponse<T>> {
    return this.api.post(url, data);
  }

  async put<T = any>(url: string, data?: any): Promise<APIResponse<T>> {
    return this.api.put(url, data);
  }

  async delete<T = any>(url: string): Promise<APIResponse<T>> {
    return this.api.delete(url);
  }

  // Specific API methods
  async getMetrics(params?: {
    node_id?: string;
    metric_type?: string;
    queue_name?: string;
    start_time?: string;
    end_time?: string;
    page?: number;
    page_size?: number;
  }): Promise<PaginatedResponse> {
    return this.get('/metrics', params);
  }

  async getClusterHealth(): Promise<APIResponse> {
    return this.get('/cluster/health');
  }

  async getAnomalies(params?: {
    severity?: string;
    anomaly_type?: string;
    node_id?: string;
    start_time?: string;
    end_time?: string;
    page?: number;
    page_size?: number;
  }): Promise<PaginatedResponse> {
    return this.get('/anomalies', params);
  }

  async getAnomalyById(id: string): Promise<APIResponse> {
    return this.get(`/anomalies/${id}`);
  }

  async getAnomalyStats(period?: string): Promise<APIResponse> {
    return this.get('/anomalies/stats', { period });
  }

  async getActions(params?: {
    action_type?: string;
    status?: string;
    node_id?: string;
    start_time?: string;
    end_time?: string;
    page?: number;
    page_size?: number;
  }): Promise<PaginatedResponse> {
    return this.get('/actions', params);
  }

  async getActionById(id: string): Promise<APIResponse> {
    return this.get(`/actions/${id}`);
  }

  async getActionStats(period?: string): Promise<APIResponse> {
    return this.get('/actions/stats', { period });
  }

  async triggerAction(actionData: {
    action_type: string;
    trigger_anomaly_id?: string;
    target_components: string[];
    parameters?: Record<string, any>;
    reason?: string;
  }): Promise<APIResponse> {
    return this.post('/actions/trigger', actionData);
  }
}

export const apiService = new ApiService();
export type { APIResponse, PaginatedResponse };