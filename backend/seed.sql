BEGIN;

TRUNCATE TABLE
    order_events,
    order_items,
    orders,
    cart_items,
    carts,
    outbox_emails,
    inventory,
    product_attribute_values,
    category_attributes,
    attributes,
    products,
    categories,
    departments,
    users
RESTART IDENTITY CASCADE;

INSERT INTO departments (name, description)
VALUES
    ('Accommodations', 'Hotels and lodging'),
    ('Experiences', 'Tours and activities');

INSERT INTO categories (department_id, name, parent_id)
VALUES
    ((SELECT id FROM departments WHERE name='Accommodations'), 'Hotels', NULL),
    ((SELECT id FROM departments WHERE name='Accommodations'), 'Apartments', NULL),
    ((SELECT id FROM departments WHERE name='Experiences'), 'Tours', NULL),
    ((SELECT id FROM departments WHERE name='Experiences'), 'Wellness', NULL);

INSERT INTO categories (department_id, name, parent_id)
VALUES
    ((SELECT id FROM departments WHERE name='Accommodations'), 'Boutique', (SELECT id FROM categories WHERE name='Hotels')),
    ((SELECT id FROM departments WHERE name='Accommodations'), '3 Star', (SELECT id FROM categories WHERE name='Hotels')),
    ((SELECT id FROM departments WHERE name='Accommodations'), '4 Star', (SELECT id FROM categories WHERE name='Hotels')),
    ((SELECT id FROM departments WHERE name='Accommodations'), '5 Star', (SELECT id FROM categories WHERE name='Hotels'));

INSERT INTO attributes (name, data_type, unit)
VALUES
    ('Beds', 'number', NULL),
    ('Guests', 'number', NULL),
    ('Breakfast Included', 'bool', NULL),
    ('WiFi', 'bool', NULL),
    ('Area', 'number', 'sqm'),
    ('View', 'string', NULL);

INSERT INTO category_attributes (category_id, attribute_id, is_required, filterable)
VALUES
    ((SELECT id FROM categories WHERE name='Hotels'), (SELECT id FROM attributes WHERE name='Beds'), true, true),
    ((SELECT id FROM categories WHERE name='Hotels'), (SELECT id FROM attributes WHERE name='Guests'), true, true),
    ((SELECT id FROM categories WHERE name='Hotels'), (SELECT id FROM attributes WHERE name='Breakfast Included'), false, true),
    ((SELECT id FROM categories WHERE name='Hotels'), (SELECT id FROM attributes WHERE name='WiFi'), false, true),
    ((SELECT id FROM categories WHERE name='Hotels'), (SELECT id FROM attributes WHERE name='Area'), false, true),
    ((SELECT id FROM categories WHERE name='Hotels'), (SELECT id FROM attributes WHERE name='View'), false, true);

INSERT INTO products (category_id, name, description, base_price, currency, image_url, specs, active)
VALUES
    ((SELECT id FROM categories WHERE name='Boutique'), 'Kala Boutique Hotel - Standard Room',
     'Cozy boutique room in the city center.', 79.00, 'EUR',
     'https://images.unsplash.com/photo-1505691938895-1758d7feb511?auto=format&fit=crop&w=1200&q=80',
     'Queen bed;City view;Free WiFi',
     true),
    ((SELECT id FROM categories WHERE name='4 Star'), 'Kala Grand Hotel - Deluxe Room',
     'Spacious room with balcony and premium amenities.', 119.00, 'EUR',
     'https://images.unsplash.com/photo-1505691938895-1758d7feb511?auto=format&fit=crop&w=1200&q=80',
     'King bed;Balcony;Breakfast included',
     true),
    ((SELECT id FROM categories WHERE name='5 Star'), 'Kala Signature Hotel - Suite',
     'Luxury suite with panoramic view and lounge area.', 189.00, 'EUR',
     'https://images.unsplash.com/photo-1500530855697-b586d89ba3ee?auto=format&fit=crop&w=1200&q=80',
     'King bed;Panoramic view;Breakfast included',
     true),
    ((SELECT id FROM categories WHERE name='Apartments'), 'Kala Apartments - Family Studio',
     'Family studio with kitchenette and extra space.', 99.00, 'EUR',
     'https://images.unsplash.com/photo-1505691723518-36a5ac3be353?auto=format&fit=crop&w=1200&q=80',
     '2 beds;Kitchenette;Free WiFi',
     true),
    ((SELECT id FROM categories WHERE name='Tours'), 'Old Town Walking Tour',
     'Guided tour through the historic center.', 25.00, 'EUR',
     'https://images.unsplash.com/photo-1500534314209-a25ddb2bd429?auto=format&fit=crop&w=1200&q=80',
     'Duration 2h;Small groups',
     true),
    ((SELECT id FROM categories WHERE name='Wellness'), 'Spa Access - Day Pass',
     'Full day access to spa and thermal area.', 35.00, 'EUR',
     'https://images.unsplash.com/photo-1501004318641-b39e6451bec6?auto=format&fit=crop&w=1200&q=80',
     'Sauna;Pool;Relax area',
     true);

INSERT INTO inventory (product_id, qty_available)
VALUES
    ((SELECT id FROM products WHERE name='Kala Boutique Hotel - Standard Room'), 10),
    ((SELECT id FROM products WHERE name='Kala Grand Hotel - Deluxe Room'), 8),
    ((SELECT id FROM products WHERE name='Kala Signature Hotel - Suite'), 4),
    ((SELECT id FROM products WHERE name='Kala Apartments - Family Studio'), 6),
    ((SELECT id FROM products WHERE name='Old Town Walking Tour'), 30),
    ((SELECT id FROM products WHERE name='Spa Access - Day Pass'), 20);

INSERT INTO product_attribute_values (product_id, attribute_id, value_number, value_bool, value_string)
VALUES
    ((SELECT id FROM products WHERE name='Kala Boutique Hotel - Standard Room'), (SELECT id FROM attributes WHERE name='Beds'), 1, NULL, NULL),
    ((SELECT id FROM products WHERE name='Kala Boutique Hotel - Standard Room'), (SELECT id FROM attributes WHERE name='Guests'), 2, NULL, NULL),
    ((SELECT id FROM products WHERE name='Kala Boutique Hotel - Standard Room'), (SELECT id FROM attributes WHERE name='Breakfast Included'), NULL, false, NULL),
    ((SELECT id FROM products WHERE name='Kala Boutique Hotel - Standard Room'), (SELECT id FROM attributes WHERE name='WiFi'), NULL, true, NULL),
    ((SELECT id FROM products WHERE name='Kala Boutique Hotel - Standard Room'), (SELECT id FROM attributes WHERE name='Area'), 22, NULL, NULL),
    ((SELECT id FROM products WHERE name='Kala Boutique Hotel - Standard Room'), (SELECT id FROM attributes WHERE name='View'), NULL, NULL, 'City'),

    ((SELECT id FROM products WHERE name='Kala Grand Hotel - Deluxe Room'), (SELECT id FROM attributes WHERE name='Beds'), 1, NULL, NULL),
    ((SELECT id FROM products WHERE name='Kala Grand Hotel - Deluxe Room'), (SELECT id FROM attributes WHERE name='Guests'), 2, NULL, NULL),
    ((SELECT id FROM products WHERE name='Kala Grand Hotel - Deluxe Room'), (SELECT id FROM attributes WHERE name='Breakfast Included'), NULL, true, NULL),
    ((SELECT id FROM products WHERE name='Kala Grand Hotel - Deluxe Room'), (SELECT id FROM attributes WHERE name='WiFi'), NULL, true, NULL),
    ((SELECT id FROM products WHERE name='Kala Grand Hotel - Deluxe Room'), (SELECT id FROM attributes WHERE name='Area'), 30, NULL, NULL),
    ((SELECT id FROM products WHERE name='Kala Grand Hotel - Deluxe Room'), (SELECT id FROM attributes WHERE name='View'), NULL, NULL, 'Park'),

    ((SELECT id FROM products WHERE name='Kala Signature Hotel - Suite'), (SELECT id FROM attributes WHERE name='Beds'), 1, NULL, NULL),
    ((SELECT id FROM products WHERE name='Kala Signature Hotel - Suite'), (SELECT id FROM attributes WHERE name='Guests'), 3, NULL, NULL),
    ((SELECT id FROM products WHERE name='Kala Signature Hotel - Suite'), (SELECT id FROM attributes WHERE name='Breakfast Included'), NULL, true, NULL),
    ((SELECT id FROM products WHERE name='Kala Signature Hotel - Suite'), (SELECT id FROM attributes WHERE name='WiFi'), NULL, true, NULL),
    ((SELECT id FROM products WHERE name='Kala Signature Hotel - Suite'), (SELECT id FROM attributes WHERE name='Area'), 45, NULL, NULL),
    ((SELECT id FROM products WHERE name='Kala Signature Hotel - Suite'), (SELECT id FROM attributes WHERE name='View'), NULL, NULL, 'Panoramic'),

    ((SELECT id FROM products WHERE name='Kala Apartments - Family Studio'), (SELECT id FROM attributes WHERE name='Beds'), 2, NULL, NULL),
    ((SELECT id FROM products WHERE name='Kala Apartments - Family Studio'), (SELECT id FROM attributes WHERE name='Guests'), 4, NULL, NULL),
    ((SELECT id FROM products WHERE name='Kala Apartments - Family Studio'), (SELECT id FROM attributes WHERE name='Breakfast Included'), NULL, false, NULL),
    ((SELECT id FROM products WHERE name='Kala Apartments - Family Studio'), (SELECT id FROM attributes WHERE name='WiFi'), NULL, true, NULL),
    ((SELECT id FROM products WHERE name='Kala Apartments - Family Studio'), (SELECT id FROM attributes WHERE name='Area'), 38, NULL, NULL),
    ((SELECT id FROM products WHERE name='Kala Apartments - Family Studio'), (SELECT id FROM attributes WHERE name='View'), NULL, NULL, 'Courtyard');

INSERT INTO users (email, password_hash, name, role)
VALUES
    ('admin@example.com', '$2a$10$N8U0H0YI8Iey4m3Q9D0KFeA2L8QivXrIYzT1sBoO8o.B0JwzI8o9y', 'Admin', 'ADMIN');

COMMIT;
