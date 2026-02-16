-- `saudedental-dev`.`User` definição

CREATE TABLE IF NOT EXISTS `User` (
                        `id` int(11) NOT NULL AUTO_INCREMENT,
                        `email` varchar(255) DEFAULT NULL,
                        `username` varchar(255) DEFAULT NULL,
                        `first_name` varchar(255) DEFAULT NULL,
                        `last_name` varchar(255) DEFAULT NULL,
                        `salt` varchar(255) DEFAULT NULL,
                        `hashed_password` varchar(255) DEFAULT NULL,
                        `role` enum('ADMIN','USER') DEFAULT 'USER',
                        `enable` tinyint(1) DEFAULT '1',
                        `created_at` datetime NOT NULL,
                        `updated_at` datetime NOT NULL,
                        `phone_number` varchar(20) DEFAULT NULL,
                        PRIMARY KEY (`id`),
                        UNIQUE KEY `email` (`email`),
                        UNIQUE KEY `username` (`username`)
) ENGINE=InnoDB AUTO_INCREMENT=10 DEFAULT CHARSET=utf8;
