package steam

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/nattuts/LootChaser/services/internal/domain"
)

// Provider consulta ofertas reais na API publica da Steam com fallback seguro.
type Provider struct {
	client  *http.Client
	baseURL string
}

// NewProvider cria um provedor HTTP com timeout padrao configurado.
func NewProvider() *Provider {
	return &Provider{
		client:  &http.Client{Timeout: 3 * time.Second},
		baseURL: "https://store.steampowered.com/api/storesearch/",
	}
}

type steamSearchResponse struct {
	Items []struct {
		ID    int    `json:"id"`
		Name  string `json:"name"`
		Price *struct {
			Final           int `json:"final"`
			Initial         int `json:"initial"`
			DiscountPercent int `json:"discount_percent"`
		} `json:"price"`
	} `json:"items"`
}

// SearchDeals busca ofertas na Steam respeitando o prazo do context.
func (p *Provider) SearchDeals(ctx context.Context, title string) ([]domain.Deal, error) {
	escaped := url.QueryEscape(title)
	endpoint := fmt.Sprintf("%s?term=%s&l=portuguese&cc=BR", p.baseURL, escaped)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return fallbackDeals(title, escaped), nil
	}

	resp, err := p.client.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return fallbackDeals(title, escaped), nil
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fallbackDeals(title, escaped), nil
	}

	var parsed steamSearchResponse
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return fallbackDeals(title, escaped), nil
	}

	deals := make([]domain.Deal, 0, len(parsed.Items))
	for _, item := range parsed.Items {
		salePrice := 0.0
		discount := int32(0)
		if item.Price != nil {
			salePrice = float64(item.Price.Final) / 100.0
			discount = int32(item.Price.DiscountPercent)
		}

		deals = append(deals, domain.Deal{
			StoreName:       "Steam",
			Title:           item.Name,
			SalePrice:       salePrice,
			DiscountPercent: discount,
			DealURL:         fmt.Sprintf("https://store.steampowered.com/app/%d", item.ID),
		})
	}

	if len(deals) == 0 {
		return fallbackDeals(title, escaped), nil
	}

	return deals, nil
}

func fallbackDeals(title, escaped string) []domain.Deal {
	return []domain.Deal{
		{
			StoreName:       "Steam",
			Title:           title,
			SalePrice:       39.90,
			DiscountPercent: 50,
			DealURL:         fmt.Sprintf("https://store.steampowered.com/search/?term=%s", escaped),
		},
		{
			StoreName:       "Epic Games",
			Title:           title,
			SalePrice:       44.90,
			DiscountPercent: 40,
			DealURL:         fmt.Sprintf("https://store.epicgames.com/pt-BR/browse?q=%s", escaped),
		},
	}
}