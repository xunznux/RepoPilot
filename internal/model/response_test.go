package model

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/openai/openai-go/v3"

	"xunznux.top/repopilot/internal/core"
)

// 通过 SDK 的反序列化路径生成响应，确保保留字段是否出现的信息。
func decodeCompletion(t *testing.T, body string) *openai.ChatCompletion {
	t.Helper()
	var resp openai.ChatCompletion
	if err := json.Unmarshal([]byte(body), &resp); err != nil {
		t.Fatal(err)
	}
	return &resp
}

func TestFromResponseText(t *testing.T) {
	resp := decodeCompletion(t, `{
		"model": "example-v1",
		"choices": [
			{"index": 1, "finish_reason": "stop", "message": {"role": "assistant", "content": "另一条回复"}},
			{"index": 0, "finish_reason": "length", "message": {"role": "assistant", "content": "  代码示例\n"}}
		],
		"usage": {"prompt_tokens": 12, "completion_tokens": 4, "total_tokens": 16}
	}`)
	got, err := fromResponse(resp)
	if err != nil {
		t.Fatal(err)
	}
	want := core.Message{
		Role: core.RoleAssistant, Content: "  代码示例\n",
		ResponseMeta: &core.ResponseMeta{
			ModelID: "example-v1", FinishReason: "length",
			Usage: &core.TokenUsage{PromptTokens: 12, CompletionTokens: 4, TotalTokens: 16},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("候选回复或响应信息不匹配，得到 %+v，元数据 %+v", got, got.ResponseMeta)
	}
}

func TestFromResponseTextWithoutCalls(t *testing.T) {
	for _, tc := range []struct {
		reason string // 本组覆盖的 finish_reason 原值，stop 表示正常结束，content_filter 表示内容过滤。
		calls  string // tool_calls 的原始 JSON，空数组 [] 和 null 均表示没有调用。
	}{
		{"stop", "[]"},
		{"content_filter", "null"},
	} {
		t.Run(tc.reason, func(t *testing.T) {
			resp := decodeCompletion(t, `{"model":"m","choices":[{"index":0,"finish_reason":"`+tc.reason+`",
				"message":{"role":"assistant","content":"保留的正文","tool_calls":`+tc.calls+`,"function_call":null}
			}]}`)
			got, err := fromResponse(resp)
			if err != nil {
				t.Fatal(err)
			}
			if got.Content != "保留的正文" || got.ToolCalls != nil || got.ResponseMeta == nil || got.ResponseMeta.FinishReason != tc.reason {
				t.Fatalf("应保留文本和结束原因，得到 %+v，元数据 %+v", got, got.ResponseMeta)
			}
		})
	}
}

func TestFromResponseToolCalls(t *testing.T) {
	for _, tc := range []struct {
		name         string // 调用消息附带正文的场景。
		contentField string // 插入响应的 content 字段片段，空串表示省略整个字段。
		wantText     string // 解码后应保留的助手正文，字段缺失或为 null 时取空串。
	}{
		{"省略正文", "", ""},
		{"正文为 null", `"content":null,`, ""},
		{"正文为空字符串", `"content":"",`, ""},
		{"调用前的说明随消息保留", `"content":"我先查看目录。",`, "我先查看目录。"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			resp := decodeCompletion(t, `{
				"model":"example-v1",
				"choices":[
					{"index":1,"finish_reason":"stop","message":{"role":"assistant","content":"其他候选"}},
					{"index":0,"finish_reason":"tool_calls","message":{
						"role":"assistant",`+tc.contentField+`
						"tool_calls":[
							{"id":"b","type":"function","function":{"name":"list_tree","arguments":"{\"path\":\".\"}"}},
							{"id":"a","type":"function","function":{"name":"list_tree","arguments":"{\"path\":\"schema\"}"}}
						]
					}}
				],
				"usage":{"prompt_tokens":10,"completion_tokens":5,"total_tokens":15}
			}`)
			got, err := fromResponse(resp)
			if err != nil {
				t.Fatal(err)
			}
			want := core.Message{
				Role: core.RoleAssistant, Content: tc.wantText,
				ToolCalls: []core.ToolCall{
					{ID: "b", Function: core.FunctionCall{Name: "list_tree", Arguments: json.RawMessage(`{"path":"."}`)}},
					{ID: "a", Function: core.FunctionCall{Name: "list_tree", Arguments: json.RawMessage(`{"path":"schema"}`)}},
				},
				ResponseMeta: &core.ResponseMeta{
					ModelID: "example-v1", FinishReason: "tool_calls",
					Usage: &core.TokenUsage{PromptTokens: 10, CompletionTokens: 5, TotalTokens: 15},
				},
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("调用消息不匹配，得到 %+v，元数据 %+v", got, got.ResponseMeta)
			}
		})
	}
}

func TestFromResponseUsage(t *testing.T) {
	const prefix = `{"model":"example","choices":[
		{"index":0,"finish_reason":"stop","message":{"role":"assistant","content":"你好"}}
	]`
	for _, tc := range []struct {
		name  string           // 用量信息的解码场景。
		field string           // 附加到响应末尾的 usage 字段片段，空串表示缺失。
		want  *core.TokenUsage // 期望保留的用量，nil 表示未知，非空指针可表示明确报告的零用量。
	}{
		{"未提供用量", "", nil},
		{"显式 null", `,"usage":null`, nil},
		{"空对象", `,"usage":{}`, nil},
		{"计数不完整", `,"usage":{"total_tokens":5}`, nil},
		{"负数不能作为用量", `,"usage":{"prompt_tokens":-1,"completion_tokens":1,"total_tokens":0}`, nil},
		{"明确报告零用量", `,"usage":{"prompt_tokens":0,"completion_tokens":0,"total_tokens":0}`, &core.TokenUsage{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := fromResponse(decodeCompletion(t, prefix+tc.field+"}"))
			if err != nil {
				t.Fatal(err)
			}
			if got.ResponseMeta == nil || !reflect.DeepEqual(got.ResponseMeta.Usage, tc.want) {
				t.Fatalf("响应信息 %+v，期望用量 %+v", got.ResponseMeta, tc.want)
			}
		})
	}
}

func TestFromResponseInvalid(t *testing.T) {
	for _, tc := range []struct {
		name string // 响应校验失败的场景。
		body string // 交给 SDK 解码的响应 JSON，空串用于模拟响应指针为 nil。
	}{
		{"空响应指针", ""},
		{"空候选列表", `{"model":"m","choices":[]}`},
		{"缺少模型 ID", `{"choices":[{"index":0,"finish_reason":"stop","message":{"role":"assistant","content":"private"}}]}`},
		{"没有零号候选", `{"model":"m","choices":[{"index":1,"finish_reason":"stop","message":{"role":"assistant","content":"private"}}]}`},
		{"缺少候选编号", `{"model":"m","choices":[{"finish_reason":"stop","message":{"role":"assistant","content":"private"}}]}`},
		{"错误角色", `{"model":"m","choices":[{"index":0,"finish_reason":"stop","message":{"role":"user","content":"private"}}]}`},
		{"缺少结束原因", `{"model":"m","choices":[{"index":0,"message":{"role":"assistant","content":"private"}}]}`},
		{"空正文", `{"model":"m","choices":[{"index":0,"finish_reason":"stop","message":{"role":"assistant","content":null}}]}`},
		{"调用结束但缺少列表", `{"model":"m","choices":[{"index":0,"finish_reason":"tool_calls","message":{"role":"assistant","content":"private"}}]}`},
		{"调用结束但列表为空", `{"model":"m","choices":[{"index":0,"finish_reason":"tool_calls","message":{"role":"assistant","tool_calls":[]}}]}`},
		{"旧版调用", `{"model":"m","choices":[{"index":0,"finish_reason":"stop","message":{"role":"assistant","content":"private","function_call":{"name":"status","arguments":"{}"}}}]}`},
		{"调用列表类型错误", `{"model":"m","choices":[{"index":0,"finish_reason":"stop","message":{"role":"assistant","content":"private","tool_calls":{}}}]}`},
		{"正文类型错误", `{"model":"m","choices":[{"index":0,"finish_reason":"stop","message":{"role":"assistant","content":7}}]}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var resp *openai.ChatCompletion
			if tc.body != "" {
				resp = decodeCompletion(t, tc.body)
			}
			got, err := fromResponse(resp)
			if !errors.Is(err, errInvalidResponse) || !reflect.DeepEqual(got, core.Message{}) {
				t.Fatalf("期望零值和 errInvalidResponse，得到 %+v, %v", got, err)
			}
			if strings.Contains(err.Error(), "private") {
				t.Fatal("错误包含模型消息正文")
			}
		})
	}
}

func TestFromResponseConflictingFinishReason(t *testing.T) {
	// 首个调用看似完整，仍不能推断模型已输出本轮全部调用。
	for _, reason := range []string{"stop", "length", "content_filter", "function_call", "unknown"} {
		t.Run(reason, func(t *testing.T) {
			resp := decodeCompletion(t, `{"model":"m","choices":[{"index":0,"finish_reason":"`+reason+`","message":{
				"role":"assistant","content":"private","tool_calls":[
					{"id":"call_1","type":"function","function":{"name":"status","arguments":"{}"}}
				]
			}}]}`)
			got, err := fromResponse(resp)
			if !errors.Is(err, errInvalidResponse) || !reflect.DeepEqual(got, core.Message{}) {
				t.Fatalf("不应交出正文或部分调用，得到 %+v, %v", got, err)
			}
			if strings.Contains(err.Error(), "private") {
				t.Fatal("错误包含模型消息正文")
			}
		})
	}
}

func TestFromResponseInvalidSecondCall(t *testing.T) {
	resp := decodeCompletion(t, `{"model":"m","choices":[{"index":0,"finish_reason":"tool_calls","message":{
		"role":"assistant","content":"我先查看目录。","tool_calls":[
			{"id":"a","type":"function","function":{"name":"status","arguments":"{}"}},
			{"id":"b","type":"function","function":{"name":"list_tree","arguments":"{"}}
		]
	}}]}`)
	got, err := fromResponse(resp)
	if !errors.Is(err, errInvalidResponse) || !strings.Contains(err.Error(), "tool_calls[1]") || !reflect.DeepEqual(got, core.Message{}) {
		t.Fatalf("应整批失败并指出第二个调用，得到 %+v, %v", got, err)
	}
}

func TestFromToolCalls(t *testing.T) {
	// 先让 SDK 解码响应，再核对内层参数原文，避免直接构造 SDK 对象绕过转义。
	resp := decodeCompletion(t, `{"choices":[{"index":0,"finish_reason":"tool_calls","message":{
		"role":"assistant","content":null,"tool_calls":[
			{"id":"call_b","type":"function","function":{"name":"list_tree","arguments":"{ \"path\": \".\", \"limit\": 9007199254740993 }"}},
			{"id":"007","type":"function","function":{"name":"list_tree","arguments":"{\"path\":\"目录/\\\"示例\\\"\"}"}}
		]
	}}]}`)
	calls := resp.Choices[0].Message.ToolCalls
	got, err := fromToolCalls(calls)
	if err != nil {
		t.Fatal(err)
	}
	want := []core.ToolCall{
		{ID: "call_b", Function: core.FunctionCall{Name: "list_tree", Arguments: json.RawMessage(`{ "path": ".", "limit": 9007199254740993 }`)}},
		{ID: "007", Function: core.FunctionCall{Name: "list_tree", Arguments: json.RawMessage(`{"path":"目录/\"示例\""}`)}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("调用顺序或内容不匹配，得到 %+v，期望 %+v", got, want)
	}

	// 把同一批调用放回历史，请求字段应与收到的调用一致。
	history, err := toToolCallMessage(core.Message{Role: core.RoleAssistant, ToolCalls: got})
	if err != nil {
		t.Fatal(err)
	}
	body := sdkJSONBody(t, history)
	var original map[string]any
	if err := json.Unmarshal([]byte(resp.Choices[0].Message.RawJSON()), &original); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(body["tool_calls"], original["tool_calls"]) {
		t.Fatalf("回填历史时调用发生变化：%v", body["tool_calls"])
	}
}

func TestFromToolCallsEmpty(t *testing.T) {
	if got, err := fromToolCalls(nil); got != nil || err != nil {
		t.Fatalf("无调用时应返回 nil, nil，得到 %v, %v", got, err)
	}
}

func TestFromToolCallsInvalid(t *testing.T) {
	// 首项有效，第二项出错时不能返回已转换的首项。
	const prefix = `{"choices":[{"message":{"role":"assistant","tool_calls":[
		{"id":"a","type":"function","function":{"name":"status","arguments":"{}"}},`
	for _, tc := range []struct {
		name string // 第二项调用的非法字段或类型。
		call string // 第二项调用的 JSON，适配器仅支持 function 函数调用，拒绝 custom 自定义调用。
	}{
		{"不支持的类型", `{"id":"b","type":"custom","custom":{"name":"run","input":"private"}}`},
		{"缺少类型", `{"id":"b","function":{"name":"status","arguments":"{}"}}`},
		{"同时携带两个分支", `{"id":"b","type":"function","function":{"name":"status","arguments":"{}"},"custom":{"name":"run","input":"private"}}`},
		{"缺少 ID", `{"type":"function","function":{"name":"status","arguments":"{}"}}`},
		{"空白 ID", `{"id":" ","type":"function","function":{"name":"status","arguments":"{}"}}`},
		{"ID 是数字", `{"id":7,"type":"function","function":{"name":"status","arguments":"{}"}}`},
		{"缺少函数名", `{"id":"b","type":"function","function":{"arguments":"{}"}}`},
		{"函数名是数字", `{"id":"b","type":"function","function":{"name":42,"arguments":"{}"}}`},
		{"缺少参数", `{"id":"b","type":"function","function":{"name":"status"}}`},
		{"外层参数是对象", `{"id":"b","type":"function","function":{"name":"status","arguments":{}}}`},
		{"内层 JSON 截断", `{"id":"b","type":"function","function":{"name":"read_file","arguments":"{\"path\":\"private\""}}`},
		{"内层是数组", `{"id":"b","type":"function","function":{"name":"status","arguments":"[]"}}`},
		{"参数重复编码", `{"id":"b","type":"function","function":{"name":"status","arguments":"\"{}\""}}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			resp := decodeCompletion(t, prefix+tc.call+`]}}]}`)
			got, err := fromToolCalls(resp.Choices[0].Message.ToolCalls)
			if got != nil || !errors.Is(err, errInvalidResponse) {
				t.Fatalf("期望 nil 和 errInvalidResponse，得到 %+v, %v", got, err)
			}
			if !strings.Contains(err.Error(), "tool_calls[1]") || strings.Contains(err.Error(), "private") {
				t.Fatalf("错误应指出下标且不含原始参数：%v", err)
			}
		})
	}
}
