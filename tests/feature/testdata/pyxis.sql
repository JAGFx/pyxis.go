-- pyxis's schema at master 74014e3 (its 26 migrations), with rows written by hand covering every column.

CREATE TABLE `doctrine_migration_versions` (
  `version` varchar(191) NOT NULL,
  `executed_at` datetime DEFAULT NULL,
  `execution_time` int DEFAULT NULL,
  PRIMARY KEY (`version`)
);

CREATE TABLE `account` (
  `id` int NOT NULL AUTO_INCREMENT,
  `name` varchar(255) NOT NULL,
  `created_at` datetime NOT NULL,
  `updated_at` datetime DEFAULT NULL,
  `enabled` tinyint(1) NOT NULL DEFAULT '1',
  PRIMARY KEY (`id`)
) DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE `budget` (
  `id` int NOT NULL AUTO_INCREMENT,
  `name` varchar(255) NOT NULL,
  `amount` int NOT NULL,
  `created_at` datetime NOT NULL,
  `updated_at` datetime DEFAULT NULL,
  `read_only` tinyint(1) NOT NULL DEFAULT '0',
  `enabled` tinyint(1) NOT NULL DEFAULT '1',
  PRIMARY KEY (`id`)
) DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE `assignment` (
  `id` int NOT NULL AUTO_INCREMENT,
  `account_id` int NOT NULL,
  `name` varchar(255) NOT NULL,
  `amount` int NOT NULL,
  `created_at` datetime NOT NULL,
  `updated_at` datetime DEFAULT NULL,
  `target` int DEFAULT NULL,
  PRIMARY KEY (`id`),
  FOREIGN KEY (`account_id`) REFERENCES `account` (`id`) ON DELETE CASCADE
) DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE `entry` (
  `id` int NOT NULL AUTO_INCREMENT,
  `budget_id` int DEFAULT NULL,
  `name` varchar(255) NOT NULL,
  `amount` int NOT NULL,
  `created_at` datetime NOT NULL,
  `updated_at` datetime DEFAULT NULL,
  `account_id` int NOT NULL,
  `flags` json NOT NULL,
  `assignment_id` int DEFAULT NULL,
  PRIMARY KEY (`id`),
  FOREIGN KEY (`budget_id`) REFERENCES `budget` (`id`),
  FOREIGN KEY (`account_id`) REFERENCES `account` (`id`),
  FOREIGN KEY (`assignment_id`) REFERENCES `assignment` (`id`) ON DELETE SET NULL
) DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE `history_budget` (
  `id` int NOT NULL AUTO_INCREMENT,
  `budget_id` int DEFAULT NULL,
  `date` date NOT NULL,
  `relative_progress` double NOT NULL,
  `amount` int NOT NULL,
  `spent` int DEFAULT NULL,
  PRIMARY KEY (`id`),
  FOREIGN KEY (`budget_id`) REFERENCES `budget` (`id`)
) DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE `periodic_entry` (
  `id` int NOT NULL AUTO_INCREMENT,
  `name` varchar(255) NOT NULL,
  `amount` int DEFAULT NULL,
  `execution_date` datetime NOT NULL,
  `created_at` datetime NOT NULL,
  `updated_at` datetime DEFAULT NULL,
  `account_id` int NOT NULL,
  `last_execution_date` datetime DEFAULT NULL,
  `assignment_id` int DEFAULT NULL,
  `enabled` tinyint(1) NOT NULL DEFAULT '1',
  `disable_when_target_reached` tinyint(1) NOT NULL DEFAULT '0',
  PRIMARY KEY (`id`),
  FOREIGN KEY (`account_id`) REFERENCES `account` (`id`),
  FOREIGN KEY (`assignment_id`) REFERENCES `assignment` (`id`) ON DELETE SET NULL
) DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE `periodic_entry_budget` (
  `periodic_entry_id` int NOT NULL,
  `budget_id` int NOT NULL,
  PRIMARY KEY (`periodic_entry_id`, `budget_id`),
  FOREIGN KEY (`budget_id`) REFERENCES `budget` (`id`) ON DELETE CASCADE,
  FOREIGN KEY (`periodic_entry_id`) REFERENCES `periodic_entry` (`id`) ON DELETE CASCADE
) DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

INSERT INTO `doctrine_migration_versions` VALUES
  ('DoctrineMigrations\\Version20250916145521', '2025-09-17 15:51:30', 12),
  ('DoctrineMigrations\\Version20261018090000', '2026-10-25 09:00:00', 8);

INSERT INTO `account` (`id`, `name`, `created_at`, `updated_at`, `enabled`) VALUES
  (1, 'Livret A', '2019-09-17 20:03:52', '2025-03-01 08:02:33', 1),
  (3, 'Compte clos', '2020-01-04 10:00:00', NULL, 0);

INSERT INTO `budget` (`id`, `name`, `amount`, `created_at`, `updated_at`, `read_only`, `enabled`) VALUES
  (2, 'Vacances', 120000, '2019-09-17 20:03:52', '2025-03-01 08:02:33', 0, 1),
  (5, 'Ancien budget', 30000, '2019-09-17 20:03:52', NULL, 0, 0),
  (7, 'Budget initial', 0, '2019-09-17 20:03:52', NULL, 1, 1);

INSERT INTO `assignment` (`id`, `account_id`, `name`, `amount`, `created_at`, `updated_at`, `target`) VALUES
  (4, 1, 'Épargne de précaution', 160000, '2025-09-17 16:13:07', NULL, NULL),
  (6, 3, 'Enveloppe Noël', 0, '2025-10-01 09:00:00', '2025-11-02 10:00:00', 50000);

INSERT INTO `entry` (`id`, `budget_id`, `name`, `amount`, `created_at`, `updated_at`, `account_id`, `flags`, `assignment_id`) VALUES
  (10, NULL, 'Import des dépenses', 1847699, '2025-09-17 15:51:39', '2025-09-17 15:51:39', 1, '["hidden"]', NULL),
  (11, 2, 'Train', -8990, '2025-07-14 09:30:00', NULL, 1, '[]', NULL),
  (12, 7, 'Équilibrage', -2500, '2026-01-03 18:00:00', '2026-01-03 18:00:00', 3, '["balance"]', NULL),
  (13, NULL, 'Versement Noël', 15000, '2026-11-05 14:00:04', '2026-11-05 14:00:04', 3, '["periodic_entry"]', 6),
  (14, 5, 'Transfert', 1200, '2026-02-01 12:00:00', NULL, 1, '["transfert", "hidden"]', NULL);

INSERT INTO `history_budget` (`id`, `budget_id`, `date`, `relative_progress`, `amount`, `spent`) VALUES
  (1, 2, '2025-01-01', 33.333333333333336, 120000, 40000),
  (2, NULL, '2024-01-01', 0, 30000, NULL);

INSERT INTO `periodic_entry` (`id`, `name`, `amount`, `execution_date`, `created_at`, `updated_at`, `account_id`, `last_execution_date`, `assignment_id`, `enabled`, `disable_when_target_reached`) VALUES
  (2, 'Provision charges annuelles', NULL, '2018-01-05 00:00:00', '2019-09-17 20:03:52', '2026-11-05 14:00:04', 1, '2026-11-05 14:00:04', NULL, 1, 0),
  (3, 'Épargne Noël', 15000, '2025-10-05 00:00:00', '2025-10-01 09:00:00', NULL, 3, NULL, 6, 0, 1);

INSERT INTO `periodic_entry_budget` (`periodic_entry_id`, `budget_id`) VALUES
  (2, 2),
  (2, 5);
