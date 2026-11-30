package grpcadapter

import (
	"context"
	"errors"

	collectorv1 "github.com/nattuts/LootChaser/services/gen/lootchaser/collector/v1"
	"github.com/nattuts/LootChaser/services/internal/domain"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// CollectorServer adapta o dominio Collector para o contrato gRPC.
type CollectorServer struct {
	collectorv1.UnimplementedCollectorServiceServer
	service *domain.Service
}

// NewCollectorServer cria uma nova instancia do servidor gRPC.
func NewCollectorServer(service *domain.Service) *CollectorServer {
	return &CollectorServer{service: service}
}

// FetchDeals traduz a requisicao gRPC, chama o dominio e mapeia erros para status gRPC.
func (s *CollectorServer) FetchDeals(ctx context.Context, req *collectorv1.FetchDealsRequest) (*collectorv1.FetchDealsResponse, error) {
	deals, err := s.service.FindDeals(ctx, req.GetGameTitle())
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrInvalidTitle):
			return nil, status.Error(codes.InvalidArgument, err.Error())
		case errors.Is(err, domain.ErrNotFound):
			return nil, status.Error(codes.NotFound, err.Error())
		case errors.Is(err, domain.ErrStoreTimeout):
			return nil, status.Error(codes.DeadlineExceeded, err.Error())
		default:
			return nil, status.Error(codes.Internal, "erro interno ao coletar ofertas")
		}
	}

	protoDeals := make([]*collectorv1.Deal, 0, len(deals))
	for _, d := range deals {
		protoDeals = append(protoDeals, &collectorv1.Deal{
			StoreName:       d.StoreName,
			Title:           d.Title,
			SalePrice:       d.SalePrice,
			DiscountPercent: d.DiscountPercent,
			DealUrl:         d.DealURL,
		})
	}

	return &collectorv1.FetchDealsResponse{Deals: protoDeals}, nil
}