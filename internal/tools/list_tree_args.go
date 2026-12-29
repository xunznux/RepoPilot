package tools

import (
	"encoding/json/v2"
	"errors"
)

var errInvalidListTreeArgs = errors.New("list_tree 参数必须是只含一个 path 字段的 JSON 对象，path 为非空字符串，根目录用 . 表示")

type listTreeArgs struct {
	Path string `json:"path"`
}

// parseListTreeArgs 只检查实参格式。保留解码后的路径原样，供后续按 Scope 检查访问权限。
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
