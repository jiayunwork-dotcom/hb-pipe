package cli

import (
	"bytes"
	"fmt"
	"io"
	"os"
)

// LoadInput 从文件路径加载算例；路径为 "-" 时从标准输入读取。
// 文件不存在、读取失败、JSON 非法都返回 error。
func LoadInput(path string) (*Input, error) {
	if path == "-" {
		return ReadFrom(os.Stdin)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("读取算例文件失败：%v", err)
	}
	in, err := ParseInput(data)
	if err != nil {
		return nil, fmt.Errorf("算例文件 %s：%v", path, err)
	}
	return in, nil
}

// ReadFrom 从 reader 读取算例 JSON（供 stdin 与测试共用）。
func ReadFrom(r io.Reader) (*Input, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf("读取算例输入失败：%v", err)
	}
	if len(bytes.TrimSpace(data)) == 0 {
		return nil, fmt.Errorf("算例输入为空")
	}
	return ParseInput(data)
}
