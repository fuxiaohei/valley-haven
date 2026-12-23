# 物品与背包（inventory）

> 容量、堆叠、耐久、配装与物品管理。

共 10 条机制。数据来自 [Gameplay Atlas](https://gameplayatlas.loopyhop.com/)，中文内容取自原站 `catalog.json`。

---

## 异形背包拼装 · `inventory-shape-packing`

> 让物品的轮廓决定能带走什么。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/inventory-shape-packing/
- 标签：spatial, planning, optimization

**规则**

玩家旋转、移动不同尺寸的物品，将它们塞入有限格子；物品不能重叠或越界。空隙是否能容纳下一件战利品，会直接改变保留和丢弃的选择。

**核心循环**

1. 查看新物品形状
2. 旋转并重排背包
3. 取舍无法容纳的物品
4. 确认携带方案

**设计取舍**

- 先放大件还是先保留关键物品？几何最优不一定是战术最优。
- 为未来留空位，还是立刻把收益装满？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 背包形状 | 凹凸边界增加局部难题；规则矩形更容易比较方案。 |
| 物品旋转 | 允许旋转降低卡死概率，禁止旋转会强化提前规划。 |

**代表案例**

- **背包英雄**（Backpack Hero）：战利品占据不同格子，背包扩张和摆放影响下一场战斗可用的物品。
  - 观察要点：观察背包格子中的物品轮廓与悬浮说明；静态图不能证明一整轮增益触发。
  - 来源：[Official Steam store](https://store.steampowered.com/app/1970580/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1970580/)（原图：`https://images.loopyhop.com/gameplayatlas/a324f313f9e49930a9b5d3f7.jpg`）
- **安全屋：整理谜题**（Save Room - Organization Puzzle）：每关要求把给定物品全部装下，同时满足装弹和生命条件；使用物品的顺序也会腾出空间。
  - 观察要点：观察枪械、弹药与有限格子之间的尺寸关系，尤其是长条物品留下的空隙。
  - 来源：[Official Steam store](https://store.steampowered.com/app/1955330/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1955330/)（原图：`https://images.loopyhop.com/gameplayatlas/78be55ba806cd29a599c0352.jpg`）

**对比**

《背包英雄》让装包服务于持续构筑；《安全屋》把固定物品集合做成有终点的逻辑题。

**组合建议**

组合提案：考古探险中完整文物占异形大格，拆解能省空间却损失研究价值。

**相关机制**：物品邻接增益（`inventory-adjacency`，物品与背包）；删除卡牌与抽取密度（`inventory-deck-thinning`，物品与背包）；有限槽位的能力配装（`inventory-equipment-budget`，物品与背包）；格数与堆叠上限（`inventory-stack-limits`，物品与背包）

**上手演练**

- 情境：背包剩一个 L 形空隙，新捡到的长剑占三格。
- 行动：你旋转长剑，再把两瓶药移到角落试着腾出直线空间。
- 结果：长剑终于放下，但原本留给下一件战利品的空位消失了。
- 下一步：遇到新物品时，再比较价值、形状与必须携带的用品。

**小原型**

- 范围：small；交互：solo
- 第一步：用一个小格子背包和五种固定形状物品，实现拖动、旋转与冲突提示。
- 常见坑：先别加装备属性；最基本的拾取、旋转和放回必须顺手。
- 可观察的试玩问题：观察玩家是否为了保留重要物品主动重排，而非每次直接丢掉最大件。

---

## 物品邻接增益 · `inventory-adjacency`

> 同一件道具，换个邻居就能改变价值。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/inventory-adjacency/
- 标签：spatial, optimization, planning

**规则**

物品除了占格，还根据邻接、方向或周边类别触发加成。玩家在有限空间内搭出有效连接，战斗结果再反馈布局强弱；这里只讨论物品之间的空间关系。

**核心循环**

1. 读出物品作用范围
2. 摆放目标邻居
3. 检验加成连接
4. 根据结果调整布局

**设计取舍**

- 把核心道具围满，还是让多个次级引擎分散运作？
- 更强单件若破坏已有连接，是否还值得换入？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 作用方向 | 仅某一侧生效会增加朝向解题；全邻接更自由。 |
| 加成叠加 | 可叠加会形成集中投资；上限则鼓励分散布局。 |

**代表案例**

- **背包英雄**（Backpack Hero）：道具位置会改变效果，盾牌等物品的邻接关系能形成构筑核心。
  - 观察要点：观察背包格子中的物品轮廓与悬浮说明；静态图不能证明一整轮增益触发。
  - 来源：[Official Steam store](https://store.steampowered.com/app/1970580/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1970580/)（原图：`https://images.loopyhop.com/gameplayatlas/a324f313f9e49930a9b5d3f7.jpg`）
- **背包乱斗**（Backpack Battles）：购入物品后安排背包，通过物品间协同增强自动战斗的组合。
  - 观察要点：观察购物区域与背包布局并列的界面；具体邻接收益仍需阅读物品规则。
  - 来源：[Official Steam store](https://store.steampowered.com/app/2427700/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/2427700/)（原图：`https://images.loopyhop.com/gameplayatlas/10835b1cf4b6192ac99951fc.jpg`）

**对比**

前者在地牢冒险中逐步改包；后者把商店购买与每轮摆放反复绑定。

**组合建议**

组合提案：药剂背包里冷却石保护相邻药瓶，火药却会破坏同一区域的稳定性。

**相关机制**：异形背包拼装（`inventory-shape-packing`，物品与背包）；删除卡牌与抽取密度（`inventory-deck-thinning`，物品与背包）；有限槽位的能力配装（`inventory-equipment-budget`，物品与背包）；格数与堆叠上限（`inventory-stack-limits`，物品与背包）

**上手演练**

- 情境：背包里的宝石能增强相邻武器，但武器旁边放着药水。
- 行动：你移动药水，把宝石贴到武器边上。
- 结果：武器预览伤害上升，同时背包另一处出现难利用的空隙。
- 下一步：拿到新物品后，重新比较单件强度与已有连接。

**小原型**

- 范围：small；交互：solo
- 第一步：做六种物品和两种邻接规则，用连线即时显示哪些效果正在生效。
- 常见坑：先限制效果触发顺序；相邻、斜角、方向和连锁同时加入容易解释不清。
- 可观察的试玩问题：让玩家在放置前预测加成，检查实际结果是否符合其理解。

---

## 负重与搬运预算 · `inventory-weight-budget`

> 容量不是能否装下，而是还能否带着它行动。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/inventory-weight-budget/
- 标签：planning, risk, economy

**规则**

每件物品贡献重量，累计超额后行动受到限制。玩家比较用途与重量，丢弃、存放或分批搬运战利品；重量条将看不见的后勤成本变成即时反馈。

**核心循环**

1. 估算返程所需补给
2. 拾取并查看负重
3. 比较保留价值
4. 卸货后继续探索

**设计取舍**

- 低价值重物值得多走一趟，还是应留给后续专门运输？
- 把容量用于收益还是安全补给？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 超重惩罚曲线 | 突然无法行动制造强制取舍；渐进减速让风险更可估量。 |
| 卸货距离 | 距离越远，路线与中转点越有价值。 |

**代表案例**

- **上古卷轴5：天际 特别版**（The Elder Scrolls V: Skyrim Special Edition）：超过负重上限会限制跑动和快速旅行，物品价值与重量形成清晰的取舍。
  - 观察要点：系统参考图：观察携带装备的角色与野外环境；本图没有负重条或超重状态提示。
  - 来源：[Game wiki](https://en.uesp.net/wiki/Skyrim:Carry_Weight)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/489830/)（原图：`https://images.loopyhop.com/gameplayatlas/7a620adaefbded13373e38e4.jpg`）
- **英灵神殿**（Valheim）：背包同时受格数与重量约束；超重会消耗移动所需耐力，迫使玩家减载。
  - 观察要点：系统参考图：装备中的角色与探索环境。画面不显示负重、修理窗口或墓碑回收过程。
  - 来源：[Game wiki](https://valheim.fandom.com/wiki/Inventory)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/892970/)（原图：`https://images.loopyhop.com/gameplayatlas/35d08bd3d6d6e126d6530ec7.jpg`）

**对比**

《天际》主要限制移动方式；《英灵神殿》又把负重接入耐力预算，并保留格数限制。

**组合建议**

组合提案：救援游戏允许拖拽伤员，但伤员重量会挤占撤离途中可带的补给。

**相关机制**：死亡后的资源回收（`inventory-death-retrieval`，物品与背包）；工具耐久与维护（`inventory-durability`，物品与背包）；可耗尽的照明储备（`inventory-light-reserve`，物品与背包）；格数与堆叠上限（`inventory-stack-limits`，物品与背包）

**上手演练**

- 情境：负重上限是 20，你已带 18，新矿石重 5。
- 行动：你放下重 4 的普通石头，带上矿石。
- 结果：总重回到限制内，可以正常返程，但放弃了一部分材料。
- 下一步：回基地卸货，再决定是否专门回来搬剩余物资。

**小原型**

- 范围：small；交互：solo
- 第一步：做十种有重量与用途的物品、一条负重条和超重减速。
- 常见坑：物品价值如果总和重量成正比，取舍会退化成固定排序。
- 可观察的试玩问题：改变下一次任务需求，观察玩家是否保留不同物品而非总按售价排序。

---

## 格数与堆叠上限 · `inventory-stack-limits`

> 同类可以合并，物品种类却仍然占用空间。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/inventory-stack-limits/
- 标签：planning, optimization, economy

**规则**

物品占用有限栏位，同类物品在上限内堆叠；不同类型或品质往往需要分开。玩家决定保留多种少量样品还是少种大量原料，并通过箱子腾出携带栏位。

**核心循环**

1. 合并兼容物品
2. 查看剩余栏位
3. 保留样品或大宗材料
4. 入库释放空间

**设计取舍**

- 最后一格要留给未知掉落，还是带备用工具？
- 保留多种各一份的材料，还是只带少数几种并把它们堆满？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 堆叠上限 | 高上限利于批量生产；低上限让采集路线更短。 |
| 品质能否合并 | 不同品质分栏增加整理压力，也让高品质更醒目。 |

**代表案例**

- **星露谷物语**（Stardew Valley）：背包通过购买升级增加栏位；同类且同品质的可堆叠物品合并，工具占独立格。
  - 观察要点：系统参考图：农场里的作物、工具用途与存储需求形成背包压力；本图未打开背包，不展示堆叠操作。
  - 来源：[Game wiki](https://stardewvalleywiki.com/Inventory)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/413150/)（原图：`https://images.loopyhop.com/gameplayatlas/4c4b746d325141a0612a040c.jpg`）
- **泰拉瑞亚**（Terraria）：常规背包之外设有钱币、弹药等专门栏位，快速堆叠辅助把资源放入箱子。
  - 观察要点：系统参考图：屏幕顶部快捷栏把常用物品随场景显示；完整背包与堆叠操作未展开。
  - 来源：[Game wiki](https://terraria.wiki.gg/wiki/Inventory)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/105600/)（原图：`https://images.loopyhop.com/gameplayatlas/2d87f640da5802848f7b4d2f.jpg`）

**对比**

前者以背包升级控制早期采集规模；后者用专用栏位与整理操作减轻种类繁多的负担。

**组合建议**

组合提案：自然调查中每种标本只需保留一份，其余可合并为研究材料，让种类与数量有不同用途。

**相关机制**：物品邻接增益（`inventory-adjacency`，物品与背包）；死亡后的资源回收（`inventory-death-retrieval`，物品与背包）；删除卡牌与抽取密度（`inventory-deck-thinning`，物品与背包）；有限槽位的能力配装（`inventory-equipment-budget`，物品与背包）

**上手演练**

- 情境：背包只剩一格，已有一堆未满的木头，地上还有新花种。
- 行动：你先把木头合并进旧堆，再决定空格给种子还是备用工具。
- 结果：数量增加没有多占格，但新增物品种类仍会用掉最后一格。
- 下一步：下一次拾取前，考虑是否回箱子整理不同种类的物品。

**小原型**

- 范围：small；交互：solo
- 第一步：做六格背包、三种材料和一个堆叠上限，允许拆分与合并。
- 常见坑：品质、绑定状态等都能拆出额外种类；初版保持类型差异清楚。
- 可观察的试玩问题：观察玩家能否预测一次拾取会占几格，并据此规划回程。

---

## 工具耐久与维护 · `inventory-durability`

> 工具会耗尽，出发前必须估算它能撑多久。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/inventory-durability/
- 标签：planning, risk, time

**规则**

使用工具或承受伤害会降低耐久，归零后无法继续正常使用。玩家准备备用件、寻找修理条件或制造替代品；耐久条让一次远行逐渐接近维护节点。

**核心循环**

1. 检查剩余耐久
2. 执行采集或战斗
3. 判断还能否继续
4. 修理或替换工具

**设计取舍**

- 备用工具占空间，但能避免提前返程，带不带？
- 现在回去修理最稳，继续挖下一处矿能否撑到收工？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 修理消耗 | 免费修理偏向路线管理；材料收费同时产生资源回流。 |
| 损坏结果 | 保留坏工具鼓励回收；直接消失则提高准备压力。 |

**代表案例**

- **英灵神殿**（Valheim）：装备耐久耗尽后可在合适的工作台或锻造设施修理，修理本身不消耗材料。
  - 观察要点：系统参考图：装备中的角色与探索环境。画面不显示负重、修理窗口或墓碑回收过程。
  - 来源：[Game wiki](https://valheim.fandom.com/wiki/Repair_shack)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/892970/)（原图：`https://images.loopyhop.com/gameplayatlas/35d08bd3d6d6e126d6530ec7.jpg`）
- **饥荒**（Don't Starve）：多数普通工具有有限使用次数，耗尽后消失；因此需要储备材料或替换工具。
  - 观察要点：观察角色携带的斧头和采集环境；系统参考图未显示耐久数值或工具耗尽。
  - 来源：[Game wiki](https://dontstarve.wiki.gg/wiki/Durability)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/219740/)（原图：`https://images.loopyhop.com/gameplayatlas/b0be87c7477156497856298d.jpg`）

**对比**

《英灵神殿》把维护变成返站节奏；《饥荒》的普通工具损耗更直接进入制造和材料预算。

**组合建议**

组合提案：矿镐耐久影响敲击稳定性，但允许玩家在矿洞搭建临时修理台延长远行。

**相关机制**：可耗尽的照明储备（`inventory-light-reserve`，物品与背包）；氧气采集预算（`gathering-oxygen-gathering`，采集）；死亡后的资源回收（`inventory-death-retrieval`，物品与背包）；负重与搬运预算（`inventory-weight-budget`，物品与背包）

**上手演练**

- 情境：镐子还能挖三次，目标矿脉需要五次，备用镐会占背包空间。
- 行动：你先回工作台修理，腾出原本准备带备用镐的位置。
- 结果：出发晚了一点，但这趟能够完成开采并多带一格材料。
- 下一步：返程后查看剩余耐久，决定下次修理还是带备件。

**小原型**

- 范围：small；交互：solo
- 第一步：做一把工具、固定使用损耗、一处修理点和明确的剩余使用提示。
- 常见坑：不要只增加频繁点击修理；维护需要影响出发准备或路线才有取舍。
- 可观察的试玩问题：提供短途与长途任务，观察玩家是否改变修理和备件安排。

---

## 可耗尽的照明储备 · `inventory-light-reserve`

> 光既提供安全，也占用有限补给。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/inventory-light-reserve/
- 标签：risk, time, planning

**规则**

玩家消耗火把或燃料维持照明，越深入越接近耗尽。黑暗带来危险或规则变化，因此补光、冒险前进和返程之间形成选择；亮度或燃烧条持续显示余量。

**核心循环**

1. 准备照明用品
2. 前进并消耗光源
3. 评估黑暗风险
4. 补光或安全撤回

**设计取舍**

- 把最后一支火把用于深入，还是留给返程？
- 照明不足时，去熟悉的短路线，还是冒险探索可能有补给的岔路？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 消耗触发 | 随真实时间消耗造成操作压力；按步数消耗更偏计划。 |
| 黑暗收益 | 有额外收益会鼓励冒险；只有惩罚则强调准备。 |

**代表案例**

- **暗黑地牢**（Darkest Dungeon）：探索会降低光照值，消耗火把可提高光照；较暗环境会同时改变危险与奖励。
  - 观察要点：观察顶部的光照刻度和底部物品栏中的火把；补给数量与当前照明分开显示。
  - 来源：[Game wiki](https://darkestdungeon.wiki.gg/wiki/Light_Meter)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/262060/)（原图：`https://images.loopyhop.com/gameplayatlas/1bb66dda01a0c2b13c4481bd.jpg`）
- **饥荒**（Don't Starve）：装备火把时持续消耗耐久并照明；彻底黑暗中的攻击使备用光源具有生存价值。
  - 观察要点：观察角色手持火把形成的局部亮区与周围黑暗；截图显示照明效果，没有展示燃烧时长。
  - 来源：[Game wiki](https://dontstarve.wiki.gg/wiki/Torch)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/219740/)（原图：`https://images.loopyhop.com/gameplayatlas/014112fad1d006184782240c.jpg`）

**对比**

前者用光照调节风险收益档位；后者把光源作为夜间生存的即时底线。

**组合建议**

组合提案：洞穴摄影需要暂时熄灯拍摄发光生物，玩家必须预留重新点亮的燃料。

**相关机制**：工具耐久与维护（`inventory-durability`，物品与背包）；死亡后的资源回收（`inventory-death-retrieval`，物品与背包）；负重与搬运预算（`inventory-weight-budget`，物品与背包）；昏迷倒计时与看守（`stealth-knockout-window`，潜行）

**上手演练**

- 情境：火把还能亮一分钟，前面的岔路通向奖励，出口在身后。
- 行动：你估算来回路程，决定只探索最近的房间。
- 结果：得到一份奖励后照明已经明显变弱，继续前进会增加摸黑风险。
- 下一步：回到补给处补光，或接受黑暗的代价再走一段。

**小原型**

- 范围：small；交互：solo
- 第一步：做一条有岔路的走廊、会消耗的光源和一种清楚的黑暗惩罚。
- 常见坑：纯粹看不清可能只令人烦躁；黑暗改变什么规则必须让玩家知道。
- 可观察的试玩问题：观察玩家是否在燃料耗尽前主动决定返程，而非被动等到一片漆黑。

---

## 未知道具鉴定 · `inventory-identification`

> 先承担试用风险，还是花资源换取确定性？

- 原站：https://gameplayatlas.loopyhop.com/mechanic/inventory-identification/
- 标签：information, risk, discovery

**规则**

拾取的道具先隐藏名称或效果，玩家通过鉴定、观察或使用来确认。尝试可能消耗道具或触发负面效果，而已获得的知识让以后同类物品更容易判断。

**核心循环**

1. 拾取未知物品
2. 选择安全鉴定或试用
3. 观察结果并记录
4. 据此决定保留用途

**设计取舍**

- 紧急时喝未知药水可能获救，也可能雪上加霜。
- 有限鉴定资源优先给高价值装备，还是先排除危险消耗品？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 知识保留范围 | 单局保留促使每轮重新学习；跨局保留形成长期图鉴。 |
| 试错代价 | 低代价鼓励实验；高代价使线索和鉴定工具更重要。 |

**代表案例**

- **破碎的像素地牢**（Shattered Pixel Dungeon）：药水与卷轴的外观对应关系在各局变化；使用和鉴定工具帮助揭示真实身份。
  - 观察要点：系统参考图：背包窗口展示物品分类与有限栏位；没有展示完整鉴定过程。
  - 来源：[Game wiki](https://pixeldungeon.fandom.com/wiki/Shattered_Pixel_Dungeon/Journal)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1769170/)（原图：`https://images.loopyhop.com/gameplayatlas/6d416aa162e2fd88e6835689.jpg`）
- **Caves of Qud**（Caves of Qud）：未知神器可以通过检查来尝试理解，混乱等角色状态会影响检查；理解后可识别同类物品。
  - 观察要点：系统参考图：观察场景、文本记录与快捷操作同时呈现的方式；画面未展示神器鉴定。
  - 来源：[Developer patch notes](https://store.steampowered.com/news/posts/?appids=333640&enddate=1598676844&feed=steam_community_announcements)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/333640/)（原图：`https://images.loopyhop.com/gameplayatlas/a4375f44759b0e95d4debe2b.jpg`）

**对比**

前者主要重新洗牌物品外观与效果的对应；后者强调角色面对陌生技术时的理解能力。

**组合建议**

组合提案：炼金经营中可付费鉴定原料，也可小剂量试药，结果写入本轮药性记录。

**相关机制**：竞拍与止损报价（`commerce-auction-bidding`，商业与贸易）；价格试探（`commerce-price-discovery`，商业与贸易）；食谱知识解锁（`cooking-recipe-learning`，烹饪）；死亡后的资源回收（`inventory-death-retrieval`，物品与背包）

**上手演练**

- 情境：你血量很低，包里有一瓶未知药水和仅剩一次鉴定机会。
- 行动：你把鉴定用在药水上，确认它的效果后再饮用。
- 结果：这次避免了盲喝风险，但下件未知装备就没有免费答案了。
- 下一步：记住这种药水的外观，之后同类物品可以直接判断。

**小原型**

- 范围：small；交互：solo
- 第一步：做四种随机外观药水、一项鉴定资源，以及本局共享的已知效果记录。
- 常见坑：先限制负面效果强度；没有线索的即死结果很难产生可学习的判断。
- 可观察的试玩问题：观察玩家在安全与危急状态下是否采用不同鉴定顺序。

---

## 删除卡牌与抽取密度 · `inventory-deck-thinning`

> 删掉弱卡，让想要的组合更常出现。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/inventory-deck-thinning/
- 标签：optimization, planning, randomness

**规则**

玩家管理可反复抽取的牌库，删除卡牌通常需要支付资源或访问特定节点。减少无用牌会提高关键牌出现频率，但也可能损失应对不同局面的能力。

**核心循环**

1. 识别低效卡牌
2. 获取删除机会
3. 权衡费用与覆盖面
4. 观察后续抽牌稳定性

**设计取舍**

- 删掉最弱单卡，还是删掉与当前策略冲突的牌？
- 极薄牌库更稳定，但面对干扰时是否过于脆弱？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 删除成本递增 | 递增费用限制快速压缩，迫使玩家排序。 |
| 初始牌库冗余 | 弱牌越多，前期删除越有价值；冗余少则更难取舍。 |

**代表案例**

- **杀戮尖塔**（Slay the Spire）：商人可收费永久移除卡牌，部分事件也提供移除机会；删除基础牌能改变抽牌结构。
  - 观察要点：画面正在进行敌方回合，可见角色、敌人和状态图标，底部没有可操作手牌；删牌操作没有在本图出现。
  - 来源：[Game wiki](https://slaythespire.wiki.gg/wiki/The_Merchant)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/646570/)（原图：`https://images.loopyhop.com/gameplayatlas/82c30d3444cd2a30d9c25200.jpg`）
- **怪物火车**（Monster Train）：玩家可在商店付费清除卡牌，也能利用特定地图节点移除，使卡组更集中。
  - 观察要点：系统参考图：底部可见本回合手牌与左侧牌堆计数，适合理解抽取密度；本图没有商店删牌。
  - 来源：[Community walkthrough](https://www.neoseeker.com/monster-train/walkthrough/Map_and_Facilities)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1102190/)（原图：`https://images.loopyhop.com/gameplayatlas/09df738a9ea850e3924dab42.jpg`）

**对比**

两者都把删牌当成成长；地图机会、费用与战斗牌型不同，使同样的压缩策略产生不同机会成本。

**组合建议**

组合提案：调查游戏中的线索牌库允许归档无关线索，以提高下一轮抽到关键证据的概率。

**相关机制**：战斗牌库循环（`combat-combat-deck-cycle`，战斗）；物品邻接增益（`inventory-adjacency`，物品与背包）；有限槽位的能力配装（`inventory-equipment-budget`，物品与背包）；异形背包拼装（`inventory-shape-packing`，物品与背包）

**上手演练**

- 情境：十张牌里只有两张能配合核心招式，商店允许付费删一张。
- 行动：你删掉一张常常用不上的牌，放弃本次购买新牌的机会。
- 结果：牌库变小，关键牌更容易出现，但少了一种备用应对。
- 下一步：打几轮观察稳定性，再判断下次该删冗余还是补短板。

**小原型**

- 范围：small；交互：solo
- 第一步：做十张固定牌、可查看的抽牌记录，以及一次付费删除机会。
- 常见坑：需要让删牌前后可比较；只写概率说明而看不到实际抽牌变化很难理解。
- 可观察的试玩问题：让玩家解释为何删掉一张可用的牌，并检查关键组合是否更稳定出现。

---

## 有限槽位的能力配装 · `inventory-equipment-budget`

> 拥有所有能力，也不等于能同时装备。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/inventory-equipment-budget/
- 标签：planning, optimization, progression

**规则**

每个能力占用一定容量，玩家在固定预算下搭配少数强能力或多个小能力。更换通常发生在安全节点，出发后用实际表现检验组合，再回到节点调整。

**核心循环**

1. 查看可用容量
2. 选定核心能力
3. 补齐协同与短板
4. 实战后回站重配

**设计取舍**

- 纯输出最大化，还是牺牲一部分效率换生存或便利？
- 带一个高容量的强能力，还是带几种小能力应对更多情况？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 容量成长 | 逐步加容量给予组合成长；固定容量强调持续取舍。 |
| 重配位置 | 随时更换鼓励逐题应对；仅安全点更换要求预判。 |

**代表案例**

- **空洞骑士**（Hollow Knight）：护符消耗不同数量的护符槽，通常在长椅处装备，有限槽位限制同时生效的效果。
  - 观察要点：系统参考图：观察左上角生命、灵魂与吉欧的同时呈现；本图没有护符菜单或暗影回收过程。
  - 来源：[Game wiki](https://hollowknight.wiki/w/Charms)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/367520/)（原图：`https://images.loopyhop.com/gameplayatlas/3ce10bc837c1941490633d0d.jpg`）
- **晶体管**（Transistor）：函数可作为主动、升级或被动能力安装，同时受可用内存与各类槽位限制。
  - 观察要点：系统参考图：观察函数能力在战场上的范围与反馈；本图未打开内存与配装菜单。
  - 来源：[Community mechanics guide](https://steamcommunity.com/sharedfiles/filedetails/?id=2278545223)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/237930/)（原图：`https://images.loopyhop.com/gameplayatlas/954777b9c3f887a3b4e8aac8.jpg`）

**对比**

护符主要选择被动组合；函数还让同一能力在主动、增幅与被动角色间转换。

**组合建议**

组合提案：探险机器人同一块芯片既能装备成扫描器，也能给机械臂增幅，但会占用不同容量。

**相关机制**：物品邻接增益（`inventory-adjacency`，物品与背包）；删除卡牌与抽取密度（`inventory-deck-thinning`，物品与背包）；异形背包拼装（`inventory-shape-packing`，物品与背包）；格数与堆叠上限（`inventory-stack-limits`，物品与背包）

**上手演练**

- 情境：你有五格能力容量，强攻占三格，护盾与侦察各占两格。
- 行动：准备进陌生地图时，你选择护盾加侦察，暂时放弃强攻。
- 结果：伤害下降，但探索时更容易发现危险并承受失误。
- 下一步：回到休息点，根据实际遇到的威胁重新配置。

**小原型**

- 范围：small；交互：solo
- 第一步：做五种有明确用途的能力和一个容量上限，用两种不同任务验证搭配。
- 常见坑：先避免几十个百分比加成；用途有区别才能让容量取舍容易理解。
- 可观察的试玩问题：切换任务后，观察玩家是否主动换装，并能说明牺牲了什么。

---

## 死亡后的资源回收 · `inventory-death-retrieval`

> 一次失败会生成一个必须重新规划的取回任务。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/inventory-death-retrieval/
- 标签：risk, planning, economy

**规则**

死亡把部分资源留在危险地点，玩家复活后可以重新准备再去取回。取回收益必须与路途危险比较；地图标记、遗物或敌对残影明确提示损失仍有恢复可能。

**核心循环**

1. 死亡并留下资源
2. 准备回收路线
3. 穿越危险取回
4. 撤离或继续原任务

**设计取舍**

- 裸身速跑取回，还是先花时间制造备用装备？
- 损失很小时是否放弃回收，避免把小失误变成连锁失败？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 重复死亡规则 | 旧资源保留减轻焦虑；覆盖旧资源强化单次回收压力。 |
| 回收地点安全性 | 资源略偏离死点可避免必死循环；原地回收更残酷。 |

**代表案例**

- **英灵神殿**（Valheim）：默认死亡会把携带物留在墓碑中，玩家返回后可取回，旧墓碑不会因下一次死亡简单被替换。
  - 观察要点：系统参考图：夜间野外环境说明回收路线的场景背景；没有展示墓碑或物品回收。
  - 来源：[Game wiki](https://valheim.fandom.com/wiki/Death)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/892970/)（原图：`https://images.loopyhop.com/gameplayatlas/699fbbd09083bf5ba473e62b.jpg`）
- **空洞骑士**（Hollow Knight）：死亡留下持有吉欧的暗影，击败它可取回货币并恢复灵魂容量；再次死亡会覆盖旧暗影。
  - 观察要点：系统参考图：观察左上角生命、灵魂与吉欧的同时呈现；本图没有护符菜单或暗影回收过程。
  - 来源：[Game wiki](https://hollowknight.wiki/w/Shade)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/367520/)（原图：`https://images.loopyhop.com/gameplayatlas/3ce10bc837c1941490633d0d.jpg`）

**对比**

前者主要回收装备物资且可保留多个遗物点；后者以单个暗影制造更明确的二次失败代价。

**组合建议**

组合提案：远航失事后货箱随潮汐漂流，玩家能买保险保住价值，或自己规划一次寻回航线。

**相关机制**：负重与搬运预算（`inventory-weight-budget`，物品与背包）；地区价差运输（`commerce-regional-arbitrage`，商业与贸易）；工具耐久与维护（`inventory-durability`，物品与背包）；可耗尽的照明储备（`inventory-light-reserve`，物品与背包）

**上手演练**

- 情境：你在洞穴深处失败，一袋材料留在怪物旁边，复活点在入口。
- 行动：你先拿一把备用武器，再沿较安全的支路返回。
- 结果：取回材料后损失得到补偿，但准备和绕路消耗了时间。
- 下一步：根据剩余状态选择撤离，或继续完成上次没做完的目标。

**小原型**

- 范围：small；交互：solo
- 第一步：做一个可重复进入的小关卡、死亡掉落包与明确回收标记。
- 常见坑：别让连续失败无限堆叠惩罚；先定义再次死亡时旧掉落如何处理。
- 可观察的试玩问题：用高价值与低价值掉落各测试一次，观察玩家是否会合理选择放弃回收。

---
