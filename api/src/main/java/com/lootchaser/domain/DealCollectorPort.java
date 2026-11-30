package com.lootchaser.domain;

import java.util.List;

public interface DealCollectorPort {
    List<ExternalDeal> fetchDealsForTitle(String gameTitle);
}