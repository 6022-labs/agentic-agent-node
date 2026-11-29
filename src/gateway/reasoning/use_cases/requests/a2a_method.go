package requests

import "github.com/samber/lo"

// A2AMethod is the JSON-RPC method of an A2A v1.0 request.
type A2AMethod string

const (
	A2AMethodSendMessage                      A2AMethod = "SendMessage"
	A2AMethodSendStreamingMessage             A2AMethod = "SendStreamingMessage"
	A2AMethodGetTask                          A2AMethod = "GetTask"
	A2AMethodListTasks                        A2AMethod = "ListTasks"
	A2AMethodCancelTask                       A2AMethod = "CancelTask"
	A2AMethodSubscribeToTask                  A2AMethod = "SubscribeToTask"
	A2AMethodCreateTaskPushNotificationConfig A2AMethod = "CreateTaskPushNotificationConfig"
	A2AMethodGetTaskPushNotificationConfig    A2AMethod = "GetTaskPushNotificationConfig"
	A2AMethodListTaskPushNotificationConfigs  A2AMethod = "ListTaskPushNotificationConfigs"
	A2AMethodDeleteTaskPushNotificationConfig A2AMethod = "DeleteTaskPushNotificationConfig"
	A2AMethodGetExtendedAgentCard             A2AMethod = "GetExtendedAgentCard"
)

// a2aV03Methods are A2A 0.3 method names, refused as an unsupported version rather than an unknown method.
var a2aV03Methods = []A2AMethod{
	"message/send", "message/stream", "tasks/get", "tasks/list", "tasks/cancel", "tasks/resubscribe",
	"tasks/pushNotificationConfig/set", "tasks/pushNotificationConfig/get",
	"tasks/pushNotificationConfig/list", "tasks/pushNotificationConfig/delete",
	"agent/getAuthenticatedExtendedCard",
}

func (m A2AMethod) String() string {
	return string(m)
}

// IsStreaming is a method that needs capabilities.streaming.
func (m A2AMethod) IsStreaming() bool {
	return m == A2AMethodSendStreamingMessage || m == A2AMethodSubscribeToTask
}

// IsPushNotificationConfig is a method that needs capabilities.pushNotifications.
func (m A2AMethod) IsPushNotificationConfig() bool {
	return lo.Contains([]A2AMethod{
		A2AMethodCreateTaskPushNotificationConfig,
		A2AMethodGetTaskPushNotificationConfig,
		A2AMethodListTaskPushNotificationConfigs,
		A2AMethodDeleteTaskPushNotificationConfig,
	}, m)
}

// IsV03 is an A2A 0.3 method name.
func (m A2AMethod) IsV03() bool {
	return lo.Contains(a2aV03Methods, m)
}
