CREATE TABLE IF NOT EXISTS templates(
                                        id INT AUTO_INCREMENT PRIMARY KEY,
                                        name VARCHAR(255) NOT NULL UNIQUE,
    path VARCHAR(255) NOT NULL,
    ticker VARCHAR(255),
    fields TEXT NOT NULL
    ) ENGINE=InnoDB;