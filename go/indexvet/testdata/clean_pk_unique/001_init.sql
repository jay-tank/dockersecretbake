CREATE TABLE categories (
    id BIGINT PRIMARY KEY REFERENCES categories(id),
    slug TEXT
);

CREATE TABLE profiles (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL UNIQUE REFERENCES categories(id)
);
