package a2a

import "github.com/samber/lo"

// Method is the JSON-RPC method of an A2A v1.0 request.
type Method string

const (
	MethodSendMessage                      Method = "SendMessage"
	MethodSendStreamingMessage             Method = "SendStreamingMessage"
	MethodGetTask                          Method = "GetTask"
	MethodListTasks                        Method = "ListTasks"
	MethodCancelTask                       Method = "CancelTask"
	MethodSubscribeToTask                  Method = "SubscribeToTask"
	MethodCreateTaskPushNotificationConfig Method = "CreateTaskPushNotificationConfig"
	MethodGetTaskPushNotificationConfig    Method = "GetTaskPushNotificationConfig"
	MethodListTaskPushNotificationConfigs  Method = "ListTaskPushNotificationConfigs"
	MethodDeleteTaskPushNotificationConfig Method = "DeleteTaskPushNotificationConfig"
	MethodGetExtendedAgentCard             Method = "GetExtendedAgentCard"
)

// v03Methods are A2A 0.3 method names, refused as an unsupported version rather than an unknown method.
var v03Methods = []Method{
	"message/send", "message/stream", "tasks/get", "tasks/list", "tasks/cancel", "tasks/resubscribe",
	"tasks/pushNotificationConfig/set", "tasks/pushNotificationConfig/get",
	"tasks/pushNotificationConfig/list", "tasks/pushNotificationConfig/delete",
	"agent/getAuthenticatedExtendedCard",
}

func (m Method) String() string {
	return string(m)
}

// IsStreaming is a method that needs capabilities.streaming.
func (m Method) IsStreaming() bool {
	return m == MethodSendStreamingMessage || m == MethodSubscribeToTask
}

// IsPushNotificationConfig is a method that needs capabilities.pushNotifications.
func (m Method) IsPushNotificationConfig() bool {
	return lo.Contains([]Method{
		MethodCreateTaskPushNotificationConfig,
		MethodGetTaskPushNotificationConfig,
		MethodListTaskPushNotificationConfigs,
		MethodDeleteTaskPushNotificationConfig,
	}, m)
}

// IsV03 is an A2A 0.3 method name.
func (m Method) IsV03() bool {
	return lo.Contains(v03Methods, m)
}
