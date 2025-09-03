# 🍕 Pizza Shop Challenge - Go Backend

A high-performance, production-ready Go backend for the Pizza Shop Challenge application.

## 🚀 **Quick Start**

### Prerequisites
- Go 1.21+
- PostgreSQL 15+
- Make (for development commands)

### 1. Environment Setup
```bash
# Copy environment file
cp env.example .env

# Edit .env with your database credentials
# DATABASE_URL=postgres://dev:dev@localhost:5432/pizza_shop?sslmode=disable
```

### 2. Database Setup
```bash
# Start PostgreSQL (if not running)
brew services start postgresql@15

# Add PostgreSQL to PATH
export PATH="/opt/homebrew/opt/postgresql@15/bin:$PATH"

# Create database
createdb pizza_shop

# Create user (if needed)
createuser -s dev
psql -U dev -d pizza_shop -c "ALTER USER dev PASSWORD 'dev';"
```

### 3. Install Dependencies
```bash
go mod tidy
```

### 4. Run the Server
```bash
make run
```

The server will start on `http://localhost:8000`

### 5. Seed Database (Optional)
```bash
make seed
# or
go run cmd/seed/main.go
```

## 🏗️ **Architecture**

### **Project Structure**
```
backend/
├── cmd/                    # Application entry points
│   ├── server/            # Main server application
│   └── seed/              # Database seeder
├── internal/               # Private application code
│   ├── config/            # Configuration management
│   ├── database/          # Database connection & migrations
│   ├── handlers/          # HTTP request handlers
│   ├── middleware/        # HTTP middleware
│   ├── models/            # Data models & DTOs
│   ├── repository/        # Data access layer
│   └── services/          # Business logic layer
├── pkg/                   # Public libraries
│   └── utils/             # Utility functions
├── migrations/            # Database migration files
├── scripts/               # Utility scripts
├── Dockerfile             # Container configuration
├── Makefile               # Development commands
└── go.mod                 # Go module file
```

### **Architecture Pattern**
```
HTTP Request → Handler → Service → Repository → Database
     ↑           ↓         ↓         ↓         ↓
Response ← Handler ← Service ← Repository ← Database
```

### **Key Components**
- **Handlers**: HTTP request/response handling with Gin
- **Services**: Business logic and orchestration
- **Repositories**: Data access and persistence with pgx
- **Middleware**: Authentication, CORS, logging
- **Models**: Data structures and DTOs with validation tags
- **Config**: Environment and application configuration

## 🔧 **Development Commands**

### **Make Commands**
```bash
make run          # Start development server
make build        # Build production binary
make test         # Run all tests
make seed         # Seed database
make clean        # Clean build artifacts
make fmt          # Format code
make lint         # Lint code
make deps         # Install dependencies
make help         # Show all available commands
```

### **Go Commands**
```bash
go run cmd/server/main.go    # Run server
go run cmd/seed/main.go      # Seed database
go test ./...                # Run tests
go mod tidy                  # Clean dependencies
go fmt ./...                 # Format code
```

## 🗄️ **Database**

### **Schema**
- **users**: User accounts and authentication
- **pizzas**: Pizza menu items
- **pizza_ingredients**: Pizza ingredient relationships
- **orders**: Customer orders
- **order_items**: Items within orders

### **Migrations**
Database migrations run automatically on startup. The schema includes:
- Proper normalization for data integrity
- Indexes for performance optimization
- Foreign key constraints for relationships
- Timestamp tracking for audit trails

### **Connection**
- Connection pooling with pgxpool
- Configurable connection limits
- Health checks and reconnection logic

## 🌐 **API Endpoints**

### **Public Endpoints**
- `GET /api/health` - Health check
- `GET /api/pizzas` - Get all pizzas
- `POST /api/auth/signup` - User registration
- `POST /api/auth/login` - User authentication

### **Protected Endpoints**
- `POST /api/orders/` - Create order
- `GET /api/orders/mine` - Get user's orders
- `GET /api/orders/:orderId` - Get specific order

### **Admin Endpoints**
- `GET /api/admin/dashboard` - Admin dashboard stats
- `POST /api/admin/pizzas` - Create new pizza
- `GET /api/admin/orders` - Get all orders

### **Webhook Endpoints**
- `POST /api/webhook/delivery-update` - Delivery status updates

## 🔒 **Security Features**

### **Authentication**
- JWT-based authentication
- bcrypt password hashing
- Configurable JWT secret
- Token expiration handling

### **Authorization**
- Role-based access control
- Admin middleware for protected routes
- User context in requests

### **Validation**
- Request/response validation
- Input sanitization
- SQL injection prevention
- CORS configuration

## 🧪 **Testing**

### **Test Structure**
- Unit tests for all handlers
- Service layer testing
- Repository layer testing
- Integration tests for critical flows

### **Running Tests**
```bash
make test              # Run all tests
make test-coverage     # Run tests with coverage
go test ./internal/... # Run specific package tests
```

### **Test Tools**
- `testify` for assertions and mocking
- `httptest` for HTTP testing
- Database fixtures for test data
- Test database isolation

## 🐳 **Docker**

### **Build Image**
```bash
make docker-build
```

### **Run Container**
```bash
make docker-run
```

### **Docker Features**
- Multi-stage build for smaller images
- Alpine Linux base for security
- Non-root user for security
- Health checks for monitoring
- Environment variable configuration

## 📊 **Performance Features**

### **Optimizations**
- Connection pooling for database
- Efficient SQL queries with pgx
- Minimal memory allocations
- Fast JSON serialization
- Concurrent request handling

### **Monitoring**
- Request logging with timestamps
- Response time tracking
- Error rate monitoring
- Health check endpoints

## 🔧 **Configuration**

### **Environment Variables**
```bash
PORT=8000                                    # Server port
DATABASE_URL=postgres://...                 # Database connection
JWT_SECRET=your-secret-key                 # JWT signing key
ENVIRONMENT=development                     # Environment mode
```

### **Database Configuration**
- Connection pooling settings
- Timeout configurations
- SSL mode settings
- Connection limits

## 🚀 **Deployment**

### **Production Considerations**
- Set `ENVIRONMENT=production`
- Use strong JWT secret
- Configure database connection limits
- Enable SSL for database connections
- Set appropriate CORS origins

### **Health Checks**
- `/api/health` endpoint for load balancers
- Database connectivity checks
- Graceful shutdown handling

## 📚 **Documentation**

- [Migration Guide](MIGRATION_GUIDE.md) - Complete migration details
- [Migration Summary](MIGRATION_SUMMARY.md) - Migration overview
- [API Documentation](#api-endpoints) - Endpoint details
- [Database Schema](#database) - Database design

## 🤝 **Contributing**

1. Follow Go coding standards
2. Add tests for new features
3. Update documentation
4. Use conventional commit messages

## 📄 **License**

This project is part of the Pizza Shop Challenge.
