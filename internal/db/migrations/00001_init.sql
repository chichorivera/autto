-- +goose Up
-- Esquema inicial de Autto v0.1: usuarios, ajustes, catálogo y fotos.

CREATE TABLE users (
    id            INTEGER PRIMARY KEY,
    email         TEXT    NOT NULL UNIQUE COLLATE NOCASE,
    name          TEXT    NOT NULL,
    password_hash TEXT    NOT NULL,
    role          TEXT    NOT NULL CHECK (role IN ('admin', 'vendedor')),
    created_at    TEXT    NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    updated_at    TEXT    NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
);

CREATE TABLE sessions (
    token_hash TEXT    PRIMARY KEY,
    user_id    INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    expires_at TEXT    NOT NULL,
    created_at TEXT    NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
);
CREATE INDEX sessions_user_idx ON sessions (user_id);

-- Ajustes del sitio como pares clave → JSON.
CREATE TABLE settings (
    key        TEXT PRIMARY KEY,
    value      TEXT NOT NULL,
    updated_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
);

CREATE TABLE brands (
    id   INTEGER PRIMARY KEY,
    name TEXT    NOT NULL UNIQUE COLLATE NOCASE,
    slug TEXT    NOT NULL UNIQUE
);

CREATE TABLE models (
    id       INTEGER PRIMARY KEY,
    brand_id INTEGER NOT NULL REFERENCES brands (id) ON DELETE CASCADE,
    name     TEXT    NOT NULL COLLATE NOCASE,
    slug     TEXT    NOT NULL,
    UNIQUE (brand_id, slug)
);

CREATE TABLE vehicles (
    id               INTEGER PRIMARY KEY,
    slug             TEXT    NOT NULL,
    brand_id         INTEGER NOT NULL REFERENCES brands (id),
    model_id         INTEGER NOT NULL REFERENCES models (id),
    version          TEXT    NOT NULL DEFAULT '',
    year             INTEGER NOT NULL CHECK (year BETWEEN 1950 AND 2100),
    km               INTEGER NOT NULL DEFAULT 0 CHECK (km >= 0),
    price            INTEGER NOT NULL CHECK (price >= 0),          -- CLP, sin decimales
    price_uf         REAL,                                          -- opcional
    fuel             TEXT    NOT NULL DEFAULT 'bencina'
                     CHECK (fuel IN ('bencina', 'diesel', 'hibrido', 'electrico', 'gas')),
    transmission     TEXT    NOT NULL DEFAULT 'manual'
                     CHECK (transmission IN ('manual', 'automatica')),
    body             TEXT    NOT NULL DEFAULT 'sedan'
                     CHECK (body IN ('sedan', 'hatchback', 'suv', 'camioneta', 'station', 'coupe', 'convertible', 'furgon', 'minivan')),
    drivetrain       TEXT    NOT NULL DEFAULT '4x2' CHECK (drivetrain IN ('4x2', '4x4', 'awd')),
    color            TEXT    NOT NULL DEFAULT '',
    doors            INTEGER NOT NULL DEFAULT 5,
    engine_cc        INTEGER NOT NULL DEFAULT 0,
    plate            TEXT    NOT NULL DEFAULT '',
    plate_visibility TEXT    NOT NULL DEFAULT 'oculta'
                     CHECK (plate_visibility IN ('oculta', 'parcial', 'visible')),
    description      TEXT    NOT NULL DEFAULT '',
    equipment        TEXT    NOT NULL DEFAULT '[]',                 -- JSON: ["Aire acondicionado", ...]
    status           TEXT    NOT NULL DEFAULT 'borrador'
                     CHECK (status IN ('borrador', 'disponible', 'reservado', 'vendido')),
    featured         INTEGER NOT NULL DEFAULT 0 CHECK (featured IN (0, 1)),
    published_at     TEXT,
    sold_at          TEXT,
    ml_item_id       TEXT UNIQUE,
    ml_synced_at     TEXT,
    locked_fields    TEXT    NOT NULL DEFAULT '[]',                 -- JSON: campos que el sync de ML no sobrescribe
    created_at       TEXT    NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    updated_at       TEXT    NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
);
CREATE INDEX vehicles_status_idx ON vehicles (status, published_at DESC);
CREATE INDEX vehicles_brand_model_idx ON vehicles (brand_id, model_id);
CREATE INDEX vehicles_price_idx ON vehicles (price);

CREATE TABLE vehicle_photos (
    id         INTEGER PRIMARY KEY,
    vehicle_id INTEGER NOT NULL REFERENCES vehicles (id) ON DELETE CASCADE,
    key        TEXT    NOT NULL UNIQUE,   -- prefijo en storage, ej. "v/12/9f3c..."
    width      INTEGER NOT NULL,
    height     INTEGER NOT NULL,
    position   INTEGER NOT NULL DEFAULT 0, -- 0 = portada
    alt        TEXT    NOT NULL DEFAULT '',
    created_at TEXT    NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
);
CREATE INDEX vehicle_photos_vehicle_idx ON vehicle_photos (vehicle_id, position);

-- +goose Down
DROP TABLE vehicle_photos;
DROP TABLE vehicles;
DROP TABLE models;
DROP TABLE brands;
DROP TABLE settings;
DROP TABLE sessions;
DROP TABLE users;
