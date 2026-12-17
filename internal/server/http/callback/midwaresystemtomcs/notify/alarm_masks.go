package notify

import (
	"pod2/internal/biz/devicealarm"
	"pod2/internal/model/basemodel"
)

func rollerAlarmMasks(oldStatus, newStatus basemodel.RollerStatus) []devicealarm.RegisterMask {
	return []devicealarm.RegisterMask{
		{RegisterKey: devicealarm.RegisterWriteWarningCode1, OldValue: oldStatus.WriteWarningCode1, NewValue: newStatus.WriteWarningCode1},
		{RegisterKey: devicealarm.RegisterWriteAlarmCode1, OldValue: oldStatus.WriteAlarmCode1, NewValue: newStatus.WriteAlarmCode1},
		{RegisterKey: devicealarm.RegisterReadWarningCode1, OldValue: oldStatus.ReadWarningCode1, NewValue: newStatus.ReadWarningCode1},
		{RegisterKey: devicealarm.RegisterReadWarningCode2, OldValue: oldStatus.ReadWarningCode2, NewValue: newStatus.ReadWarningCode2},
		{RegisterKey: devicealarm.RegisterReadAlarmCode1, OldValue: oldStatus.ReadAlarmCode1, NewValue: newStatus.ReadAlarmCode1},
		{RegisterKey: devicealarm.RegisterReadAlarmCode2, OldValue: oldStatus.ReadAlarmCode2, NewValue: newStatus.ReadAlarmCode2},
	}
}

func bufferAlarmMasks(oldStatus, newStatus basemodel.BufferStatus) []devicealarm.RegisterMask {
	return []devicealarm.RegisterMask{
		{RegisterKey: devicealarm.RegisterWriteWarningCode1, OldValue: oldStatus.WriteWarningCode1, NewValue: newStatus.WriteWarningCode1},
		{RegisterKey: devicealarm.RegisterWriteAlarmCode1, OldValue: oldStatus.WriteAlarmCode1, NewValue: newStatus.WriteAlarmCode1},
		{RegisterKey: devicealarm.RegisterReadWarningCode1, OldValue: oldStatus.ReadWarningCode1, NewValue: newStatus.ReadWarningCode1},
		{RegisterKey: devicealarm.RegisterReadWarningCode2, OldValue: oldStatus.ReadWarningCode2, NewValue: newStatus.ReadWarningCode2},
		{RegisterKey: devicealarm.RegisterReadAlarmCode1, OldValue: oldStatus.ReadAlarmCode1, NewValue: newStatus.ReadAlarmCode1},
		{RegisterKey: devicealarm.RegisterReadAlarmCode2, OldValue: oldStatus.ReadAlarmCode2, NewValue: newStatus.ReadAlarmCode2},
	}
}

func lifterAlarmMasks(oldStatus, newStatus basemodel.LifterStatus) []devicealarm.RegisterMask {
	return []devicealarm.RegisterMask{
		{RegisterKey: devicealarm.RegisterWriteWarningCode1, OldValue: oldStatus.WriteWarningCode1, NewValue: newStatus.WriteWarningCode1},
		{RegisterKey: devicealarm.RegisterWriteAlarmCode1, OldValue: oldStatus.WriteAlarmCode1, NewValue: newStatus.WriteAlarmCode1},
		{RegisterKey: devicealarm.RegisterReadWarningCode1, OldValue: oldStatus.ReadWarningCode1, NewValue: newStatus.ReadWarningCode1},
		{RegisterKey: devicealarm.RegisterReadWarningCode2, OldValue: oldStatus.ReadWarningCode2, NewValue: newStatus.ReadWarningCode2},
		{RegisterKey: devicealarm.RegisterReadAlarmCode1, OldValue: oldStatus.ReadAlarmCode1, NewValue: newStatus.ReadAlarmCode1},
		{RegisterKey: devicealarm.RegisterReadAlarmCode2, OldValue: oldStatus.ReadAlarmCode2, NewValue: newStatus.ReadAlarmCode2},
		{RegisterKey: devicealarm.RegisterReadAlarmCode3, OldValue: oldStatus.ReadAlarmCode3, NewValue: newStatus.ReadAlarmCode3},
		{RegisterKey: devicealarm.RegisterReadAlarmCode4, OldValue: oldStatus.ReadAlarmCode4, NewValue: newStatus.ReadAlarmCode4},
		{RegisterKey: devicealarm.RegisterReadAlarmCode5, OldValue: oldStatus.ReadAlarmCode5, NewValue: newStatus.ReadAlarmCode5},
	}
}

func (svc *Handler) recordRollerAlarmChanges(oldStatus, newStatus basemodel.RollerStatus) error {
	return svc.deviceAlarmService.RecordRaised(devicealarm.DeviceTypeRoller, newStatus.DeviceID, rollerAlarmMasks(oldStatus, newStatus))
}

func (svc *Handler) recordBufferAlarmChanges(oldStatus, newStatus basemodel.BufferStatus) error {
	return svc.deviceAlarmService.RecordRaised(devicealarm.DeviceTypeBuffer, newStatus.DeviceID, bufferAlarmMasks(oldStatus, newStatus))
}

func (svc *Handler) recordLifterAlarmChanges(oldStatus, newStatus basemodel.LifterStatus) error {
	return svc.deviceAlarmService.RecordRaised(devicealarm.DeviceTypeLifter, newStatus.DeviceID, lifterAlarmMasks(oldStatus, newStatus))
}
