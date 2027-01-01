package tools

import (
	"encoding/json/v2"
	"errors"
)

var errInvalidListTreeArgs = errors.New("list_tree 参数必须是只含一个 path 字段的 JSON 对象，path 为非空字符串，根目录用 . 表示")

type listTreeArgs struct {
	Path string `json:"path"` // 解码后的目录路径，根目录用 "." 表示，原始路径段留给权限检查。
}

// parseListTreeArgs
// 输入：raw 是 list_tree 的原始 JSON 字节。
// 输出：成功返回 listTreeArgs 和 nil，失败返回零值和 errInvalidListTreeArgs。
// 逻辑简述：严格解码唯一的非空字符串字段 path，拒绝重复键、错误大小写和额外字段。保留解码后的路径原文供权限检查。
// case：{"path":"xx/../yy"} 能通过格式检查，随后由目录权限检查拒绝。
func parseListTreeArgs(raw []byte) (listTreeArgs, error) {
	var args listTreeArgs
	// v2 默认拒绝重复键并区分字段大小写，额外字段仍需显式拒绝。
	if err := json.Unmarshal(raw, &args, json.RejectUnknownMembers(true)); err != nil {
		// 失败时可能已写入部分字段，解码错误也可能包含原文。只返回零值和固定提示。
		return listTreeArgs{}, errInvalidListTreeArgs
	}
	// 缺少 path、null 和空字符串都可能解码成功，但都没有提供必填的非空路径。
	if args.Path == "" {
		return listTreeArgs{}, errInvalidListTreeArgs
	}
	return args, nil
}
