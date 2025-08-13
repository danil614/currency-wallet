-- Инициализация схемы и тестовые данные
CREATE TABLE IF NOT EXISTS exchange_rates(
                                             from_currency TEXT NOT NULL,
                                             to_currency   TEXT NOT NULL,
                                             rate          REAL NOT NULL,
                                             PRIMARY KEY (from_currency, to_currency)
    );

-- базовые пары USD / EUR / RUB
INSERT INTO exchange_rates (from_currency, to_currency, rate) VALUES
                                                                  ('USD','RUB',90.12),
                                                                  ('USD','EUR',0.91),

                                                                  ('EUR','RUB',98.33),
                                                                  ('EUR','USD',1.10),

                                                                  ('RUB','USD',0.0111),
                                                                  ('RUB','EUR',0.0102)
    ON CONFLICT (from_currency, to_currency) DO NOTHING;

CREATE TABLE IF NOT EXISTS users (
                                     id SERIAL PRIMARY KEY,
                                     username TEXT UNIQUE NOT NULL,
                                     email TEXT UNIQUE NOT NULL,
                                     password TEXT NOT NULL,
                                     created_at TIMESTAMP NOT NULL DEFAULT now()
    );
CREATE TABLE IF NOT EXISTS balances (
                                        user_id BIGINT PRIMARY KEY,
                                        usd NUMERIC NOT NULL DEFAULT 0,
                                        rub NUMERIC NOT NULL DEFAULT 0,
                                        eur NUMERIC NOT NULL DEFAULT 0,
                                        CONSTRAINT fk_user FOREIGN KEY(user_id) REFERENCES users(id) ON DELETE CASCADE
    );