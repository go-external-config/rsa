package rsa

import (
	config "github.com/go-external-config/go/env"
	"github.com/go-external-config/rsa/env"
)

func init() {
	config.RegisterPropertySource(env.NewRsaPropertySource())
}
