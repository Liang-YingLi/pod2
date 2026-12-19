-- Baseline for the isolated pod2_regression database.
-- It intentionally keeps only one roller (01), one buffer (01) and one lifter (01)
-- enabled, so worker selection and task generation are deterministic.

SET FOREIGN_KEY_CHECKS = 0;

TRUNCATE TABLE main_task;
TRUNCATE TABLE task_command;
TRUNCATE TABLE roller_task;
TRUNCATE TABLE tcs_task;
TRUNCATE TABLE agv_task;
TRUNCATE TABLE history_main_task;
TRUNCATE TABLE history_roller_task;
TRUNCATE TABLE history_tcs_task;
TRUNCATE TABLE history_agv_task;
TRUNCATE TABLE agv_idle_schedule_task;
TRUNCATE TABLE alarm_record;
TRUNCATE TABLE sys_user;
TRUNCATE TABLE sys_audit_log;

SET FOREIGN_KEY_CHECKS = 1;

-- Device network / usability baseline. Real roller_pi and the device simulators
-- are expected to bring their own device back online through heartbeats.
UPDATE roller
SET roller_ip = '127.0.0.1',
    bind_agv_id = '2194',
    upper_floor = 2,
    lower_floor = 2,
    floors = '[{"floor":"1","taskCall":"None","materialType":"None"},{"floor":"2","taskCall":"None","materialType":"None"}]',
    mid_ware_net_status = 2,
    plc_net_status = 2,
    usable_status = 1,
    enable_status = 1,
    buffer_down_vulcan_task_limit_num = 5,
    buffer_down_umbriel_task_limit_num = 5,
    lifter_down_vulcan_task_limit_num = 5,
    lifter_down_umbriel_task_limit_num = 5,
    material_type_limit = 1,
    update_time = NOW()
WHERE roller_id = '01';

UPDATE roller
SET enable_status = -1,
    mid_ware_net_status = 2,
    plc_net_status = 2,
    usable_status = 2,
    floors = '[{"floor":"1","taskCall":"None","materialType":"None"},{"floor":"2","taskCall":"None","materialType":"None"}]',
    update_time = NOW()
WHERE roller_id <> '01';

UPDATE buffer
SET buffer_ip = '127.0.0.1',
    mid_ware_net_status = 2,
    plc_net_status = 2,
    usable_status = 1,
    enable_status = 1,
    update_time = NOW()
WHERE buffer_id = '01';

UPDATE buffer
SET mid_ware_net_status = 2,
    plc_net_status = 2,
    usable_status = 2,
    enable_status = -1,
    update_time = NOW()
WHERE buffer_id <> '01';

UPDATE lifter
SET lifter_ip = '127.0.0.1',
    mid_ware_net_status = 2,
    plc_net_status = 2,
    usable_status = 1,
    enable_status = 1,
    update_time = NOW()
WHERE lifter_id IN ('01', '03', '04');

UPDATE lifter
SET mid_ware_net_status = 2,
    plc_net_status = 2,
    usable_status = 2,
    enable_status = -1,
    update_time = NOW()
WHERE lifter_id NOT IN ('01', '03', '04');

-- Only AGV 2194 (roller 01) may receive a task.
UPDATE agv
SET `lock` = 1,
    is_idle_schedule = -1,
    current_position = stay_point_a
WHERE agv_id <> '2194';

UPDATE agv
SET `lock` = -1,
    is_idle_schedule = -1,
    current_position = stay_point_a
WHERE agv_id = '2194';

UPDATE worker
SET status = 'RollerAbnormal',
    floors = '[{"floor":"1","taskCall":"None","materialType":"None"},{"floor":"2","taskCall":"None","materialType":"None"}]',
    update_time = NOW();

-- Unlock only the ports used by the regression scenarios.
UPDATE port
SET `lock` = 1,
    status = -1,
    floors = '[{"floor":"1","taskCall":"None","materialType":"None"},{"floor":"2","taskCall":"None","materialType":"None"}]',
    update_time = NOW();

UPDATE port
SET `lock` = -1,
    status = -1
WHERE port_id IN ('0201FG1', '0201FD2', '0301FG1', '0303FD1', '0304FD1');

-- The current pod2 snapshot/seed data has lifter 04's port location set to
-- "1", which fails pod2's map-code format check and leaves its tasks Raw.
-- Use a valid-format location in the isolated regression database.
UPDATE port
SET port_location = '195250DD079091',
    update_time = NOW()
WHERE port_id = '0304FD1';

-- Status rows are recreated by the real roller_pi and the simulators.
DELETE FROM roller_status WHERE device_id = '01';
DELETE FROM buffer_status WHERE device_id = '01';
DELETE FROM lifter_status WHERE device_id IN ('01', '03', '04');

-- Make timeout-based auto cancellation slow enough not to affect normal tests.
TRUNCATE TABLE time_limit;
INSERT INTO time_limit
    (id, time_limit_for_agv_moving, time_limit_for_docking,
     time_limit_for_raw_and_dispatched, time_limit_for_agv_recover,
     create_time, update_time)
VALUES
    (1, '60', '60', '60', '60', NOW(), NOW());

-- GetFALocation expects two repair-area rows.
TRUNCATE TABLE repair_area;
INSERT INTO repair_area (repair_location, task_num, create_time, update_time)
VALUES ('244500DD037270', 0, NOW(), NOW()),
       ('244500DD037270', 0, NOW(), NOW());
