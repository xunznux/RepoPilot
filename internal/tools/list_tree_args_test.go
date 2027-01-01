package tools

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestParseListTreeArgs(t *testing.T) {
	for _, tc := range []struct {
		name string // 本例验证的路径写法。
		raw  string // 工具收到的原始 JSON 参数。
		want string // 预期解码后的路径，保留空格和待检查的路径段。
	}{
		{"根目录", `{"path":"."}`, "."},
		{"数字组成的目录名", `{"path":"123"}`, "123"},
		{"中文目录", ` {"path":"文档/示例"} `, "文档/示例"},
		{"合法转义", `{"p\u0061th":"compose\u002ftest"}`, "compose/test"},
		// minLength 为 1。路径中的空格有意义，解析层不能替调用方改名。
		{"保留空格", `{"path":" "}`, " "},
		// 后续权限检查需要看到原始路径段，提前 Clean 会抹掉上级跳转。
		{"保留待检查的上级跳转", `{"path":"other/../compose"}`, "other/../compose"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseListTreeArgs(json.RawMessage(tc.raw))
			if err != nil || got.Path != tc.want {
				t.Fatalf("期望路径 %q，得到 %q，错误 %v", tc.want, got.Path, err)
			}
		})
	}
}

func TestParseListTreeArgsRejectsInvalid(t *testing.T) {
	for _, tc := range []struct {
		name string // 参数不符合约定的原因。
		raw  string // 应被解析器拒绝的原始输入。
	}{
		{"空输入", ""},
		{"截断", `{"path":"private-dir"`},
		{"多份 JSON", `{"path":"."} {}`},
		{"非法 UTF-8", "{\"path\":\"\xff\"}"},
		{"顶层 null", `null`},
		{"顶层数组", `[{"path":"."}]`},
		{"重复编码", `"{\"path\":\".\"}"`},
		{"缺少路径", `{}`},
		{"路径为 null", `{"path":null}`},
		{"路径为空", `{"path":""}`},
		{"路径为数字", `{"path":123}`},
		{"路径为布尔值", `{"path":true}`},
		{"路径为对象", `{"path":{}}`},
		{"路径为数组", `{"path":["."]}`},
		{"字段大小写错误", `{"Path":"."}`},
		// 保留合法 path，确保失败确实来自额外字段，同时防止泄露已解码的部分结果。
		{"额外字段", `{"path":".","limit":10}`},
		{"指定提交", `{"path":".","sha":"main"}`},
		{"未声明的字段名", `{"path":"private-dir","private-field":1}`},
		{"大小写变体并存", `{"path":".","Path":"private-dir"}`},
		{"重复字段", `{"path":".","path":"private-dir"}`},
		{"转义后重名", `{"path":".","p\u0061th":"private-dir"}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseListTreeArgs(json.RawMessage(tc.raw))
			if !errors.Is(err, errInvalidListTreeArgs) || got != (listTreeArgs{}) {
				t.Fatalf("参数无效时应返回零值和可分类错误，得到 %+v，%v", got, err)
			}
			if strings.Contains(err.Error(), "private-") || !strings.Contains(err.Error(), "path") {
				t.Fatal("错误应提示 path 规则，不能回显原始字段名或路径")
			}
		})
	}
}
