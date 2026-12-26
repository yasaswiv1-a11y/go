-- PostgreSQL practice queries for practice_db.
-- Run the query sections individually in psql.

-- Inspect the schema and tables
\c practice_db
\dn
\dt practice.*
\d practice.customers
\d practice.orders

-- SELECT, WHERE and ORDER BY
SELECT customer_id, name, city
FROM practice.customers
WHERE city = 'london'
ORDER BY name;

-- Aggregates and GROUP BY
SELECT city, COUNT(*) AS customer_count
FROM practice.customers
GROUP BY city
ORDER BY customer_count DESC, city;

SELECT customer_id, COUNT(*) AS order_count, SUM(amount) AS total_amount
FROM practice.orders
GROUP BY customer_id
ORDER BY total_amount DESC;

-- INNER JOIN and LEFT JOIN
SELECT c.customer_id, c.name, o.order_id, o.amount
FROM practice.customers AS c
INNER JOIN practice.orders AS o ON o.customer_id = c.customer_id
ORDER BY c.customer_id, o.order_id;

SELECT c.customer_id, c.name, o.order_id, o.amount
FROM practice.customers AS c
LEFT JOIN practice.orders AS o ON o.customer_id = c.customer_id
ORDER BY c.customer_id, o.order_id;

-- Compare a query plan before and after adding the index
DROP INDEX IF EXISTS practice.orders_customer_idx;
EXPLAIN SELECT * FROM practice.orders WHERE customer_id = 1;
CREATE INDEX IF NOT EXISTS orders_customer_idx
ON practice.orders (customer_id);
EXPLAIN SELECT * FROM practice.orders WHERE customer_id = 1;

-- Transaction examples: run one block at a time.
BEGIN;
UPDATE practice.customers SET city = 'Temporary City' WHERE customer_id = 1;
SELECT customer_id, name, city FROM practice.customers WHERE customer_id = 1;
ROLLBACK;

BEGIN;
UPDATE practice.customers SET city = 'london' WHERE customer_id = 1;
COMMIT;

-- CRUD examples
INSERT INTO practice.customers (name, city)
VALUES ('script-demo', 'Paris')
RETURNING customer_id, name, city;

UPDATE practice.customers SET city = 'Rome' WHERE name = 'script-demo';
SELECT * FROM practice.customers WHERE name = 'script-demo';
DELETE FROM practice.customers WHERE name = 'script-demo';
