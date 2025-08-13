import React from 'react';
import { render, screen } from '@testing-library/react';
import { BrowserRouter } from 'react-router-dom';
import ProtectedRoute from '../ProtectedRoute';

// Mock the AuthContext
const mockAuthContext = {
  user: null,
  token: null,
  login: jest.fn(),
  logout: jest.fn(),
  isLoading: false,
};

jest.mock('../../contexts/AuthContext', () => ({
  useAuth: () => mockAuthContext,
}));

const TestComponent = () => <div data-testid="protected-content">Protected Content</div>;

const renderProtectedRoute = () => {
  return render(
    <BrowserRouter>
      <ProtectedRoute>
        <TestComponent />
      </ProtectedRoute>
    </BrowserRouter>
  );
};

describe('ProtectedRoute', () => {
  test('shows loading when isLoading is true', () => {
    mockAuthContext.isLoading = true;
    mockAuthContext.user = null;
    
    renderProtectedRoute();
    expect(screen.getByText('Loading...')).toBeInTheDocument();
    expect(screen.queryByTestId('protected-content')).not.toBeInTheDocument();
  });

  test('redirects to login when user is not authenticated', () => {
    mockAuthContext.isLoading = false;
    mockAuthContext.user = null;
    
    renderProtectedRoute();
    // Since we're using Navigate, the component won't render the protected content
    expect(screen.queryByTestId('protected-content')).not.toBeInTheDocument();
  });

  test('renders children when user is authenticated', () => {
    mockAuthContext.isLoading = false;
    mockAuthContext.user = {
      id: '1',
      username: 'testuser',
      email: 'test@example.com',
      roles: ['admin'],
    };
    
    renderProtectedRoute();
    expect(screen.getByTestId('protected-content')).toBeInTheDocument();
  });
});