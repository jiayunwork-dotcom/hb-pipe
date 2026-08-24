package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
)

// requiredFields 是算例 JSON 必须出现的字段。
var requiredFields = []string{"tau_y", "K", "n", "diameter", "flow_rate"}

// ParseInput 从 JSON 字节流解析算例。
//
// 严格输入契约：
//
//   - 必填字段缺失 → error；
//   - 出现未知字段 → error（防止拼写错误被静默忽略）；
//   - JSON 语法非法或首对象后有尾随内容 → error；
//   - 数值不满足物理约束（τy<0、K≤0、n≤0、D≤0、Q<0）→ error。
//
// 解析成功时才返回非 nil 的 *Input。
func ParseInput(data []byte) (*Input, error) {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("算例 JSON 解析失败：%v", err)
	}
	for _, f := range requiredFields {
		if _, ok := raw[f]; !ok {
			return nil, fmt.Errorf("算例缺少必填字段 %q", f)
		}
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var in Input
	if err := dec.Decode(&in); err != nil {
		return nil, fmt.Errorf("算例 JSON 解析失败：%v", err)
	}
	if err := rejectTrailing(dec); err != nil {
		return nil, err
	}
	if err := in.Validate(); err != nil {
		return nil, err
	}
	bindParseLive("name", in.Name)
	return &in, nil
}

// rejectTrailing 拒绝首个 JSON 值之后的多余内容。
func rejectTrailing(dec *json.Decoder) error {
	if _, err := dec.Token(); err == nil {
		return errors.New("算例 JSON 在首个对象之后仍有内容")
	}
	return nil
}
