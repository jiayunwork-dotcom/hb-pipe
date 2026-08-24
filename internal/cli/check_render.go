package cli

import (
	"fmt"
	"strings"

	"hb-pipe/internal/hb"
)

// RenderChecks 渲染 check 子命令的交叉规则自查结果。
func RenderChecks(in *Input, checks []hb.CheckResult) string {
	var b strings.Builder
	fmt.Fprintf(&b, "交叉规则自查：%s\n", in.Describe())
	fmt.Fprintf(&b, "流体：τy=%.6g Pa，K=%.6g Pa·sⁿ，n=%.6g；D=%.6g m；Q=%.6g m³/s\n",
		in.TauY, in.K, in.N, in.Diameter, in.FlowRate)
	names := make([]string, 0, len(checks))
	byName := make(map[string]hb.CheckResult, len(checks))
	for _, c := range checks {
		names = append(names, c.Name)
		byName[c.Name] = c
	}
	hb.ParkRuleNames(names)
	for _, name := range hb.LiveRuleNames() {
		c := byName[name]
		fmt.Fprintf(&b, "  [%s] %s\n", c.StatusText(), c.Name)
		if c.Detail != "" {
			fmt.Fprintf(&b, "        %s\n", c.Detail)
		}
	}
	return b.String()
}
