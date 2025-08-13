# RabbitMQ Anomaly Detection Web Dashboard

A React-based web dashboard for monitoring and managing the RabbitMQ Anomaly Detection and Self-Healing System.

## Features

- **Real-time Dashboard**: Overview of cluster health, anomalies, and system metrics
- **Cluster Health Monitoring**: Live status of RabbitMQ nodes and resource usage
- **Anomaly Timeline**: Visual representation of detected anomalies over time
- **Metrics Visualization**: Detailed metrics data with filtering and pagination
- **Action Management**: View action history and manually trigger remediation actions
- **Role-based Access Control**: Different permissions for admin, operator, and viewer roles
- **Responsive Design**: Works on desktop and mobile devices

## Technology Stack

- **React 18** with TypeScript
- **React Router** for navigation
- **Chart.js** with React Chart.js 2 for data visualization
- **Axios** for API communication
- **CSS3** with custom styling
- **Nginx** for production serving

## Getting Started

### Prerequisites

- Node.js 16 or higher
- npm or yarn package manager

### Installation

1. Clone the repository and navigate to the web-dashboard directory:
```bash
cd web-dashboard
```

2. Install dependencies:
```bash
npm install
```

3. Start the development server:
```bash
npm start
```

The application will open in your browser at `http://localhost:3000`.

### Environment Variables

Create a `.env` file in the root directory for custom configuration:

```env
REACT_APP_API_URL=http://localhost:8084
```

## Available Scripts

- `npm start` - Start development server
- `npm test` - Run unit tests
- `npm run build` - Build for production
- `npm run test:watch` - Run tests in watch mode

## Project Structure

```
src/
├── components/          # Reusable UI components
│   ├── ClusterHealthCard.tsx
│   ├── AnomalyTimelineChart.tsx
│   ├── Navbar.tsx
│   ├── ProtectedRoute.tsx
│   └── __tests__/       # Component tests
├── contexts/            # React contexts
│   └── AuthContext.tsx  # Authentication context
├── pages/               # Page components
│   ├── Dashboard.tsx    # Main dashboard
│   ├── Login.tsx        # Login page
│   ├── Metrics.tsx      # Metrics page
│   ├── Anomalies.tsx    # Anomalies page
│   ├── Actions.tsx      # Actions page
│   └── __tests__/       # Page tests
├── services/            # API services
│   ├── apiService.ts    # Main API service
│   └── __tests__/       # Service tests
├── App.tsx              # Main app component
├── index.tsx            # Entry point
└── index.css            # Global styles
```

## Authentication

The dashboard supports role-based authentication with three user types:

### Demo Accounts

- **Admin** (admin/admin123): Full access to all features
- **Operator** (operator/operator123): Can view data and trigger actions
- **Viewer** (viewer/viewer123): Read-only access

### Permissions

- **Admin**: All permissions
- **Operator**: View all data, trigger actions
- **Viewer**: View-only access to dashboards and data

## API Integration

The dashboard communicates with the API Gateway service running on port 8084. Key endpoints:

- `GET /api/v1/cluster/health` - Cluster health status
- `GET /api/v1/metrics` - Time-series metrics data
- `GET /api/v1/anomalies` - Detected anomalies
- `GET /api/v1/actions` - Action history
- `POST /api/v1/actions/trigger` - Trigger manual actions

## Features Overview

### Dashboard Page
- Cluster health overview with node status
- Resource usage indicators (memory, disk)
- Anomaly and action statistics
- Real-time anomaly timeline chart

### Metrics Page
- Filterable metrics data table
- Support for different metric types (queue depth, message rate, etc.)
- Pagination and search functionality
- Time-based filtering

### Anomalies Page
- List of detected anomalies with severity indicators
- Detailed anomaly information modal
- Filtering by severity, type, and node
- Confidence scores and deviation metrics

### Actions Page
- Action history with execution details
- Manual action triggering (for authorized users)
- Success/failure indicators
- Performance improvement metrics

## Testing

The project includes comprehensive unit tests using Jest and React Testing Library:

```bash
# Run all tests
npm test

# Run tests in watch mode
npm run test:watch

# Run tests with coverage
npm test -- --coverage
```

### Test Coverage

- Component rendering and interaction
- Authentication flow
- API service methods
- Error handling
- User permissions

## Building for Production

1. Build the application:
```bash
npm run build
```

2. The build artifacts will be in the `build/` directory.

3. For Docker deployment:
```bash
docker build -t rabbitmq-dashboard .
docker run -p 3000:80 rabbitmq-dashboard
```

## Docker Deployment

The dashboard includes a multi-stage Dockerfile for production deployment:

```dockerfile
# Build stage with Node.js
FROM node:18-alpine AS builder
# ... build steps

# Production stage with Nginx
FROM nginx:alpine
# ... serve static files
```

### Docker Compose

The dashboard is included in the main docker-compose.yml:

```yaml
web-dashboard:
  build:
    context: ./web-dashboard
  ports:
    - "3000:80"
  depends_on:
    - api-gateway
```

## Configuration

### Nginx Configuration

The production build uses Nginx with:
- Client-side routing support
- API proxy to the backend
- Static asset caching
- Security headers
- Gzip compression

### Proxy Configuration

API requests are proxied to the API Gateway service:
- Development: `http://localhost:8084`
- Production: `http://api-gateway:8080`

## Performance Considerations

- **Code Splitting**: React lazy loading for route-based splitting
- **Memoization**: React.memo for expensive components
- **Efficient Re-renders**: Proper dependency arrays in useEffect
- **Asset Optimization**: Nginx compression and caching
- **Bundle Size**: Tree shaking and production optimizations

## Browser Support

- Chrome 90+
- Firefox 88+
- Safari 14+
- Edge 90+

## Troubleshooting

### Common Issues

1. **API Connection Errors**
   - Verify API Gateway is running on port 8084
   - Check CORS configuration
   - Ensure proper authentication tokens

2. **Build Failures**
   - Clear node_modules and reinstall dependencies
   - Check Node.js version compatibility
   - Verify TypeScript configuration

3. **Authentication Issues**
   - Clear browser localStorage
   - Check JWT token expiration
   - Verify user credentials

### Development Tips

- Use React Developer Tools for debugging
- Check browser console for errors
- Use network tab to monitor API calls
- Enable React strict mode for development

## Contributing

1. Follow the existing code style and patterns
2. Add tests for new features
3. Update documentation as needed
4. Use TypeScript for type safety
5. Follow React best practices

## Security Considerations

- JWT tokens stored in localStorage
- HTTPS recommended for production
- CSP headers configured in Nginx
- Input validation on all forms
- Role-based access control enforced