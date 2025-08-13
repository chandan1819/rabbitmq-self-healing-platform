import React from 'react';
import { render, screen, fireEvent } from '@testing-library/react';
import { BrowserRouter } from 'react-router-dom';
import Navbar from '../Navbar';

// Mock the AuthContext
const mockLogout = jest.fn();
jest.mock('../../contexts/AuthContext', () => ({
  useAuth: () => ({
    user: {
      id: '1',
      username: 'testuser',
      email: 'test@example.com',
      roles: ['admin'],
    },
    logout: mockLogout,
  }),
}));

const renderNavbar = () => {
  return render(
    <BrowserRouter>
      <Navbar />
    </BrowserRouter>
  );
};

describe('Navbar', () => {
  beforeEach(() => {
    mockLogout.mockClear();
  });

  test('renders navbar with brand name', () => {
    renderNavbar();
    expect(screen.getByText('RabbitMQ Anomaly Detection')).toBeInTheDocument();
  });

  test('renders navigation links', () => {
    renderNavbar();
    expect(screen.getByText('Dashboard')).toBeInTheDocument();
    expect(screen.getByText('Metrics')).toBeInTheDocument();
    expect(screen.getByText('Anomalies')).toBeInTheDocument();
    expect(screen.getByText('Actions')).toBeInTheDocument();
  });

  test('displays user welcome message', () => {
    renderNavbar();
    expect(screen.getByText('Welcome, testuser')).toBeInTheDocument();
  });

  test('calls logout when logout button is clicked', () => {
    renderNavbar();
    const logoutButton = screen.getByText('Logout');
    fireEvent.click(logoutButton);
    expect(mockLogout).toHaveBeenCalledTimes(1);
  });

  test('navigation links have correct href attributes', () => {
    renderNavbar();
    expect(screen.getByText('Dashboard').closest('a')).toHaveAttribute('href', '/');
    expect(screen.getByText('Metrics').closest('a')).toHaveAttribute('href', '/metrics');
    expect(screen.getByText('Anomalies').closest('a')).toHaveAttribute('href', '/anomalies');
    expect(screen.getByText('Actions').closest('a')).toHaveAttribute('href', '/actions');
  });
});