package com.lootchaser.domain;

public record ExternalDeal(
    String storeName,
    String title,
    double salePrice,
    int discountPercent,
    String dealUrl
) {}

