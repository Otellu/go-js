package repository

import (
	"context"
	"fmt"

	"pizza-api-go/internal/database"
	"pizza-api-go/internal/models"

	"github.com/jackc/pgx/v5"
)

type OrderRepository struct {
	db *database.DB
}

func NewOrderRepository(db *database.DB) *OrderRepository {
	return &OrderRepository{db: db}
}

func (r *OrderRepository) Create(ctx context.Context, order *models.Order, items []models.OrderItem) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %v", err)
	}
	defer tx.Rollback(ctx)

	// Insert order
	query := `
		INSERT INTO orders (user_id, status, delivery_address, total_amount, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id`

	err = tx.QueryRow(ctx, query,
		order.UserID, order.Status, order.DeliveryAddress, order.TotalAmount,
		order.CreatedAt, order.UpdatedAt).Scan(&order.ID)

	if err != nil {
		return fmt.Errorf("failed to create order: %v", err)
	}

	// Insert order items
	for i := range items {
		items[i].OrderID = order.ID
		itemQuery := `
			INSERT INTO order_items (order_id, pizza_id, pizza_name, price, quantity)
			VALUES ($1, $2, $3, $4, $5)`

		_, err = tx.Exec(ctx, itemQuery,
			items[i].OrderID, items[i].PizzaID, items[i].PizzaName,
			items[i].Price, items[i].Quantity)

		if err != nil {
			return fmt.Errorf("failed to insert order item: %v", err)
		}
	}

	return tx.Commit(ctx)
}

func (r *OrderRepository) GetByUserID(ctx context.Context, userID int) ([]models.Order, error) {
	var query string
	var args []interface{}

	if userID == 0 {
		// Get all orders for admin
		query = `
			SELECT o.id, o.user_id, o.status, o.delivery_address, o.total_amount, o.created_at, o.updated_at,
				   u.name as user_name, u.email as user_email
			FROM orders o
			LEFT JOIN users u ON o.user_id = u.id
			ORDER BY o.created_at DESC`
	} else {
		// Get orders for specific user
		query = `
			SELECT id, user_id, status, delivery_address, total_amount, created_at, updated_at
			FROM orders WHERE user_id = $1 ORDER BY created_at DESC`
		args = append(args, userID)
	}

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query orders: %v", err)
	}
	defer rows.Close()

	var orders []models.Order
	for rows.Next() {
		var order models.Order
		var userName, userEmail *string

		if userID == 0 {
			// Admin view - includes user info
			err := rows.Scan(
				&order.ID, &order.UserID, &order.Status, &order.DeliveryAddress,
				&order.TotalAmount, &order.CreatedAt, &order.UpdatedAt,
				&userName, &userEmail)
			if err != nil {
				return nil, fmt.Errorf("failed to scan order: %v", err)
			}
			// Set user info if available
			if userName != nil {
				order.User = &models.User{Name: *userName, Email: *userEmail}
			}
		} else {
			// User view - basic order info
			err := rows.Scan(
				&order.ID, &order.UserID, &order.Status, &order.DeliveryAddress,
				&order.TotalAmount, &order.CreatedAt, &order.UpdatedAt)
			if err != nil {
				return nil, fmt.Errorf("failed to scan order: %v", err)
			}
		}

		// Get order items for each order
		items, err := r.getOrderItems(ctx, order.ID)
		if err != nil {
			return nil, err
		}
		order.Items = items

		orders = append(orders, order)
	}

	// Ensure we always return an empty slice instead of nil
	if orders == nil {
		orders = []models.Order{}
	}
	return orders, nil
}

func (r *OrderRepository) GetByID(ctx context.Context, orderID, userID int) (*models.Order, error) {
	query := `
		SELECT id, user_id, status, delivery_address, total_amount, created_at, updated_at
		FROM orders WHERE id = $1 AND user_id = $2`

	var order models.Order
	err := r.db.QueryRow(ctx, query, orderID, userID).Scan(
		&order.ID, &order.UserID, &order.Status, &order.DeliveryAddress,
		&order.TotalAmount, &order.CreatedAt, &order.UpdatedAt)

	if err != nil {
		return nil, fmt.Errorf("failed to get order by ID: %v", err)
	}

	// Get order items
	items, err := r.getOrderItems(ctx, orderID)
	if err != nil {
		return nil, err
	}
	order.Items = items

	return &order, nil
}

func (r *OrderRepository) getOrderItems(ctx context.Context, orderID int) ([]models.OrderItem, error) {
	query := `
		SELECT id, order_id, pizza_id, pizza_name, price, quantity
		FROM order_items WHERE order_id = $1`

	rows, err := r.db.Query(ctx, query, orderID)
	if err != nil {
		return nil, fmt.Errorf("failed to query order items: %v", err)
	}
	defer rows.Close()

	var items []models.OrderItem
	for rows.Next() {
		var item models.OrderItem
		err := rows.Scan(
			&item.ID, &item.OrderID, &item.PizzaID, &item.PizzaName,
			&item.Price, &item.Quantity)
		if err != nil {
			return nil, fmt.Errorf("failed to scan order item: %v", err)
		}
		items = append(items, item)
	}

	return items, nil
}

func (r *OrderRepository) UpdateStatus(ctx context.Context, orderID int, status string) error {
	query := `UPDATE orders SET status = $1, updated_at = CURRENT_TIMESTAMP WHERE id = $2`
	_, err := r.db.Exec(ctx, query, status, orderID)
	if err != nil {
		return fmt.Errorf("failed to update order status: %v", err)
	}
	return nil
}
func (r *OrderRepository) BeginTx(ctx context.Context) (pgx.Tx, error) {
	return r.db.Begin(ctx)
}

func (r *OrderRepository) CreateWithTx(ctx context.Context, tx pgx.Tx, order *models.Order, items []models.OrderItem) error {
	// Insert order
	query := `
		INSERT INTO orders (user_id, status, delivery_address, total_amount, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id`
	if err := tx.QueryRow(ctx, query,
		order.UserID, order.Status, order.DeliveryAddress, order.TotalAmount,
		order.CreatedAt, order.UpdatedAt).Scan(&order.ID); err != nil {
		return fmt.Errorf("create order (tx): %v", err)
	}

	// Insert items
	for i := range items {
		items[i].OrderID = order.ID
		_, err := tx.Exec(ctx, `
			INSERT INTO order_items (order_id, pizza_id, pizza_name, price, quantity)
			VALUES ($1, $2, $3, $4, $5)
		`, items[i].OrderID, items[i].PizzaID, items[i].PizzaName, items[i].Price, items[i].Quantity)
		if err != nil {
			return fmt.Errorf("create order item (tx): %v", err)
		}
	}
	return nil
}