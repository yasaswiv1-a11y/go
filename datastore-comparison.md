# Datastore comparison: one product in three databases

Sample record: product 102, a Stationery Pen, price 2, stock 50.

| Datastore | How the product is represented | A good fit |
|---|---|---|
| PostgreSQL | A row in practice.products, with typed columns and a primary key | Relational data, relationships, and transactions |
| MongoDB | A document in store_db.products, with fields such as productId, name, price, and stock | Flexible documents that may have nested or changing fields |
| Redis | A string key product:102 containing JSON text. A hash can store each field separately. | Cached or short-lived values with fast key lookup and expiry |

## Observations

The product has the same logical fields in each system, while the storage shape differs. PostgreSQL uses a table schema, MongoDB a document, and Redis a key-value entry. Redis can assign a TTL so the cached value expires. PostgreSQL and MongoDB suit the main product record, while Redis can hold a temporary copy for quick access.

The product was practised in MongoDB Compass and Redis Insight. MongoDB stores a product as a document; Redis stores the JSON cache value as a string and the product fields as a hash under a separate key.
