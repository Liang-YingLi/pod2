package auth

import (
	"time"

	"pod2/internal/model/basemodel"
	"pod2/log"
)

func (s *Service) RecordAudit(principal *Principal, action, target, detail, clientIP string) {
	if principal == nil || principal.User == nil {
		s.audit(0, "", action, target, detail, clientIP)
		return
	}
	s.audit(principal.User.ID, principal.User.Username, action, target, detail, clientIP)
}

func (s *Service) audit(userID uint, username, action, target, detail, clientIP string) {
	entry := &basemodel.SysAuditLog{
		UserID:     userID,
		Username:   truncateRunes(username, 64),
		Action:     action,
		Target:     truncateRunes(target, 255),
		Detail:     truncateRunes(detail, auditDetailLimit),
		ClientIP:   truncateRunes(clientIP, 64),
		CreateTime: time.Now(),
	}
	if err := s.repo.CreateAuditLog(entry); err != nil {
		log.WebLogger.Errorf("记录审计日志失败: %v", err)
	}
}
