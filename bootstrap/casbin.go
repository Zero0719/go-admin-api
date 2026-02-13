package bootstrap

import (
	"github.com/Zero0719/go-admin-api/pkg/casbin"
)

func SetupCasbin() {
	casbin.Init()
}