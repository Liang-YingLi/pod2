package main

import (
	servicercs "pod2/internal/biz/rcs"
	"pod2/internal/biz/sharebountypool"
	"pod2/internal/biz/taskhandler"
	webauth "pod2/internal/biz/webui/auth"
	"pod2/internal/server/cronjob"
	httpapi "pod2/internal/server/http"
)

type App struct {
	Router      httpapi.RouterDeps
	TaskHandler *taskhandler.Service
	Rcs         *servicercs.Service
	Cron        *cronjob.Service
	BountyPool  *sharebountypool.Service
	Auth        *webauth.Service
}
