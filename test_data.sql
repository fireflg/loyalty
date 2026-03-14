INSERT INTO users (login, password_hash) VALUES
                                             ('alice', 'hash_alice'),
                                             ('bob', 'hash_bob'),
                                             ('carol', 'hash_carol');

INSERT INTO points_balance (user_id, balance) VALUES
                                                  (1, 1000),
                                                  (2, 500),
                                                  (3, 0);

INSERT INTO orders (user_id, number, status, accrual) VALUES
-- Пользователь Alice
(1, '12345678901', 'NEW', NULL),
(1, '12345678902', 'PROCESSED', 150.00),
(1, '12345678903', 'INVALID', 0),
-- Пользователь Bob
(2, '22345678901', 'NEW', NULL),
(2, '22345678902', 'PROCESSED', 75.50),
-- Пользователь Carol
(3, '32345678901', 'PROCESSED', 200.00);