package com.lootchaser.infraestructure.grpc;

import com.lootchaser.domain.DealCollectorPort;
import com.lootchaser.domain.ExternalDeal;
import com.lootchaser.grpc.collector.v1.CollectorServiceGrpc;
import com.lootchaser.grpc.collector.v1.FetchDealsRequest;
import com.lootchaser.grpc.collector.v1.FetchDealsResponse;
import io.grpc.StatusRuntimeException;
import io.quarkus.grpc.GrpcClient;
import jakarta.enterprise.context.ApplicationScoped;
import org.jboss.logging.Logger;

import java.util.Collections;
import java.util.List;
import java.util.concurrent.TimeUnit;

@ApplicationScoped
public class GrpcDealCollectorAdapter implements DealCollectorPort {

    private static final Logger LOG = Logger.getLogger(GrpcDealCollectorAdapter.class);

    @GrpcClient("collector")
    CollectorServiceGrpc.CollectorServiceBlockingStub stub;

    @Override
    public List<ExternalDeal> fetchDealsForTitle(String gameTitle) {
        try {
            FetchDealsResponse response = stub
                    .withDeadlineAfter(2, TimeUnit.SECONDS)
                    .fetchDeals(FetchDealsRequest.newBuilder().setGameTitle(gameTitle).build());

            return response.getDealsList().stream()
                    .map(d -> new ExternalDeal(
                            d.getStoreName(),
                            d.getTitle(),
                            d.getSalePrice(),
                            d.getDiscountPercent(),
                            d.getDealUrl()))
                    .toList();
        } catch (StatusRuntimeException e) {
            LOG.warnf("Servico Go indisponivel ou excedeu o prazo (%s) ao buscar '%s'. Respondendo com degradacao graciosa.",
                    e.getStatus().getCode(), gameTitle);
            return Collections.emptyList();
        } catch (Exception e) {
            LOG.warnf("Erro inesperado ao chamar servico Go para '%s': %s", gameTitle, e.getMessage());
            return Collections.emptyList();
        }
    }
}