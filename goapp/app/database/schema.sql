USE zetawiki;

CREATE TABLE `page_comments` (
  `id` int(10) unsigned NOT NULL AUTO_INCREMENT,
  `page_id` int(11) NOT NULL,
  `parent_id` int(10) unsigned DEFAULT NULL,
  `message` text CHARACTER SET utf8mb3 COLLATE utf8mb3_general_ci NOT NULL,
  `created` datetime NOT NULL,
  `user_id` int(11) NOT NULL,
  `email` varchar(256) CHARACTER SET utf8mb3 COLLATE utf8mb3_general_ci DEFAULT NULL,
  `name_2602` varchar(256) CHARACTER SET utf8mb3 COLLATE utf8mb3_general_ci NOT NULL DEFAULT '',
  `user_name` varchar(256) CHARACTER SET utf8mb3 COLLATE utf8mb3_general_ci DEFAULT NULL,
  `ip` varchar(15) CHARACTER SET utf8mb3 COLLATE utf8mb3_general_ci DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `curid` (`page_id`),
  KEY `parent_id` (`parent_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci ROW_FORMAT=COMPACT;
CREATE TABLE `user_profiles` (
  `user_id` int(11) unsigned NOT NULL,
  `t` tinyint(3) unsigned NOT NULL DEFAULT 1 COMMENT 'avatar type',
  `ghint` varchar(100) CHARACTER SET ascii COLLATE ascii_general_ci DEFAULT NULL COMMENT 'gravatar email hint',
  `ghash` varchar(64) CHARACTER SET ascii COLLATE ascii_bin DEFAULT NULL COMMENT 'gravatar hash',
  PRIMARY KEY (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;
CREATE TABLE `user_social` (
  `id` int(11) unsigned NOT NULL AUTO_INCREMENT,
  `provider` varchar(8) CHARACTER SET ascii COLLATE ascii_general_ci NOT NULL,
  `social_id` decimal(25,0) unsigned NOT NULL,
  `deauthorized_at` datetime DEFAULT NULL,
  `deleted_at` datetime DEFAULT NULL,
  `deletion_code` varbinary(100) DEFAULT NULL,
  `origin_user_id` int(10) unsigned DEFAULT NULL,
  `user_id` int(10) unsigned DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `provider` (`provider`,`social_id`),
  UNIQUE KEY `origin_user_id` (`origin_user_id`),
  KEY `idx_user_social_deletion_code` (`deletion_code`)
) ENGINE=InnoDB DEFAULT CHARSET=binary;

USE ldb;

CREATE TABLE `aiedit_prompts` (
  `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT,
  `user_id` bigint(20) unsigned NOT NULL,
  `user_name` varchar(255) NOT NULL,
  `title` varchar(255) NOT NULL,
  `request_type` varchar(50) NOT NULL,
  `content` longtext NOT NULL,
  `use_count` int(10) unsigned NOT NULL DEFAULT 0,
  `created_at` timestamp NULL DEFAULT current_timestamp(),
  `updated_at` timestamp NULL DEFAULT current_timestamp() ON UPDATE current_timestamp(),
  PRIMARY KEY (`id`),
  UNIQUE KEY `idx_aiedit_prompts_title` (`title`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
CREATE TABLE `aiedit_tasks` (
  `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT,
  `user_id` bigint(20) unsigned NOT NULL DEFAULT 0,
  `user_name` varchar(255) NOT NULL DEFAULT '',
  `page_id` int(10) unsigned NOT NULL DEFAULT 0,
  `page_title` varchar(255) NOT NULL,
  `request_type` varchar(32) NOT NULL DEFAULT 'create',
  `phase` varchar(64) NOT NULL DEFAULT 'Pending',
  `llm_input` longtext NOT NULL,
  `llm_output` longtext DEFAULT NULL,
  `llm_model` varchar(128) DEFAULT NULL,
  `attempts` int(10) unsigned NOT NULL DEFAULT 0,
  `error_count` int(10) unsigned NOT NULL DEFAULT 0,
  `skip_count` int(10) unsigned NOT NULL DEFAULT 0,
  `revid` bigint(20) unsigned NOT NULL DEFAULT 0,
  `last_error` text DEFAULT NULL,
  `created_at` timestamp NULL DEFAULT current_timestamp(),
  `updated_at` timestamp NULL DEFAULT current_timestamp() ON UPDATE current_timestamp(),
  PRIMARY KEY (`id`),
  KEY `idx_aiedit_tasks_phase_id` (`phase`,`id`),
  KEY `idx_aiedit_tasks_title_phase` (`page_title`,`phase`),
  KEY `aiedit_tasks_page_id` (`page_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
CREATE TABLE `app_settings` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `setting_key` varchar(64) NOT NULL,
  `value_json` longtext CHARACTER SET utf8mb4 COLLATE utf8mb4_bin NOT NULL CHECK (json_valid(`value_json`)),
  PRIMARY KEY (`id`),
  UNIQUE KEY `uq_app_settings_setting_key` (`setting_key`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;
CREATE TABLE `binder_pages` (
  `page_id` int(10) unsigned DEFAULT NULL,
  `binder_id` int(10) unsigned NOT NULL,
  `page_namespace` int(11) NOT NULL,
  `page_title` varbinary(255) NOT NULL,
  PRIMARY KEY (`binder_id`,`page_namespace`,`page_title`),
  KEY `page_id` (`page_id`),
  KEY `binder_page_title` (`page_namespace`,`page_title`)
) ENGINE=InnoDB DEFAULT CHARSET=ascii COLLATE=ascii_general_ci;
CREATE TABLE `binders` (
  `id` int(11) NOT NULL,
  `enabled` tinyint(1) NOT NULL DEFAULT 0,
  `seq` smallint(5) unsigned NOT NULL DEFAULT 9999,
  `title_doc` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '',
  `docs` int(11) NOT NULL DEFAULT 0,
  `links` int(11) NOT NULL DEFAULT 0,
  `cache` blob DEFAULT NULL,
  `created_at` timestamp NULL DEFAULT NULL,
  `updated_at` timestamp NULL DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `enabled` (`enabled`)
) ENGINE=InnoDB DEFAULT CHARSET=ascii COLLATE=ascii_general_ci ROW_FORMAT=COMPACT;
CREATE TABLE `common_report_items` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `report_id` int(10) unsigned NOT NULL,
  `name` varchar(200) NOT NULL,
  `total` bigint(12) unsigned NOT NULL DEFAULT 0,
  `daum_blog` int(10) unsigned NOT NULL DEFAULT 0,
  `daum_book` int(10) unsigned NOT NULL DEFAULT 0,
  `naver_blog` int(10) unsigned NOT NULL DEFAULT 0,
  `naver_book` int(10) unsigned NOT NULL DEFAULT 0,
  `naver_news` int(10) unsigned NOT NULL DEFAULT 0,
  `google_search` bigint(10) unsigned NOT NULL DEFAULT 0,
  `created_at` datetime NOT NULL,
  `updated_at` datetime NOT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb3 COLLATE=utf8mb3_general_ci;
CREATE TABLE `common_reports` (
  `id` int(11) unsigned NOT NULL AUTO_INCREMENT,
  `comment` varchar(200) NOT NULL DEFAULT '',
  `created_at` datetime NOT NULL,
  `updated_at` datetime NOT NULL,
  `user_id` int(10) unsigned NOT NULL,
  `user_name` varchar(255) DEFAULT NULL,
  `old_state` int(11) NOT NULL DEFAULT 0,
  `phase` varchar(20) DEFAULT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb3 COLLATE=utf8mb3_general_ci;
CREATE TABLE `disambig_pages` (
  `disambig_id` int(10) unsigned NOT NULL,
  `page_title` varbinary(255) NOT NULL,
  `page_id` int(10) unsigned DEFAULT NULL,
  PRIMARY KEY (`page_title`),
  UNIQUE KEY `disambig_page_id` (`page_id`),
  KEY `disambig_id` (`disambig_id`)
) ENGINE=InnoDB DEFAULT CHARSET=ascii COLLATE=ascii_general_ci ROW_FORMAT=COMPACT;
CREATE TABLE `disambigs` (
  `id` int(10) unsigned NOT NULL,
  `cache` blob DEFAULT NULL,
  `entries` int(10) unsigned NOT NULL DEFAULT 0,
  `created_at` timestamp NULL DEFAULT NULL,
  `updated_at` timestamp NULL DEFAULT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=ascii COLLATE=ascii_general_ci ROW_FORMAT=COMPACT;
CREATE TABLE `not_matches` (
  `id` int(10) unsigned NOT NULL AUTO_INCREMENT,
  `title` varchar(191) NOT NULL,
  `hit` smallint(5) unsigned NOT NULL DEFAULT 1,
  `cat` tinyint(3) unsigned NOT NULL DEFAULT 0,
  `text_count` smallint(5) unsigned NOT NULL DEFAULT 0,
  `public` tinyint(1) NOT NULL DEFAULT 0,
  `last_hit` datetime DEFAULT NULL,
  `created_at` datetime NOT NULL,
  `updated_at` datetime NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `title` (`title`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;
CREATE TABLE `onelines` (
  `id` int(10) unsigned NOT NULL AUTO_INCREMENT,
  `user_id` smallint(6) NOT NULL,
  `user_name` varchar(255) DEFAULT NULL,
  `created` datetime NOT NULL,
  `message` varchar(200) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb3 COLLATE=utf8mb3_general_ci;
CREATE TABLE `posts` (
  `id` int(11) unsigned NOT NULL AUTO_INCREMENT,
  `channel_id` int(11) unsigned NOT NULL,
  `user_id` int(11) unsigned NOT NULL,
  `user_name` varchar(255) DEFAULT NULL,
  `cat` varchar(8) DEFAULT NULL,
  `title` varchar(255) NOT NULL,
  `body` text NOT NULL,
  `is_notice` tinyint(1) NOT NULL DEFAULT 0,
  `hit` int(10) NOT NULL DEFAULT 1,
  `replies_count` int(10) unsigned NOT NULL DEFAULT 0,
  `tags_str` varchar(64) NOT NULL,
  `delete_user_id` int(10) unsigned DEFAULT NULL,
  `created_at` timestamp NULL DEFAULT NULL,
  `updated_at` timestamp NULL DEFAULT NULL,
  `deleted_at` timestamp NULL DEFAULT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
CREATE TABLE `replies` (
  `id` int(10) unsigned NOT NULL AUTO_INCREMENT,
  `post_id` int(10) unsigned NOT NULL,
  `body` varchar(500) DEFAULT NULL,
  `user_id` int(10) unsigned NOT NULL,
  `user_name` varchar(255) NOT NULL DEFAULT 'Unknown',
  `delete_user_id` int(10) unsigned DEFAULT NULL,
  `created_at` timestamp NULL DEFAULT NULL,
  `updated_at` timestamp NULL DEFAULT NULL,
  `deleted_at` timestamp NULL DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `post_id` (`post_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;
CREATE TABLE `runboxes` (
  `id` int(10) unsigned NOT NULL AUTO_INCREMENT,
  `hash` varchar(255) NOT NULL,
  `phase` varchar(10) NOT NULL,
  `user_id` int(10) unsigned NOT NULL,
  `page_id` int(10) unsigned NOT NULL,
  `type` varchar(10) NOT NULL,
  `payload` longtext CHARACTER SET utf8mb4 COLLATE utf8mb4_bin NOT NULL CHECK (json_valid(`payload`)),
  `outs` longtext CHARACTER SET utf8mb4 COLLATE utf8mb4_bin DEFAULT NULL,
  `cpu` float DEFAULT NULL,
  `mem` float DEFAULT NULL,
  `time` float DEFAULT NULL,
  `created_at` timestamp NULL DEFAULT NULL,
  `updated_at` timestamp NULL DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `unique_hash` (`hash`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;
CREATE TABLE `schema_migrations` (
  `version` varchar(32) NOT NULL,
  `name` varchar(255) NOT NULL,
  `applied_at` timestamp NOT NULL DEFAULT current_timestamp(),
  PRIMARY KEY (`version`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;
CREATE TABLE `stat_cf_daily` (
  `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT,
  `timeslot` date NOT NULL COMMENT 'UTC date',
  `name` varchar(64) NOT NULL,
  `value` text NOT NULL COMMENT 'JSON text',
  PRIMARY KEY (`id`),
  UNIQUE KEY `stat_cf_daily_timeslot_name_unique` (`timeslot`,`name`),
  KEY `stat_cf_daily_timeslot_index` (`timeslot`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
CREATE TABLE `stat_cf_hourly` (
  `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT,
  `timeslot` datetime NOT NULL COMMENT 'UTC',
  `name` varchar(64) NOT NULL,
  `value` text NOT NULL COMMENT 'JSON text',
  PRIMARY KEY (`id`),
  UNIQUE KEY `stat_cf_hourly_timeslot_name_unique` (`timeslot`,`name`),
  KEY `stat_cf_hourly_timeslot_index` (`timeslot`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
CREATE TABLE `stat_ga_daily` (
  `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT,
  `timeslot` date NOT NULL COMMENT 'GA property date',
  `active_users` bigint(20) unsigned NOT NULL DEFAULT 0,
  `screen_page_views` bigint(20) unsigned NOT NULL DEFAULT 0,
  `sessions` bigint(20) unsigned NOT NULL DEFAULT 0,
  PRIMARY KEY (`id`),
  UNIQUE KEY `stat_ga_daily_timeslot_unique` (`timeslot`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;
CREATE TABLE `stat_ga_hourly` (
  `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT,
  `timeslot` datetime NOT NULL COMMENT 'UTC hour derived from GA property timezone',
  `active_users` bigint(20) unsigned NOT NULL DEFAULT 0,
  `screen_page_views` bigint(20) unsigned NOT NULL DEFAULT 0,
  `sessions` bigint(20) unsigned NOT NULL DEFAULT 0,
  PRIMARY KEY (`id`),
  UNIQUE KEY `stat_ga_hourly_timeslot_unique` (`timeslot`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;
CREATE TABLE `stat_gsc_daily` (
  `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT,
  `timeslot` date NOT NULL COMMENT 'Search Console property date',
  `clicks` bigint(20) unsigned NOT NULL DEFAULT 0,
  `impressions` bigint(20) unsigned NOT NULL DEFAULT 0,
  `ctr` decimal(9,4) NOT NULL DEFAULT 0.0000,
  `position` decimal(9,4) NOT NULL DEFAULT 0.0000,
  PRIMARY KEY (`id`),
  UNIQUE KEY `stat_gsc_daily_timeslot_unique` (`timeslot`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
CREATE TABLE `stat_gsc_hourly` (
  `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT,
  `timeslot` datetime NOT NULL COMMENT 'UTC hour derived from Search Console Pacific time',
  `clicks` bigint(20) unsigned NOT NULL DEFAULT 0,
  `impressions` bigint(20) unsigned NOT NULL DEFAULT 0,
  `ctr` decimal(9,4) NOT NULL DEFAULT 0.0000,
  `position` decimal(9,4) NOT NULL DEFAULT 0.0000,
  PRIMARY KEY (`id`),
  UNIQUE KEY `stat_gsc_hourly_timeslot_unique` (`timeslot`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
CREATE TABLE `stat_k8s_daily` (
  `timeslot` varchar(191) NOT NULL,
  `node_cpu_usage` double DEFAULT NULL,
  `node_cpu_allocatable` double DEFAULT NULL,
  `node_memory_usage` double DEFAULT NULL,
  `node_memory_allocatable` double DEFAULT NULL,
  `pod_cpu_usage` double DEFAULT NULL,
  `pod_memory_usage` double DEFAULT NULL,
  `pod_count` bigint(20) DEFAULT NULL,
  `pvc_storage_usage` double DEFAULT NULL,
  `pvc_storage_capacity` double DEFAULT NULL,
  `defender_fighting_ratio` double DEFAULT NULL,
  `defender_max_level` double DEFAULT NULL,
  PRIMARY KEY (`timeslot`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;
CREATE TABLE `stat_k8s_hourly` (
  `timeslot` varchar(191) NOT NULL,
  `node_cpu_usage` double DEFAULT NULL,
  `node_cpu_allocatable` double DEFAULT NULL,
  `node_memory_usage` double DEFAULT NULL,
  `node_memory_allocatable` double DEFAULT NULL,
  `pod_cpu_usage` double DEFAULT NULL,
  `pod_memory_usage` double DEFAULT NULL,
  `pod_count` bigint(20) DEFAULT NULL,
  `pvc_storage_usage` double DEFAULT NULL,
  `pvc_storage_capacity` double DEFAULT NULL,
  `defender_fighting_ratio` double DEFAULT NULL,
  `defender_max_level` double DEFAULT NULL,
  PRIMARY KEY (`timeslot`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;
CREATE TABLE `stat_mw_daily` (
  `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT,
  `timeslot` date NOT NULL COMMENT 'KST date',
  `pages` bigint(20) unsigned NOT NULL DEFAULT 0,
  `articles` bigint(20) unsigned NOT NULL DEFAULT 0,
  `edits` bigint(20) unsigned NOT NULL DEFAULT 0,
  `images` bigint(20) unsigned NOT NULL DEFAULT 0,
  `users` bigint(20) unsigned NOT NULL DEFAULT 0,
  `activeusers` bigint(20) unsigned NOT NULL DEFAULT 0,
  `admins` bigint(20) unsigned NOT NULL DEFAULT 0,
  `jobs` bigint(20) unsigned NOT NULL DEFAULT 0,
  PRIMARY KEY (`id`),
  UNIQUE KEY `stat_mw_daily_timeslot_unique` (`timeslot`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
CREATE TABLE `stat_mw_hourly` (
  `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT,
  `timeslot` datetime NOT NULL COMMENT 'UTC hour',
  `pages` bigint(20) unsigned NOT NULL DEFAULT 0,
  `articles` bigint(20) unsigned NOT NULL DEFAULT 0,
  `edits` bigint(20) unsigned NOT NULL DEFAULT 0,
  `images` bigint(20) unsigned NOT NULL DEFAULT 0,
  `users` bigint(20) unsigned NOT NULL DEFAULT 0,
  `activeusers` bigint(20) unsigned NOT NULL DEFAULT 0,
  `admins` bigint(20) unsigned NOT NULL DEFAULT 0,
  `jobs` bigint(20) unsigned NOT NULL DEFAULT 0,
  PRIMARY KEY (`id`),
  UNIQUE KEY `stat_mw_hourly_timeslot_unique` (`timeslot`),
  KEY `stat_mw_hourly_timeslot_index` (`timeslot`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;
CREATE TABLE `write_requests` (
  `id` int(10) unsigned NOT NULL AUTO_INCREMENT,
  `title` varchar(160) NOT NULL,
  `user_id` mediumint(8) unsigned NOT NULL,
  `user_name` varchar(255) DEFAULT NULL,
  `20190209_exist` tinyint(1) NOT NULL DEFAULT 0,
  `rate` int(10) unsigned NOT NULL DEFAULT 0,
  `ref` int(10) unsigned NOT NULL DEFAULT 0,
  `hit` int(10) unsigned NOT NULL DEFAULT 0,
  `writed_at` datetime DEFAULT NULL,
  `writer_id` int(10) NOT NULL DEFAULT -1,
  `writer_name` varchar(255) NOT NULL DEFAULT '',
  `created_at` datetime NOT NULL,
  `updated_at` datetime NOT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `title` (`title`),
  KEY `idx_wr_writed_at_id` (`writed_at`,`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

INSERT INTO `schema_migrations` VALUES ('202605120001','202605120001_edit_tasks.up.sql','2026-06-06 07:46:30');
INSERT INTO `schema_migrations` VALUES ('202605240001','202605240001_editbot_prompts.up.sql','2026-06-06 07:46:30');
INSERT INTO `schema_migrations` VALUES ('202605310001','202605310001_app_settings.up.sql','2026-06-06 07:46:30');
INSERT INTO `schema_migrations` VALUES ('202606060001','202606060001_aiedit_rebrand.up.sql','2026-06-06 07:46:30');
INSERT INTO `schema_migrations` VALUES ('202606200001','202606200001_add_pageid_to_aiedit_tasks.up.sql','2026-06-21 16:40:40');
INSERT INTO `schema_migrations` VALUES ('202606210001','202606210001_drop_aiedit_prompt_favorites.up.sql','2026-06-21 16:40:40');
INSERT INTO `schema_migrations` VALUES ('202608010001','202608010001_collection_page_indexes.up.sql','2026-08-02 07:29:00');
INSERT INTO `schema_migrations` VALUES ('202608150001','202608150001_add_defender_stat_columns.up.sql','2026-08-15 11:46:51');
