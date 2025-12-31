package config

import "time"

const (
	DefaultPort           = 50051
	DefaultWorkDir        = "/tmp/msk"
	DefaultExecuteTimeout = 5 * time.Minute
	DefaultPingTimeout    = 5 * time.Second
	DefaultChunkSize      = 64 * 1024
	DefaultDirPermission  = 0755
	AppName               = "msk"
)
