# 自动化（automation）

> 生产链、物流分流、电力、管道与条件控制。

共 10 条机制。数据来自 [Gameplay Atlas](https://gameplayatlas.loopyhop.com/)，中文内容取自原站 `catalog.json`。

---

## 传送带路径规划 · `automation-belt-routing`

> 让物料绕过障碍、穿过交叉点，持续抵达机器入口。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/automation-belt-routing/
- 标签：spatial, optimization, planning

**规则**

玩家铺设有方向的运输带，把生产端连接到消费端。占地、交叉方式和吞吐上限限制路线；断料与积压直接显示设计是否有效。

**核心循环**

1. 确定起终点
2. 选择绕行或跨越
3. 铺带并供料
4. 观察堵点再改线

**设计取舍**

- 短路线省空间，但可能堵住未来扩建。
- 专线更易诊断，混线减少铺设量却更难管理。

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 交叉自由度 | 增加高架或地下通道，难点从避障转向吞吐规划。 |
| 单带容量 | 较低容量促使并行扩线，较高容量允许集中主干。 |

**代表案例**

- **异星工厂**（Factorio）：二维地面带有两条物料通道，可用地下传送带穿越其他线路。
  - 观察要点：观察工厂中机器与运输带的空间关系；系统参考图不证明具体流速。
  - 来源：[Official wiki](https://wiki.factorio.com/Belt_transport_system)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/427520/)（原图：`https://images.loopyhop.com/gameplayatlas/5742d714963e8c6dfe24aa8a.jpg`）
- **幸福工厂**（Satisfactory）：三维传送带配合支架和升降机，允许把物流分层布置。
  - 观察要点：观察设备之间的立体运输路线；并非每个交叉点都可从此图看清。
  - 来源：[Official wiki](https://satisfactory.wiki.gg/wiki/Conveyor_Belt)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/526870/)（原图：`https://images.loopyhop.com/gameplayatlas/b40013c853368b85334023a2.jpg`）

**对比**

前者强调平面占地和双通道，后者把高度变成额外的布线空间。

**组合建议**

设计一座空间逐层开放的浮岛工厂：玩家先在小平面内布线，再通过解谜解锁运输桥。

**相关机制**：无人运输网络（`automation-aerial-logistics`，自动化）；分流与产能配比（`automation-flow-splitting`，自动化）；生产模块蓝图复用（`automation-blueprint-reuse`，自动化）；副产物消纳与回流（`automation-byproduct-loop`，自动化）

**上手演练**

- 情境：矿机在左边，熔炉在右边，中间有一条已经满载的传送带。
- 行动：你绕过交叉点铺一条单向带，并检查每段朝向。
- 结果：矿石开始抵达熔炉；若某段反向，物料会在前一格堆住。
- 下一步：观察持续供料，再为下一台机器预留接口。

**小原型**

- 范围：small；交互：solo
- 第一步：做小网格、一个物料源、一个接收器和有方向的带格，物料用点表示即可。
- 常见坑：先验证方向与堵塞，再加多层运输和复杂交叉，否则很难查出断料原因。
- 可观察的试玩问题：让玩家修一条只有一处反向的线路，观察他能否通过积压位置找到问题。

---

## 分流与产能配比 · `automation-flow-splitting`

> 把有限输入分给多台机器，避免一边吃撑、一边断粮。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/automation-flow-splitting/
- 标签：optimization, planning, spatial

**规则**

玩家用分流器把一条输入接到多个消费者。每台机器有不同消耗速度，某个出口积压会改变实际分配；以稳定开工率而非建筑数量判断成功。

**核心循环**

1. 计算各支路需求
2. 选择分流拓扑
3. 运行到稳定状态
4. 调整机器或支路

**设计取舍**

- 平均分配简单，但需求不等时会浪费供给。
- 串联喂料占地小，却需要等待前端缓冲填满。

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 需求比例差 | 差异越大，平均分流越不够用，需要优先级或多级分配。 |
| 缓冲容量 | 大缓冲平滑短时波动，也拉长稳定运行前的等待。 |

**代表案例**

- **异星工厂**（Factorio）：分流器在两个输出间分配物料，并支持输入、输出优先级。
  - 观察要点：观察并列生产区和输送通道；具体分流规则以文字来源为准。
  - 来源：[Official wiki](https://wiki.factorio.com/Splitter)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/427520/)（原图：`https://images.loopyhop.com/gameplayatlas/78f7eb08a4cf5dbe3d6dbe73.jpg`）
- **幸福工厂**（Satisfactory）：普通分流器有三个输出，可用重复串联的分流器给机器阵列供料。
  - 观察要点：观察机器阵列的供料布局；系统图不显示每分钟分配数字。
  - 来源：[Official wiki](https://satisfactory.wiki.gg/wiki/Conveyor_Splitter)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/526870/)（原图：`https://images.loopyhop.com/gameplayatlas/1db8e2c9a0e5c892be3371b8.jpg`）

**对比**

两个出口加优先级便于处理抢料；三个出口使三分支网络更直接。

**组合建议**

让自动厨房同时处理食堂和高价订单，玩家调节分流优先级，承受不同订单的超时成本。

**相关机制**：无人运输网络（`automation-aerial-logistics`，自动化）；传送带路径规划（`automation-belt-routing`，自动化）；生产模块蓝图复用（`automation-blueprint-reuse`，自动化）；副产物消纳与回流（`automation-byproduct-loop`，自动化）

**上手演练**

- 情境：同一条带每轮送来6块矿，两台机器分别需要2块和4块。
- 行动：你把支路分配改成约1比2，避免机械地对半分。
- 结果：两台机器都能连续工作，前端积压与后端缺料同时减少。
- 下一步：新增机器后重新算需求，再调整支路。

**小原型**

- 范围：small；交互：solo
- 第一步：做一个固定供给源、两个不同消耗速度的接收器和可调分流器，显示开工率。
- 常见坑：不要先加入几十种配方；两种不同需求已经能检验比例是否影响产出。
- 可观察的试玩问题：玩家看到“一台堆料、一台停机”时，是否会改比例，而非只增加输入？

---

## 按物料筛选运输 · `automation-item-filtering`

> 为混合物流设定规则，让不同物品自动走向正确出口。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/automation-item-filtering/
- 标签：information, optimization, planning

**规则**

玩家设定允许通过的物品类型，把混合输入拆成专线。未匹配物品必须有去处，否则可能阻塞；正确分类、误投与溢出构成反馈。

**核心循环**

1. 查看混入的物品
2. 配置过滤条件
3. 设置未匹配出口
4. 测试异常输入

**设计取舍**

- 精细白名单更可靠，但新增产品时需要维护。
- 保留回收通道占空间，却避免一个异物停掉全线。

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 物品种类 | 种类越多，记忆过滤规则越困难，分类界面越重要。 |
| 错误后果 | 允许自动退回会鼓励实验；不可逆污染会迫使先做测试。 |

**代表案例**

- **异星工厂**（Factorio）：分流器可指定物品过滤，并把选中的类型导向指定侧。
  - 观察要点：观察物料线路的分区；这张系统图不展示过滤设置面板。
  - 来源：[Official wiki](https://wiki.factorio.com/Splitter)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/427520/)（原图：`https://images.loopyhop.com/gameplayatlas/3ce24c08bcd2d6e78214318e.jpg`）
- **幸福工厂**（Satisfactory）：智能分流器可分别设置出口规则，并提供溢出等特殊选项。
  - 观察要点：观察工厂物流场景；出口规则需要查阅案例说明。
  - 来源：[Official wiki](https://satisfactory.wiki.gg/wiki/Smart_Splitter)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/526870/)（原图：`https://images.loopyhop.com/gameplayatlas/3914da7942b8b87c6b1bc2c2.jpg`）

**对比**

前者围绕双出口的选定物品分离；后者用多出口规则组织类型与溢出。

**组合建议**

让矿石夹杂有害碎片：玩家先观察颜色特征，再设计过滤线，错误材料进入熔炉会降低成品质量。

**相关机制**：无人运输网络（`automation-aerial-logistics`，自动化）；传送带路径规划（`automation-belt-routing`，自动化）；生产模块蓝图复用（`automation-blueprint-reuse`，自动化）；副产物消纳与回流（`automation-byproduct-loop`，自动化）

**上手演练**

- 情境：混合运输带送来铁矿和煤，熔炉燃料口只需要煤。
- 行动：你把煤送入燃料支路，矿石走另一出口，并留出异常物品去处。
- 结果：正确物料抵达各自入口，一件混入的杂物也不会堵住全线。
- 下一步：加入新品种物料后，检查过滤规则是否仍完整。

**小原型**

- 范围：small；交互：solo
- 第一步：只用三类物品、一个过滤节点和默认出口，显示每种物品最终走到哪里。
- 常见坑：规则优先级与“没有匹配”必须可见，避免玩家只能靠反复拆线调试。
- 可观察的试玩问题：故意混入一种新物品，观察玩家是否能给它安排去处并保持原线路运行。

---

## 多级生产链 · `automation-production-chain`

> 把上一道工序的产出变成下一道的输入，逐级制造复杂物品。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/automation-production-chain/
- 标签：planning, progression, optimization

**规则**

玩家从最终产品倒推中间材料，配置机器配方并连接供料。任何前置缺失都会让后段停机；产线完成后可持续输出目标产品。

**核心循环**

1. 选定目标产品
2. 拆解配方依赖
3. 建设前后工序
4. 试产并补齐短板

**设计取舍**

- 集中生产通用零件便于复用，但会形成共享瓶颈。
- 提前扩建上游有余量，却占用眼前稀缺的材料。

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 依赖深度 | 层级增多会放大规划感，也增加定位停机原因的难度。 |
| 中间品复用率 | 复用越高，局部扩产越容易影响其他产品。 |

**代表案例**

- **异星工厂**（Factorio）：组装机选择配方，机械臂提供材料和移走成品；更复杂产品需要多种中间品。
  - 观察要点：观察组装设备与供料线组成的生产区域；不是配方面板截图。
  - 来源：[Official wiki](https://wiki.factorio.com/Assembling_machine_1)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/427520/)（原图：`https://images.loopyhop.com/gameplayatlas/824d3fddf2653e17ef6102f0.jpg`）
- **幸福工厂**（Satisfactory）：构造机处理基础加工，组装机等设备继续合并中间材料，运输带直接接入机器端口。
  - 观察要点：观察多类设备之间的物流联系；系统图不逐项展示配方。
  - 来源：[Official wiki](https://satisfactory.wiki.gg/wiki/Constructor)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/526870/)（原图：`https://images.loopyhop.com/gameplayatlas/b40013c853368b85334023a2.jpg`）

**对比**

Factorio把机器间搬运作为独立环节；Satisfactory用机器端口减少这一层，突出空间布局。

**组合建议**

订单只公布最终产品和交付日期，玩家可复用现有半成品产线，也可为急单搭建临时链。

**相关机制**：无人运输网络（`automation-aerial-logistics`，自动化）；传送带路径规划（`automation-belt-routing`，自动化）；生产模块蓝图复用（`automation-blueprint-reuse`，自动化）；副产物消纳与回流（`automation-byproduct-loop`，自动化）

**上手演练**

- 情境：目标是做齿轮，机器需要铁板，而铁板还要先由矿石熔炼。
- 行动：你从齿轮配方往前补齐熔炉、矿石输入与中间运输。
- 结果：只要前置环节持续供料，最终机器便开始稳定出货。
- 下一步：查看哪一段最常停工，把下一份投资用在瓶颈处。

**小原型**

- 范围：medium；交互：solo
- 第一步：先做矿石→铁板→齿轮三步，每步一种机器，显示输入缺口和每轮产量。
- 常见坑：配方树、物流和机器速度会互相放大调试成本，先固定其中两项再改第三项。
- 可观察的试玩问题：当最终机器断料时，玩家是否沿依赖关系追到真正短缺的上游环节？

---

## 管道与液体输送 · `automation-fluid-routing`

> 通过管线、泵与分支把液体送到正确设备。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/automation-fluid-routing/
- 标签：spatial, optimization, information

**规则**

玩家连接液体来源与消耗端，并处理距离、高度或分支造成的限制。缺液会停产，错误连接可能混入不需要的液体；检查流量和设备状态后改管。

**核心循环**

1. 标出供液端
2. 规划管道与泵
3. 接入生产设备
4. 检查流动并修正

**设计取舍**

- 共用管网节省建造，但故障影响范围更大。
- 增加泵或独立支路提高可控性，同时提高用电与维护成本。

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 高度限制 | 需要克服高度时，厂区选址也成为物流决策。 |
| 流量可视化 | 直接显示方向和瓶颈能把试错变成可推理的诊断。 |

**代表案例**

- **异星工厂**（Factorio）：管道组成流体网络，泵提供定向传输与网络分段；2.0规则不应套用旧版逐管衰减经验。
  - 观察要点：观察液体工业设备与管道的连接；系统图无法证明版本相关流体算法。
  - 来源：[Developer design notes](https://www.factorio.com/blog/post/fff-430)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/427520/)（原图：`https://images.loopyhop.com/gameplayatlas/93e0fb471bdf527b148496e6.jpg`）
- **幸福工厂**（Satisfactory）：管道泵帮助液体克服扬程限制；供液路线的高差会影响泵的摆放。
  - 观察要点：观察三维厂区高差；扬程数值并未在此系统图中展示。
  - 来源：[Official wiki](https://satisfactory.wiki.gg/wiki/Pipeline_Pump)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/526870/)（原图：`https://images.loopyhop.com/gameplayatlas/1db8e2c9a0e5c892be3371b8.jpg`）

**对比**

前者强调管网分段与方向；后者把高度直接纳入输液设计。

**组合建议**

在山地温室中建水肥网络：上层作物利润高，却需要额外扬水设施和备用水箱。

**相关机制**：无人运输网络（`automation-aerial-logistics`，自动化）；传送带路径规划（`automation-belt-routing`，自动化）；传感器条件控制（`automation-conditional-control`，自动化）；分流与产能配比（`automation-flow-splitting`，自动化）

**上手演练**

- 情境：水源在低处，两台高处设备同时缺水，现有管线没有足够输送能力。
- 行动：你在合适位置加泵，并把拥挤支路改为独立供水。
- 结果：设备开始得到液体，流量指示能看出哪一段仍受限。
- 下一步：扩建前先核对供水余量，再接入新负载。

**小原型**

- 范围：medium；交互：solo
- 第一步：先做节点式管网、储液量和一条明确的高度限制，不必模拟真实流体表面。
- 常见坑：物理精度、循环管网和多液体混合会大幅增加状态问题，应分阶段加入。
- 可观察的试玩问题：出现缺液时，玩家能否区分“源头不够”“输送太慢”和“高度不达标”？

---

## 电力供需平衡 · `automation-power-budget`

> 让发电、储能与负载保持匹配，避免扩产拖垮整座工厂。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/automation-power-budget/
- 标签：planning, risk, optimization

**规则**

玩家接通机器并建设电源，观察总需求与可用供给。用电高峰或燃料中断造成减速或停机；预留余量、储能和分区是不同的应对方法。

**核心循环**

1. 估算新增负载
2. 增加电源或储能
3. 接入新设备
4. 观察峰值与故障

**设计取舍**

- 提前铺大发电设施更稳，却推迟其他生产投资。
- 独立电网能隔离故障，但不能直接共享所有余量。

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 峰谷差 | 波动大时，储能与启动顺序比平均功率更重要。 |
| 缺电惩罚 | 减速给玩家恢复时间；全网跳闸会强化预警与备用方案。 |

**代表案例**

- **异星工厂**（Factorio）：供电不足时多数用电设备会降低运行速度；电网统计可观察生产、消耗和储能。
  - 观察要点：观察发电设施与工厂规模；截图不展示完整负载曲线。
  - 来源：[Official wiki](https://wiki.factorio.com/Electric_system)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/427520/)（原图：`https://images.loopyhop.com/gameplayatlas/6416a96301c0f1ec057f2d9a.jpg`）
- **幸福工厂**（Satisfactory）：用电需求超过可供容量时电网可能跳闸，玩家需要恢复供需并重新启动。
  - 观察要点：观察电力基础设施所在厂区；跳闸过程不是静态画面的可见事实。
  - 来源：[Community wiki (legacy mirror)](https://satisfactory.fandom.com/wiki/Power)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/526870/)（原图：`https://images.loopyhop.com/gameplayatlas/3914da7942b8b87c6b1bc2c2.jpg`）

**对比**

降速型反馈允许带病运行；跳闸型反馈把供电余量变成更紧迫的约束。

**组合建议**

让远征队回城后集中充电，玩家需在夜间生产和次日探索续航之间安排负载。

**相关机制**：副产物消纳与回流（`automation-byproduct-loop`，自动化）；无人运输网络（`automation-aerial-logistics`，自动化）；传送带路径规划（`automation-belt-routing`，自动化）；生产模块蓝图复用（`automation-blueprint-reuse`，自动化）

**上手演练**

- 情境：电网最多供10单位电，现有机器用8单位，新机器启动还要4单位。
- 行动：你先关闭一台非必要机器，再筹材料扩大发电。
- 结果：关键机器恢复稳定，但被关闭工序暂时停止产出。
- 下一步：扩容完成后恢复负载，并留出下一次高峰的余量。

**小原型**

- 范围：small；交互：solo
- 第一步：做总供给、三台不同负载和开关，明确显示超载如何影响设备。
- 常见坑：先决定断电规则；一会儿全停、一会儿随机停且无解释，会破坏可预测性。
- 可观察的试玩问题：供电不足时，玩家是否能选出暂时停掉的工序，并解释保留哪些产出？

---

## 传感器条件控制 · `automation-conditional-control`

> 让机器根据温度、库存或其他信号自动启停。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/automation-conditional-control/
- 标签：information, optimization, creativity

**规则**

玩家读取传感器数值，设定阈值或逻辑，再把输出连到设备。条件满足时机器改变状态；观察振荡、延迟或误触发，再调整规则。

**核心循环**

1. 选择要监测的量
2. 设置条件
3. 接线到执行器
4. 制造边界情况并调试

**设计取舍**

- 把启停阈值设得很接近能紧贴目标，但是否会让设备在边界反复开关？
- 只按库存控制，还是再加一个电量条件？多一个条件值得增加多少调试工作？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 信号延迟 | 延迟增大会让提前量和安全余量变得必要。 |
| 逻辑复杂度 | 简单条件适合入门；组合逻辑支持玩家自制控制器。 |

**代表案例**

- **异星工厂**（Factorio）：电路网络传递物品等信号，玩家可依条件控制机械臂、泵和其他可接线实体。
  - 观察要点：观察自动化工厂背景；此系统图不展示完整电路接线。
  - 来源：[Official wiki](https://wiki.factorio.com/Circuit_network)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/427520/)（原图：`https://images.loopyhop.com/gameplayatlas/b8efc8ac1101b631c0d059e5.jpg`）
- **缺氧**（Oxygen Not Included）：温度传感器按设定阈值发出红绿信号，可用于控制加热等设备。
  - 观察要点：观察基地设备与房间布局；具体传感器阈值由文字来源说明。
  - 来源：[Community wiki](https://oxygennotincluded.wiki.gg/wiki/Thermo_Sensor)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/457140/)（原图：`https://images.loopyhop.com/gameplayatlas/7f890132ccd1f25ef932f89f.jpg`）

**对比**

Factorio适合以产量和库存为中心的控制；缺氧把环境状态直接变成自动化输入。

**组合建议**

玩家设计孵化室控制器，在温度与耗电之间找到稳定区间，再用更复杂物种检验同一控制逻辑。

**相关机制**：生产模块蓝图复用（`automation-blueprint-reuse`，自动化）；管道与液体输送（`automation-fluid-routing`，自动化）；按物料筛选运输（`automation-item-filtering`，自动化）；目标风味评分（`cooking-judged-flavor`，烹饪）

**上手演练**

- 情境：仓库只需维持5到10份零件，机器一直生产会把仓库塞满。
- 行动：你设定低于5份开机、达到10份停机，并连接到生产设备。
- 结果：库存消耗后自动补货，到目标时停下，减少频繁手动开关。
- 下一步：改变消耗速度，观察规则会不会反复切换或来不及补货。

**小原型**

- 范围：medium；交互：solo
- 第一步：做一个库存传感器、一个开关设备和可调阈值，持续展示读数与开关原因。
- 常见坑：复杂逻辑门和大量传感器会让故障难定位，先保证一条控制链可以逐步追踪。
- 可观察的试玩问题：玩家能否通过改变阈值消除来回启停，并说明每次开关由什么触发？

---

## 无人运输网络 · `automation-aerial-logistics`

> 把重复搬运交给飞行单位，再围绕覆盖、能源和吞吐重新规划。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/automation-aerial-logistics/
- 标签：planning, spatial, optimization

**规则**

玩家设置供给点、需求点与运输设施，让飞行单位搬运物品。覆盖或航线、充能和装卸能力限制效率；运输队列与缺货提示需要扩容的位置。

**核心循环**

1. 建立供需端点
2. 部署飞行运力
3. 补充能源
4. 观察拥堵并扩容

**设计取舍**

- 飞行可以绕开地形，但长距离与频繁小批量可能拖低效率。
- 集中枢纽易管理，分散节点更接近消费者。

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 单次载量 | 载量增大适合大宗运输，载量小会放大往返成本。 |
| 补能约束 | 充能点稀疏会让节点位置比直线距离更关键。 |

**代表案例**

- **异星工厂**（Factorio）：物流机器人在机器人网络内按物流箱的供需设定搬运，并需要充电。
  - 观察要点：观察大型工厂的物流场景；图中不一定能分辨单个机器人。
  - 来源：[Official wiki](https://wiki.factorio.com/Logistic_network)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/427520/)（原图：`https://images.loopyhop.com/gameplayatlas/fe23b041939f366a9d833694.jpg`）
- **幸福工厂**（Satisfactory）：无人机在本机港口与指定目标港口之间运货，把跨地形运输变为港口配对问题。
  - 观察要点：观察分散厂区的尺度；系统参考图不是无人机调度界面。
  - 来源：[Official wiki](https://satisfactory.wiki.gg/wiki/Drone)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/526870/)（原图：`https://images.loopyhop.com/gameplayatlas/b40013c853368b85334023a2.jpg`）

**对比**

前者是覆盖区域内的请求网络；后者围绕港口之间的指定往返路线。

**组合建议**

为雪山研究站运送物资：玩家可修昂贵的道路，也可建设受天气窗口限制的无人机港。

**相关机制**：传送带路径规划（`automation-belt-routing`，自动化）；分流与产能配比（`automation-flow-splitting`，自动化）；生产模块蓝图复用（`automation-blueprint-reuse`，自动化）；副产物消纳与回流（`automation-byproduct-loop`，自动化）

**上手演练**

- 情境：两座工坊需要零件，唯一运输机总在远处往返，近处也开始缺货。
- 行动：你增加一个中转库存，调整需求量，让运输机成批补货。
- 结果：小批量往返减少，但新增节点也需要能源与维护。
- 下一步：看队列与缺货记录，再决定添运力还是改节点位置。

**小原型**

- 范围：medium；交互：solo
- 第一步：用地图节点、固定航程时间和一架带充电状态的运输机，先不用自由飞行寻路。
- 常见坑：大量自主单位、碰撞和动态航线容易带来性能问题，先验证订单分配规则。
- 可观察的试玩问题：在远近需求同时出现时，玩家是否能通过改库存或线路减少缺货等待？

---

## 生产模块蓝图复用 · `automation-blueprint-reuse`

> 把验证过的生产单元保存下来，快速复制并适配新场地。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/automation-blueprint-reuse/
- 标签：creativity, planning, optimization

**规则**

玩家先搭出能运行的模块，再记录布局与配置并重复放置。材料、可用空间和外部连接仍需满足；复制后用产出表现检验接口是否接好。

**核心循环**

1. 试做一个模块
2. 保存布局
3. 选择位置并复制
4. 接好外部接口

**设计取舍**

- 通用模块适应面广，但可能不如定制布局紧凑。
- 先复制一份测试接口，还是一次铺满以节省操作？原模块有错会跟着复制多少次？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 模板尺寸 | 小模板鼓励接口标准化，大模板降低重复劳动。 |
| 复制成本 | 保留材料成本让蓝图省操作而不跳过资源经营。 |

**代表案例**

- **异星工厂**（Factorio）：框选设施可制作蓝图，放置后生成建造虚影，玩家或建筑机器人再完成施工。
  - 观察要点：观察重复工厂布局；此系统图不展示蓝图编辑操作。
  - 来源：[Official wiki](https://wiki.factorio.com/Blueprint)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/427520/)（原图：`https://images.loopyhop.com/gameplayatlas/4ab60d49c231cc8013a9ffa0.jpg`）
- **幸福工厂**（Satisfactory）：蓝图设计器在限定体积内保存模块，再从建造菜单放置这些模块。
  - 观察要点：观察三维模块化厂区；此图不说明蓝图设计器的容量等级。
  - 来源：[Official wiki](https://satisfactory.wiki.gg/wiki/Blueprint)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/526870/)（原图：`https://images.loopyhop.com/gameplayatlas/1db8e2c9a0e5c892be3371b8.jpg`）

**对比**

Factorio从现有世界框选并安排后续建造；Satisfactory先在指定设计空间制作模板。

**组合建议**

让玩家把通过压力测试的防灾设施存为模块，下一个关卡改变地形，要求重新安排接口。

**相关机制**：无人运输网络（`automation-aerial-logistics`，自动化）；传送带路径规划（`automation-belt-routing`，自动化）；副产物消纳与回流（`automation-byproduct-loop`，自动化）；传感器条件控制（`automation-conditional-control`，自动化）

**上手演练**

- 情境：你已经搭好一套能稳定做铁板的小产线，现在需要三倍产量。
- 行动：你保存这一模块，在空地复制两份，再逐个接通输入和电力。
- 结果：布局不用重搭，但接口没接好的副本仍不能生产。
- 下一步：确认新模块稳定后更新蓝图，避免继续复制旧问题。

**小原型**

- 范围：small；交互：solo
- 第一步：做小网格上的框选、保存与放置，并检查材料和占位；先只支持几种建筑。
- 常见坑：旋转、镜像、跨层与版本兼容会增加保存格式复杂度，先把原样复制做可靠。
- 可观察的试玩问题：玩家复制后是否会检查接口，且发现原模块错误后能修正而非继续放大故障？

---

## 副产物消纳与回流 · `automation-byproduct-loop`

> 给不想要的产出找到去处，避免它把主产品生产一起堵停。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/automation-byproduct-loop/
- 标签：optimization, planning, risk

**规则**

一条工序同时产生多种输出，玩家必须为每一种设计使用、储存或排出路径。副产物积满会限制生产，转化与回流则把废物变成下一环输入。

**核心循环**

1. 列出全部输出
2. 安排主副产物流向
3. 监测积压
4. 新增消耗或回流

**设计取舍**

- 直接处理简单可靠，回收利用更省资源却增加耦合。
- 临时大仓延后问题，但不能解决长期供需不平衡。

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 副产比例 | 比例越高，处理链越接近核心生产目标。 |
| 可处置方式 | 允许随时丢弃降低停线风险；必须利用则强化闭环规划。 |

**代表案例**

- **异星工厂**（Factorio）：高级石油加工同时产出多类油品，玩家用裂解把过剩油品转成下游需要的类型。
  - 观察要点：观察化工生产区；系统参考图不展示某个储罐是否已满。
  - 来源：[Official wiki](https://wiki.factorio.com/Oil_processing)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/427520/)（原图：`https://images.loopyhop.com/gameplayatlas/9eb531db2659bcebb48bdc1b.jpg`）
- **幸福工厂**（Satisfactory）：炼油厂的部分配方同时输出固体和液体，任一输出没有出口都可能阻碍持续加工。
  - 观察要点：观察多设备加工场景；配方与副产物比例需要看文字来源。
  - 来源：[Official wiki](https://satisfactory.wiki.gg/wiki/Refinery)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/526870/)（原图：`https://images.loopyhop.com/gameplayatlas/3914da7942b8b87c6b1bc2c2.jpg`）

**对比**

Factorio的裂解围绕多种油品调平；Satisfactory常要求同时处理固液两种物流接口。

**组合建议**

在糖厂经营中把残渣卖给牧场或回流发电；两个出口的价格和用量波动，迫使玩家保留弹性。

**相关机制**：电力供需平衡（`automation-power-budget`，自动化）；无人运输网络（`automation-aerial-logistics`，自动化）；传送带路径规划（`automation-belt-routing`，自动化）；生产模块蓝图复用（`automation-blueprint-reuse`，自动化）

**上手演练**

- 情境：工厂每做一份主产品都产生废液，废液罐已经快满。
- 行动：你先接上处理出口，再尝试把部分废液送给能使用它的工序。
- 结果：主产线恢复运转；回收端若需求不足，积压仍会回来。
- 下一步：持续比较副产物生成与消耗速度，调整回流或保底出口。

**小原型**

- 范围：medium；交互：solo
- 第一步：做一种主产品、一种副产物和有限容量，提供“处理掉”与“再利用”两条路径。
- 常见坑：复杂回流容易产生互相等待的死锁；先保证每种产出都有可解释的最终去处。
- 可观察的试玩问题：让回收端暂时停机，玩家能否找出积压源并恢复主线，而非只继续加仓库？

---
