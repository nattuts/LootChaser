package com.lootchaser.grpc;

import com.lootchaser.domain.ExternalDeal;
import com.lootchaser.grpc.collector.v1.CollectorServiceGrpc;
import com.lootchaser.grpc.collector.v1.Deal;
import com.lootchaser.grpc.collector.v1.FetchDealsRequest;
import com.lootchaser.grpc.collector.v1.FetchDealsResponse;
import com.lootchaser.infraestructure.grpc.GrpcDealCollectorAdapter;
import io.grpc.ManagedChannel;
import io.grpc.ManagedChannelBuilder;
import io.grpc.Server;
import io.grpc.ServerBuilder;
import io.grpc.stub.StreamObserver;
import org.junit.jupiter.api.Test;

import java.lang.reflect.Field;
import java.util.List;

import static org.junit.jupiter.api.Assertions.*;

class GrpcCollectorAdapterTest {

    @Test
    void shouldFetchDealsFromGrpcServerAndFallbackWhenDown() throws Exception {
        Server server = ServerBuilder.forPort(0)
                .addService(new CollectorServiceGrpc.CollectorServiceImplBase() {
                    @Override
                    public void fetchDeals(FetchDealsRequest req, StreamObserver<FetchDealsResponse> responseObserver) {
                        responseObserver.onNext(FetchDealsResponse.newBuilder()
                                .addDeals(Deal.newBuilder()
                                        .setStoreName("Steam")
                                        .setTitle(req.getGameTitle())
                                        .setSalePrice(19.99)
                                        .setDiscountPercent(75)
                                        .setDealUrl("https://store.steampowered.com")
                                        .build())
                                .build());
                        responseObserver.onCompleted();
                    }
                })
                .build()
                .start();

        ManagedChannel channel = ManagedChannelBuilder.forAddress("localhost", server.getPort())
                .usePlaintext()
                .build();

        GrpcDealCollectorAdapter adapter = new GrpcDealCollectorAdapter();
        Field stubField = GrpcDealCollectorAdapter.class.getDeclaredField("stub");
        stubField.setAccessible(true);
        stubField.set(adapter, CollectorServiceGrpc.newBlockingStub(channel));

        // 1. Servidor gRPC no ar
        List<ExternalDeal> deals = adapter.fetchDealsForTitle("Celeste");
        assertEquals(1, deals.size());
        assertEquals("Steam", deals.get(0).storeName());

        // 2. Servidor gRPC parado -> Fallback gracioso sem lancar excecao
        server.shutdownNow();
        channel.shutdownNow();
        List<ExternalDeal> fallbackDeals = adapter.fetchDealsForTitle("Celeste");
        assertTrue(fallbackDeals.isEmpty());
    }
}