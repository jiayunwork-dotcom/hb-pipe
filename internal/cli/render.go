package cli

import (
	"fmt"
	"strings"

	"hb-pipe/internal/fluid"
	"hb-pipe/internal/hb"
)

// RenderDrop 渲染 drop 子命令的核算报表。
// 输出包含 τw、r0、Δp/L 与是否流动，单位与输入保持 SI 一致。
func RenderDrop(in *Input, res hb.Result) string {
	var b strings.Builder
	fmt.Fprintf(&b, "算例：%s\n", in.Describe())
	fmt.Fprintf(&b, "流体：τy=%.6g Pa，K=%.6g Pa·sⁿ，n=%.6g（%s）\n",
		in.TauY, in.K, in.N, fluid.ConsistencyUnit(in.N))
	pipe := in.Pipe()
	fmt.Fprintf(&b, "管道：D=%.6g m，Q=%.6g m³/s（%s），v̄=%.6g m/s\n",
		in.Diameter, in.FlowRate, FormatFlow(in.FlowRate), pipe.Velocity(in.FlowRate))
	fmt.Fprintf(&b, "壁面剪应力：τw = %s（%s）\n",
		res.WallShearText(), FormatPressure(res.TauW))
	fmt.Fprintf(&b, "未屈服核半径：r0 = %s\n", res.CoreRadiusText())
	fmt.Fprintf(&b, "压降梯度：Δp/L = %s（%s）\n",
		res.GradientText(), FormatPressure(res.DeltaPPerL))
	fmt.Fprintf(&b, "壁面剪切率：γ̇w = %s\n", FormatShearRate(res.WallShearRate))
	fmt.Fprintf(&b, "流动状态：%s\n", res.FlowingText())
	if !res.Flowing {
		fmt.Fprintf(&b, "说明：τw 未超过 τy，流体整体未屈服，无有效层流。\n")
	}
	return b.String()
}
