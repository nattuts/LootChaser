# ADR 002: Adoção de Microsserviço Coletor em Go com Comunicação gRPC e Fallback Gracioso

* **Status:** Aceito
* **Data:** 2026-11-30
* **Decisores:** Nathalia Emmily Floripes Castro

## Contexto

O sistema **LootChaser** centraliza o catálogo de lojas e jogos digitais em uma API principal desenvolvida em Java 21 com Quarkus (`api/`). Para enriquecer os dados cadastrados no banco relacional com preços e descontos em tempo real provenientes de APIs públicas externas (como a vitrine da Steam), surgiu a necessidade de realizar consultas HTTP concorrentes, normalização de valores e deduplicação de ofertas sem bloquear as threads de requisição da API principal nem acoplar regras de scraping ao domínio central.

Além disso, como APIs externas de lojas estão sujeitas a latência variável, limites de taxa (*rate limiting*) e indisponibilidade temporária, a consulta de ofertas externas não pode comprometer a disponibilidade do catálogo principal do LootChaser.

## Decisão

Implementar um segundo serviço independente em **Go** (`services/`), responsável exclusivamente pela coleta, normalização e deduplicação de ofertas externas, comunicando-se com a API Quarkus via **gRPC** sobre HTTP/2 com contrato definido em Protocol Buffers (`proto/lootchaser/collector/v1/collector.proto`).

Foram estabelecidas as seguintes diretrizes técnicas:
1. **Separação de responsabilidades (Ports & Adapters):** A API Quarkus define a porta de domínio `DealCollectorPort` e a implementa por meio do adaptador `GrpcDealCollectorAdapter`, isolando o domínio das bibliotecas de rede e geração de stubs gRPC.
2. **Idempotência e deduplicação:** O coletor em Go deduplica ofertas por chave normalizada (`store + external_id`) antes de retornar a resposta, mantendo cada chamada livre de efeitos colaterais no banco da API.
3. **Timeout e degradação graciosa:** O cliente gRPC no Quarkus aplica prazo máximo (*deadline*) curto para chamadas remotas. Caso o coletor esteja indisponível (`Status.Code.UNAVAILABLE`), exceda o tempo limite (`DEADLINE_EXCEEDED`) ou falhe na consulta externa, o adaptador registra o alerta em log estruturado e retorna uma lista vazia, fazendo com que `GET /games/{id}/deals` responda `HTTP 200` com os dados locais do jogo e `"collectorStatus": "DEGRADED_OR_EMPTY"`.

## Alternativas Consideradas

* **Executar chamadas HTTP externas diretamente dentro da API Quarkus:** Rejeitada por misturar lógica de integração/parsing de vitrines externas com o núcleo transacional JPA/Hibernate e dificultar o isolamento de falhas e testes independentes.
* **Comunicação via REST/JSON entre Quarkus e Go:** Rejeitada em favor de gRPC/Protobuf por oferecer contrato fortemente tipado compartilhado entre Java e Go, menor sobrecarga de serialização e suporte nativo a *deadlines* e *health checks* padronizados (`grpc.health.v1.Health`).
* **Mensageria assíncrona (RabbitMQ/Kafka):** Rejeitada para o escopo atual por exigir infraestrutura adicional (brokers) inviável dentro das restrições de memória dos planos gratuitos de implantação em nuvem.

## Consequências

* **Positivas:** Isolamento claro entre catálogo transacional (Java/Quarkus) e coleta concorrente (Go); contrato único versionado via `.proto`; resiliência comprovada quando o coletor está fora do ar (ambiente de nuvem gratuito) ou sob falha de rede.
* **Negativas:** Necessidade de manter duas cadeias de build (Maven/JDK 21 e Go 1.23) no pipeline de CI e na orquestração local com Docker Compose, além de sincronizar a geração de código Protobuf entre os dois diretórios.