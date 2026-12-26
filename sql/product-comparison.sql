-- Same sample product as mongo/products-practice.js and redis/command-sheet.md
CREATE TABLE IF NOT EXISTS practice.products (
    product_id integer PRIMARY KEY,
    name text NOT NULL,
    category text NOT NULL,
    price numeric(10, 2) NOT NULL,
    stock integer NOT NULL
);

INSERT INTO practice.products (product_id, name, category, price, stock)
VALUES (102, 'Pen', 'Stationery', 2.00, 50)
ON CONFLICT (product_id) DO UPDATE
SET name = EXCLUDED.name,
    category = EXCLUDED.category,
    price = EXCLUDED.price,
    stock = EXCLUDED.stock;

SELECT * FROM practice.products WHERE product_id = 102;
