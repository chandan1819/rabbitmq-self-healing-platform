# Contributing to RabbitMQ Self-Healing Platform

Thank you for your interest in contributing to the RabbitMQ Self-Healing Platform! This document provides guidelines and information for contributors.

## 🤝 How to Contribute

### Reporting Issues
- Use GitHub Issues to report bugs or request features
- Search existing issues before creating new ones
- Provide detailed information including:
  - Steps to reproduce
  - Expected vs actual behavior
  - Environment details (OS, Kubernetes version, etc.)
  - Relevant logs or error messages

### Submitting Pull Requests
1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Make your changes
4. Add tests for new functionality
5. Ensure all tests pass
6. Update documentation as needed
7. Commit your changes (`git commit -m 'Add amazing feature'`)
8. Push to the branch (`git push origin feature/amazing-feature`)
9. Open a Pull Request

## 🛠️ Development Setup

### Prerequisites
- Go 1.19+
- Python 3.8+
- Node.js 16+
- Docker
- Kubernetes cluster (local or remote)

### Local Development
```bash
# Clone the repository
git clone https://github.com/chandan1819/rabbitmq-self-healing-platform.git
cd rabbitmq-self-healing-platform

# Set up development environment
make dev-setup

# Run tests
make test

# Build all services
make build
```

### Running Services Locally
```bash
# Start dependencies (Kafka, InfluxDB, etc.)
docker-compose up -d

# Run individual services
cd data-collection && go run main.go
cd ml-services && python main.py
cd web-dashboard && npm start
```

## 📝 Code Style Guidelines

### Go Code
- Follow `gofmt` formatting
- Use `golint` and `go vet`
- Write comprehensive tests
- Include godoc comments for public functions
- Follow Go naming conventions

### Python Code
- Follow PEP 8 style guide
- Use `black` for code formatting
- Use `flake8` for linting
- Write docstrings for all functions and classes
- Include type hints where appropriate

### TypeScript/JavaScript
- Use Prettier for formatting
- Follow ESLint rules
- Write JSDoc comments
- Use TypeScript for type safety
- Follow React best practices

### Documentation
- Use clear, concise language
- Include code examples
- Update relevant documentation with changes
- Follow markdown best practices

## 🧪 Testing Guidelines

### Unit Tests
- Write tests for all new functionality
- Maintain high test coverage (>80%)
- Use appropriate testing frameworks:
  - Go: `testing` package
  - Python: `pytest`
  - TypeScript: `Jest`

### Integration Tests
- Add integration tests for new features
- Test service interactions
- Verify end-to-end workflows

### Performance Tests
- Include performance tests for critical paths
- Benchmark new algorithms or optimizations
- Document performance characteristics

## 📋 Pull Request Guidelines

### Before Submitting
- [ ] All tests pass
- [ ] Code follows style guidelines
- [ ] Documentation is updated
- [ ] Commit messages are clear and descriptive
- [ ] Changes are backwards compatible (or breaking changes are documented)

### PR Description Template
```markdown
## Description
Brief description of changes

## Type of Change
- [ ] Bug fix
- [ ] New feature
- [ ] Breaking change
- [ ] Documentation update

## Testing
- [ ] Unit tests added/updated
- [ ] Integration tests added/updated
- [ ] Manual testing completed

## Checklist
- [ ] Code follows style guidelines
- [ ] Self-review completed
- [ ] Documentation updated
- [ ] Tests pass locally
```

## 🏗️ Architecture Guidelines

### Service Design
- Follow microservices principles
- Implement proper error handling
- Use structured logging
- Include health checks
- Design for scalability

### API Design
- Follow RESTful principles
- Use consistent naming conventions
- Include proper HTTP status codes
- Implement rate limiting
- Document all endpoints

### Database Design
- Use appropriate data models
- Implement proper indexing
- Consider data retention policies
- Plan for migrations

## 🔒 Security Guidelines

### Code Security
- Never commit secrets or credentials
- Use environment variables for configuration
- Implement proper input validation
- Follow OWASP guidelines
- Use secure communication (TLS)

### Dependency Management
- Keep dependencies up to date
- Review security advisories
- Use dependency scanning tools
- Pin dependency versions

## 📖 Documentation Standards

### Code Documentation
- Document all public APIs
- Include usage examples
- Explain complex algorithms
- Document configuration options

### User Documentation
- Write clear installation instructions
- Provide troubleshooting guides
- Include configuration examples
- Create user-friendly guides

## 🚀 Release Process

### Versioning
- Follow Semantic Versioning (SemVer)
- Tag releases appropriately
- Maintain changelog
- Document breaking changes

### Release Checklist
- [ ] All tests pass
- [ ] Documentation updated
- [ ] Version bumped
- [ ] Changelog updated
- [ ] Release notes prepared

## 🆘 Getting Help

### Community Support
- GitHub Discussions for questions
- GitHub Issues for bugs
- Documentation for guides

### Development Questions
- Check existing issues and discussions
- Provide detailed context when asking questions
- Be respectful and patient

## 🎯 Areas for Contribution

### High Priority
- Bug fixes and stability improvements
- Performance optimizations
- Documentation improvements
- Test coverage improvements

### Medium Priority
- New ML algorithms
- Additional integrations
- UI/UX improvements
- Monitoring enhancements

### Low Priority
- Code refactoring
- Developer tooling
- Example applications
- Blog posts and tutorials

## 📊 Contribution Recognition

Contributors will be recognized in:
- README.md contributors section
- Release notes
- Project documentation
- Community highlights

## 📄 License

By contributing to this project, you agree that your contributions will be licensed under the MIT License.

---

Thank you for contributing to the RabbitMQ Self-Healing Platform! 🙏