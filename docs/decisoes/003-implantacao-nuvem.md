# ADR 003: Estratégia de Implantação em Nuvem com Render (Docker) e Neon (PostgreSQL Serverless)

* **Status:** Aceito
* **Data:** 2026-11-30
* **Decisores:** Nathalia Emmily Floripes Castro

## Contexto

Para cumprir o requisito de disponibilizar o sistema funcional em ambiente público na nuvem sem custos de infraestrutura, foi necessário escolher uma plataforma de hospedagem para o contêiner da API Quarkus e um serviço de banco de dados PostgreSQL persistente, garantindo compatibilidade com as migrações automáticas do Flyway e isolamento seguro de credenciais.

As restrições observadas nos planos gratuitos de nuvem incluem:
* Limite de memória RAM por contêiner (512 MB no plano gratuito do Render), o que inviabiliza hospedar múltiplos serviços pesados na mesma instância gratuita;
* Suspensão automática (*cold start*) do banco de dados após períodos de inatividade;
* Proibição de versionar senhas ou cadeias de conexão no repositório Git.

## Decisão

Adotar uma arquitetura híbrida de implantação:
1. **Ambiente Completo Local (`compose.yaml`):** Orquestra os três contêineres (`postgres`, `collector` em Go e `api` em Quarkus) com *healthchecks* encadeados (`depends_on: condition: service_healthy`), permitindo execução reproduzível de todo o ecossistema com um único comando (`docker compose up --build`).
2. **Ambiente Público em Nuvem (Render + Neon):**
   * **Banco de Dados:** PostgreSQL gerenciado na nuvem no **Neon** (`neon.tech`), com SSL obrigatório (`sslmode=require`) e execução automática das migrações Flyway na inicialização da aplicação.
   * **Aplicação Web:** Serviço Docker hospedado no **Render** (`render.com`), construído via multi-stage build (`api/Dockerfile` com Eclipse Temurin 21 JRE Alpine), recebendo todas as credenciais (`DB_URL`, `DB_USER`, `DB_PASSWORD`) e parâmetros de conexão exclusivamente por variáveis de ambiente da plataforma.
   * **Tolerância a Cold Start e Degradação Graciosa:** Ajuste de timeout de aquisição de conexão JDBC (`QUARKUS_DATASOURCE_JDBC_ACQUISITION_TIMEOUT=30`) para suportar a reativação do banco *serverless* do Neon, combinado ao fallback gRPC da API Quarkus, que mantém todos os endpoints REST e a documentação OpenAPI/Swagger operacionais mesmo sem o contêiner auxiliar Go implantado na nuvem gratuita.

## Alternativas Consideradas

* **Banco de dados embutido em memória (H2) na nuvem:** Rejeitada por não persistir dados entre reinicializações do contêiner e por divergir do PostgreSQL utilizado em desenvolvimento e testes.
* **Hospedar API Quarkus, Coletor Go e PostgreSQL em uma única VM gratuita:** Rejeitada pela complexidade de configuração manual de rede/TLS e pelo risco de estouro de memória RAM durante builds ou picos de uso da JVM.
* **Deploy sem Docker (buildpack direto no Render):** Rejeitada porque o build multi-stage em `api/Dockerfile` garante exatamente o mesmo artefato `quarkus-run.jar` validado localmente e no CI.

## Consequências

* **Positivas:** URL pública HTTPS ativa (`https://lootchaser-api.onrender.com`), banco relacional persistente com migrações versionadas pelo Flyway, zero segredos expostos no código-fonte e paridade entre o ambiente local e o ambiente de produção.
* **Negativas:** A primeira requisição após período de ociosidade no plano gratuito sofre latência adicional (*cold start* do Render e do Neon), e as consultas ao endpoint `/games/{id}/deals` operam em modo degradado (`DEGRADED_OR_EMPTY`) no ambiente público até que o serviço Go seja implantado em instância dedicada.