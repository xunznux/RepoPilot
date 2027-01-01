package core

import "encoding/json"

// RoleType 表示消息在对话中的角色。外部传入的角色值仍需校验。
type RoleType string

const (
	// RoleSystem 表示应用提供的系统指令。
	RoleSystem RoleType = "system"
	// RoleUser 表示用户输入。
	RoleUser RoleType = "user"
	// RoleAssistant 表示模型生成的回答或工具调用请求。
	RoleAssistant RoleType = "assistant"
	// RoleTool 表示应用回填的工具执行结果。
	RoleTool RoleType = "tool"
)

// FunctionCall 描述模型请求调用的函数及其参数。
type FunctionCall struct {
	// Name 是工具的注册名，例如 list_tree。
	Name string
	// Arguments 保存解开协议外层字符串后的 JSON 参数，例如 {"path":"."}。
	// 各工具的参数结构不同，选定工具后再按其类型解码和校验。
	Arguments json.RawMessage
}

// ToolCall 表示模型发起的一次工具调用请求。工具是否执行由应用决定。
type ToolCall struct {
	// ID 来自模型响应。即使函数名和参数都相同，也要按调用 ID 回填结果。
	ID string
	// Function 保存本次调用的函数信息。
	Function FunctionCall
}

// TokenUsage 记录模型服务报告的本次请求用量。
type TokenUsage struct {
	// PromptTokens 包含本次请求发送的历史消息等输入。
	PromptTokens int
	// CompletionTokens 表示模型生成的 token 数。
	CompletionTokens int
	// TotalTokens 保留服务端报告的总量。
	TotalTokens int
}

// ResponseMeta 保存模型响应的附加信息，供能力探测和用量统计使用。
type ResponseMeta struct {
	// ModelID 是服务端实际返回的模型标识，可能与请求时的别名不同。
	ModelID string
	// FinishReason 保留服务端的结束原因。stop 表示正常停止，tool_calls 表示请求工具，
	// length 表示长度截断，content_filter 表示内容被过滤。适配器拒绝旧版 function_call，原生循环拒绝未知值。
	FinishReason string
	// Usage 为 nil 表示服务端未提供用量，不能按零消耗统计。
	Usage *TokenUsage
}

// Message 表示对话历史中的一条消息。
type Message struct {
	// Role 标识消息角色。system 提供系统指令，user 提问，assistant 回答或请求工具，tool 回填结果。
	Role RoleType
	// Content 保存消息正文。模型请求调用工具时，正文可以为空。
	Content string
	// ToolCalls 仅用于 RoleAssistant 消息，记录模型一次发起的一个或多个工具调用。
	ToolCalls []ToolCall
	// ToolCallID 仅用于 RoleTool 消息，指向本条结果对应的 ToolCall.ID。
	ToolCallID string
	// ResponseMeta 仅用于模型响应。适配器构造下一次请求时应忽略此字段。
	ResponseMeta *ResponseMeta
}
