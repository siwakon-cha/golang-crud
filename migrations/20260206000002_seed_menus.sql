-- +goose Up
-- +goose StatementBegin
INSERT INTO menus (name, description, price, category, is_available) VALUES
    ('Pad Thai', 'Traditional Thai stir-fried noodles with shrimp, tofu, and peanuts', 120.00, 'Main Course', true),
    ('Tom Yum Goong', 'Spicy and sour soup with prawns, mushrooms, and lemongrass', 150.00, 'Soup', true),
    ('Green Curry', 'Thai green curry with chicken, eggplant, and basil', 130.00, 'Main Course', true),
    ('Som Tam', 'Spicy green papaya salad with tomatoes and peanuts', 80.00, 'Salad', true),
    ('Mango Sticky Rice', 'Sweet sticky rice with fresh mango and coconut cream', 90.00, 'Dessert', true),
    ('Thai Iced Tea', 'Sweet and creamy Thai-style iced tea', 50.00, 'Beverage', true),
    ('Spring Rolls', 'Crispy fried spring rolls with vegetables and sweet chili sauce', 70.00, 'Appetizer', true),
    ('Massaman Curry', 'Rich and mild curry with beef, potatoes, and peanuts', 140.00, 'Main Course', true),
    ('Pad See Ew', 'Stir-fried wide rice noodles with Chinese broccoli', 110.00, 'Main Course', true),
    ('Coconut Ice Cream', 'Homemade coconut ice cream with toppings', 60.00, 'Dessert', true);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM menus WHERE name IN (
    'Pad Thai', 'Tom Yum Goong', 'Green Curry', 'Som Tam', 'Mango Sticky Rice',
    'Thai Iced Tea', 'Spring Rolls', 'Massaman Curry', 'Pad See Ew', 'Coconut Ice Cream'
);
-- +goose StatementEnd
