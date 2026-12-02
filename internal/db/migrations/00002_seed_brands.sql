-- +goose Up
-- Marcas y modelos más vendidos en el mercado chileno. Son editables desde el admin.

INSERT INTO brands (name, slug) VALUES
    ('Audi', 'audi'), ('BMW', 'bmw'), ('BYD', 'byd'), ('Changan', 'changan'),
    ('Chery', 'chery'), ('Chevrolet', 'chevrolet'), ('Citroën', 'citroen'),
    ('Fiat', 'fiat'), ('Ford', 'ford'), ('Geely', 'geely'), ('Great Wall', 'great-wall'),
    ('Haval', 'haval'), ('Honda', 'honda'), ('Hyundai', 'hyundai'), ('JAC', 'jac'),
    ('Jeep', 'jeep'), ('Kia', 'kia'), ('Mazda', 'mazda'), ('Mercedes-Benz', 'mercedes-benz'),
    ('MG', 'mg'), ('Mitsubishi', 'mitsubishi'), ('Nissan', 'nissan'), ('Peugeot', 'peugeot'),
    ('RAM', 'ram'), ('Renault', 'renault'), ('Subaru', 'subaru'), ('Suzuki', 'suzuki'),
    ('Toyota', 'toyota'), ('Volkswagen', 'volkswagen'), ('Volvo', 'volvo');

INSERT INTO models (brand_id, name, slug)
SELECT b.id, m.name, m.slug
FROM (
    SELECT 'audi' AS brand, 'A3' AS name, 'a3' AS slug UNION ALL
    SELECT 'audi', 'A4', 'a4' UNION ALL SELECT 'audi', 'Q3', 'q3' UNION ALL SELECT 'audi', 'Q5', 'q5' UNION ALL
    SELECT 'bmw', 'Serie 1', 'serie-1' UNION ALL SELECT 'bmw', 'Serie 3', 'serie-3' UNION ALL
    SELECT 'bmw', 'X1', 'x1' UNION ALL SELECT 'bmw', 'X3', 'x3' UNION ALL
    SELECT 'byd', 'Dolphin', 'dolphin' UNION ALL SELECT 'byd', 'Song Plus', 'song-plus' UNION ALL SELECT 'byd', 'Yuan Plus', 'yuan-plus' UNION ALL
    SELECT 'changan', 'CS35 Plus', 'cs35-plus' UNION ALL SELECT 'changan', 'CS55 Plus', 'cs55-plus' UNION ALL SELECT 'changan', 'Hunter', 'hunter' UNION ALL
    SELECT 'chery', 'Tiggo 2 Pro', 'tiggo-2-pro' UNION ALL SELECT 'chery', 'Tiggo 4 Pro', 'tiggo-4-pro' UNION ALL
    SELECT 'chery', 'Tiggo 7 Pro', 'tiggo-7-pro' UNION ALL SELECT 'chery', 'Tiggo 8 Pro', 'tiggo-8-pro' UNION ALL
    SELECT 'chevrolet', 'Sail', 'sail' UNION ALL SELECT 'chevrolet', 'Onix', 'onix' UNION ALL
    SELECT 'chevrolet', 'Tracker', 'tracker' UNION ALL SELECT 'chevrolet', 'Groove', 'groove' UNION ALL
    SELECT 'chevrolet', 'Captiva', 'captiva' UNION ALL SELECT 'chevrolet', 'Colorado', 'colorado' UNION ALL
    SELECT 'chevrolet', 'Silverado', 'silverado' UNION ALL SELECT 'chevrolet', 'Spark', 'spark' UNION ALL
    SELECT 'citroen', 'C3', 'c3' UNION ALL SELECT 'citroen', 'C4 Cactus', 'c4-cactus' UNION ALL SELECT 'citroen', 'Berlingo', 'berlingo' UNION ALL
    SELECT 'fiat', 'Mobi', 'mobi' UNION ALL SELECT 'fiat', 'Argo', 'argo' UNION ALL SELECT 'fiat', 'Strada', 'strada' UNION ALL
    SELECT 'ford', 'Ranger', 'ranger' UNION ALL SELECT 'ford', 'Territory', 'territory' UNION ALL
    SELECT 'ford', 'Explorer', 'explorer' UNION ALL SELECT 'ford', 'F-150', 'f-150' UNION ALL SELECT 'ford', 'EcoSport', 'ecosport' UNION ALL
    SELECT 'geely', 'Coolray', 'coolray' UNION ALL SELECT 'geely', 'Azkarra', 'azkarra' UNION ALL SELECT 'geely', 'GX3 Pro', 'gx3-pro' UNION ALL
    SELECT 'great-wall', 'Poer', 'poer' UNION ALL SELECT 'great-wall', 'Wingle 5', 'wingle-5' UNION ALL SELECT 'great-wall', 'Wingle 7', 'wingle-7' UNION ALL
    SELECT 'haval', 'Jolion', 'jolion' UNION ALL SELECT 'haval', 'H6', 'h6' UNION ALL
    SELECT 'honda', 'Civic', 'civic' UNION ALL SELECT 'honda', 'HR-V', 'hr-v' UNION ALL
    SELECT 'honda', 'CR-V', 'cr-v' UNION ALL SELECT 'honda', 'WR-V', 'wr-v' UNION ALL
    SELECT 'hyundai', 'Accent', 'accent' UNION ALL SELECT 'hyundai', 'Grand i10', 'grand-i10' UNION ALL
    SELECT 'hyundai', 'Creta', 'creta' UNION ALL SELECT 'hyundai', 'Tucson', 'tucson' UNION ALL
    SELECT 'hyundai', 'Santa Fe', 'santa-fe' UNION ALL SELECT 'hyundai', 'Venue', 'venue' UNION ALL SELECT 'hyundai', 'Elantra', 'elantra' UNION ALL
    SELECT 'jac', 'JS2', 'js2' UNION ALL SELECT 'jac', 'JS4', 'js4' UNION ALL SELECT 'jac', 'T8', 't8' UNION ALL
    SELECT 'jeep', 'Renegade', 'renegade' UNION ALL SELECT 'jeep', 'Compass', 'compass' UNION ALL
    SELECT 'jeep', 'Grand Cherokee', 'grand-cherokee' UNION ALL SELECT 'jeep', 'Wrangler', 'wrangler' UNION ALL
    SELECT 'kia', 'Morning', 'morning' UNION ALL SELECT 'kia', 'Rio', 'rio' UNION ALL SELECT 'kia', 'Soluto', 'soluto' UNION ALL
    SELECT 'kia', 'Sonet', 'sonet' UNION ALL SELECT 'kia', 'Seltos', 'seltos' UNION ALL
    SELECT 'kia', 'Sportage', 'sportage' UNION ALL SELECT 'kia', 'Sorento', 'sorento' UNION ALL SELECT 'kia', 'Cerato', 'cerato' UNION ALL
    SELECT 'mazda', 'Mazda 2', 'mazda-2' UNION ALL SELECT 'mazda', 'Mazda 3', 'mazda-3' UNION ALL
    SELECT 'mazda', 'CX-3', 'cx-3' UNION ALL SELECT 'mazda', 'CX-30', 'cx-30' UNION ALL
    SELECT 'mazda', 'CX-5', 'cx-5' UNION ALL SELECT 'mazda', 'BT-50', 'bt-50' UNION ALL
    SELECT 'mercedes-benz', 'Clase A', 'clase-a' UNION ALL SELECT 'mercedes-benz', 'Clase C', 'clase-c' UNION ALL
    SELECT 'mercedes-benz', 'GLA', 'gla' UNION ALL SELECT 'mercedes-benz', 'GLC', 'glc' UNION ALL
    SELECT 'mg', 'MG3', 'mg3' UNION ALL SELECT 'mg', 'ZS', 'zs' UNION ALL SELECT 'mg', 'HS', 'hs' UNION ALL SELECT 'mg', 'GT', 'gt' UNION ALL
    SELECT 'mitsubishi', 'L200', 'l200' UNION ALL SELECT 'mitsubishi', 'Outlander', 'outlander' UNION ALL
    SELECT 'mitsubishi', 'ASX', 'asx' UNION ALL SELECT 'mitsubishi', 'Montero Sport', 'montero-sport' UNION ALL
    SELECT 'nissan', 'Versa', 'versa' UNION ALL SELECT 'nissan', 'March', 'march' UNION ALL
    SELECT 'nissan', 'Kicks', 'kicks' UNION ALL SELECT 'nissan', 'Qashqai', 'qashqai' UNION ALL
    SELECT 'nissan', 'X-Trail', 'x-trail' UNION ALL SELECT 'nissan', 'Navara', 'navara' UNION ALL
    SELECT 'peugeot', '208', '208' UNION ALL SELECT 'peugeot', '2008', '2008' UNION ALL
    SELECT 'peugeot', '3008', '3008' UNION ALL SELECT 'peugeot', 'Partner', 'partner' UNION ALL
    SELECT 'ram', '700', '700' UNION ALL SELECT 'ram', '1500', '1500' UNION ALL
    SELECT 'renault', 'Kwid', 'kwid' UNION ALL SELECT 'renault', 'Duster', 'duster' UNION ALL
    SELECT 'renault', 'Oroch', 'oroch' UNION ALL SELECT 'renault', 'Koleos', 'koleos' UNION ALL
    SELECT 'subaru', 'XV', 'xv' UNION ALL SELECT 'subaru', 'Forester', 'forester' UNION ALL SELECT 'subaru', 'Outback', 'outback' UNION ALL
    SELECT 'suzuki', 'Swift', 'swift' UNION ALL SELECT 'suzuki', 'Baleno', 'baleno' UNION ALL
    SELECT 'suzuki', 'Dzire', 'dzire' UNION ALL SELECT 'suzuki', 'Vitara', 'vitara' UNION ALL
    SELECT 'suzuki', 'S-Cross', 's-cross' UNION ALL SELECT 'suzuki', 'Jimny', 'jimny' UNION ALL
    SELECT 'toyota', 'Yaris', 'yaris' UNION ALL SELECT 'toyota', 'Corolla', 'corolla' UNION ALL
    SELECT 'toyota', 'Corolla Cross', 'corolla-cross' UNION ALL SELECT 'toyota', 'RAV4', 'rav4' UNION ALL
    SELECT 'toyota', 'Hilux', 'hilux' UNION ALL SELECT 'toyota', 'Fortuner', 'fortuner' UNION ALL
    SELECT 'toyota', '4Runner', '4runner' UNION ALL SELECT 'toyota', 'Land Cruiser Prado', 'land-cruiser-prado' UNION ALL
    SELECT 'volkswagen', 'Gol', 'gol' UNION ALL SELECT 'volkswagen', 'Polo', 'polo' UNION ALL
    SELECT 'volkswagen', 'Virtus', 'virtus' UNION ALL SELECT 'volkswagen', 'T-Cross', 't-cross' UNION ALL
    SELECT 'volkswagen', 'Tiguan', 'tiguan' UNION ALL SELECT 'volkswagen', 'Amarok', 'amarok' UNION ALL
    SELECT 'volvo', 'XC40', 'xc40' UNION ALL SELECT 'volvo', 'XC60', 'xc60' UNION ALL SELECT 'volvo', 'XC90', 'xc90'
) AS m
JOIN brands b ON b.slug = m.brand;

-- +goose Down
DELETE FROM models;
DELETE FROM brands;
