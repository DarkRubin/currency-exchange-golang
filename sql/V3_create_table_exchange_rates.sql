CREATE TABLE exchange_rates (
    id INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
    base_currency_id INTEGER NOT NULL REFERENCES currencies(id) ON DELETE CASCADE,
    target_currency_id INTEGER NOT NULL REFERENCES currencies(id) ON DELETE CASCADE,
    rate REAL(6, 6) NOT NULL CHECK ( rate > 0 ),
    UNIQUE(base_currency_id, target_currency_id)
);