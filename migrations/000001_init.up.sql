CREATE TABLE IF NOT EXISTS items
(
    id          SERIAL PRIMARY KEY,
    amount      DECIMAL(12, 2) NOT NULL CHECK (amount >= 0),
    date        DATE           NOT NULL,
    category    VARCHAR(100)   NOT NULL,
    description TEXT
);

CREATE INDEX idx_items_date ON items (date);
CREATE INDEX idx_items_category ON items (category);