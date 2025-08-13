import React from 'react';
import { render, screen, fireEvent, waitFor } from '@testing-library/react';
import { BrowserRouter } from 'react-router-dom';
import Login from '../Login';

// Mock the AuthContext
const mockLogin = jest.fn();
const mockAuthContext = {
  user: null,
  token: null,
  login: mockLogin,
  logout: jest.fn(),
  isLoading: false,
};

jest.mock('../../contexts/AuthContext', () => ({
  useAuth: () => mockAuthContext,
}));

const renderLogin = () => {
  return render(
    <BrowserRouter>
      <Login />
    </BrowserRouter>
  );
};

describe('Login', () => {
  beforeEach(() => {
    mockLogin.mockClear();
    mockAuthContext.user = null;
  });

  test('renders login form', () => {
    renderLogin();
    
    expect(screen.getByText('RabbitMQ Anomaly Detection')).toBeInTheDocument();
    expect(screen.getByText('Sign in to access the dashboard')).toBeInTheDocument();
    expect(screen.getByLabelText('Username')).toBeInTheDocument();
    expect(screen.getByLabelText('Password')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Sign In' })).toBeInTheDocument();
  });

  test('shows demo accounts information', () => {
    renderLogin();
    
    expect(screen.getByText('Demo Accounts:')).toBeInTheDocument();
    expect(screen.getByText(/Admin: admin \/ admin123/)).toBeInTheDocument();
    expect(screen.getByText(/Operator: operator \/ operator123/)).toBeInTheDocument();
    expect(screen.getByText(/Viewer: viewer \/ viewer123/)).toBeInTheDocument();
  });

  test('calls login function when form is submitted', async () => {
    mockLogin.mockResolvedValue(undefined);
    renderLogin();
    
    const usernameInput = screen.getByLabelText('Username');
    const passwordInput = screen.getByLabelText('Password');
    const submitButton = screen.getByRole('button', { name: 'Sign In' });
    
    fireEvent.change(usernameInput, { target: { value: 'admin' } });
    fireEvent.change(passwordInput, { target: { value: 'admin123' } });
    fireEvent.click(submitButton);
    
    await waitFor(() => {
      expect(mockLogin).toHaveBeenCalledWith('admin', 'admin123');
    });
  });

  test('shows error message when login fails', async () => {
    const errorMessage = 'Invalid credentials';
    mockLogin.mockRejectedValue(new Error(errorMessage));
    renderLogin();
    
    const usernameInput = screen.getByLabelText('Username');
    const passwordInput = screen.getByLabelText('Password');
    const submitButton = screen.getByRole('button', { name: 'Sign In' });
    
    fireEvent.change(usernameInput, { target: { value: 'admin' } });
    fireEvent.change(passwordInput, { target: { value: 'wrongpassword' } });
    fireEvent.click(submitButton);
    
    await waitFor(() => {
      expect(screen.getByText(errorMessage)).toBeInTheDocument();
    });
  });

  test('disables form during login process', async () => {
    mockLogin.mockImplementation(() => new Promise(resolve => setTimeout(resolve, 100)));
    renderLogin();
    
    const usernameInput = screen.getByLabelText('Username');
    const passwordInput = screen.getByLabelText('Password');
    const submitButton = screen.getByRole('button', { name: 'Sign In' });
    
    fireEvent.change(usernameInput, { target: { value: 'admin' } });
    fireEvent.change(passwordInput, { target: { value: 'admin123' } });
    fireEvent.click(submitButton);
    
    expect(screen.getByRole('button', { name: 'Signing in...' })).toBeInTheDocument();
    expect(usernameInput).toBeDisabled();
    expect(passwordInput).toBeDisabled();
    
    await waitFor(() => {
      expect(screen.getByRole('button', { name: 'Sign In' })).toBeInTheDocument();
    });
  });

  test('redirects when user is already authenticated', () => {
    mockAuthContext.user = {
      id: '1',
      username: 'testuser',
      email: 'test@example.com',
      roles: ['admin'],
    };
    
    renderLogin();
    
    // The component should redirect, so the login form shouldn't be visible
    expect(screen.queryByText('Sign in to access the dashboard')).not.toBeInTheDocument();
  });
});