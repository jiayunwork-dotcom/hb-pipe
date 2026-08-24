package cli

// UsageText 返回命令行帮助文本。
func UsageText() string {
	return `hb-pipe —— Herschel–Bulkley 圆管层流压降核算

用法:
  hb-pipe drop <算例.json>    核算并打印 τw、r0、Δp/L 与流动状态
  hb-pipe check <算例.json>   交叉规则自查（流量加倍 / τy 升高 / 牛顿退化）
  hb-pipe version             打印版本
  hb-pipe help                显示本帮助

算例示例:
  hb-pipe drop example/mud-laminar.json

算例文件可写 "-" 从 stdin 读取:
  cat example/mud-laminar.json | hb-pipe drop -

输入 JSON 字段（SI 单位）:
  tau_y     屈服应力 τy（Pa，必须 ≥ 0）
  K         稠度系数（Pa·sⁿ，必须 > 0）
  n         流变行为指数（必须 > 0）
  diameter  管径 D（m，必须 > 0）
  flow_rate 流量 Q（m³/s，必须 > 0；Q=0 视为无流动）
  name      算例名（可选）
  notes     备注（可选）

失败行为:
  τy<0、K≤0、n≤0、D≤0、Q<0、Q=0（τw≤τy 无流动）、字段缺失、
  未知字段、JSON 非法、文件不存在——一律向 stderr 输出错误信息
  并以非零退出码结束，绝不静默给出数值。
`
}
