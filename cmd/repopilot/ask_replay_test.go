package main

import (
	"bytes"
	"encoding/json/v2"
	"net/http"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// TestAskReplay
// 输入：正式清单中的 Eino 提交、固定模型响应、提交和两层目录的脱敏样本。
// 输出：两条结果分别关联原始调用，最终只交付支持 compose/ 的根目录 E1。
// 逻辑简述：从命令入口运行完整查证过程，只在 HTTP 传输层返回样本。
//
//	runCLI → 模型首次 POST → 同一条 assistant 要求两次 list_tree
//	       → 提交 GET → 根树 GET → 仅查询 compose 时再 GET 子树
//	       → 模型第二次 POST → 逐项核对两条结果 → 核验答复和退出码
func TestAskReplay(t *testing.T) {
	// runCLI 从当前目录加载 repos.lock。切换目录和替换传输层都只用于串行测试。
	t.Chdir("../..")
	const (
		commit     = "2a53e467b071335fc9010f829f7a9aae76743668"
		rootSHA    = "0c8042133737f262f8c767372f5fd8267456ab98"
		composeSHA = "b66406f45460291bb32ebd6bb104c817c76dcf71"
		api        = "https://api.github.com/repos/cloudwego/eino/"
		visible    = "README.md\nadk/\ncomponents/\ncompose/\nflow/\nschema/"
		// 保留助手正文和子目录实参中的空白，避免只重建语义相同的调用。
		assistantText = "我会核对目录清单。"
		composeCall   = `{"id":"call_002","type":"function","function":{"name":"list_tree","arguments":"{\"path\": \"compose\"}"}}`
		repeatCall    = `{"id":"call_002","type":"function","function":{"name":"list_tree","arguments":"{\"path\":\".\"}"}}`
	)
	// 根树原有 25 项。独立列出允许展示的 6 项，避免用被测过滤逻辑计算期望。
	root := expectedTreeCall{"call_001", `{"path":"."}`, ".", "E1", visible}
	type treeGET struct {
		url  string // 只允许匿名查询指定提交或单层树，不接受 recursive 参数。
		body string // 该次请求对应的固定响应，不向公网转发。
	}
	base := []treeGET{
		{api + "commits/" + commit, readTreeSample(t, "eino_commit.json")},
		{api + "git/trees/" + rootSHA, readTreeSample(t, "eino_root_tree.json")},
	}
	child := treeGET{api + "git/trees/" + composeSHA, readTreeSample(t, "eino_compose_tree.json")}
	for _, tc := range []struct {
		name  string              // 区分复用祖先目录和复用同一份证据。
		calls string              // 首轮固定响应的两个调用，独立于下方的结果断言。
		want  [2]expectedTreeCall // 两条结果各自携带原 ID，即使命中缓存。
		gets  []treeGET           // 两次 POST 之间允许出现的全部 GitHub 请求。
	}{
		{
			name:  "根目录和子目录",
			calls: askCall + "," + composeCall,
			want:  [2]expectedTreeCall{root, {"call_002", `{"path": "compose"}`, "compose", "E2", composeListing(t, child.body)}},
			gets:  append(base, child),
		},
		{
			// 故意先发 call_002。按 ID 排序再回填也会得到两个 E1，但不符合原始顺序。
			name:  "两次根目录",
			calls: repeatCall + "," + askCall,
			want:  [2]expectedTreeCall{{"call_002", `{"path":"."}`, ".", "E1", visible}, root},
			gets:  base,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			total := len(tc.gets) + 2
			interceptAsk(t, total, func(n int, req *http.Request) string {
				if _, ok := req.Context().Deadline(); !ok {
					t.Errorf("第 %d 次请求缺少截止时间", n)
				}
				switch n {
				case 1:
					checkAskGeneration(t, req, commit, "")
					return `{"model":"test-chat","choices":[{"index":0,"finish_reason":"tool_calls",
						"message":{"role":"assistant","content":"` + assistantText + `","tool_calls":[` + tc.calls + `]}}]}`
				case total:
					// 固定答案本身无法证明配对。必须在模型收到历史的位置检查实际编码的请求。
					checkAskGeneration(t, req, commit, assistantText, tc.want[:]...)
					return askAnswer
				default:
					// 第 2 次 HTTP 请求才是首个 GET。缓存失效或选错子树都会偏离预定顺序。
					want := tc.gets[n-2]
					if req.Method != http.MethodGet || req.URL.String() != want.url || req.Header.Get("Authorization") != "" {
						t.Errorf("第 %d 次请求与预期的匿名目录查询不符", n)
						return "{}"
					}
					return want.body
				}
			})

			var out, diag bytes.Buffer
			args := []string{"ask", "--repo", "cloudwego/eino", "--ref", commit, askQuestion}
			code := runCLI(t.Context(), args, &out, &diag)
			var got askAnswerJSON
			if code != 0 || json.Unmarshal(out.Bytes(), &got, json.RejectUnknownMembers(true)) != nil || got.RunID == "" ||
				!strings.Contains(diag.String(), "run_id="+got.RunID) {
				t.Fatalf("命令应正常退出并交付同一运行编号的答复和诊断，退出码 %d", code)
			}
			// 两条 tool 消息均须送达。问题只问目录位置，未引用的子目录清单不应出现在答复里。
			want := askAnswerJSON{
				RunID: got.RunID, Status: "answered", StopReason: "complete", Unknowns: []string{},
				Claims: []askClaimJSON{{Text: "存在路径「compose/」", EvidenceIDs: []string{"E1"}}},
				Evidence: []askTreeEvidenceJSON{{ID: "E1", Kind: "tree", Repo: "cloudwego/eino", SHA: commit,
					Path: ".", URL: "https://github.com/cloudwego/eino/tree/" + commit}},
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatal("最终答复应只引用锁定提交下根目录 E1 直接列出的 compose/")
			}
			if !t.Failed() {
				t.Logf("模型 POST 2 次，匿名 GET %d 次，消息 2 → 5，%s → %s，%s → %s，答复引用 E1",
					len(tc.gets), tc.want[0].callID, tc.want[0].evidenceID, tc.want[1].callID, tc.want[1].evidenceID)
			}
		})
	}
}

// readTreeSample
// 输入：项目 testdata/github 下的固定样本名。
// 输出：供内存传输层返回的原始 JSON。
// 逻辑简述：样本缺失立即停止测试，不能用联网查询补齐。
func readTreeSample(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile("testdata/github/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// composeListing
// 输入：按锁定提交的 git ls-tree 目录元数据构造的 compose 单层样本。
// 输出：本例 58 个已授权普通文件的完整清单。
// 逻辑简述：样本已按文件名排序，直接取原始名称作为期望，不从运行时的结果反推。
func composeListing(t *testing.T, sample string) string {
	t.Helper()
	var tree struct {
		Tree []struct {
			Path string `json:"path"` // compose 下的直接文件名，不带父路径。
		} `json:"tree"` // 锁定版本的子树只有普通文件。
	}
	if json.Unmarshal([]byte(sample), &tree) != nil || len(tree.Tree) != 58 {
		t.Fatal("compose 样本应含锁定版本的 58 项")
	}
	var names []string
	for _, entry := range tree.Tree {
		names = append(names, entry.Path)
	}
	if !slices.Contains(names, "tool_node.go") {
		t.Fatal("compose 样本缺少本例核对的 tool_node.go")
	}
	return strings.Join(names, "\n")
}

// TestAskReplayForbiddenSecondCall
// 输入：样本调用先列根目录，再把带尾随斜杠的目录展示名误用为工具实参。
// 输出：只有一次模型请求和两次 GitHub 读取。拒绝第二项后，退出 5，答复不含半轮证据。
// 逻辑简述：即使第一项已列出目标，也不能跳过第二项的权限校验或把第一项单独回填。
func TestAskReplayForbiddenSecondCall(t *testing.T) {
	t.Chdir("../..")
	const invalid = `{"id":"call_002","type":"function","function":{"name":"list_tree","arguments":"{\"path\":\"compose/\"}"}}`
	interceptAsk(t, 3, func(n int, req *http.Request) string {
		if n == 1 {
			checkAskGeneration(t, req, liveEinoCommit, "")
			return doctorToolReply(askCall + "," + invalid)
		}
		if req.Method != http.MethodGet || req.URL.Host != "api.github.com" || req.Header.Get("Authorization") != "" {
			t.Fatal("只允许匿名读取提交和根树，不能向模型回填第一项")
		}
		if n == 2 {
			return readTreeSample(t, "eino_commit.json")
		}
		return readTreeSample(t, "eino_root_tree.json")
	})
	var out, diag bytes.Buffer
	args := []string{"ask", "--repo", "cloudwego/eino", "--ref", liveEinoCommit, askQuestion}
	code := runCLI(t.Context(), args, &out, &diag)
	var got askAnswerJSON
	if json.Unmarshal(out.Bytes(), &got) != nil || code != 5 || got.Status != "failed" ||
		got.StopReason != "forbidden" || len(got.Evidence) != 0 || len(got.Claims) != 0 {
		t.Fatal("同轮第二项越权时应返回拒绝，不能交付第一项证据")
	}
}
