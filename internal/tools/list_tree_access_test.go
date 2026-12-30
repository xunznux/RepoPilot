package tools

import (
	"io/fs"
	"slices"
	"testing"
)

func TestCheckListTreePermission(t *testing.T) {
	allow := []string{"flow/agent/react/", "compose/", "README.md"}
	original := slices.Clone(allow)
	for _, tc := range []struct {
		target   string
		mode     accessMode
		children []string
	}{
		{".", accessPartial, []string{"README.md", "compose/", "flow/"}},
		{"compose", accessFull, nil},
		{"compose/internal", accessFull, nil},
		{"flow", accessPartial, []string{"agent/"}},
		{"flow/agent", accessPartial, []string{"react/"}},
		{"flow/agent/react", accessFull, nil},
		{"flow/agent/react/sub", accessFull, nil},
		{"flow/agent/multiagent", accessDenied, nil},
		{"flow/retriever", accessDenied, nil},
		{"flow/../internal", accessDenied, nil},
		{"compose_extra", accessDenied, nil},
		{"flow/agent/reactive", accessDenied, nil},
		{"flow/age", accessDenied, nil},
		{"README.md", accessDenied, nil},
		{"README.md/sub", accessDenied, nil},
		{"Compose", accessDenied, nil},
	} {
		t.Run(tc.target, func(t *testing.T) {
			got := checkListTreePermission(allow, tc.target)
			if got.Mode != tc.mode || !slices.Equal(got.Children, tc.children) {
				t.Fatalf("期望权限 %d、候选 %q，得到 %+v", tc.mode, tc.children, got)
			}
		})
	}
	if !slices.Equal(allow, original) {
		t.Fatal("权限检查不能修改应用传入的原始授权")
	}
}

func TestListTreeAccessRejectsInvalidPaths(t *testing.T) {
	// 将非法路径放进完整授权的目录，避免仅因没有匹配的规则而通过测试。
	allow := []string{"compose/"}
	for _, target := range []string{
		"", "/", "/compose", "./compose", "../compose", "other/../compose",
		"compose/", "compose//sub", "compose/./sub", "compose/../compose",
		"compose/..", "compose/../../secret", "compose/..\\secret", "compose/C:/secret",
		"compose/a\x00b", "compose/x\ry", "compose/x\ny", "compose/\xff",
	} {
		got := checkListTreePermission(allow, target)
		if got.Mode != accessDenied || len(got.Children) != 0 {
			t.Errorf("非法路径 %q 应拒绝，得到 %+v", target, got)
		}
	}
	for _, target := range []string{".", "compose"} {
		if got := checkListTreePermission(nil, target); got.Mode != accessDenied {
			t.Errorf("无授权时应拒绝 %q，得到 %+v", target, got)
		}
	}
}

func TestListTreeAccessProjectsChildren(t *testing.T) {
	// 文件授权 a 不授予目录权限，其他规则仍可以让同名目录成为导航入口。
	allow := []string{"a", "a/y/deep/", "a/y/other.go", "a/x.go", "文档/有 空格/"}
	for target, want := range map[string][]string{
		".":  {"a", "a/", "文档/"},
		"a":  {"x.go", "y/"},
		"文档": {"有 空格/"},
	} {
		got := checkListTreePermission(allow, target)
		if got.Mode != accessPartial || !slices.Equal(got.Children, want) {
			t.Fatalf("%q 应只展示本层的 %q，得到 %+v", target, want, got)
		}
	}
	// 修改这次结果不能让下一次调用获得更宽的授权。
	root := checkListTreePermission(allow, ".")
	root.Children[0] = "secret/"
	if allow[0] != "a" || checkListTreePermission(allow, "secret").Mode != accessDenied {
		t.Fatal("候选子项与原始授权共享了可写切片")
	}
}

func TestListTreeAccessAllowsChild(t *testing.T) {
	allow := []string{"flow/agent/react/", "README.md", "compose/"}
	root := checkListTreePermission(allow, ".")
	flow := checkListTreePermission(allow, "flow")
	full := checkListTreePermission(allow, "compose")
	for _, tc := range []struct {
		access listTreeAccess
		name   string
		mode   fs.FileMode
		want   bool
	}{
		{root, "README.md", 0644, true},
		{root, "README.md", fs.ModeDir, false},
		{root, "flow", 0644, false},
		{root, "flow", fs.ModeDir, true},
		{root, "go.mod", 0644, false},
		{flow, "agent", fs.ModeDir, true},
		{flow, "retriever", fs.ModeDir, false},
		{flow, "agent/react", fs.ModeDir, false},
		{full, "file.go", 0755, true},
		{full, "internal", fs.ModeDir | 0755, true},
		{listTreeAccess{}, "file.go", 0644, false},
		{listTreeAccess{Mode: 99}, "file.go", 0644, false},
	} {
		if got := tc.access.allowsChild(tc.name, tc.mode); got != tc.want {
			t.Errorf("权限 %+v 对子项 %q (%v) 应为 %t，得到 %t", tc.access, tc.name, tc.mode, tc.want, got)
		}
	}
	for _, name := range []string{"", ".", "..", "a/b", "a/", "../secret", "a\\b", "x\x00y"} {
		if full.allowsChild(name, fs.ModeDir) {
			t.Errorf("完整授权仍须拒绝非法直接子项 %q", name)
		}
	}
	for _, mode := range []fs.FileMode{fs.ModeSymlink, fs.ModeIrregular, fs.ModeDevice, fs.ModeDir | fs.ModeSymlink} {
		if full.allowsChild("secret", mode) || root.allowsChild("README.md", mode) {
			t.Errorf("不应将 %v 作为普通文件或目录展示", mode)
		}
	}
}

func TestListTreeAccessAfterParsing(t *testing.T) {
	// JSON 中的转义要先解码。参数格式合法不代表解码后的路径已经获准。
	for _, tc := range []struct {
		raw  string
		want accessMode
	}{
		{`{"path":"compose\u002fsub"}`, accessFull},
		{`{"path":"compose/\u002e\u002e/compose"}`, accessDenied},
		{`{"path":"flow"}`, accessPartial},
		{`{"path":"flow/agent/multiagent"}`, accessDenied},
	} {
		args, err := parseListTreeArgs([]byte(tc.raw))
		if err != nil {
			t.Fatalf("合法 JSON 参数应能解析，得到 %v", err)
		}
		got := checkListTreePermission([]string{"compose/", "flow/agent/react/"}, args.Path)
		if got.Mode != tc.want {
			t.Errorf("解析后的路径 %q 应得到权限 %d，实际得到 %+v", args.Path, tc.want, got)
		}
	}
}
