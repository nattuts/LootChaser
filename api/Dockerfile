FROM maven:3.9.9-eclipse-temurin-21 AS build
WORKDIR /workspace

COPY protos ./protos
COPY api/pom.xml ./api/pom.xml
RUN mvn -f api/pom.xml dependency:go-offline -B

COPY api/src ./api/src
RUN mvn -f api/pom.xml package -DskipTests -B

FROM eclipse-temurin:21-jre-alpine
RUN apk add --no-cache curl
WORKDIR /app
COPY --from=build /workspace/api/target/quarkus-app/lib/ ./lib/
COPY --from=build /workspace/api/target/quarkus-app/*.jar ./
COPY --from=build /workspace/api/target/quarkus-app/app/ ./app/
COPY --from=build /workspace/api/target/quarkus-app/quarkus/ ./quarkus/

EXPOSE 8080
ENTRYPOINT ["java", "-jar", "quarkus-run.jar"]