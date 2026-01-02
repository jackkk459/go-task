package postgres

import (
    "context"
    "database/sql"
    "log"
    "time"
    "fmt"
    "subscriptions/internal/domain"
)

type SubscriptionRepo struct {
    db *sql.DB
}

func New(db *sql.DB) *SubscriptionRepo {
    return &SubscriptionRepo{db: db}
}

func (r *SubscriptionRepo) Create(ctx context.Context, s *domain.Subscription) error {
    log.Printf("DB: Creating subscription for user %s", s.UserID)
    err := r.db.QueryRowContext(ctx,
        `INSERT INTO subscriptions (service_name, price, user_id, start_date, end_date)
         VALUES ($1, $2, $3, $4, $5) RETURNING id`,
        s.Service, s.Price, s.UserID, s.StartDate, s.EndDate,
    ).Scan(&s.ID)
    if err != nil {
        log.Printf("DB Error creating subscription: %v", err)
    }
    return err
}

func (r *SubscriptionRepo) GetByID(ctx context.Context, id int64) (*domain.Subscription, error) {
    log.Printf("DB: Getting subscription by id %d", id)
    var s domain.Subscription
    err := r.db.QueryRowContext(ctx,
        `SELECT id, service_name, price, user_id, start_date, end_date
         FROM subscriptions WHERE id=$1`, id,
    ).Scan(&s.ID, &s.Service, &s.Price, &s.UserID, &s.StartDate, &s.EndDate)
    if err != nil {
        log.Printf("DB Error getting subscription by id %d: %v", id, err)
    }
    return &s, err
}

func (r *SubscriptionRepo) List(ctx context.Context) ([]domain.Subscription, error) {
    log.Printf("DB: Listing subscriptions")
    rows, err := r.db.QueryContext(ctx,
        `SELECT id, service_name, price, user_id, start_date, end_date FROM subscriptions`)
    if err != nil {
        log.Printf("DB Error listing subscriptions: %v", err)
        return nil, err
    }
    defer rows.Close()

    var res []domain.Subscription
    for rows.Next() {
        var s domain.Subscription
        if err := rows.Scan(&s.ID, &s.Service, &s.Price, &s.UserID, &s.StartDate, &s.EndDate); err != nil {
            log.Printf("DB Error scanning subscription row: %v", err)
            continue
        }
        res = append(res, s)
    }
    return res, nil
}

func (r *SubscriptionRepo) Update(ctx context.Context, s *domain.Subscription) error {
    log.Printf("DB: Updating subscription %d", s.ID)
    _, err := r.db.ExecContext(ctx,
        `UPDATE subscriptions
         SET service_name=$1, price=$2, start_date=$3, end_date=$4
         WHERE id=$5`,
        s.Service, s.Price, s.StartDate, s.EndDate, s.ID,
    )
    if err != nil {
        log.Printf("DB Error updating subscription %d: %v", s.ID, err)
    }
    return err
}

func (r *SubscriptionRepo) Delete(ctx context.Context, id int64) error {
    log.Printf("DB: Deleting subscription %d", id)
    _, err := r.db.ExecContext(ctx, `DELETE FROM subscriptions WHERE id=$1`, id)
    if err != nil {
        log.Printf("DB Error deleting subscription %d: %v", id, err)
    }
    return err
}

func (r *SubscriptionRepo) Sum(ctx context.Context, from, to time.Time, userID, service string) (int, error) {
    log.Printf("DB: Calculating sum from %v to %v, userID: %s, service: %s", from, to, userID, service)
    query := `SELECT COALESCE(SUM(price), 0) FROM subscriptions
              WHERE start_date >= $1 AND start_date <= $2`
    args := []interface{}{from, to}
    
    if userID != "" && service != "" {
        query += " AND user_id = $3 AND service_name = $4"
        args = append(args, userID, service)
    } else if userID != "" {
        query += " AND user_id = $3"
        args = append(args, userID)
    } else if service != "" {
        query += " AND service_name = $3"
        args = append(args, service)
    }

    var sum int
    err := r.db.QueryRowContext(ctx, query, args...).Scan(&sum)
    if err != nil {
        log.Printf("DB Error calculating sum: %v", err)
    }
    return sum, err
}
