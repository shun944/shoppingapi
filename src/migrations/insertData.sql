INSERT INTO products (
    name,
    price,
    image,
    description,
    category_id,
    stock,
    rating,
    reviewCount,
    discount,
    brand_id,
    createdAt,
    updatedAt,
    seller,
    tags,
    dimensions,
    weight,
    shippingCost,
    isFeatured
)
VALUES
('Smartphone X', 699.99, 'https://example.com/images/smartphone_x.jpg', 'A high-end smartphone with excellent features.', 1, 50, 4.5, 120, 10.00, 1, NOW(), NOW(), 'Seller A', '["smartphone", "electronics", "mobile"]', '{"width": 7.5, "height": 15.0, "depth": 0.8}', 0.2, 5.99, TRUE),
('Laptop Pro', 1299.99, 'https://example.com/images/laptop_pro.jpg', 'A powerful laptop for professionals.', 1, 30, 4.8, 85, 15.00, 2, NOW(), NOW(), 'Seller B', '["laptop", "computers", "work"]', '{"width": 35.0, "height": 24.0, "depth": 2.0}', 1.5, 9.99, TRUE),
('Wireless Headphones', 199.99, 'https://example.com/images/headphones.jpg', 'Noise-cancelling wireless headphones.', 1, 100, 4.7, 200, NULL, 3, NOW(), NOW(), 'Seller C', '["headphones", "audio", "wireless"]', '{"width": 15.0, "height": 20.0, "depth": 5.0}', 0.3, 4.99, FALSE),
('Gaming Mouse', 49.99, 'https://example.com/images/gaming_mouse.jpg', 'Ergonomic gaming mouse with customizable buttons.', 5, 200, 4.6, 150, 5.00, 4, NOW(), NOW(), 'Seller D', '["mouse", "gaming", "accessories"]', '{"width": 6.0, "height": 12.0, "depth": 4.0}', 0.1, 2.99, FALSE),
('4K TV', 899.99, 'https://example.com/images/4k_tv.jpg', 'A 55-inch 4K Ultra HD Smart TV.', 1, 20, 4.9, 50, 20.00, 5, NOW(), NOW(), 'Seller E', '["tv", "electronics", "4k"]', '{"width": 123.0, "height": 71.0, "depth": 8.0}', 15.0, 29.99, TRUE);

INSERT INTO categories (name, description, createdAt, updatedAt)
VALUES
('Electronics', 'Devices and gadgets such as smartphones, laptops, and TVs.', NOW(), NOW()),
('Clothing', 'Apparel including shirts, pants, dresses, and accessories.', NOW(), NOW()),
('Home Appliances', 'Appliances for home use such as refrigerators and washing machines.', NOW(), NOW()),
('Books', 'Various genres of books including fiction, non-fiction, and educational.', NOW(), NOW()),
('Toys', 'Toys and games for children of all ages.', NOW(), NOW());

INSERT INTO brands (name, description, logo, createdAt, updatedAt)
VALUES
('BrandX', 'A leading brand in electronics.', 'https://example.com/logos/brandx.png', NOW(), NOW()),
('BrandY', 'Known for high-quality laptops and computers.', 'https://example.com/logos/brandy.png', NOW(), NOW()),
('BrandZ', 'Specializes in audio equipment and accessories.', 'https://example.com/logos/brandz.png', NOW(), NOW()),
('BrandG', 'Popular for gaming peripherals and accessories.', 'https://example.com/logos/brandg.png', NOW(), NOW()),
('BrandT', 'Renowned for high-end televisions and displays.', 'https://example.com/logos/brandt.png', NOW(), NOW());