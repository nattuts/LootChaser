package domain

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

var (
	// ErrInvalidTitle indica que o titulo informado e vazio ou invalido.
	ErrInvalidTitle = errors.New("titulo do jogo invalido")
	// ErrNotFound indica que nenhuma oferta foi encontrada para o titulo.
	ErrNotFound = errors.New("nenhuma oferta encontrada")
	// ErrStoreTimeout indica que a consulta externa excedeu o prazo do contexto.
	ErrStoreTimeout = errors.New("tempo limite excedido ao consultar lojas")
)

// Deal representa uma promocao encontrada em uma loja digital.
type Deal struct {
	StoreName       string
	Title           string
	SalePrice       float64
	DiscountPercent int32
	DealURL         string
}

// StoreProvider define a porta pequena para provedores externos de ofertas.
type StoreProvider interface {
	SearchDeals(ctx context.Context, title string) ([]Deal, error)
}

// Service encapsula as regras de negocio da coleta de ofertas.
type Service struct {
	provider StoreProvider
}

// NewService cria uma nova instancia do servico de coleta.
func NewService(provider StoreProvider) *Service {
	return &Service{provider: provider}
}

// FindDeals valida a entrada e consulta o provedor respeitando o prazo do contexto.
func (s *Service) FindDeals(ctx context.Context, title string) ([]Deal, error) {
	cleanTitle := strings.TrimSpace(title)
	if cleanTitle == "" {
		return nil, fmt.Errorf("validacao de entrada: %w", ErrInvalidTitle)
	}

	type result struct {
		deals []Deal
		err   error
	}

	ch := make(chan result, 1)
	go func() {
		deals, err := s.provider.SearchDeals(ctx, cleanTitle)
		ch <- result{deals: deals, err: err}
	}()

	select {
	case <-ctx.Done():
		return nil, fmt.Errorf("consulta cancelada ou expirada: %w", ErrStoreTimeout)
	case res := <-ch:
		if res.err != nil {
			return nil, fmt.Errorf("falha ao buscar ofertas: %w", res.err)
		}
		if len(res.deals) == 0 {
			return nil, fmt.Errorf("busca por %q: %w", cleanTitle, ErrNotFound)
		}
		return res.deals, nil
	}
}