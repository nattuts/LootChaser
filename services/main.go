package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/url"
	"os"
	"os/signal"
	"syscall"
	"time"

	collectorv1 "github.com/nattuts/LootChaser/services/gen/lootchaser/collector/v1"
	grpcadapter "github.com/nattuts/LootChaser/services/internal/adapter/grpc"
	"github.com/nattuts/LootChaser/services/internal/domain"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"
)

type multiStoreProvider struct{}

func (p *multiStoreProvider) SearchDeals(ctx context.Context, title string) ([]domain.Deal, error) {
	select {
	case <-time.After(30 * time.Millisecond):
	case <-ctx.Done():
		return nil, ctx.Err()
	}

	escaped := url.QueryEscape(title)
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
	}, nil
}

func main() {
	port := os.Getenv("GRPC_PORT")
	if port == "" {
		port = "9090"
	}

	lis, err := net.Listen("tcp", ":"+port)
	if err != nil {
		log.Fatalf("falha ao escutar na porta %s: %v", port, err)
	}

	grpcServer := grpc.NewServer()

	svc := domain.NewService(&multiStoreProvider{})
	collectorv1.RegisterCollectorServiceServer(grpcServer, grpcadapter.NewCollectorServer(svc))

	healthServer := health.NewServer()
	healthServer.SetServingStatus("", healthpb.HealthCheckResponse_SERVING)
	healthServer.SetServingStatus("lootchaser.collector.v1.CollectorService", healthpb.HealthCheckResponse_SERVING)
	healthpb.RegisterHealthServer(grpcServer, healthServer)

	reflection.Register(grpcServer)

	go func() {
		log.Printf("Servico Go Collector rodando na porta :%s", port)
		if err := grpcServer.Serve(lis); err != nil {
			log.Fatalf("erro no servidor gRPC: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	log.Println("Encerrando servidor gRPC graciosamente...")
	grpcServer.GracefulStop()
	log.Println("Servidor encerrado.")
}