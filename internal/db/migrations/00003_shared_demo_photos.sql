-- +goose Up
-- Las fotos del paquete de demo (claves "demo/…") las comparten varios autos:
-- la unicidad de la clave se mantiene solo para las fotos subidas.
-- SQLite no permite quitar un UNIQUE con ALTER TABLE, así que se reconstruye.
CREATE TABLE vehicle_photos_new (
    id         INTEGER PRIMARY KEY,
    vehicle_id INTEGER NOT NULL REFERENCES vehicles (id) ON DELETE CASCADE,
    key        TEXT    NOT NULL,          -- prefijo en storage, ej. "v/12/9f3c..."
    width      INTEGER NOT NULL,
    height     INTEGER NOT NULL,
    position   INTEGER NOT NULL DEFAULT 0, -- 0 = portada
    alt        TEXT    NOT NULL DEFAULT '',
    created_at TEXT    NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
);
INSERT INTO vehicle_photos_new SELECT id, vehicle_id, key, width, height, position, alt, created_at FROM vehicle_photos;
DROP TABLE vehicle_photos;
ALTER TABLE vehicle_photos_new RENAME TO vehicle_photos;
CREATE INDEX vehicle_photos_vehicle_idx ON vehicle_photos (vehicle_id, position);
CREATE UNIQUE INDEX vehicle_photos_key_idx ON vehicle_photos (key) WHERE key NOT LIKE 'demo/%';

-- +goose Down
DELETE FROM vehicle_photos WHERE key LIKE 'demo/%';
DROP INDEX vehicle_photos_key_idx;
CREATE UNIQUE INDEX vehicle_photos_key_idx ON vehicle_photos (key);
