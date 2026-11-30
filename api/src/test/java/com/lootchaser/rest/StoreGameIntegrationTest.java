package com.lootchaser.rest;

import io.quarkus.test.junit.QuarkusTest;
import io.restassured.http.ContentType;
import org.junit.jupiter.api.Test;

import static io.restassured.RestAssured.given;
import static org.hamcrest.Matchers.*;

@QuarkusTest
class StoreAndGameIntegrationTest {

    @Test
    void shouldCreateStoreAndGameListPaginatedAndFetchDealsWithFallback() {
        // 1. Criar Store
        Number storeId = given()
                .contentType(ContentType.JSON)
                .body("""
                      {"name": "Steam", "domain": "store.steampowered.com", "baseUrl": "https://store.steampowered.com"}
                      """)
                .when().post("/stores")
                .then()
                .statusCode(201)
                .body("name", equalTo("Steam"))
                .extract().path("id");

        // 2. Criar Game vinculado a Store
        Number gameId = given()
                .contentType(ContentType.JSON)
                .body("""
                      {"title": "Hades", "genre": "Roguelike", "basePrice": 73.99, "storeId": %d}
                      """.formatted(storeId.longValue()))
                .when().post("/games")
                .then()
                .statusCode(201)
                .body("title", equalTo("Hades"))
                .extract().path("id");

        // 3. Paginacao e filtro
        given()
                .queryParam("page", 0)
                .queryParam("size", 5)
                .queryParam("title", "Had")
                .when().get("/games")
                .then()
                .statusCode(200)
                .body("size()", greaterThanOrEqualTo(1));

        // 4. Endpoint /games/{id}/deals responde 200 mesmo com Go desligado (degradacao graciosa)
        given()
                .when().get("/games/" + gameId.longValue() + "/deals")
                .then()
                .statusCode(200)
                .body("game.title", equalTo("Hades"))
                .body("collectorStatus", equalTo("DEGRADED_OR_EMPTY"));
    }
}