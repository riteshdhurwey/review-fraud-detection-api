CREATE TABLE reviews (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    event_id      VARCHAR(255) NOT NULL UNIQUE,
    user_id       UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    product_id    UUID NOT NULL REFERENCES products(id) ON DELETE RESTRICT,
    rating        SMALLINT NOT NULL CHECK (rating BETWEEN 1 AND 5),
    review_text   TEXT,
    ip_address    INET,
    submitted_at  TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_reviews_user_id ON reviews(user_id, submitted_at);
CREATE INDEX idx_reviews_product_id ON reviews(product_id, submitted_at);
CREATE INDEX idx_reviews_event_id ON reviews(event_id);