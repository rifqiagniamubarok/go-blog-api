-- Create impressions table
CREATE TABLE IF NOT EXISTS impressions (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    created_at DATETIME(3) NULL,
    updated_at DATETIME(3) NULL,
    deleted_at DATETIME(3) NULL,
    post_id BIGINT UNSIGNED NOT NULL,
    INDEX idx_impressions_deleted_at (deleted_at),
    INDEX idx_impressions_post_id (post_id),
    CONSTRAINT fk_impressions_post FOREIGN KEY (post_id) REFERENCES posts(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
 