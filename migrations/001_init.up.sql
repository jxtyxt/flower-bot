-- 1. Клиенты (верифицированные через Telegram contact)
CREATE TABLE IF NOT EXISTS clients (
    id SERIAL PRIMARY KEY,
    tg_id BIGINT UNIQUE NOT NULL,
    phone VARCHAR(20) UNIQUE NOT NULL, -- верифицированный номер из request_contact
    name VARCHAR(255),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- 2. Каталог товаров
CREATE TABLE IF NOT EXISTS products (
    id SERIAL PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    price BIGINT NOT NULL,
    description TEXT,
    photo_url TEXT,
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- 3. Промокоды (создаются ТОЛЬКО админом)
CREATE TABLE IF NOT EXISTS promo_codes (
    id SERIAL PRIMARY KEY,
    code VARCHAR(50) UNIQUE NOT NULL,
    discount_percent INTEGER NOT NULL CHECK (discount_percent > 0 AND discount_percent <= 100),
    source VARCHAR(100),
    usage_limit INTEGER,                 -- NULL = без ограничений
    usage_count INTEGER DEFAULT 0,
    min_order_amount BIGINT DEFAULT 0,   -- 0 = без минимальной суммы
    valid_until TIMESTAMP WITH TIME ZONE, -- NULL = бессрочно
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- 4. Заказы
CREATE TABLE IF NOT EXISTS orders (
    id SERIAL PRIMARY KEY,
    client_tg_id BIGINT NOT NULL REFERENCES clients(tg_id) ON DELETE RESTRICT,
    phone VARCHAR(20) NOT NULL,          -- дублируем из clients для истории заказа
    product_id INTEGER REFERENCES products(id) ON DELETE SET NULL,
    budget BIGINT,
    promo_code_id INTEGER REFERENCES promo_codes(id) ON DELETE SET NULL, -- только ОДИН промокод
    total_amount BIGINT NOT NULL,
    delivery_time TIMESTAMP WITH TIME ZONE NOT NULL,
    status VARCHAR(50) DEFAULT 'new',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- 5. Отзывы
CREATE TABLE IF NOT EXISTS reviews (
    id SERIAL PRIMARY KEY,
    client_tg_id BIGINT NOT NULL,
    client_name VARCHAR(255) NOT NULL,
    message_text TEXT NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Индексы
CREATE INDEX IF NOT EXISTS idx_orders_client_tg_id ON orders(client_tg_id);
CREATE INDEX IF NOT EXISTS idx_orders_phone ON orders(phone);
CREATE INDEX IF NOT EXISTS idx_promo_codes_code ON promo_codes(code);