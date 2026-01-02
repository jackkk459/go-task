package repository

import (
    "context"
    "time"
    
    "subscriptions/internal/domain"
)

type SubscriptionRepository interface {
    Create(ctx context.Context, s *domain.Subscription) error
    GetByID(ctx context.Context, id int64) (*domain.Subscription, error)
    List(ctx context.Context) ([]domain.Subscription, error)
    Update(ctx context.Context, s *domain.Subscription) error
    Delete(ctx context.Context, id int64) error
    Sum(ctx context.Context, from, to time.Time, userID, service string) (int, error)
}
