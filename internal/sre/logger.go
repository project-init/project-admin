package sre

import (
	"github.com/project-init/gommon/pkg/sre/log"
)

func LogFatal(err error) {
	log.Get().Error(err.Error())
	panic(err)
}
