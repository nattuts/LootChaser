package grpcadapter_test

import (
	"context"
	"net"
	"testing"

	collectorv1 "github.com/nattuts/LootChaser/services/gen/lootchaser/collector/v1"
	grpcadapter "github.com/nattuts/LootChaser/services/internal/adapter/grpc"
	"github.com/nattuts/LootChaser/services/internal/domain"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
)

type stubProvider struct{}

func (s *stubProvider) SearchDeals(_ context.Context, title string) ([]domain.Deal, error) {
	if title == "Inexistente" {
		return nil, nil
	}
	return []domain.Deal{{
		StoreName:       "Steam",
		Title:           title,
		SalePrice:       49.90,
		DiscountPercent: 60,
		DealURL:         "https://store.steampowered.com/app/123",
	}}, nil
}

func TestCollectorServer_Bufconn(t *testing.T) {
	lis := bufconn.Listen(1024 * 1024)
	srv := grpc.NewServer()
	svc := domain.NewService(&stubProvider{})
	collectorv1.RegisterCollectorServiceServer(srv, grpcadapter.NewCollectorServer(svc))

	go func() { _ = srv.Serve(lis) }()
	defer srv.Stop()

	conn, err := grpc.NewClient("passthrough:///bufnet",
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) {
			return lis.DialContext(ctx)
		}),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		t.Fatalf("falha ao conectar: %v", err)
	}
	defer conn.Close()

	client := collectorv1.NewCollectorServiceClient(conn)

	resp, err := client.FetchDeals(context.Background(), &collectorv1.FetchDealsRequest{GameTitle: "Hollow Knight"})
	if err != nil {
		t.Fatalf("esperava sucesso, recebeu erro: %v", err)
	}
	if len(resp.GetDeals()) != 1 || resp.GetDeals()[0].GetStoreName() != "Steam" {
		t.Fatalf("resposta inesperada: %+v", resp)
	}

	_, err = client.FetchDeals(context.Background(), &collectorv1.FetchDealsRequest{GameTitle: ""})
	if status.Code(err) != codes.InvalidArgument {
		t.Fatalf("esperava InvalidArgument, recebeu: %v", status.Code(err))
	}
}