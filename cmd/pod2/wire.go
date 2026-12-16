//go:build wireinject
// +build wireinject

package main

import (
	"github.com/google/wire"

	servicesrcs "pod2/internal/biz/rcs"
	"pod2/internal/biz/repair"
	"pod2/internal/biz/roller"
	"pod2/internal/biz/sharebountypool"
	"pod2/internal/biz/task"
	"pod2/internal/biz/taskhandler"
	"pod2/internal/biz/tcs"
	alarmservice "pod2/internal/biz/webui/alarm"
	alarmserviceimpl "pod2/internal/biz/webui/alarm/impl"
	deviceservice "pod2/internal/biz/webui/device/service/v1"
	deviceserviceimpl "pod2/internal/biz/webui/device/service/v1/impl"
	"pod2/internal/data"
	"pod2/internal/data/redis"
	alarmdaoimpl "pod2/internal/data/webui/alarm/dao/v1/impl"
	devicedaoimpl "pod2/internal/data/webui/device/dao/v1/impl"
	"pod2/internal/server/cronjob"
	httpapi "pod2/internal/server/http"
	"pod2/internal/server/http/callback/midwaresystemtomcs/manual"
	"pod2/internal/server/http/callback/midwaresystemtomcs/notify"
	"pod2/internal/server/http/callback/midwaresystemtomcs/plc"
	callbackrcs "pod2/internal/server/http/callback/v1/rcs"
	alarmcontroller "pod2/internal/server/http/webui/alarm/v1"
	devicecontroller "pod2/internal/server/http/webui/device/v1"
	taskhttp "pod2/internal/server/http/webui/task"
)

func wireApp() (*App, func(), error) {
	panic(wire.Build(
		data.Open,
		redis.NewClient,
		data.ProviderSet,
		wire.Bind(new(deviceservice.Service), new(*deviceserviceimpl.ServiceImpl)),
		wire.Bind(new(alarmservice.Service), new(*alarmserviceimpl.AlarmServiceImpl)),
		devicedaoimpl.NewDaoImpl,
		deviceserviceimpl.NewDeviceServiceImpl,
		devicecontroller.NewDeviceController,
		alarmdaoimpl.NewDaoImpl,
		alarmserviceimpl.NewAlarmServiceImpl,
		alarmcontroller.NewAlarmController,
		roller.NewService,
		tcs.NewService,
		servicesrcs.NewService,
		repair.NewService,
		taskhandler.NewService,
		sharebountypool.NewService,
		cronjob.NewService,
		manual.NewHandler,
		notify.NewHandler,
		plc.NewHandler,
		callbackrcs.NewHandler,
		task.NewUsecase,
		taskhttp.NewHandler,
		wire.Struct(new(httpapi.RouterDeps), "*"),
		wire.Struct(new(App), "*"),
	))
}
