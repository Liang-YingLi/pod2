package devicealarm

import (
	"fmt"
	"sort"
	"strconv"
	"time"

	"pod2/internal/biz/repo"
	"pod2/internal/model/basemodel"
)

const (
	DeviceTypeRoller = "01"
	DeviceTypeBuffer = "02"
	DeviceTypeLifter = "03"

	RegisterWriteWarningCode1 = "writeWarningCode1"
	RegisterWriteAlarmCode1   = "writeAlarmCode1"
	RegisterReadWarningCode1  = "readWarningCode1"
	RegisterReadWarningCode2  = "readWarningCode2"
	RegisterReadAlarmCode1    = "readAlarmCode1"
	RegisterReadAlarmCode2    = "readAlarmCode2"
	RegisterReadAlarmCode3    = "readAlarmCode3"
	RegisterReadAlarmCode4    = "readAlarmCode4"
	RegisterReadAlarmCode5    = "readAlarmCode5"
)

type RegisterMask struct {
	RegisterKey string
	OldValue    string
	NewValue    string
}

type Service struct {
	alarmRuleRepo    repo.AlarmRuleRepo
	alarmRecordRepo  repo.AlarmRecordRepo
	rollerStatusRepo repo.RollerStatusRepo
	bufferStatusRepo repo.BufferStatusRepo
	lifterStatusRepo repo.LifterStatusRepo
}

func NewService(alarmRuleRepo repo.AlarmRuleRepo, alarmRecordRepo repo.AlarmRecordRepo, rollerStatusRepo repo.RollerStatusRepo, bufferStatusRepo repo.BufferStatusRepo, lifterStatusRepo repo.LifterStatusRepo) *Service {
	return &Service{
		alarmRuleRepo:    alarmRuleRepo,
		alarmRecordRepo:  alarmRecordRepo,
		rollerStatusRepo: rollerStatusRepo,
		bufferStatusRepo: bufferStatusRepo,
		lifterStatusRepo: lifterStatusRepo,
	}
}

type ActiveAlarm struct {
	DeviceType  string
	DeviceID    string
	RegisterKey string
	BitNo       uint8
	AlarmCode   string
	AlarmInfo   string
	Solution    string
	Level       string
}

func (s *Service) RecordRaised(deviceType, deviceID string, masks []RegisterMask) error {
	rules, err := s.alarmRuleRepo.GetEnabledByDeviceType(deviceType)
	if err != nil {
		return err
	}

	ruleByKey := make(map[string]basemodel.AlarmRule, len(rules))
	for _, rule := range rules {
		ruleByKey[ruleKey(rule.RegisterKey, rule.BitNo)] = rule
	}

	now := time.Now()
	var records []basemodel.AlarmRecord
	for _, mask := range masks {
		if mask.NewValue == "" {
			continue
		}
		oldValue, err := parseMask(mask.OldValue)
		if err != nil {
			return fmt.Errorf("parse old %s: %w", mask.RegisterKey, err)
		}
		newValue, err := parseMask(mask.NewValue)
		if err != nil {
			return fmt.Errorf("parse new %s: %w", mask.RegisterKey, err)
		}
		raised := newValue &^ oldValue
		for bit := 0; bit < 16; bit++ {
			if raised&(uint16(1)<<uint(bit)) == 0 {
				continue
			}
			record := basemodel.AlarmRecord{
				DeviceType:  deviceType,
				DeviceID:    deviceID,
				RegisterKey: mask.RegisterKey,
				BitNo:       uint8(bit),
				RawValue:    newValue,
				CreateTime:  now,
			}
			if rule, ok := ruleByKey[ruleKey(mask.RegisterKey, uint8(bit))]; ok {
				record.RuleID = rule.ID
				record.AlarmCode = rule.AlarmCode
				record.AlarmInfo = rule.AlarmInfo
				record.Solution = rule.Solution
				record.Level = rule.Level
			}
			records = append(records, record)
		}
	}
	if len(records) == 0 {
		return nil
	}
	return s.alarmRecordRepo.CreateBatch(records)
}

func (s *Service) ListActive() ([]*ActiveAlarm, error) {
	rules, err := s.alarmRuleRepo.GetAllEnabled()
	if err != nil {
		return nil, err
	}
	ruleByKey := make(map[string]basemodel.AlarmRule, len(rules))
	for _, rule := range rules {
		ruleByKey[ruleKey(rule.RegisterKey, rule.BitNo)] = rule
	}

	var active []*ActiveAlarm
	rollerStatuses, err := s.rollerStatusRepo.GetAllRollerStatus()
	if err != nil {
		return nil, err
	}
	for _, status := range rollerStatuses {
		masks := []RegisterMask{
			{RegisterKey: RegisterWriteWarningCode1, NewValue: status.WriteWarningCode1},
			{RegisterKey: RegisterWriteAlarmCode1, NewValue: status.WriteAlarmCode1},
			{RegisterKey: RegisterReadWarningCode1, NewValue: status.ReadWarningCode1},
			{RegisterKey: RegisterReadWarningCode2, NewValue: status.ReadWarningCode2},
			{RegisterKey: RegisterReadAlarmCode1, NewValue: status.ReadAlarmCode1},
			{RegisterKey: RegisterReadAlarmCode2, NewValue: status.ReadAlarmCode2},
		}
		items, err := collectActive(DeviceTypeRoller, status.DeviceID, masks, ruleByKey)
		if err != nil {
			return nil, err
		}
		active = append(active, items...)
	}

	bufferStatuses, err := s.bufferStatusRepo.GetAllBufferStatus()
	if err != nil {
		return nil, err
	}
	for _, status := range bufferStatuses {
		masks := []RegisterMask{
			{RegisterKey: RegisterWriteWarningCode1, NewValue: status.WriteWarningCode1},
			{RegisterKey: RegisterWriteAlarmCode1, NewValue: status.WriteAlarmCode1},
			{RegisterKey: RegisterReadWarningCode1, NewValue: status.ReadWarningCode1},
			{RegisterKey: RegisterReadWarningCode2, NewValue: status.ReadWarningCode2},
			{RegisterKey: RegisterReadAlarmCode1, NewValue: status.ReadAlarmCode1},
			{RegisterKey: RegisterReadAlarmCode2, NewValue: status.ReadAlarmCode2},
		}
		items, err := collectActive(DeviceTypeBuffer, status.DeviceID, masks, ruleByKey)
		if err != nil {
			return nil, err
		}
		active = append(active, items...)
	}

	lifterStatuses, err := s.lifterStatusRepo.GetAllLifterStatus()
	if err != nil {
		return nil, err
	}
	for _, status := range lifterStatuses {
		masks := []RegisterMask{
			{RegisterKey: RegisterWriteWarningCode1, NewValue: status.WriteWarningCode1},
			{RegisterKey: RegisterWriteAlarmCode1, NewValue: status.WriteAlarmCode1},
			{RegisterKey: RegisterReadWarningCode1, NewValue: status.ReadWarningCode1},
			{RegisterKey: RegisterReadWarningCode2, NewValue: status.ReadWarningCode2},
			{RegisterKey: RegisterReadAlarmCode1, NewValue: status.ReadAlarmCode1},
			{RegisterKey: RegisterReadAlarmCode2, NewValue: status.ReadAlarmCode2},
			{RegisterKey: RegisterReadAlarmCode3, NewValue: status.ReadAlarmCode3},
			{RegisterKey: RegisterReadAlarmCode4, NewValue: status.ReadAlarmCode4},
			{RegisterKey: RegisterReadAlarmCode5, NewValue: status.ReadAlarmCode5},
		}
		items, err := collectActive(DeviceTypeLifter, status.DeviceID, masks, ruleByKey)
		if err != nil {
			return nil, err
		}
		active = append(active, items...)
	}

	sort.Slice(active, func(i, j int) bool {
		if active[i].DeviceType != active[j].DeviceType {
			return active[i].DeviceType < active[j].DeviceType
		}
		if active[i].DeviceID != active[j].DeviceID {
			return active[i].DeviceID < active[j].DeviceID
		}
		if active[i].RegisterKey != active[j].RegisterKey {
			return active[i].RegisterKey < active[j].RegisterKey
		}
		return active[i].BitNo < active[j].BitNo
	})
	return active, nil
}

func collectActive(deviceType, deviceID string, masks []RegisterMask, ruleByKey map[string]basemodel.AlarmRule) ([]*ActiveAlarm, error) {
	var result []*ActiveAlarm
	for _, mask := range masks {
		if mask.NewValue == "" {
			continue
		}
		rawValue, err := parseMask(mask.NewValue)
		if err != nil {
			return nil, fmt.Errorf("parse active %s: %w", mask.RegisterKey, err)
		}
		for bit := 0; bit < 16; bit++ {
			if rawValue&(uint16(1)<<uint(bit)) == 0 {
				continue
			}
			alarm := &ActiveAlarm{
				DeviceType:  deviceType,
				DeviceID:    deviceID,
				RegisterKey: mask.RegisterKey,
				BitNo:       uint8(bit),
			}
			if rule, ok := ruleByKey[ruleKey(mask.RegisterKey, uint8(bit))]; ok {
				alarm.AlarmCode = rule.AlarmCode
				alarm.AlarmInfo = rule.AlarmInfo
				alarm.Solution = rule.Solution
				alarm.Level = rule.Level
			}
			result = append(result, alarm)
		}
	}
	return result, nil
}

func parseMask(value string) (uint16, error) {
	if value == "" {
		return 0, nil
	}
	if len(value) != 16 {
		return 0, fmt.Errorf("invalid bit mask length %d", len(value))
	}
	parsed, err := strconv.ParseUint(value, 2, 16)
	if err != nil {
		return 0, err
	}
	return uint16(parsed), nil
}

func ruleKey(registerKey string, bitNo uint8) string {
	return registerKey + ":" + strconv.Itoa(int(bitNo))
}
