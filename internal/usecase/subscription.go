package usecase

import (
    "context"
    "log"
    "time"
    
    "subscriptions/internal/domain"
    "subscriptions/internal/repository"
)

type SubscriptionUseCase struct {
    repo repository.SubscriptionRepository
}

func New(repo repository.SubscriptionRepository) *SubscriptionUseCase {
    return &SubscriptionUseCase{repo: repo}
}

func (uc *SubscriptionUseCase) Create(ctx context.Context, s *domain.Subscription) error {
    log.Printf("Creating subscription for user %s", s.UserID)
    return uc.repo.Create(ctx, s)
}

func (uc *SubscriptionUseCase) GetByID(ctx context.Context, id int64) (*domain.Subscription, error) {
    log.Printf("Getting subscription %d", id)
    return uc.repo.GetByID(ctx, id)
}

func (uc *SubscriptionUseCase) List(ctx context.Context) ([]domain.Subscription, error) {
    log.Printf("Listing all subscriptions")
    return uc.repo.List(ctx)
}

func (uc *SubscriptionUseCase) Update(ctx context.Context, s *domain.Subscription) error {
    log.Printf("Updating subscription %d", s.ID)
    return uc.repo.Update(ctx, s)
}

func (uc *SubscriptionUseCase) Delete(ctx context.Context, id int64) error {
    log.Printf("Deleting subscription %d", id)
    return uc.repo.Delete(ctx, id)
}

func (uc *SubscriptionUseCase) Sum(ctx context.Context, from, to time.Time, userID, service string) (int, error) {
    log.Printf("Calculating sum from %v to %v, user: %s, service: %s", from, to, userID, service)
    return uc.repo.Sum(ctx, from, to, userID, service)
}
