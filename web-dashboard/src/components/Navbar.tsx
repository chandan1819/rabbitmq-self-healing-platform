import React from 'react';
import { Link, useLocation } from 'react-router-dom';
import { useAuth } from '../contexts/AuthContext';

const Navbar: React.FC = () => {
  const { user, logout } = useAuth();
  const location = useLocation();

  const isActive = (path: string) => {
    return location.pathname === path ? 'active' : '';
  };

  return (
    <nav className="navbar">
      <div className="navbar-content">
        <div className="navbar-brand">
          RabbitMQ Anomaly Detection
        </div>
        <ul className="navbar-nav">
          <li>
            <Link to="/" className={isActive('/')}>
              Dashboard
            </Link>
          </li>
          <li>
            <Link to="/metrics" className={isActive('/metrics')}>
              Metrics
            </Link>
          </li>
          <li>
            <Link to="/anomalies" className={isActive('/anomalies')}>
              Anomalies
            </Link>
          </li>
          <li>
            <Link to="/actions" className={isActive('/actions')}>
              Actions
            </Link>
          </li>
        </ul>
        <div style={{ display: 'flex', alignItems: 'center', gap: '15px' }}>
          <span>Welcome, {user?.username}</span>
          <button className="btn btn-secondary" onClick={logout}>
            Logout
          </button>
        </div>
      </div>
    </nav>
  );
};

export default Navbar;