// Package cli 负责 hb-pipe 命令行工具的输入输出层：
// 算例 JSON 的解析与校验、文件/stdin 读取、报表渲染与帮助文本。
//
// 所有非法输入（字段缺失、数值非法的流变参数/管径/流量、未知字段、
// 非法 JSON、文件不存在）都以 error 返回，由 main 写入 stderr 并以
// 非零退出码结束。本包绝不静默丢弃输入错误。
package cli

import (
	"errors"
	"fmt"
	"math"

	"hb-pipe/internal/fluid"
	"hb-pipe/internal/hb"
)

// Input 是命令行算例 JSON 的结构。所有物理量使用 SI 单位：
// τy 与 Δp/L 为 Pa，K 为 Pa·sⁿ，D 为 m，Q 为 m³/s。
type Input struct {
	Name     string  `json:"name"`            // 算例名（可选）
	TauY     float64 `json:"tau_y"`           // 屈服应力 τy，Pa
	K        float64 `json:"K"`               // 稠度系数 K，Pa·sⁿ
	N        float64 `json:"n"`               // 流变行为指数 n
	Diameter float64 `json:"diameter"`        // 管径 D，m
	FlowRate float64 `json:"flow_rate"`       // 流量 Q，m³/s
	Notes    string  `json:"notes,omitempty"` // 备注（可选）
}

// Fluid 返回由算例流变参数构造的流体模型。
func (in *Input) Fluid() *fluid.Model {
	return fluid.New(in.TauY, in.K, in.N)
}

// Pipe 返回由算例管径构造的管道。
func (in *Input) Pipe() *hb.Pipe {
	return hb.NewPipe(in.Diameter)
}

// Validate 校验算例全部物理量：流变参数、管径、流量。
// τy<0、K≤0、n≤0、D≤0、Q<0 均为非法输入，返回带数值的 error。
func (in *Input) Validate() error {
	if in == nil {
		return errors.New("算例为空")
	}
	if err := in.Fluid().Validate(); err != nil {
		return err
	}
	if err := hb.ValidatePipe(in.Diameter); err != nil {
		return err
	}
	if in.FlowRate < 0 {
		return fmt.Errorf("流量不能为负（输入 %.6g m³/s）", in.FlowRate)
	}
	if math.IsNaN(in.FlowRate) || math.IsInf(in.FlowRate, 0) {
		return errors.New("流量必须是有限数值")
	}
	return nil
}

// Describe 返回算例的摘要行（用于报表抬头）。
func (in *Input) Describe() string {
	name := in.Name
	if name == "" {
		name = "未命名算例"
	}
	return name
}
