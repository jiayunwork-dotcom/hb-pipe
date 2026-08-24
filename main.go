// Command hb-pipe 是 Herschel–Bulkley 圆管层流压降核算命令行工具。
//
// 用户以 JSON 给出流变参数 τy、K、n 与管径 D、流量 Q，工具反求
// 壁面剪应力 τw、未屈服核半径 r0 与压降梯度 Δp/L，并给出是否流动。
// n=1、τy=0 时严格退回牛顿 Hagen–Poiseuille：Δp/L = 128·μ·Q/(π·D⁴)。
//
// 子命令：
//
//	hb-pipe drop <算例.json>    核算并打印 τw、r0、Δp/L 与流动状态
//	hb-pipe check <算例.json>   交叉规则自查（Q 加倍 / τy 升高 / 牛顿退化）
//	hb-pipe version             打印版本
//	hb-pipe help                显示帮助
//
// 算例文件路径可写 "-" 表示从 stdin 读取。
//
// 求解主逻辑在 internal/，本文件只做子命令接线。所有错误写入 stderr
// 并以非零退出码结束；非法输入与迭代不收敛绝不静默给出数值。
package main

import (
	"fmt"
	"os"

	"hb-pipe/internal/cli"
	"hb-pipe/internal/hb"
)

// version 是 CLI 版本号。
const version = "1.0.0"

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		fail("缺少子命令，运行 hb-pipe help 查看用法")
	}
	switch args[0] {
	case "drop":
		if len(args) < 2 {
			fail("drop 需要一个算例文件参数（或 - 表示 stdin）")
		}
		runDrop(args[1])
	case "check":
		if len(args) < 2 {
			fail("check 需要一个算例文件参数（或 - 表示 stdin）")
		}
		runCheck(args[1])
	case "version", "-v", "--version":
		fmt.Printf("hb-pipe %s\n", version)
	case "help", "-h", "--help":
		fmt.Print(cli.UsageText())
	default:
		fail("未知子命令 %q，运行 hb-pipe help 查看用法", args[0])
	}
}

// runDrop 加载算例、核算并打印报表。
func runDrop(path string) {
	in, err := cli.LoadInput(path)
	if err != nil {
		fail("%s", cli.InvalidInputMessage(err))
	}
	res, err := hb.Solve(in.Fluid(), in.Diameter, in.FlowRate, hb.DefaultOptions())
	if err != nil {
		fail("%s", cli.InvalidInputMessage(err))
	}
	fmt.Print(cli.RenderDrop(in, res))
}

// runCheck 加载算例并执行交叉规则自查。
func runCheck(path string) {
	in, err := cli.LoadInput(path)
	if err != nil {
		fail("%s", cli.InvalidInputMessage(err))
	}
	checks, err := hb.RunChecks(in.Fluid(), in.Diameter, in.FlowRate, hb.DefaultOptions())
	if err != nil {
		fail("%s", cli.InvalidInputMessage(err))
	}
	fmt.Print(cli.RenderChecks(in, checks))
}

// fail 把错误写入 stderr 并以退出码 1 结束。
func fail(format string, a ...any) {
	fmt.Fprintf(os.Stderr, "hb-pipe: "+format+"\n", a...)
	os.Exit(1)
}
