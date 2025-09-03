CREATE TABLE products (
    id INT AUTO_INCREMENT PRIMARY KEY, -- 商品ID (主キー)
    name VARCHAR(255) NOT NULL,        -- 商品名
    price DECIMAL(10, 2) NOT NULL,     -- 価格 (最大10桁、小数点以下2桁)
    image VARCHAR(2083),               -- 画像URL (最大長はURLの標準最大値)
    description TEXT,                  -- 商品説明
    category_id INT,             -- カテゴリID (外部キーとして使用する場合は、categoriesテーブルを参照)
    stock INT DEFAULT 0,               -- 在庫数 (デフォルトは0)
    rating DECIMAL(3, 2),              -- 評価 (最大値: 5.00)
    reviewCount INT DEFAULT 0,         -- レビュー数
    discount DECIMAL(5, 2),            -- 割引率または割引額
    brand_id INT,                -- ブランドID -- ブランドID (外部キーとして使用する場合は、brandsテーブルを参照)
    createdAt DATETIME DEFAULT CURRENT_TIMESTAMP, -- 作成日時
    updatedAt DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP, -- 更新日時
    seller VARCHAR(255),               -- 販売者情報
    tags JSON,                         -- タグ (JSON形式で保存)
    dimensions JSON,                   -- 寸法 (JSON形式で保存)
    weight DECIMAL(10, 2),             -- 重量
    shippingCost DECIMAL(10, 2),       -- 配送料
    isFeatured BOOLEAN DEFAULT FALSE   -- 特集商品フラグ (デフォルトはFALSE)
);

CREATE TABLE categories (
    id INT AUTO_INCREMENT PRIMARY KEY, -- カテゴリID (主キー)
    name VARCHAR(255) NOT NULL,        -- カテゴリ名
    description TEXT,                  -- カテゴリ説明
    createdAt DATETIME DEFAULT CURRENT_TIMESTAMP, -- 作成日時
    updatedAt DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP -- 更新日時
);

CREATE TABLE brands (
    id INT AUTO_INCREMENT PRIMARY KEY, -- ブランドID (主キー)
    name VARCHAR(255) NOT NULL,        -- ブランド名
    description TEXT,                  -- ブランド説明
    logo VARCHAR(2083),                -- ブランドロゴのURL
    createdAt DATETIME DEFAULT CURRENT_TIMESTAMP, -- 作成日時
    updatedAt DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP -- 更新日時
);