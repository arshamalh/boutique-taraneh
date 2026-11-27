package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/lib/pq"
)

type Shipping struct {
	Recipient  string `json:"recipient"`
	Phone      string `json:"phone"`
	Province   string `json:"province"`
	City       string `json:"city"`
	Address    string `json:"address"`
	PostalCode string `json:"postal_code"`
}

type OrderItem struct {
	ProductID *int64 `json:"product_id"`
	VariantID *int64 `json:"variant_id"`
	Name      string `json:"name"`
	Size      string `json:"size"`
	Color     string `json:"color"`
	UnitPrice int64  `json:"unit_price"`
	Quantity  int    `json:"quantity"`
}

type Order struct {
	ID        int64       `json:"id"`
	UserID    int64       `json:"user_id"`
	UserPhone string      `json:"user_phone,omitempty"`
	Status    string      `json:"status"`
	Total     int64       `json:"total"`
	Shipping  Shipping    `json:"shipping"`
	Note      string      `json:"note"`
	Items     []OrderItem `json:"items"`
	CreatedAt time.Time   `json:"created_at"`
}

type CartLine struct {
	VariantID int64 `json:"variant_id"`
	Quantity  int   `json:"quantity"`
}

// StockError says which line could not be fulfilled.
type StockError struct {
	VariantID int64
	Name      string
	Available int
}

func (e *StockError) Error() string { return "out of stock: " + e.Name }
func (e *StockError) Unwrap() error { return ErrOutOfStock }

// CreateOrder prices the cart from the database (never from the client),
// reserves stock and stores the order as pending_payment.
func (s *Store) CreateOrder(ctx context.Context, userID int64, lines []CartLine, ship Shipping, note string) (*Order, error) {
	merged := map[int64]int{}
	var orderIDs []int64
	for _, l := range lines {
		if l.Quantity <= 0 || l.Quantity > 50 {
			return nil, ErrInvalid
		}
		if _, ok := merged[l.VariantID]; !ok {
			orderIDs = append(orderIDs, l.VariantID)
		}
		merged[l.VariantID] += l.Quantity
	}
	if len(merged) == 0 || len(merged) > 50 {
		return nil, ErrInvalid
	}
	for _, f := range []*string{&ship.Recipient, &ship.Phone, &ship.Province, &ship.City, &ship.Address, &ship.PostalCode} {
		*f = strings.TrimSpace(*f)
	}
	if ship.Recipient == "" || ship.Phone == "" || ship.Province == "" || ship.City == "" || ship.Address == "" {
		return nil, ErrInvalid
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback() //nolint:errcheck

	type row struct {
		productID int64
		name      string
		size      string
		color     string
		price     int64
		stock     int
		status    string
	}
	found := map[int64]row{}
	rows, err := tx.QueryContext(ctx, `
		SELECT v.id, p.id, p.name, v.size, v.color, p.price, v.stock, p.status
		FROM product_variants v JOIN products p ON p.id = v.product_id
		WHERE v.id = ANY($1)
		ORDER BY v.id
		FOR UPDATE OF v`, pq.Array(orderIDs))
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var id int64
		var r row
		if err := rows.Scan(&id, &r.productID, &r.name, &r.size, &r.color, &r.price, &r.stock, &r.status); err != nil {
			rows.Close()
			return nil, err
		}
		found[id] = r
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}

	o := &Order{UserID: userID, Status: "pending_payment", Shipping: ship, Note: strings.TrimSpace(note)}
	for _, vid := range orderIDs {
		qty := merged[vid]
		r, ok := found[vid]
		if !ok || r.status != "active" || r.price <= 0 { // price 0 = "coming soon"
			return nil, &StockError{VariantID: vid, Name: r.name}
		}
		if r.stock < qty {
			return nil, &StockError{VariantID: vid, Name: r.name, Available: r.stock}
		}
		pid, v := r.productID, vid
		o.Items = append(o.Items, OrderItem{ProductID: &pid, VariantID: &v, Name: r.name,
			Size: r.size, Color: r.color, UnitPrice: r.price, Quantity: qty})
		o.Total += r.price * int64(qty)
	}

	if err := tx.QueryRowContext(ctx, `
		INSERT INTO orders (user_id, total, recipient, phone, province, city, address, postal_code, note)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9) RETURNING id, created_at`,
		userID, o.Total, ship.Recipient, ship.Phone, ship.Province, ship.City, ship.Address, ship.PostalCode, o.Note,
	).Scan(&o.ID, &o.CreatedAt); err != nil {
		return nil, err
	}
	for _, it := range o.Items {
		if _, err := tx.ExecContext(ctx, `UPDATE product_variants SET stock = stock - $2 WHERE id=$1`,
			*it.VariantID, it.Quantity); err != nil {
			return nil, err
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO order_items (order_id, product_id, variant_id, name, size, color, unit_price, quantity)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`,
			o.ID, it.ProductID, it.VariantID, it.Name, it.Size, it.Color, it.UnitPrice, it.Quantity); err != nil {
			return nil, err
		}
	}
	return o, tx.Commit()
}

// ListOrders returns orders for one user, or all orders when userID == 0.
func (s *Store) ListOrders(ctx context.Context, userID int64, status string, limit int) ([]*Order, error) {
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT o.id, o.user_id, u.phone, o.status, o.total, o.recipient, o.phone, o.province, o.city,
		       o.address, o.postal_code, o.note, o.created_at
		FROM orders o JOIN users u ON u.id = o.user_id
		WHERE ($1 = 0 OR o.user_id = $1) AND ($2 = '' OR o.status = $2)
		ORDER BY o.created_at DESC LIMIT $3`, userID, status, limit)
	if err != nil {
		return nil, err
	}
	var out []*Order
	byID := map[int64]*Order{}
	var ids []int64
	for rows.Next() {
		o := &Order{Items: []OrderItem{}}
		sh := &o.Shipping
		if err := rows.Scan(&o.ID, &o.UserID, &o.UserPhone, &o.Status, &o.Total, &sh.Recipient, &sh.Phone,
			&sh.Province, &sh.City, &sh.Address, &sh.PostalCode, &o.Note, &o.CreatedAt); err != nil {
			rows.Close()
			return nil, err
		}
		out = append(out, o)
		byID[o.ID] = o
		ids = append(ids, o.ID)
	}
	rows.Close()
	if err := rows.Err(); err != nil || len(ids) == 0 {
		if out == nil {
			out = []*Order{}
		}
		return out, err
	}

	items, err := s.db.QueryContext(ctx, `
		SELECT order_id, product_id, variant_id, name, size, color, unit_price, quantity
		FROM order_items WHERE order_id = ANY($1) ORDER BY id`, pq.Array(ids))
	if err != nil {
		return nil, err
	}
	defer items.Close()
	for items.Next() {
		var oid int64
		var it OrderItem
		var pid, vid sql.NullInt64
		if err := items.Scan(&oid, &pid, &vid, &it.Name, &it.Size, &it.Color, &it.UnitPrice, &it.Quantity); err != nil {
			return nil, err
		}
		if pid.Valid {
			it.ProductID = &pid.Int64
		}
		if vid.Valid {
			it.VariantID = &vid.Int64
		}
		byID[oid].Items = append(byID[oid].Items, it)
	}
	return out, items.Err()
}

var validTransitions = map[string][]string{
	"pending_payment": {"paid", "cancelled"},
	"paid":            {"shipped", "cancelled"},
	"shipped":         {"delivered"},
}

// SetOrderStatus moves an order forward; cancelling puts the stock back.
func (s *Store) SetOrderStatus(ctx context.Context, id int64, to string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback() //nolint:errcheck

	var from string
	err = tx.QueryRowContext(ctx, `SELECT status FROM orders WHERE id=$1 FOR UPDATE`, id).Scan(&from)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	allowed := false
	for _, next := range validTransitions[from] {
		allowed = allowed || next == to
	}
	if !allowed {
		return ErrInvalid
	}
	if to == "cancelled" {
		if _, err := tx.ExecContext(ctx, `
			UPDATE product_variants v SET stock = v.stock + oi.quantity
			FROM order_items oi WHERE oi.order_id = $1 AND oi.variant_id = v.id`, id); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, `UPDATE orders SET status=$2, updated_at=now() WHERE id=$1`, id, to); err != nil {
		return err
	}
	return tx.Commit()
}
