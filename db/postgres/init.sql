BEGIN;

CREATE TABLE IF NOT EXISTS events (
    id BIGSERIAL PRIMARY KEY,
    performer_id BIGINT NOT NULL,
    venue_id BIGINT NOT NULL,
    name VARCHAR(255) NOT NULL,
    date_start TIMESTAMPTZ NOT NULL,
    is_sold_out BOOLEAN DEFAULT FALSE,
    date_post TIMESTAMPTZ NOT NULL,
    date_sale_start TIMESTAMPTZ NOT NULL,
    max_price_cof DOUBLE PRECISION NOT NULL,
    min_price_cof DOUBLE PRECISION NOT NULL
);

CREATE TABLE IF NOT EXISTS tickets (
    id BIGSERIAL PRIMARY KEY,
    event_id BIGINT NOT NULL REFERENCES events(id) ON DELETE CASCADE,
    venue_id BIGINT NOT NULL,
    sector_name VARCHAR(100) NOT NULL,
    row_no INT NOT NULL,
    seat_no INT NOT NULL,
    price BIGINT NOT NULL,
    status VARCHAR(50) NOT NULL DEFAULT 'created',
    user_id BIGINT DEFAULT NULL,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_tickets_event_status ON tickets(event_id, status);

COMMIT;

DO $$
BEGIN
  IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'event_service') THEN
    EXECUTE 'ALTER ROLE event_service WITH REPLICATION';
  END IF;
END$$;

