package task

import (
	"rslytics-app-api/internal/service"
)

// sTask 是 task 微服务业务接口的默认实现。
type sTask struct{}

// init 在包加载时注册 task 业务实现到 service 层。
func init() {
	service.RegisterTask(New())
}

// New 创建 task 微服务业务实现实例。
func New() *sTask {
	return &sTask{}
}
