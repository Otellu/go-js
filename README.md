# Code Challenge: Ingredient Inventory Management System

## Overview

You are tasked with building an **Ingredient Inventory Management System** for an existing pizza shop application. The goal is to add inventory tracking capabilities that integrate seamlessly with the current order processing flow.

**Time Allocation**: This challenge is designed to be completed in **2-3 hours** for a working prototype.

---

## Current System Context

### Existing Application

- **Backend**: Go API with Gin framework, PostgreSQL database
- **Frontend**: React with Vite, component-based architecture
- **Authentication**: JWT-based auth with user/admin roles
- **Database**: PostgreSQL with tables for users, pizzas, orders, order_items, pizza_ingredients

### Key Files to Understand

- `database/seed.sql` - Current database schema
- `internal/models/` - Data models for pizzas, orders, users
- `internal/services/order_service.go` - Current order processing logic
- `src/pages/AdminDashboard.jsx` - Admin interface
- `src/services/api.js` - Frontend API integration

---

## Challenge Requirements

### Core Objectives ✅

**Your solution MUST achieve these outcomes:**

1. **📊 Basic Ingredient Tracking**

   - Store quantity levels for pizza ingredients (simple integer quantities)
   - Basic API endpoints to manage stock levels

2. **🔄 Concurrent Order Processing**

   - When orders are confirmed, automatically reduce ingredient quantities
   - Handle multiple simultaneous orders safely (proper Go concurrency)
   - Prevent negative stock with proper locking/transactions

3. **🚨 Stock Validation**
   - Prevent orders when insufficient ingredients available
   - Return clear error messages for stock issues

### Implementation Freedom 🎨

**You have complete creative control over:**

- **Database Design**: Schema structure, table relationships, indexing strategy
- **API Architecture**: Endpoint design, request/response formats, error handling
- **Frontend UX**: Component structure, state management, user interface design
- **Technology Choices**: Additional libraries, patterns, or tools you want to use
- **Data Flow**: How components communicate and data flows through the system
- **Performance Optimizations**: Caching, batching, or other performance techniques

---

## Success Criteria

### Must-Have Features (MVP)

- [ ] **Ingredient Stock Management**: Basic API endpoints to manage ingredient quantities
- [ ] **Concurrent Order Processing**: Handle multiple simultaneous orders safely
- [ ] **Stock Deduction**: Automatically reduce stock when orders confirmed
- [ ] **Overselling Prevention**: Block orders when ingredients insufficient

### Nice-to-Have Features (Bonus Points)

- [ ] **Advanced Concurrency**: Optimistic locking, retry mechanisms
- [ ] **Recipe Management**: Define ingredient amounts per pizza
- [ ] **Performance Testing**: Load testing with concurrent requests
- [ ] **Admin Interface**: Simple UI to view/manage stock levels

---

## Getting Started

### Setup Instructions

1. **Clone the repository** and review the existing codebase
2. **Start the application** using `npm run dev:all`
3. **Explore the database** structure in `database/seed.sql`
4. **Study existing patterns** in the codebase for consistency

### Credentials

The application comes with pre-seeded accounts:

**Admin Account:**

- Email: `admin@pizza-shop.com`
- Password: `password`
- Access: Full admin dashboard, user management, order management

**User Account:**

- Email: `user@pizza-shop.com`
- Password: `password`
- Access: Browse pizzas, place orders, view order history

### Recommended Approach

1. **Database Setup**: Create basic ingredients table with proper indexes
2. **API Endpoints**: Build stock management endpoints (CRUD operations)
3. **Order Integration**: Modify order service with transactional stock deduction
4. **Concurrency Testing**: Test multiple simultaneous orders for race conditions

### Technical Constraints

- **Must use**: Existing Go backend and React frontend
- **Must maintain**: Current authentication and routing patterns
- **Database**: Must use PostgreSQL (you can modify the schema)
- **No breaking changes**: Existing functionality must continue to work

---

## Submission Guidelines

### What to Include

1. **Complete Source Code**: All modifications and new files
2. **Database Migration**: Scripts to set up your schema changes
3. **README Documentation**:
   - Setup and running instructions
   - Feature overview and demo guide
   - Technical decisions and trade-offs
   - Any assumptions or limitations
4. **Test Data**: Sample ingredients and scenarios for demonstration

### What We'll Test

- **Basic Flow**: Create ingredients → Place orders → Verify stock deduction
- **Concurrency**: Multiple simultaneous orders for same ingredients
- **Edge Cases**: Insufficient stock, race conditions, validation errors
- **API Functionality**: Stock management endpoints work correctly

---

## Sample User Stories

```
As a developer, I want to:
- Manage ingredient stock levels via API endpoints
- Ensure concurrent orders don't cause race conditions
- Test the system handles multiple simultaneous requests

As a customer, I want to:
- Have my order confirmed only if ingredients are available
- Receive clear feedback if a pizza can't be made

As the system, I need to:
- Handle multiple concurrent orders safely
- Automatically reduce stock when orders are confirmed
- Prevent overselling through proper concurrency control
```

---

## Tips for Success

### 🚀 **Standing Out**

- Demonstrate proper Go concurrency patterns (mutexes, channels, etc.)
- Handle race conditions elegantly
- Show understanding of database transactions
- Implement robust error handling for concurrent scenarios

---

**Remember**: There's no single "correct" solution. We're interested in seeing your approach to problem-solving, code organization, and building features that real users would find valuable.

**Good luck!** 🍕✨

---
