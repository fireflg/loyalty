CREATE TABLE users (
   id BIGSERIAL PRIMARY KEY,
   login VARCHAR(255) NOT NULL UNIQUE,
   password_hash TEXT NOT NULL
);

CREATE TABLE orders (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL
        REFERENCES users(id) ON DELETE CASCADE,
    number TEXT NOT NULL UNIQUE,
    status VARCHAR(20) NOT NULL,
    accrual NUMERIC(10,2),
    uploaded_at TIMESTAMP NOT NULL DEFAULT now()
);

CREATE TABLE withdrawals (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL,
    order_number TEXT NOT NULL,
    sum NUMERIC NOT NULL,
    processed_at TIMESTAMP NOT NULL DEFAULT now()
);