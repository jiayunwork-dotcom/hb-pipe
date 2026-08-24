# hb-pipe

hb-pipe 是 Herschel–Bulkley 非牛顿流体的圆管层流压降核算命令行工具。用户以 JSON 给出屈服应力 τy、稠度系数 K、流变行为指数 n、管径 D 与流量 Q，工具由流量反求壁面剪应力 τw、未屈服核半径 r0（τy>0 时为管道中心的固体平动芯）与压降梯度 Δp/L，并给出是否流动（τw 须大于 τy 才有流动）。n=1、τy=0 时严格退回牛顿 Hagen–Poiseuille：Δp/L = 128·μ·Q/(π·D⁴)。它是非牛顿管流内核核算，不做泵阀采购，也不做管网平差。

## 用法

```text
go run . drop example/mud-laminar.json
```

`drop` 打印 τw、r0、Δp/L、壁面剪切率与流动状态。其它子命令：

```text
hb-pipe drop <算例.json>            核算并打印 τw、r0、Δp/L 与流动状态
hb-pipe check <算例.json>           交叉规则自查（Q 加倍 / τy 升高 / 牛顿退化）
hb-pipe version                     打印版本
hb-pipe help                        显示帮助
```

算例文件路径写 `-` 时从 stdin 读取：

```text
cat example/mud-laminar.json | hb-pipe drop -
```

### 算例格式

`example/mud-laminar.json` 是预置的钻井泥浆层流算例（τy=8 Pa、K=0.65 Pa·sⁿ、n=0.75、D=0.127 m、Q=0.02 m³/s），核半径为正、处于层流范围，可直接运行：

```json
{
  "name": "mud-laminar",
  "tau_y": 8.0,
  "K": 0.65,
  "n": 0.75,
  "diameter": 0.127,
  "flow_rate": 0.02
}
```

- `tau_y`、`K`、`n`、`diameter`、`flow_rate` 为必填，单位依次为 Pa、Pa·sⁿ、无量纲、m、m³/s。
- `name`、`notes` 可选；出现未知字段会报错。
- 该算例的核算结果为 τw≈32 Pa、r0≈0.0159 m（r0/R≈0.25）、Δp/L≈1009 Pa/m，流动状态为流动。

## 关键约定

- 剪切应力沿径向线性分布 τ(r)=τw·r/R，核边界 r0=R·τy/τw；τy=0 时 r0=0（无核）。
- 流量由壁面剪应力闭式积分并二分反求；指数 n 只出现在剪切率本构 (τ−τy)/K=γ̇ⁿ 里，不对半径求幂。
- n=1、τy=0 退回 Hagen–Poiseuille；流量加倍则 τw 与 Δp/L 升高，n<1 时升幅小于线性，n=1 时精确线性翻倍；τy 升高时同 Δp/L 下流量下降、核变大。
- 迭代可设上限（`internal/hb` 的 SolveOptions），达到上限返回未收敛错误而不是近似数值。

## 失败行为

τy<0、K≤0、n≤0、D≤0、Q<0、Q=0（τw≤τy 无流动）、必填字段缺失、未知字段、JSON 非法、文件不存在——一律向 stderr 输出错误信息并以非零退出码结束，绝不静默给出数值。

## 构建与测试

```text
go build ./...
go test ./...
go run . drop example/mud-laminar.json
go run . check example/mud-laminar.json
```

## 目录

- `internal/fluid/` — 流变学模型、参数校验、本构关系、单位换算与流变仪数据拟合
- `internal/hb/` — 圆管层流求解：流量闭式、壁面剪应力反求迭代、核半径、压降梯度、交叉规则自查与数值验证
- `internal/cli/` — 算例 JSON 解析、文件/stdin 读取、报表渲染与帮助文本
- `example/` — 离线小算例
