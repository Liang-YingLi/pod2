/*
 Navicat Premium Data Transfer

 Source Server         : 容器mysql
 Source Server Type    : MySQL
 Source Server Version : 80040 (8.0.40)
 Source Host           : localhost:3306
 Source Schema         : pod2

 Target Server Type    : MySQL
 Target Server Version : 80040 (8.0.40)
 File Encoding         : 65001

 Date: 09/12/2024 17:44:57
*/

SET NAMES utf8mb4;
SET FOREIGN_KEY_CHECKS = 0;

-- ----------------------------
-- Table structure for agv
-- ----------------------------
DROP TABLE IF EXISTS `agv`;
CREATE TABLE `agv`  (
  `id` bigint UNSIGNED NOT NULL AUTO_INCREMENT,
  `agv_id` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT NULL,
  `lock` tinyint NULL DEFAULT NULL,
  `create_time` datetime NOT NULL,
  `update_time` datetime NULL DEFAULT NULL,
  `deleted_time` datetime NULL DEFAULT NULL,
  `is_idle_schedule` tinyint NULL DEFAULT NULL,
  `stay_point_a` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT NULL,
  `stay_point_b` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT NULL,
  `stay_point_c` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT NULL,
  `current_position` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT NULL,
  PRIMARY KEY (`id`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 889 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_general_ci ROW_FORMAT = DYNAMIC;

-- ----------------------------
-- Records of agv
-- ----------------------------
INSERT INTO `agv` VALUES (1, '2194', 1, '2024-07-17 05:04:10', '2024-12-06 01:30:33', NULL, -1, '205850DD069000', '158000DD054300', '205850DD069000', '205850DD069000');
INSERT INTO `agv` VALUES (2, '2195', 1, '2024-07-17 05:04:11', '2024-11-22 16:30:14', NULL, -1, '205850DD065000', '157000DD055300', '205850DD065000', '205850DD065000');
INSERT INTO `agv` VALUES (3, '2196', 1, '2024-07-17 05:04:13', '2024-09-04 16:49:24', NULL, -1, '205850DD063000', '156000DD054300', '205850DD063000', '205850DD063000');
INSERT INTO `agv` VALUES (4, '2197', 1, '2024-07-17 05:04:14', '2024-12-05 09:17:47', NULL, -1, '205850DD061000', '155000DD055300', '205850DD061000', '205850DD061000');
INSERT INTO `agv` VALUES (5, '2198', 1, '2024-07-17 05:04:15', '2024-11-13 15:40:31', NULL, -1, '205850DD059000', '154000DD054300', '205850DD059000', '205850DD059000');
INSERT INTO `agv` VALUES (6, '2199', 1, '2024-05-30 16:56:30', '2024-11-22 16:26:25', NULL, -1, '205850DD057000', '153000DD055300', '205850DD057000', '205850DD057000');
INSERT INTO `agv` VALUES (7, '2203', 1, '2024-07-17 05:04:16', '2024-11-22 16:26:25', NULL, -1, '205850DD055000', '152000DD054300', '205850DD055000', '205850DD055000');
INSERT INTO `agv` VALUES (8, '2204', 1, '2024-07-17 05:04:17', '2024-09-26 16:40:48', NULL, -1, '205850DD055000', '149000DD054300', '205850DD055000', '205850DD055000');
INSERT INTO `agv` VALUES (9, '2205', 1, '2024-07-17 05:04:18', '2024-09-23 17:01:42', NULL, -1, '205850DD053000', '148000DD055300', '205850DD053000', '205850DD053000');
INSERT INTO `agv` VALUES (10, '2206', 1, '2024-07-17 05:04:19', '2024-09-23 17:01:43', NULL, -1, '205850DD051000', '147000DD054300', '205850DD051000', '205850DD051000');
INSERT INTO `agv` VALUES (11, '2207', 1, '2024-07-17 05:04:20', '2024-11-22 16:30:20', NULL, -1, '205850DD049000', '146000DD055300', '205850DD049000', '205850DD049000');
INSERT INTO `agv` VALUES (12, '2208', 1, '2024-07-17 05:04:21', '2024-09-23 17:01:43', NULL, -1, '205850DD047000', '145000DD054300', '205850DD047000', '205850DD047000');

-- ----------------------------
-- Table structure for agv_idle_schedule_task
-- ----------------------------
DROP TABLE IF EXISTS `agv_idle_schedule_task`;
CREATE TABLE `agv_idle_schedule_task`  (
  `id` bigint UNSIGNED NOT NULL AUTO_INCREMENT,
  `agv_task_id` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `agv_code` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `task_status` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `task_type` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `to_position` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `arrival_time` datetime NULL DEFAULT NULL,
  `create_time` datetime NOT NULL,
  `update_time` datetime NULL DEFAULT NULL,
  `deleted_time` datetime NULL DEFAULT NULL,
  PRIMARY KEY (`id`) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci ROW_FORMAT = DYNAMIC;

-- ----------------------------
-- Records of agv_idle_schedule_task
-- ----------------------------

-- ----------------------------
-- Table structure for agv_task
-- ----------------------------
DROP TABLE IF EXISTS `agv_task`;
CREATE TABLE `agv_task`  (
  `id` bigint UNSIGNED NOT NULL AUTO_INCREMENT,
  `agv_task_id` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `agv_code` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `priority` tinyint NULL DEFAULT NULL,
  `task_status` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `task_type` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `start_time` datetime NULL DEFAULT NULL,
  `manual_repair_position` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `from_position` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `to_position` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `path` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `main_task_id` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `create_time` datetime NOT NULL,
  `arrival_time` datetime NULL DEFAULT NULL,
  `update_time` datetime NULL DEFAULT NULL,
  `deleted_time` datetime NULL DEFAULT NULL,
  PRIMARY KEY (`id`) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci ROW_FORMAT = DYNAMIC;

-- ----------------------------
-- Records of agv_task
-- ----------------------------

-- ----------------------------
-- Table structure for buffer
-- ----------------------------
DROP TABLE IF EXISTS `buffer`;
CREATE TABLE `buffer`  (
  `id` bigint UNSIGNED NOT NULL AUTO_INCREMENT,
  `buffer_id` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT NULL,
  `buffer_ip` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT NULL,
  `mid_ware_net_status` tinyint NULL DEFAULT NULL,
  `plc_net_status` tinyint NULL DEFAULT NULL,
  `usable_status` tinyint NULL DEFAULT NULL,
  `port_list` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT NULL,
  `load_port_list` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT NULL,
  `unload_port_list` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT NULL,
  `create_time` datetime NOT NULL,
  `update_time` datetime NULL DEFAULT NULL,
  `deleted_time` datetime NULL DEFAULT NULL,
  `enable_status` tinyint NULL DEFAULT NULL,
  PRIMARY KEY (`id`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 16 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_general_ci ROW_FORMAT = DYNAMIC;

-- ----------------------------
-- Records of buffer
-- ----------------------------
INSERT INTO `buffer` VALUES (1, '01', '10.12.219.88', 1, 1, 1, '{\"0201FG1\",\"0201FD2\"}', '{\"0201FG1\"}', '{\"0201FD2\"}', '2024-05-30 17:01:09', '2024-11-27 14:40:38', NULL, 1);
INSERT INTO `buffer` VALUES (2, '02', '10.12.219.87', 1, 1, 1, '{\"0202FG1\",\"0202FD2\"}', '{\"0202FG1\"}', '{\"0202FD2\"}', '2024-06-03 17:23:33', '2024-11-27 14:40:38', NULL, 1);
INSERT INTO `buffer` VALUES (3, '03', '10.12.219.180', 1, 1, 1, '{\"0203FG1\",\"0203FD2\"}', '{\"0203FG1\"}', '{\"0203FD2\"}', '2024-06-03 17:23:38', '2024-11-27 14:40:38', NULL, 1);
INSERT INTO `buffer` VALUES (4, '04', '10.12.219.179', 1, 1, 1, '{\"0204FG1\",\"0204FD2\"}', '{\"0204FG1\"}', '{\"0204FD2\"}', '2024-06-03 17:23:43', '2024-11-27 14:40:39', NULL, 1);
INSERT INTO `buffer` VALUES (5, '05', '10.12.219.172', 1, 1, 1, '{\"0205FG1\",\"0205FD2\"}', '{\"0205FG1\"}', '{\"0205FD2\"}', '2024-05-30 17:07:42', '2024-11-27 14:40:39', NULL, 1);
INSERT INTO `buffer` VALUES (6, '06', '10.12.219.171', 1, 1, 1, '{\"0206FG1\",\"0206FD2\"}', '{\"0206FG1\"}', '{\"0206FD2\"}', '2024-09-24 16:34:01', '2024-11-27 14:40:38', NULL, 1);
INSERT INTO `buffer` VALUES (7, '07', '10.12.219.203', 1, 1, 1, '{\"0207FG1\",\"0207FD2\"}', '{\"0207FG1\"}', '{\"0207FD2\"}', '2024-12-06 16:39:27', '2024-12-06 16:39:29', NULL, 1);
INSERT INTO `buffer` VALUES (8, '08', '10.12.219.202', 1, 1, 1, '{\"0208FG1\",\"0208FD2\"}', '{\"0208FG1\"}', '{\"0208FD2\"}', '2024-12-06 16:39:28', '2024-12-06 16:39:30', NULL, 1);

-- ----------------------------
-- Table structure for buffer_status
-- ----------------------------
DROP TABLE IF EXISTS `buffer_status`;
CREATE TABLE `buffer_status`  (
  `id` bigint UNSIGNED NOT NULL AUTO_INCREMENT,
  `device_id` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `device_type` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `create_time` datetime NOT NULL,
  `update_time` datetime NULL DEFAULT NULL,
  `deleted_time` datetime NULL DEFAULT NULL,
  `write_alive_count` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `write_warning_code1` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `write_alarm_code1` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `write_task_status` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `write_task_code` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `write_agv_code` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `write_agv_arrived` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `write_mcs_task_cancel` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `read_alive_count` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `read_usable_status` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `read_warning_code1` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `read_warning_code2` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `read_alarm_code1` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `read_alarm_code2` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `read_task_call` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `read_load_type` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `read_task_status` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `read_mcs_task_cancel` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `read_material_type` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  PRIMARY KEY (`id`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 17 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci ROW_FORMAT = DYNAMIC;

-- ----------------------------
-- Records of buffer_status
-- ----------------------------
INSERT INTO `buffer_status` VALUES (1, '01', '02', '2024-08-24 00:33:34', '2024-11-20 15:04:52', NULL, '', '0000000000000000', '0000000000000000', '{\"FG11\":\"1\",\"FG12\":\"1\",\"FD21\":\"1\",\"FD22\":\"1\"}', '{\"FG11\":\"\",\"FG12\":\"\",\"FD21\":\"\",\"FD22\":\"\"}', '{\"FG11\":\"0\",\"FG12\":\"0\",\"FD21\":\"0\",\"FD22\":\"0\"}', '{\"FG11\":\"0\",\"FG12\":\"0\",\"FD21\":\"0\",\"FD22\":\"0\"}', '', '29146', '2', '0000000000000000', '0000000000000000', '0000000000000000', '0000000000000000', '{\"FG11\":\"0\",\"FG12\":\"0\",\"FD21\":\"0\",\"FD22\":\"0\"}', '{\"FG11\":\"2\",\"FG12\":\"2\",\"FD21\":\"1\",\"FD22\":\"1\"}', '{\"FG11\":\"0\",\"FG12\":\"0\",\"FD21\":\"0\",\"FD22\":\"0\"}', '0', NULL);
INSERT INTO `buffer_status` VALUES (2, '02', '02', '2024-08-21 03:45:52', '2024-11-15 21:44:11', NULL, '', '0000000000000000', '0000000000000000', '{\"FG11\":\"1\",\"FG12\":\"1\",\"FD21\":\"1\",\"FD22\":\"1\"}', '{\"FG11\":\"\",\"FG12\":\"\",\"FD21\":\"\",\"FD22\":\"\"}', '{\"FG11\":\"0\",\"FG12\":\"0\",\"FD21\":\"0\",\"FD22\":\"0\"}', '{\"FG11\":\"0\",\"FG12\":\"0\",\"FD21\":\"0\",\"FD22\":\"0\"}', '', '9993', '2', '0000000000000000', '0000000000000000', '0000000000000000', '0000000000000000', '{\"FG11\":\"0\",\"FG12\":\"0\",\"FD21\":\"0\",\"FD22\":\"0\"}', '{\"FG11\":\"2\",\"FG12\":\"2\",\"FD21\":\"1\",\"FD22\":\"1\"}', '{\"FG11\":\"0\",\"FG12\":\"0\",\"FD21\":\"0\",\"FD22\":\"0\"}', '0', NULL);
INSERT INTO `buffer_status` VALUES (3, '03', '02', '2024-08-21 02:24:18', '2024-11-16 19:46:49', NULL, '', '0000000000000000', '0000000000000000', '{\"FG11\":\"1\",\"FG12\":\"1\",\"FD21\":\"1\",\"FD22\":\"1\"}', '{\"FG11\":\"\",\"FG12\":\"\",\"FD21\":\"\",\"FD22\":\"\"}', '{\"FG11\":\"0\",\"FG12\":\"0\",\"FD21\":\"0\",\"FD22\":\"0\"}', '{\"FG11\":\"0\",\"FG12\":\"0\",\"FD21\":\"0\",\"FD22\":\"0\"}', '', '19509', '2', '0000000000000000', '0000000000000000', '0000000000000000', '0000000000000000', '{\"FG11\":\"0\",\"FG12\":\"0\",\"FD21\":\"0\",\"FD22\":\"0\"}', '{\"FG11\":\"2\",\"FG12\":\"2\",\"FD21\":\"1\",\"FD22\":\"1\"}', '{\"FG11\":\"0\",\"FG12\":\"0\",\"FD21\":\"0\",\"FD22\":\"0\"}', '0', NULL);
INSERT INTO `buffer_status` VALUES (4, '04', '02', '2024-08-20 22:21:36', '2024-11-19 19:23:30', NULL, '', '0000000000000000', '0000000000000000', '{\"FG11\":\"1\",\"FG12\":\"1\",\"FD21\":\"1\",\"FD22\":\"1\"}', '{\"FG11\":\"\",\"FG12\":\"\",\"FD21\":\"\",\"FD22\":\"\"}', '{\"FG11\":\"0\",\"FG12\":\"0\",\"FD21\":\"0\",\"FD22\":\"0\"}', '{\"FG11\":\"0\",\"FG12\":\"0\",\"FD21\":\"0\",\"FD22\":\"0\"}', '', '21028', '2', '0000000000000000', '0000000000000000', '0000000000000000', '0000000000000000', '{\"FG11\":\"0\",\"FG12\":\"0\",\"FD21\":\"0\",\"FD22\":\"0\"}', '{\"FG11\":\"2\",\"FG12\":\"2\",\"FD21\":\"1\",\"FD22\":\"1\"}', '{\"FG11\":\"0\",\"FG12\":\"0\",\"FD21\":\"0\",\"FD22\":\"0\"}', '0', NULL);
INSERT INTO `buffer_status` VALUES (5, '05', '02', '2024-08-27 17:46:10', '2024-09-27 13:42:05', NULL, '', '0000000000000000', '0000000000000000', '{\"FG11\":\"1\",\"FG12\":\"1\",\"FD21\":\"1\",\"FD22\":\"1\"}', '{\"FG11\":\"\",\"FG12\":\"\",\"FD21\":\"\",\"FD22\":\"\"}', '{\"FG11\":\"0\",\"FG12\":\"0\",\"FD21\":\"0\",\"FD22\":\"0\"}', '{\"FG11\":\"0\",\"FG12\":\"0\",\"FD21\":\"0\",\"FD22\":\"0\"}', '', '6335', '2', '0000000000000000', '0000000000000000', '0000000000000000', '0000000000000000', '{\"FG11\":\"0\",\"FG12\":\"0\",\"FD21\":\"0\",\"FD22\":\"0\"}', '{\"FG11\":\"2\",\"FG12\":\"2\",\"FD21\":\"1\",\"FD22\":\"1\"}', '{\"FG11\":\"0\",\"FG12\":\"0\",\"FD21\":\"0\",\"FD22\":\"0\"}', '0', NULL);
INSERT INTO `buffer_status` VALUES (6, '06', '02', '2024-08-21 20:19:50', '2024-11-22 16:31:58', NULL, '', '0000000000000000', '0000000000000000', '{\"FG11\":\"1\",\"FG12\":\"1\",\"FD21\":\"1\",\"FD22\":\"1\"}', '{\"FG11\":\"0206FG194354704434\",\"FG12\":\"0206FG194354704434\",\"FD21\":\"\",\"FD22\":\"\"}', '{\"FG11\":\"0\",\"FG12\":\"0\",\"FD21\":\"0\",\"FD22\":\"0\"}', '{\"FG11\":\"0\",\"FG12\":\"0\",\"FD21\":\"0\",\"FD22\":\"0\"}', '', '269', '2', '0000000000000000', '0000000000000000', '0000000000000000', '0000000000000000', '{\"FG11\":\"0\",\"FG12\":\"0\",\"FD21\":\"0\",\"FD22\":\"0\"}', '{\"FG11\":\"2\",\"FG12\":\"2\",\"FD21\":\"1\",\"FD22\":\"1\"}', '{\"FG11\":\"0\",\"FG12\":\"0\",\"FD21\":\"0\",\"FD22\":\"0\"}', '0', NULL);

-- ----------------------------
-- Table structure for device
-- ----------------------------
DROP TABLE IF EXISTS `device`;
CREATE TABLE `device`  (
  `id` bigint UNSIGNED NOT NULL AUTO_INCREMENT,
  `type` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT NULL,
  `bind_id` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT NULL,
  `create_time` datetime NOT NULL,
  `update_time` datetime NULL DEFAULT NULL,
  `deleted_time` datetime NULL DEFAULT NULL,
  PRIMARY KEY (`id`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 13 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_general_ci ROW_FORMAT = DYNAMIC;

-- ----------------------------
-- Records of device
-- ----------------------------
INSERT INTO `device` VALUES (1, 'Buffer', '01', '2024-05-30 17:07:42', '2024-12-06 16:55:30', NULL);
INSERT INTO `device` VALUES (2, 'Buffer', '02', '2024-06-03 17:26:29', '2024-12-06 16:55:32', NULL);
INSERT INTO `device` VALUES (3, 'Buffer', '03', '2024-06-03 17:26:33', '2024-12-06 16:55:33', NULL);
INSERT INTO `device` VALUES (4, 'Buffer', '04', '2024-06-03 17:26:38', '2024-12-06 16:55:34', NULL);
INSERT INTO `device` VALUES (5, 'Lifter', '01', '2024-06-03 17:26:38', '2024-12-06 16:55:39', NULL);
INSERT INTO `device` VALUES (6, 'Lifter', '03', '2024-06-03 17:26:38', '2024-12-06 16:55:40', NULL);
INSERT INTO `device` VALUES (7, 'Lifter', '04', '2024-06-03 17:26:38', '2024-12-06 16:55:41', NULL);
INSERT INTO `device` VALUES (8, 'Buffer', '06', '2024-06-03 17:26:38', '2024-12-06 16:55:35', NULL);
INSERT INTO `device` VALUES (9, 'Buffer', '05', '2024-06-03 17:26:38', '2024-12-06 16:55:36', NULL);
INSERT INTO `device` VALUES (11, 'Buffer', '07', '2024-12-06 16:38:30', '2024-12-06 16:55:37', NULL);
INSERT INTO `device` VALUES (12, 'Buffer', '08', '2024-12-06 16:38:31', '2024-12-06 16:55:38', NULL);

-- ----------------------------
-- Table structure for device_warning_alarm
-- ----------------------------
DROP TABLE IF EXISTS `device_warning_alarm`;
CREATE TABLE `device_warning_alarm`  (
  `primaryKey` bigint UNSIGNED NOT NULL AUTO_INCREMENT,
  `device_type` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `device_id` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `write_warning_code1` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `write_alarm_code1` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `read_warning_code1` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `read_warning_code2` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `read_alarm_code1` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `read_alarm_code2` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `read_alarm_code3` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `read_alarm_code4` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `read_alarm_code5` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `create_time` datetime NOT NULL,
  `update_time` datetime NULL DEFAULT NULL,
  `deleted_time` datetime NULL DEFAULT NULL,
  PRIMARY KEY (`primaryKey`) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci ROW_FORMAT = DYNAMIC;

-- ----------------------------
-- Records of device_warning_alarm
-- ----------------------------

-- ----------------------------
-- Table structure for history_main_task
-- ----------------------------
DROP TABLE IF EXISTS `history_main_task`;
CREATE TABLE `history_main_task`  (
  `id` bigint UNSIGNED NOT NULL AUTO_INCREMENT,
  `main_task_id` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `status` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `cancel_reason` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `task_type` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `device_id` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `port_id` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `agv_id` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `roller_id` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `floors` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `caller` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `port_floor` tinyint NULL DEFAULT NULL,
  `execute_floors` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `agv_task_id` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `rcs_uuid` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `roller_task_id` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `roller_task_from` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `tcs_task_id` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `tcs_task_from` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `task_cancel_status` bigint NULL DEFAULT NULL,
  `repeat_count` bigint NULL DEFAULT NULL,
  `priority` tinyint NULL DEFAULT NULL,
  `bounty_count` double NULL DEFAULT NULL,
  `dead_line` datetime NULL DEFAULT NULL,
  `rcs_start_time` datetime NULL DEFAULT NULL,
  `docking_start` datetime NULL DEFAULT NULL,
  `create_time` datetime NOT NULL,
  `update_time` datetime NULL DEFAULT NULL,
  `deleted_time` datetime NULL DEFAULT NULL,
  PRIMARY KEY (`id`) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci ROW_FORMAT = DYNAMIC;

-- ----------------------------
-- Records of history_main_task
-- ----------------------------

-- ----------------------------
-- Table structure for history_roller_task
-- ----------------------------
DROP TABLE IF EXISTS `history_roller_task`;
CREATE TABLE `history_roller_task`  (
  `id` bigint UNSIGNED NOT NULL AUTO_INCREMENT,
  `roller_task_id` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `roller_task_status` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `roller_task_type` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `roller_id` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `main_task_id` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `finish_floors` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `execute_floors` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `create_time` datetime NOT NULL,
  `update_time` datetime NULL DEFAULT NULL,
  `deleted_time` datetime NULL DEFAULT NULL,
  PRIMARY KEY (`id`) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci ROW_FORMAT = DYNAMIC;

-- ----------------------------
-- Records of history_roller_task
-- ----------------------------

-- ----------------------------
-- Table structure for history_tcs_task
-- ----------------------------
DROP TABLE IF EXISTS `history_tcs_task`;
CREATE TABLE `history_tcs_task`  (
  `id` bigint UNSIGNED NOT NULL AUTO_INCREMENT,
  `tcs_task_id` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `device_id` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `device_type` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `port_id` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `port_task_status` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `port_task_type` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `task_status` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `execute_floors` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `finish_floors` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `main_task_id` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `create_time` datetime NOT NULL,
  `update_time` datetime NULL DEFAULT NULL,
  `deleted_time` datetime NULL DEFAULT NULL,
  PRIMARY KEY (`id`) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci ROW_FORMAT = DYNAMIC;

-- ----------------------------
-- Records of history_tcs_task
-- ----------------------------

-- ----------------------------
-- Table structure for lifter
-- ----------------------------
DROP TABLE IF EXISTS `lifter`;
CREATE TABLE `lifter`  (
  `id` bigint UNSIGNED NOT NULL AUTO_INCREMENT,
  `lifter_id` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT NULL,
  `lifter_ip` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT NULL,
  `mid_ware_net_status` tinyint NULL DEFAULT NULL,
  `plc_net_status` tinyint NULL DEFAULT NULL,
  `usable_status` tinyint NULL DEFAULT NULL,
  `port_list` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT NULL,
  `load_port_list` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT NULL,
  `unload_port_list` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT NULL,
  `create_time` datetime NOT NULL,
  `update_time` datetime NULL DEFAULT NULL,
  `deleted_time` datetime NULL DEFAULT NULL,
  `enable_status` tinyint NULL DEFAULT NULL,
  PRIMARY KEY (`id`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 34 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_general_ci ROW_FORMAT = DYNAMIC;

-- ----------------------------
-- Records of lifter
-- ----------------------------
INSERT INTO `lifter` VALUES (1, '01', '10.12.219.161', 1, 1, 1, '{\"0301FG1\"}', '{\"0303FG1\"}', '{}', '2024-06-27 09:42:58', NULL, NULL, 1);
INSERT INTO `lifter` VALUES (2, '03', '10.12.219.244', 1, 1, 1, '{\"0303FD1\"}', '{}', '{\"0301FD1\"}', '2024-06-27 09:42:58', NULL, NULL, 1);
INSERT INTO `lifter` VALUES (3, '04', '10.12.219.243', 1, 1, 1, '{\"0304FD1\"}', '{}', '{\"0302FD1\"}', '2024-06-27 09:42:58', NULL, NULL, 1);

-- ----------------------------
-- Table structure for lifter_status
-- ----------------------------
DROP TABLE IF EXISTS `lifter_status`;
CREATE TABLE `lifter_status`  (
  `id` bigint UNSIGNED NOT NULL AUTO_INCREMENT,
  `device_type` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `device_id` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `create_time` datetime NOT NULL,
  `update_time` datetime NULL DEFAULT NULL,
  `deleted_time` datetime NULL DEFAULT NULL,
  `write_alive_count` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `write_warning_code1` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `write_alarm_code1` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `write_task_status` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `write_task_code` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `write_agv_work_floor` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `write_agv_code` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `write_agv_arrived` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `write_mcs_task_cancel` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `read_alive_count` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `read_usable_status` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `read_warning_code1` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `read_warning_code2` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `read_alarm_code1` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `read_alarm_code2` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `read_alarm_code3` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `read_alarm_code4` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `read_alarm_code5` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `read_call_floor` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `read_load_type` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `read_task_status` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `read_mcs_task_cancel` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `write_plc_auto_task_abort` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `read_plc_auto_task_abort` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `read_material_type` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  PRIMARY KEY (`id`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 4 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci ROW_FORMAT = DYNAMIC;

-- ----------------------------
-- Records of lifter_status
-- ----------------------------
INSERT INTO `lifter_status` VALUES (1, '03', '01', '2024-08-21 23:51:48', '2024-11-19 23:34:12', NULL, '1', '0000000000000000', '0000000000000000', '0', '0', '0', '0000', '0', '0', '0', '2', '0000000000000000', '0000000000000000', '1000000000010000', '0000000000000000', '0000000000000000', '0000000000000000', '0000000000000000', '0', '2', '0', '0', NULL, NULL, NULL);
INSERT INTO `lifter_status` VALUES (2, '03', '03', '2024-08-20 17:29:00', '2024-11-27 14:40:45', NULL, '0', '0000000000000000', '0000000000000000', '0', '0', '0', '0000', '0', '0', '0', '2', '0000000000000000', '0000000000000000', '0000000000000000', '0000000000000000', '0000000000000000', '0000000000000000', '0000000000000000', '0', '1', '0', '0', NULL, NULL, NULL);

-- ----------------------------
-- Table structure for main_task
-- ----------------------------
DROP TABLE IF EXISTS `main_task`;
CREATE TABLE `main_task`  (
  `id` bigint UNSIGNED NOT NULL AUTO_INCREMENT,
  `main_task_id` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `status` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `cancel_reason` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `task_type` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `device_id` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `port_id` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `agv_id` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `roller_id` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `floors` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `caller` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `port_floor` tinyint NULL DEFAULT NULL,
  `execute_floors` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `agv_task_id` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `rcs_uuid` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `roller_task_id` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `roller_task_from` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `tcs_task_id` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `tcs_task_from` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `task_cancel_status` bigint NULL DEFAULT NULL,
  `repeat_count` bigint NULL DEFAULT NULL,
  `priority` tinyint NULL DEFAULT NULL,
  `bounty_count` double NULL DEFAULT NULL,
  `dead_line` datetime NULL DEFAULT NULL,
  `rcs_start_time` datetime NULL DEFAULT NULL,
  `docking_start` datetime NULL DEFAULT NULL,
  `create_time` datetime NOT NULL,
  `update_time` datetime NULL DEFAULT NULL,
  `deleted_time` datetime NULL DEFAULT NULL,
  PRIMARY KEY (`id`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 1 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci ROW_FORMAT = DYNAMIC;

-- ----------------------------
-- Records of main_task
-- ----------------------------

-- ----------------------------
-- Table structure for port
-- ----------------------------
DROP TABLE IF EXISTS `port`;
CREATE TABLE `port`  (
  `id` bigint UNSIGNED NOT NULL AUTO_INCREMENT,
  `port_id` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT NULL,
  `lock` tinyint NULL DEFAULT NULL,
  `status` tinyint NULL DEFAULT NULL,
  `port_location` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT NULL,
  `load_type` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT NULL,
  `floors` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT NULL,
  `create_time` datetime NOT NULL,
  `update_time` datetime NULL DEFAULT NULL,
  `deleted_time` datetime NULL DEFAULT NULL,
  `repair_location` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT NULL,
  PRIMARY KEY (`id`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 6675 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_general_ci ROW_FORMAT = DYNAMIC;

-- ----------------------------
-- Records of port
-- ----------------------------
INSERT INTO `port` VALUES (1, '0201FD2', 1, -1, '223170DD026000', '1', '[{\"floor\":\"1\",\"taskCall\":\"None\",\"materialType\":\"None\"},{\"floor\":\"2\",\"taskCall\":\"None\",\"materialType\":\"None\"}]', '2024-05-30 17:13:11', '2024-09-14 20:33:38', NULL, '244500DD037270');
INSERT INTO `port` VALUES (2, '0201FG1', 1, -1, '222655DD026000', '2', '[{\"floor\":\"1\",\"taskCall\":\"None\",\"materialType\":\"None\"},{\"floor\":\"2\",\"taskCall\":\"None\",\"materialType\":\"None\"}]', '2024-05-30 17:10:03', '2024-11-29 14:07:47', NULL, '244500DD037270');
INSERT INTO `port` VALUES (3, '0202FD2', 1, -1, '221215DD026000', '1', '[{\"floor\":\"1\",\"taskCall\":\"None\",\"materialType\":\"None\"},{\"floor\":\"2\",\"taskCall\":\"None\",\"materialType\":\"None\"}]', '2024-06-03 17:27:59', '2024-09-14 20:34:15', NULL, '244500DD037270');
INSERT INTO `port` VALUES (4, '0202FG1', 1, -1, '220705DD026000', '2', '[{\"floor\":\"1\",\"taskCall\":\"None\",\"materialType\":\"None\"},{\"floor\":\"2\",\"taskCall\":\"None\",\"materialType\":\"None\"}]', '2024-06-03 17:27:54', '2024-09-14 20:34:15', NULL, '244500DD037270');
INSERT INTO `port` VALUES (5, '0203FD2', 1, -1, '220493DD035260', '1', '[{\"floor\":\"1\",\"taskCall\":\"None\",\"materialType\":\"None\"},{\"floor\":\"2\",\"taskCall\":\"None\",\"materialType\":\"None\"}]', '2024-06-03 17:28:12', '2024-08-21 23:41:02', NULL, '244500DD037270');
INSERT INTO `port` VALUES (6, '0203FG1', 1, -1, '222930DD035260', '2', '[{\"floor\":\"1\",\"taskCall\":\"None\",\"materialType\":\"None\"},{\"floor\":\"2\",\"taskCall\":\"None\",\"materialType\":\"None\"}]', '2024-06-03 17:28:07', '2024-08-21 23:41:02', NULL, '244500DD037270');
INSERT INTO `port` VALUES (7, '0204FD2', 1, -1, '220420DD035260', '1', '[{\"floor\":\"1\",\"taskCall\":\"None\",\"materialType\":\"None\"},{\"floor\":\"2\",\"taskCall\":\"None\",\"materialType\":\"None\"}]', '2024-06-03 17:28:24', '2024-09-19 22:01:42', NULL, '244500DD037270');
INSERT INTO `port` VALUES (8, '0204FG1', 1, -1, '220970DD035260', '2', '[{\"floor\":\"1\",\"taskCall\":\"None\",\"materialType\":\"None\"},{\"floor\":\"2\",\"taskCall\":\"None\",\"materialType\":\"None\"}]', '2024-06-03 17:28:12', '2024-09-19 22:01:41', NULL, '244500DD037270');
INSERT INTO `port` VALUES (9, '0205FD2', 1, -1, '243610DD035310', '1', '[{\"floor\":\"1\",\"taskCall\":\"None\",\"materialType\":\"None\"},{\"floor\":\"2\",\"taskCall\":\"None\",\"materialType\":\"None\"}]', '2024-06-03 17:28:24', '2024-09-23 16:57:01', NULL, '244500DD037270');
INSERT INTO `port` VALUES (10, '0205FG1', 1, -1, '244080DD035310', '2', '[{\"floor\":\"1\",\"taskCall\":\"None\",\"materialType\":\"None\"},{\"floor\":\"2\",\"taskCall\":\"None\",\"materialType\":\"None\"}]', '2024-06-03 17:28:24', '2024-09-23 16:57:01', NULL, '244500DD037270');
INSERT INTO `port` VALUES (11, '0206FD2', 1, -1, '241650DD035310', '1', '[{\"floor\":\"1\",\"taskCall\":\"None\",\"materialType\":\"None\"},{\"floor\":\"2\",\"taskCall\":\"None\",\"materialType\":\"None\"}]', '2024-06-03 17:28:24', '2024-11-22 16:30:40', NULL, '244500DD037270');
INSERT INTO `port` VALUES (12, '0206FG1', 1, -1, '242150DD035310', '2', '[{\"floor\":\"1\",\"taskCall\":\"None\",\"materialType\":\"None\"},{\"floor\":\"2\",\"taskCall\":\"None\",\"materialType\":\"None\"}]', '2024-06-03 17:28:24', '2024-11-22 16:30:40', NULL, '244500DD037270');
INSERT INTO `port` VALUES (13, '0301FG1', 1, -1, '142720DD053440', '2', '[{\"floor\":\"1\",\"taskCall\":\"None\",\"materialType\":\"None\"},{\"floor\":\"2\",\"taskCall\":\"None\",\"materialType\":\"None\"}]', '2024-06-27 09:45:48', '2024-11-19 21:44:12', NULL, '244500DD037270');
INSERT INTO `port` VALUES (14, '0303FD1', 1, -1, '195250DD079090', '1', '[{\"floor\":\"1\",\"taskCall\":\"None\",\"materialType\":\"None\"},{\"floor\":\"2\",\"taskCall\":\"None\",\"materialType\":\"None\"}]', '2024-06-27 09:46:05', '2024-12-06 01:30:31', NULL, '244500DD037270');
INSERT INTO `port` VALUES (15, '0304FD1', 1, -1, '1', '1', '[{\"floor\":\"1\",\"taskCall\":\"None\",\"materialType\":\"None\"},{\"floor\":\"2\",\"taskCall\":\"None\",\"materialType\":\"None\"}]', '2024-06-27 09:46:22', '2024-07-14 10:44:18', NULL, '244500DD037270');
INSERT INTO `port` VALUES (16, '0207FD2', 1, -1, '244440DD025910', '1', '[{\"floor\":\"1\",\"taskCall\":\"None\",\"materialType\":\"None\"},{\"floor\":\"2\",\"taskCall\":\"None\",\"materialType\":\"None\"}]', '2024-12-06 16:42:24', '2024-12-06 16:42:31', NULL, '244500DD037270');
INSERT INTO `port` VALUES (17, '0207FG1', 1, -1, '243930DD025910', '2', '[{\"floor\":\"1\",\"taskCall\":\"None\",\"materialType\":\"None\"},{\"floor\":\"2\",\"taskCall\":\"None\",\"materialType\":\"None\"}]', '2024-12-06 16:42:26', '2024-12-06 16:42:32', NULL, '244500DD037270');
INSERT INTO `port` VALUES (18, '0208FD2', 1, -1, '242380DD025910', '1', '[{\"floor\":\"1\",\"taskCall\":\"None\",\"materialType\":\"None\"},{\"floor\":\"2\",\"taskCall\":\"None\",\"materialType\":\"None\"}]', '2024-12-06 16:42:27', '2024-12-06 16:42:34', NULL, '244500DD037270');
INSERT INTO `port` VALUES (19, '0208FG1', 1, -1, '241870DD251910', '2', '[{\"floor\":\"1\",\"taskCall\":\"None\",\"materialType\":\"None\"},{\"floor\":\"2\",\"taskCall\":\"None\",\"materialType\":\"None\"}]', '2024-12-06 16:42:29', '2024-12-06 16:42:35', NULL, '244500DD037270');

-- ----------------------------
-- Table structure for roller
-- ----------------------------
DROP TABLE IF EXISTS `roller`;
CREATE TABLE `roller`  (
  `id` bigint UNSIGNED NOT NULL AUTO_INCREMENT,
  `roller_id` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT NULL,
  `roller_ip` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT NULL,
  `bind_agv_id` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT NULL,
  `upper_floor` int NULL DEFAULT NULL,
  `lower_floor` int NULL DEFAULT NULL,
  `floors` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT NULL,
  `mid_ware_net_status` tinyint NULL DEFAULT NULL,
  `plc_net_status` tinyint NULL DEFAULT NULL,
  `usable_status` tinyint NULL DEFAULT NULL,
  `create_time` datetime NOT NULL,
  `update_time` datetime NULL DEFAULT NULL,
  `deleted_time` datetime NULL DEFAULT NULL,
  `enable_status` int NULL DEFAULT NULL,
  PRIMARY KEY (`id`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 556 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_general_ci ROW_FORMAT = DYNAMIC;

-- ----------------------------
-- Records of roller
-- ----------------------------
INSERT INTO `roller` VALUES (1, '01', '172.168.40.215', '2194', 2, 2, '[{\"floor\":\"1\",\"taskCall\":\"None\",\"materialType\":\"None\"},{\"floor\":\"2\",\"taskCall\":\"None\",\"materialType\":\"None\"}]', 1, 1, 1, '2024-07-17 22:39:59', '2024-12-05 02:35:19', NULL, 1);
INSERT INTO `roller` VALUES (2, '02', '172.168.40.216', '2195', 2, 2, '[{\"floor\":\"1\",\"taskCall\":\"None\",\"materialType\":\"None\"},{\"floor\":\"2\",\"taskCall\":\"None\",\"materialType\":\"None\"}]', 1, 1, 1, '2024-07-17 22:40:00', '2024-11-27 14:40:38', NULL, 1);
INSERT INTO `roller` VALUES (3, '03', '172.168.40.217', '2196', 2, 2, '[{\"floor\":\"1\",\"taskCall\":\"None\",\"materialType\":\"None\"},{\"floor\":\"2\",\"taskCall\":\"None\",\"materialType\":\"None\"}]', 1, 1, 1, '2024-07-17 22:40:01', '2024-11-27 14:40:39', NULL, 1);
INSERT INTO `roller` VALUES (4, '04', '172.168.40.218', '2197', 2, 2, '[{\"floor\":\"1\",\"taskCall\":\"None\",\"materialType\":\"None\"},{\"floor\":\"2\",\"taskCall\":\"None\",\"materialType\":\"None\"}]', 1, 1, 1, '2024-07-17 22:40:02', '2024-11-27 14:40:39', NULL, 1);
INSERT INTO `roller` VALUES (5, '05', '172.168.40.219', '2198', 2, 2, '[{\"floor\":\"1\",\"taskCall\":\"None\",\"materialType\":\"None\"},{\"floor\":\"2\",\"taskCall\":\"None\",\"materialType\":\"None\"}]', 1, 1, 1, '2024-07-17 22:40:03', '2024-11-27 14:40:39', NULL, 1);
INSERT INTO `roller` VALUES (6, '06', '172.168.40.222', '2199', 2, 2, '[{\"floor\":\"1\",\"taskCall\":\"None\",\"materialType\":\"None\"},{\"floor\":\"2\",\"taskCall\":\"None\",\"materialType\":\"None\"}]', 1, 1, 1, '2024-07-17 22:39:56', '2024-11-27 14:40:39', NULL, 1);
INSERT INTO `roller` VALUES (7, '07', '172.168.40.223', '2203', 2, 2, '[{\"floor\":\"1\",\"taskCall\":\"None\",\"materialType\":\"None\"},{\"floor\":\"2\",\"taskCall\":\"None\",\"materialType\":\"None\"}]', 1, 1, 1, '2024-05-30 17:16:24', '2024-11-27 14:40:39', NULL, 1);
INSERT INTO `roller` VALUES (8, '08', '172.168.40.210', '2204', 2, 2, '[{\"floor\":\"1\",\"taskCall\":\"None\",\"materialType\":\"None\"},{\"floor\":\"2\",\"taskCall\":\"None\",\"materialType\":\"None\"}]', 1, 1, 1, '2024-06-03 16:14:44', '2024-11-27 14:40:38', NULL, 1);
INSERT INTO `roller` VALUES (9, '09', '172.168.40.211', '2205', 0, 2, '[{\"floor\":\"1\",\"taskCall\":\"None\",\"materialType\":\"None\"},{\"floor\":\"2\",\"taskCall\":\"None\",\"materialType\":\"None\"}]', 1, 1, 1, '2024-06-03 16:14:57', '2024-11-27 14:40:39', NULL, 1);
INSERT INTO `roller` VALUES (10, '10', '172.168.40.212', '2206', 2, 2, '[{\"floor\":\"1\",\"taskCall\":\"None\",\"materialType\":\"None\"},{\"floor\":\"2\",\"taskCall\":\"None\",\"materialType\":\"None\"}]', 1, 1, 1, '2024-06-03 16:15:02', '2024-11-27 14:40:39', NULL, 1);
INSERT INTO `roller` VALUES (11, '11', '172.168.40.213', '2207', 2, 2, '[{\"floor\":\"1\",\"taskCall\":\"None\",\"materialType\":\"None\"},{\"floor\":\"2\",\"taskCall\":\"None\",\"materialType\":\"None\"}]', 1, 1, 1, '2024-07-17 22:39:58', '2024-11-27 14:40:38', NULL, 1);
INSERT INTO `roller` VALUES (12, '12', '172.168.40.214', '2208', 2, 2, '[{\"floor\":\"1\",\"taskCall\":\"None\",\"materialType\":\"None\"},{\"floor\":\"2\",\"taskCall\":\"None\",\"materialType\":\"None\"}]', 1, 1, 1, '2024-07-17 22:39:58', '2024-11-27 14:40:38', NULL, 1);

-- ----------------------------
-- Table structure for roller_status
-- ----------------------------
DROP TABLE IF EXISTS `roller_status`;
CREATE TABLE `roller_status`  (
  `id` bigint UNSIGNED NOT NULL AUTO_INCREMENT,
  `device_id` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `device_type` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `create_time` datetime NOT NULL,
  `update_time` datetime NULL DEFAULT NULL,
  `deleted_time` datetime NULL DEFAULT NULL,
  `write_midware_version` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `write_alive_count` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `write_warning_code1` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `write_alarm_code1` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `write_task_status` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `write_operation_direction` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `writer_load_type` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `write_task_code` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `write_next_station` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `write_task_trigger` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `write_agv_arrived` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `write_manual_operation` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `write_mcs_task_cancel` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `read_device_version` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `read_alive_count` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `read_usable_status` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `read_warning_code1` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `read_warning_code2` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `read_alarm_code1` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `read_alarm_code2` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `read_agv_task_lock` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `read_product_status` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `read_product_status_manual_confirm` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `read_next_station_manual_confirm` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `read_task_status` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `read_task_trigger` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `read_task_result` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `read_manual_operation` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `read_mcs_task_cancel` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `write_sn_code_scan` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `read_sn_code_scan` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `write_auto_online` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `write_next_station_type` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `write_task_result` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `read_device_reset` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `read_auto_online` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `write_material_type` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  PRIMARY KEY (`id`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 556 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci ROW_FORMAT = DYNAMIC;

-- ----------------------------
-- Records of roller_status
-- ----------------------------
INSERT INTO `roller_status` VALUES (1, '01', '01', '2024-08-29 15:17:06', '2024-09-27 17:53:16', NULL, '0', '86', '0000000000000000', '0000000000000000', '{\"upperFloor\":\"0\",\"LowerFloor\":\"1\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '{\"upperFloor\":\"\",\"LowerFloor\":\"\"}', '{\"upperFloor\":\" \",\"LowerFloor\":\" \"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '0', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '1', '86', '1', '0000000000000000', '0000000000000000', '0000000000000000', '0000000000000000', '1', '{\"upperFloor\":\"2\",\"LowerFloor\":\"2\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"1\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '0', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '{\"upperFloor\":\"\",\"LowerFloor\":\"\"}', '{\"upperFloor\":\"\",\"LowerFloor\":\"\"}', '0', NULL, '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '0', '0', NULL);
INSERT INTO `roller_status` VALUES (2, '02', '01', '2024-08-25 21:43:30', '2024-11-22 16:50:47', NULL, '0', '684', '0000000000000000', '0000000000000000', '{\"upperFloor\":\"1\",\"LowerFloor\":\"1\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '{\"upperFloor\":\"\",\"LowerFloor\":\"\"}', '{\"upperFloor\":\"Give30261452991\",\"LowerFloor\":\"Give30261452991\"}', '{\"upperFloor\":\"06\",\"LowerFloor\":\"06\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '0', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '1', '684', '1', '0000000000000000', '0000000000000000', '0000000000000000', '0000000000000000', '1', '{\"upperFloor\":\"2\",\"LowerFloor\":\"2\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '{\"upperFloor\":\"1\",\"LowerFloor\":\"0\"}', '{\"upperFloor\":\"1\",\"LowerFloor\":\"1\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '0', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '{\"upperFloor\":\"\",\"LowerFloor\":\"\"}', '{\"upperFloor\":\"\",\"LowerFloor\":\"\"}', '1', '{\"upperFloor\":\"02\",\"LowerFloor\":\"02\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '0', '1', NULL);
INSERT INTO `roller_status` VALUES (3, '03', '01', '2024-08-29 16:57:56', '2024-11-13 08:07:05', NULL, '0', '5872', '0000000000000000', '0000000000000000', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '{\"upperFloor\":\"\",\"LowerFloor\":\"\"}', '{\"upperFloor\":\" \",\"LowerFloor\":\" \"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '1', '5873', '1', '0000000000000000', '0000000000000000', '0000000000000000', '', '1', '{\"upperFloor\":\"2\",\"LowerFloor\":\"2\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '{\"upperFloor\":\"\",\"LowerFloor\":\"\"}', '{\"upperFloor\":\"\",\"LowerFloor\":\"\"}', '1', NULL, NULL, NULL, '0', NULL);
INSERT INTO `roller_status` VALUES (4, '04', '01', '2024-08-21 17:17:22', '2024-11-22 16:55:09', NULL, '0', '714', '0000000000000000', '0000000000000000', '{\"upperFloor\":\"1\",\"LowerFloor\":\"1\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '{\"upperFloor\":\"\",\"LowerFloor\":\"\"}', '{\"upperFloor\":\" \",\"LowerFloor\":\" \"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '0', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '1', '714', '1', '0000000000000000', '0000000000000000', '0000000000000000', '0000000000000000', '1', '{\"upperFloor\":\"2\",\"LowerFloor\":\"2\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '{\"upperFloor\":\"1\",\"LowerFloor\":\"1\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '0', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '{\"upperFloor\":\"\",\"LowerFloor\":\"\"}', '{\"upperFloor\":\"\",\"LowerFloor\":\"\"}', '0', NULL, '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '0', '0', NULL);
INSERT INTO `roller_status` VALUES (5, '05', '01', '2024-08-25 21:38:00', '2024-11-22 15:23:53', NULL, '0', '160', '0000000000000000', '0000000000000000', '{\"upperFloor\":\"1\",\"LowerFloor\":\"0\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '{\"upperFloor\":\"\",\"LowerFloor\":\"\"}', '{\"upperFloor\":\" \",\"LowerFloor\":\" \"}', '{\"upperFloor\":\"\",\"LowerFloor\":\"06\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '0', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '1', '161', '2', '0000000000000000', '0000000000000000', '0000010000000000', '0000000000000000', '1', '{\"upperFloor\":\"2\",\"LowerFloor\":\"2\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '{\"upperFloor\":\"1\",\"LowerFloor\":\"1\"}', '{\"upperFloor\":\"1\",\"LowerFloor\":\"2\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"22\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '0', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '{\"upperFloor\":\"\",\"LowerFloor\":\"\"}', '{\"upperFloor\":\"\",\"LowerFloor\":\"\"}', '0', '{\"upperFloor\":\"\",\"LowerFloor\":\"02\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '0', '1', NULL);
INSERT INTO `roller_status` VALUES (6, '06', '01', '2024-08-25 21:11:37', '2024-11-22 16:50:41', NULL, '0', '228', '0000000000000000', '0000000000000000', '{\"upperFloor\":\"1\",\"LowerFloor\":\"0\"}', '{\"upperFloor\":\"1\",\"LowerFloor\":\"1\"}', '{\"upperFloor\":\"\",\"LowerFloor\":\"\"}', '{\"upperFloor\":\"Down30626908698\",\"LowerFloor\":\"Down30626908698\"}', '{\"upperFloor\":\"03\",\"LowerFloor\":\"03\"}', '{\"upperFloor\":\"1\",\"LowerFloor\":\"1\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '0', '{\"upperFloor\":\"1\",\"LowerFloor\":\"0\"}', '1', '228', '1', '0000000000000000', '0000000000000000', '0000000000000000', '0000000000000000', '1', '{\"upperFloor\":\"2\",\"LowerFloor\":\"2\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '{\"upperFloor\":\"2\",\"LowerFloor\":\"2\"}', '{\"upperFloor\":\"11\",\"LowerFloor\":\"11\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '0', '{\"upperFloor\":\"1\",\"LowerFloor\":\"0\"}', '{\"upperFloor\":\"\",\"LowerFloor\":\"\"}', '{\"upperFloor\":\"\",\"LowerFloor\":\"\"}', '0', '{\"upperFloor\":\"03\",\"LowerFloor\":\"03\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '0', '0', NULL);
INSERT INTO `roller_status` VALUES (7, '07', '01', '2024-08-20 20:08:41', '2024-08-24 05:33:37', NULL, '0', '5254', '0000000000000000', '0000000000000000', '{\"upperFloor\":\"0\",\"LowerFloor\":\"1\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '{\"upperFloor\":\"\",\"LowerFloor\":\"\"}', '{\"upperFloor\":\" \",\"LowerFloor\":\" \"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '1', '0', '2', '0000000000000000', '0000000000000000', '0000000000000000', '', '1', '{\"upperFloor\":\"2\",\"LowerFloor\":\"2\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"1\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '{\"upperFloor\":\"\",\"LowerFloor\":\"\"}', '{\"upperFloor\":\"\",\"LowerFloor\":\"\"}', NULL, NULL, NULL, NULL, NULL, NULL);
INSERT INTO `roller_status` VALUES (8, '08', '01', '2024-08-29 17:32:46', '2024-11-22 16:50:45', NULL, '0', '686', '0000000000000000', '0000000000000000', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '{\"upperFloor\":\"\",\"LowerFloor\":\"\"}', '{\"upperFloor\":\" \",\"LowerFloor\":\" \"}', '{\"upperFloor\":\"06\",\"LowerFloor\":\"06\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '0', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '1', '687', '1', '0000000000000000', '0000000000000000', '0000000000000000', '0000000000000000', '1', '{\"upperFloor\":\"2\",\"LowerFloor\":\"2\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '{\"upperFloor\":\"1\",\"LowerFloor\":\"1\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '0', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '{\"upperFloor\":\"\",\"LowerFloor\":\"\"}', '{\"upperFloor\":\"\",\"LowerFloor\":\"\"}', '0', '{\"upperFloor\":\"\",\"LowerFloor\":\"02\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '0', '0', NULL);
INSERT INTO `roller_status` VALUES (9, '09', '01', '2024-08-23 23:11:36', '2024-11-15 15:23:42', NULL, '0', '25975', '0000000000000000', '0000000000000000', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '{\"upperFloor\":\"\",\"LowerFloor\":\"\"}', '{\"upperFloor\":\" \",\"LowerFloor\":\" \"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '0', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '1', '25975', '2', '0000000000000000', '0000000000000000', '0000000000000000', '0000000000000000', '1', '{\"upperFloor\":\"0\",\"LowerFloor\":\"2\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '0', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '{\"upperFloor\":\"\",\"LowerFloor\":\"\"}', '{\"upperFloor\":\"\",\"LowerFloor\":\"\"}', '0', NULL, '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '0', '0', NULL);
INSERT INTO `roller_status` VALUES (10, '10', '01', '2024-08-20 17:34:53', '2024-11-15 23:12:24', NULL, '0', '28790', '0000000000000000', '0000000000000000', '{\"upperFloor\":\"1\",\"LowerFloor\":\"1\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '{\"upperFloor\":\"\",\"LowerFloor\":\"\"}', '{\"upperFloor\":\" \",\"LowerFloor\":\" \"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '0', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '1', '28790', '1', '0000000000000000', '0000000000000000', '0000000000000000', '0000000000000000', '1', '{\"upperFloor\":\"2\",\"LowerFloor\":\"2\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '{\"upperFloor\":\"1\",\"LowerFloor\":\"0\"}', '{\"upperFloor\":\"1\",\"LowerFloor\":\"1\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '0', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '{\"upperFloor\":\"\",\"LowerFloor\":\"\"}', '{\"upperFloor\":\"\",\"LowerFloor\":\"\"}', '1', NULL, '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '0', '1', NULL);
INSERT INTO `roller_status` VALUES (11, '11', '01', '2024-08-23 15:21:13', '2024-11-22 20:02:42', NULL, '0', '8497', '0000000000000000', '0000000000000000', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '{\"upperFloor\":\"\",\"LowerFloor\":\"\"}', '{\"upperFloor\":\"Give31108135905\",\"LowerFloor\":\"Give31108135905\"}', '{\"upperFloor\":\"06\",\"LowerFloor\":\"06\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '0', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '1', '8497', '2', '0000000000000000', '0000000000000000', '0000000000000001', '0000000000000000', '1', '{\"upperFloor\":\"2\",\"LowerFloor\":\"2\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '0', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '{\"upperFloor\":\"\",\"LowerFloor\":\"\"}', '{\"upperFloor\":\"\",\"LowerFloor\":\"\"}', '1', '{\"upperFloor\":\"02\",\"LowerFloor\":\"02\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '0', '1', NULL);
INSERT INTO `roller_status` VALUES (12, '12', '01', '2024-08-25 21:50:34', '2024-11-22 16:55:24', NULL, '0', '707', '0000000000000000', '0000000000000000', '{\"upperFloor\":\"1\",\"LowerFloor\":\"1\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '{\"upperFloor\":\"\",\"LowerFloor\":\"\"}', '{\"upperFloor\":\" \",\"LowerFloor\":\" \"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '0', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '1', '707', '1', '0000000000000000', '0000000000000000', '0000000000000000', '0000000000000000', '1', '{\"upperFloor\":\"2\",\"LowerFloor\":\"2\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '{\"upperFloor\":\"1\",\"LowerFloor\":\"1\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '0', '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '{\"upperFloor\":\"\",\"LowerFloor\":\"\"}', '{\"upperFloor\":\"\",\"LowerFloor\":\"\"}', '0', NULL, '{\"upperFloor\":\"0\",\"LowerFloor\":\"0\"}', '0', '0', NULL);

-- ----------------------------
-- Table structure for roller_task
-- ----------------------------
DROP TABLE IF EXISTS `roller_task`;
CREATE TABLE `roller_task`  (
  `id` bigint UNSIGNED NOT NULL AUTO_INCREMENT,
  `roller_task_id` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `roller_task_status` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `roller_task_type` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `roller_id` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `main_task_id` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `finish_floors` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `execute_floors` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `create_time` datetime NOT NULL,
  `update_time` datetime NULL DEFAULT NULL,
  `deleted_time` datetime NULL DEFAULT NULL,
  PRIMARY KEY (`id`) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci ROW_FORMAT = DYNAMIC;

-- ----------------------------
-- Records of roller_task
-- ----------------------------

-- ----------------------------
-- Table structure for tcs_task
-- ----------------------------
DROP TABLE IF EXISTS `tcs_task`;
CREATE TABLE `tcs_task`  (
  `id` bigint UNSIGNED NOT NULL AUTO_INCREMENT,
  `tcs_task_id` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `device_id` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `device_type` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `port_id` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `port_task_status` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `port_task_type` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `task_status` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `execute_floors` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `finish_floors` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `main_task_id` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `create_time` datetime NOT NULL,
  `update_time` datetime NULL DEFAULT NULL,
  `deleted_time` datetime NULL DEFAULT NULL,
  PRIMARY KEY (`id`) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci ROW_FORMAT = DYNAMIC;

-- ----------------------------
-- Records of tcs_task
-- ----------------------------

-- ----------------------------
-- Table structure for worker
-- ----------------------------
DROP TABLE IF EXISTS `worker`;
CREATE TABLE `worker`  (
  `id` bigint UNSIGNED NOT NULL AUTO_INCREMENT,
  `worker_id` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL,
  `agv_id` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL,
  `vehicles_id` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL,
  `vehicles_type` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL,
  `status` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NULL DEFAULT NULL,
  `floors` varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL,
  `create_time` datetime NOT NULL,
  `update_time` datetime NULL DEFAULT NULL,
  `deleted_time` datetime NULL DEFAULT NULL,
  PRIMARY KEY (`id`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 1112 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci ROW_FORMAT = DYNAMIC;

-- ----------------------------
-- Records of worker
-- ----------------------------
INSERT INTO `worker` VALUES (1, '2194', '2194', '01', 'Roller', 'Working', '[{\"floor\":\"1\",\"taskCall\":\"None\",\"materialType\":\"None\"},{\"floor\":\"2\",\"taskCall\":\"None\",\"materialType\":\"None\"}]', '2024-07-17 23:36:36', '2024-12-06 09:27:28', NULL);
INSERT INTO `worker` VALUES (2, '2195', '2195', '02', 'Roller', 'Working', '[{\"floor\":\"1\",\"taskCall\":\"None\",\"materialType\":\"None\"},{\"floor\":\"2\",\"taskCall\":\"None\",\"materialType\":\"None\"}]', '2024-07-17 23:36:37', '2024-12-06 09:27:28', NULL);
INSERT INTO `worker` VALUES (3, '2196', '2196', '03', 'Roller', 'Working', '[{\"floor\":\"1\",\"taskCall\":\"None\",\"materialType\":\"None\"},{\"floor\":\"2\",\"taskCall\":\"None\",\"materialType\":\"None\"}]', '2024-07-17 23:36:38', '2024-12-06 09:27:28', NULL);
INSERT INTO `worker` VALUES (4, '2197', '2197', '04', 'Roller', 'Working', '[{\"floor\":\"1\",\"taskCall\":\"None\",\"materialType\":\"None\"},{\"floor\":\"2\",\"taskCall\":\"None\",\"materialType\":\"None\"}]', '2024-07-17 23:36:39', '2024-12-06 09:27:27', NULL);
INSERT INTO `worker` VALUES (5, '2198', '2198', '05', 'Roller', 'Working', '[{\"floor\":\"1\",\"taskCall\":\"None\",\"materialType\":\"None\"},{\"floor\":\"2\",\"taskCall\":\"None\",\"materialType\":\"None\"}]', '2024-07-17 23:36:40', '2024-12-06 09:27:27', NULL);
INSERT INTO `worker` VALUES (6, '2199', '2199', '06', 'Roller', 'Working', '[{\"floor\":\"1\",\"taskCall\":\"None\",\"materialType\":\"None\"},{\"floor\":\"2\",\"taskCall\":\"None\",\"materialType\":\"None\"}]', '2024-07-17 23:36:41', '2024-12-06 09:27:27', NULL);
INSERT INTO `worker` VALUES (7, '2203', '2203', '07', 'Roller', 'Working', '[{\"floor\":\"1\",\"taskCall\":\"None\",\"materialType\":\"None\"},{\"floor\":\"2\",\"taskCall\":\"None\",\"materialType\":\"None\"}]', '2024-06-27 01:38:22', '2024-12-06 09:27:27', NULL);
INSERT INTO `worker` VALUES (8, '2204', '2204', '08', 'Roller', 'Working', '[{\"floor\":\"1\",\"taskCall\":\"None\",\"materialType\":\"None\"},{\"floor\":\"2\",\"taskCall\":\"None\",\"materialType\":\"None\"}]', '2024-06-27 01:38:22', '2024-12-06 09:27:27', NULL);
INSERT INTO `worker` VALUES (9, '2205', '2205', '09', 'Roller', 'Working', '[{\"floor\":\"1\",\"taskCall\":\"None\",\"materialType\":\"None\"},{\"floor\":\"2\",\"taskCall\":\"None\",\"materialType\":\"None\"}]', '2024-06-27 01:38:22', '2024-12-06 09:27:27', NULL);
INSERT INTO `worker` VALUES (10, '2206', '2206', '10', 'Roller', 'Working', '[{\"floor\":\"1\",\"taskCall\":\"None\",\"materialType\":\"None\"},{\"floor\":\"2\",\"taskCall\":\"None\",\"materialType\":\"None\"}]', '2024-06-27 01:38:22', '2024-12-06 09:27:27', NULL);
INSERT INTO `worker` VALUES (11, '2207', '2207', '11', 'Roller', 'Working', '[{\"floor\":\"1\",\"taskCall\":\"None\",\"materialType\":\"None\"},{\"floor\":\"2\",\"taskCall\":\"None\",\"materialType\":\"None\"}]', '2024-07-17 23:36:34', '2024-12-06 09:27:27', NULL);
INSERT INTO `worker` VALUES (12, '2208', '2208', '12', 'Roller', 'Working', '[{\"floor\":\"1\",\"taskCall\":\"None\",\"materialType\":\"None\"},{\"floor\":\"2\",\"taskCall\":\"None\",\"materialType\":\"None\"}]', '2024-07-17 23:36:35', '2024-12-06 09:27:27', NULL);

SET FOREIGN_KEY_CHECKS = 1;
