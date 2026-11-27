INSERT INTO categories (slug, name, sort_order) VALUES ('accessories', 'اکسسوری', 8)
ON CONFLICT (slug) DO NOTHING;
