package domain_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/nattuts/LootChaser/services/internal/domain"
)

type fakeProvider struct {
	delay time.Duration
	deals []domain.Deal
}

func (f *fakeProvider) SearchDeals(ctx context.Context, title string) ([]domain.Deal, error) {
	if f.delay > 0 {
		select {
		case <-time.After(f.delay):
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	return f.deals, nil
}

func TestFindDeals_SuccessAndDeduplication(t *testing.T) {
	svc := domain.NewService(&fakeProvider{
		deals: []domain.Deal{
			{StoreName: "Steam", Title: "Hades", SalePrice: 39.99, DiscountPercent: 40, DealURL: "https://store.steampowered.com/app/1145360"},
			{StoreName: "steam", Title: " hades ", SalePrice: 29.99, DiscountPercent: 50, DealURL: "https://store.steampowered.com/app/1145360"},
			{StoreName: "Epic Games", Title: "Hades", SalePrice: 34.90, DiscountPercent: 45, DealURL: "https://store.epicgames.com"},
		},
	})

	deals, err := svc.FindDeals(context.Background(), "Hades")
	if err != nil {
		t.Fatalf("esperava nil, recebeu: %v", err)
	}
	if len(deals) != 2 {
		t.Fatalf("esperava 2 ofertas deduplicadas, recebeu %d: %+v", len(deals), deals)
	}
	if deals[0].SalePrice != 29.99 {
		t.Fatalf("esperava que mantivesse o menor preco (29.99), recebeu: %.2f", deals[0].SalePrice)
	}
}

func TestFindDeals_InvalidTitle(t *testing.T) {
	svc := domain.NewService(&fakeProvider{})
	_, err := svc.FindDeals(context.Background(), "   ")
	if !errors.Is(err, domain.ErrInvalidTitle) {
		t.Fatalf("esperava ErrInvalidTitle, recebeu: %v", err)
	}
}

func TestFindDeals_RespectsContextDeadline(t *testing.T) {
	svc := domain.NewService(&fakeProvider{delay: 200 * time.Millisecond})
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()

	_, err := svc.FindDeals(ctx, "Cyberpunk")
	if !errors.Is(err, domain.ErrStoreTimeout) {
		t.Fatalf("esperava ErrStoreTimeout, recebeu: %v", err)
	}
}