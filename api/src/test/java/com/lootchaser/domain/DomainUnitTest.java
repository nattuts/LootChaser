package com.lootchaser.domain;

import org.junit.jupiter.api.Test;
import java.time.OffsetDateTime;
import java.util.*;

import static org.junit.jupiter.api.Assertions.*;

class DomainUnitTest {

    static class InMemoryStoreRepository implements StoreRepository {
        private final Map<Long, Store> db = new HashMap<>();
        private long seq = 1;

        @Override
        public List<Store> listAll(int pageID, int pageSize, String nameFilter) {
            return db.values().stream()
                    .filter(s -> nameFilter == null || s.name().toLowerCase().contains(nameFilter.toLowerCase()))
                    .skip((long) pageID * pageSize)
                    .limit(pageSize)
                    .toList();
        }

        @Override
        public Optional<Store> findById(Long id) { return Optional.ofNullable(db.get(id)); }

        @Override
        public Store save(Store store) {
            Store saved = new Store(seq++, store.name(), store.domain(), store.baseURL(), OffsetDateTime.now());
            db.put(saved.id(), saved);
            return saved;
        }

        @Override
        public Store update(Long id, Store store) {
            if (!db.containsKey(id)) return null;
            Store updated = new Store(id, store.name(), store.domain(), store.baseURL(), db.get(id).createdAt());
            db.put(id, updated);
            return updated;
        }

        @Override
        public boolean deleteById(Long id) { return db.remove(id) != null; }
    }

    @Test
    void shouldSaveFilterAndPaginateStoresInMemory() {
        StoreRepository repo = new InMemoryStoreRepository();
        repo.save(new Store(null, "Steam", "steampowered.com", "https://store.steampowered.com", null));
        repo.save(new Store(null, "Epic Games", "epicgames.com", "https://store.epicgames.com", null));

        assertEquals(1, repo.listAll(0, 10, "steam").size());
        assertEquals(1, repo.listAll(0, 1, null).size());
        assertTrue(repo.deleteById(1L));
        assertTrue(repo.findById(1L).isEmpty());
    }
}
