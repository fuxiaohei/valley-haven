# 解谜（puzzles）

> 空间推箱、透视与机关谜题。

共 10 条机制。数据来自 [Gameplay Atlas](https://gameplayatlas.loopyhop.com/)，中文内容取自原站 `catalog.json`。

---

## 推箱与不可逆走位 · `puzzles-box-pushing`

> 移动物体之前，先想好自己还能站在哪里。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/puzzles-box-pushing/
- 标签：spatial, planning, information

**规则**

玩家从相邻格推动箱子，通过位置变化打开路径或满足目标。推动后可能无法走到反方向，也可能把物体卡入死角，因此解题关注站位与操作顺序；撤销帮助验证方案。

**核心循环**

1. 辨认目标与死角
2. 规划可站立位置
3. 按顺序推动箱子
4. 检查目标或撤销

**设计取舍**

- 先解决远处目标，还是先腾出操作通道？
- 当前动作是否保留反向推动的站位？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 撤销范围 | 无限撤销鼓励推理实验；有限撤销增加执行压力。 |
| 箱子特殊性质 | 少量例外可扩展解法；太多例外削弱可读性。 |

**代表案例**

- **帕特里克的箱子**（Patrick’s Parabox）：箱子可以包含空间，推动箱子进入或离开其他箱子，把传统推箱扩展为递归结构。
  - 观察要点：观察箱子内外的空间、角色和目标位置；推动会改变站位条件，截图只显示一个状态。
  - 来源：[Official Steam store](https://store.steampowered.com/app/1260520/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1260520/)（原图：`https://images.loopyhop.com/gameplayatlas/e2c8cfe88657571fbae72f5e.jpg`）
- **Baba Is You**（Baba Is You）：可推动物体包括文字块，移动它们不仅改变通路，也能改变当前生效的规则。
  - 观察要点：观察文字规则、钥匙与门的空间安排；移动文字与移动物体共享同一棋盘。
  - 来源：[Official Steam store](https://store.steampowered.com/app/736260/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/736260/)（原图：`https://images.loopyhop.com/gameplayatlas/5f6b44524c7a9da99fdf99df.jpg`）

**对比**

前者改变容器与空间关系；后者让可推物体参与规则表达。

**组合建议**

组合提案：仓储谜题中货箱需要冷藏，推箱时必须保持冷气通道连通。

**相关机制**：房间资格判定（`building-room-requirements`，建造）；光束路径与接收器（`puzzles-beam-routing`，解谜）；重力方向切换（`puzzles-gravity`，解谜）；成对传送门连接（`puzzles-linked-portals`，解谜）

**上手演练**

- 情境：箱子前面是目标格，旁边有一条狭窄通道。
- 行动：你先绕到箱子另一侧，把通道留出来，再推向目标。
- 结果：目标被满足，而且你仍能绕到下一个箱子的后方。
- 下一步：检查剩余箱子所需站位，再执行下一步；卡死就撤销。

**小原型**

- 范围：small；交互：solo
- 第一步：做一张小格子地图、两个箱子、两个目标与逐步撤销。
- 常见坑：先手工验证谜题有解；多加箱子只会增加搜索量，不保证更多好决策。
- 可观察的试玩问题：观察玩家是否会提前保留站位，能否说出把箱子推入死角的后果。

---

## 重力方向切换 · `puzzles-gravity`

> 重新定义下方，把障碍变成落脚点。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/puzzles-gravity/
- 标签：spatial, dexterity, planning

**规则**

玩家改变角色或场景的重力方向，用坠落跨越常规跳跃无法到达的路径。每次切换都要预判落点、障碍与移动物体；角色轨迹直接显示推理是否正确。

**核心循环**

1. 观察下一个安全面
2. 选择切换位置
3. 改变重力并移动
4. 落稳后规划下一步

**设计取舍**

- 提前翻转获得反应时间，还是贴近边缘获得更好轨迹？
- 全场重力改变时，危险物会不会先到终点？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 切换条件 | 接触地面才能切换强化路径推理；空中切换更偏操控。 |
| 影响范围 | 只影响角色易读；影响全场增加联动解谜。 |

**代表案例**

- **VVVVVV**（VVVVVV）：角色用上下翻转重力代替普通跳跃，在尖刺和平台间寻找安全落点。
  - 观察要点：观察上下都有尖刺的通道和两侧检查点，推想重力翻转后的落点；截图不展示翻转过程。
  - 来源：[Official Steam store](https://store.steampowered.com/app/70300/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/70300/)（原图：`https://images.loopyhop.com/gameplayatlas/54da47012f804552d775e19a.jpg`）
- **桥**（The Bridge）：玩家旋转场景改变重力方向，建筑、危险物与角色位置共同参与物理谜题。
  - 观察要点：观察人物、圆球与倾斜通道的相对位置，推想旋转后谁会先滑落；本图只展示一个状态。
  - 来源：[Official Steam store](https://store.steampowered.com/app/204240/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/204240/)（原图：`https://images.loopyhop.com/gameplayatlas/9b83ec083b967d6f5667981c.jpg`）

**对比**

前者强调快速读图与精确移动；后者更关注旋转整个结构后的物理关系。

**组合建议**

组合提案：太空温室切换重力运输水和种子，但必须先固定脆弱作物。

**相关机制**：光束路径与接收器（`puzzles-beam-routing`，解谜）；推箱与不可逆走位（`puzzles-box-pushing`，解谜）；成对传送门连接（`puzzles-linked-portals`，解谜）；折叠地形连通（`puzzles-paper-folding`，解谜）

**上手演练**

- 情境：出口在天花板，地板与天花板之间有错开的尖刺。
- 行动：你走到安全缺口下方，再把重力翻向天花板。
- 结果：角色沿新方向坠落，落在天花板平台而不是刺上。
- 下一步：重新把当前位置当落脚面，判断下次翻转的安全位置。

**小原型**

- 范围：medium；交互：solo
- 第一步：先只切换角色的上下重力，制作一间有静态障碍的房间。
- 常见坑：让所有物体一起翻转会增加碰撞状态；先确认角色操作和镜头容易理解。
- 可观察的试玩问题：让玩家翻转前指出预计落点，检查是否理解轨迹而非碰运气。

---

## 成对传送门连接 · `puzzles-linked-portals`

> 把两个表面变成相邻位置，重新组织路线。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/puzzles-linked-portals/
- 标签：spatial, planning, cooperation

**规则**

玩家在允许的表面放置一对互通入口，让角色或物体从一个入口穿出另一个。入口位置、朝向与进出速度共同决定结果，玩家通过更换入口反复检验空间方案。

**核心循环**

1. 寻找可放置表面
2. 建立入口与出口
3. 送入角色或物体
4. 检验落点并调整

**设计取舍**

- 入口靠近目标，还是先获得足够的进入速度？
- 替换入口会不会切断仍需使用的通路？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 有效表面密度 | 限制表面强化解题方向；大量表面增加搜索空间。 |
| 同时连接数 | 单对入口降低记忆负担；多对支持协作网络。 |

**代表案例**

- **传送门**（Portal）：一对传送门连接可用表面，玩家通过空间和动量关系越过测试室障碍。
  - 观察要点：观察墙上的传送门与地面方块，思考物体进入后会从哪里出来；静态图不显示动量过程。
  - 来源：[Official Steam store](https://store.steampowered.com/app/400/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/400/)（原图：`https://images.loopyhop.com/gameplayatlas/3044b8852382dcaaaf2645dc.jpg`）
- **传送门2**（Portal 2）：合作模式让两位玩家各管理一对入口，形成需要协调的多段路线。
  - 观察要点：系统参考图：可见传送门与穿过空间的设施；不是激光反射解法或合作过程的证明。
  - 来源：[Official Steam store](https://store.steampowered.com/app/620/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/620/)（原图：`https://images.loopyhop.com/gameplayatlas/90208b507794e4ad17e2a940.jpg`）

**对比**

第一作集中训练单人理解；第二作的合作模式把替换入口变成沟通问题。

**组合建议**

组合提案：物流传送门只能维持一条连接，玩家安排不同材料轮流过门。

**相关机制**：光束路径与接收器（`puzzles-beam-routing`，解谜）；推箱与不可逆走位（`puzzles-box-pushing`，解谜）；重力方向切换（`puzzles-gravity`，解谜）；折叠地形连通（`puzzles-paper-folding`，解谜）

**上手演练**

- 情境：高台无法直接爬上，附近有可放入口的地面与墙面。
- 行动：你把一个入口放在落坑底部，另一个朝向高台，跳进落坑。
- 结果：下落速度从另一入口带出，把你送向高台。
- 下一步：到达新位置后，重新布置入口处理下一处障碍。

**小原型**

- 范围：large；交互：solo
- 第一步：先做二维成对传送、速度方向转换和一种可放置表面。
- 常见坑：完整三维需要处理相机、穿门碰撞和递归画面；不要把它当作普通传送按钮。
- 可观察的试玩问题：观察玩家能否利用入口朝向预测出口方向，并稳定复现同一次穿越。

---

## 时间回拨与因果调整 · `puzzles-time-scrubbing`

> 回到关键时刻，理解哪些状态会随时间倒退。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/puzzles-time-scrubbing/
- 标签：information, timing, planning

**规则**

玩家推动或回拨时间，观察物体、角色与机关如何沿时间轴变化。目标不是单纯重试，而是利用不同状态的先后关系，让某个时间点出现可行通路或互动条件。

**核心循环**

1. 观察事件顺序
2. 回拨到关键状态
3. 改变互动时机
4. 推进时间验证结果

**设计取舍**

- 障碍来自位置，还是事件先后？
- 部分对象不随时间回退时，如何利用状态差？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 可回拨对象 | 全部倒退易理解；选择性倒退产生更深因果组合。 |
| 控制粒度 | 连续拖动适合精细时机；离散阶段便于比较状态。 |

**代表案例**

- **时空幻境 周年纪念版**（Braid, Anniversary Edition）：回拨时间用于重试与解谜，不同世界引入不同时间性质，改变动作与结果的关系。
  - 观察要点：系统参考图：观察平台、角色和障碍分布；时间回拨必须结合规则说明理解。
  - 来源：[Official Steam store](https://store.steampowered.com/app/499180/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/499180/)（原图：`https://images.loopyhop.com/gameplayatlas/b27dea7731b2f858e81e3d11.jpg`）
- **花园之间**（The Gardens Between）：玩家主要控制时间流向，角色沿既定路线前进或后退，在关键时机触发交互。
  - 观察要点：系统参考图：角色沿岛屿路径与机关展开关系；截图只呈现时间轴上的一个瞬间。
  - 来源：[Official Steam store](https://store.steampowered.com/app/600990/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/600990/)（原图：`https://images.loopyhop.com/gameplayatlas/dc248960ae6e66006c1bddd3.jpg`）

**对比**

时空幻境仍直接操控角色；花园之间把操控重点转向事件时间轴本身。

**组合建议**

组合提案：修机器时只能回拨一个零件，使其与仍向前运转的其他部件同步。

**相关机制**：推箱与不可逆走位（`puzzles-box-pushing`，解谜）；从例题归纳视觉规则（`puzzles-visual-rule-learning`，解谜）；按物料筛选运输（`automation-item-filtering`，自动化）；探索换取地图信息（`exploration-earned-map`，探索）

**上手演练**

- 情境：平台移动时门会关闭，你总是晚一步赶到。
- 行动：你把时间退回平台出发前，调整出发时机再推进时间。
- 结果：这次你在门关闭前抵达，看清了两个事件的先后关系。
- 下一步：保留这个因果判断，再处理后面另一组需要配合的状态。

**小原型**

- 范围：medium；交互：solo
- 第一步：做一个角色、一个移动平台和一扇门，记录并回放它们的有限状态。
- 常见坑：先规定哪些对象会回退；任意物理和大量随机事件会让回放难以一致。
- 可观察的试玩问题：观察玩家回拨后是否有针对性地调整一个时机，而非重复整段相同操作。

---

## 光束路径与接收器 · `puzzles-beam-routing`

> 移动少量中继物，让整条能量路径成立。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/puzzles-beam-routing/
- 标签：spatial, optimization, planning

**规则**

光束需要到达指定接收器才能打开通路。玩家调整中继、反射物或传送路径，避免遮挡，并检查多个接收器是否需要同时满足；可见光线让错误容易定位。

**核心循环**

1. 定位光源与接收器
2. 摆放中继或反射物
3. 检查遮挡与连接
4. 通电后穿过通路

**设计取舍**

- 中继应靠近光源，还是能看到多个目标的交汇点？
- 拿走中继后，门会不会把自己关住？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 同时目标数 | 多目标同时开启要求网络规划；依次开启偏路线题。 |
| 遮挡规则 | 角色可挡光会增加时机与协作；否则更偏静态推理。 |

**代表案例**

- **塔罗斯的法则**（The Talos Principle）：连接器建立激光与接收器间的视线连接，用能量打开障碍。
  - 观察要点：观察红色光束在多个连接点之间形成的路径；可见光线便于排查连接或遮挡。
  - 来源：[Official Steam store](https://store.steampowered.com/app/257510/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/257510/)（原图：`https://images.loopyhop.com/gameplayatlas/e77618100b3df74b18f3c13b.jpg`）
- **传送门2**（Portal 2）：热能射线经折射方块和传送门改变路线，照到接收器后影响机关。
  - 观察要点：系统参考图：可见传送门与穿过空间的设施；不是激光反射解法或合作过程的证明。
  - 来源：[Game wiki](https://theportalwiki.com/wiki/Thermal_Discouragement_Beam)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/620/)（原图：`https://images.loopyhop.com/gameplayatlas/90208b507794e4ad17e2a940.jpg`）

**对比**

塔罗斯强调连接器网络与视线；传送门让光路跨越常规空间遮挡。

**组合建议**

组合提案：地下农场用反射镜供光，移动灌溉设备可能挡住光束。

**相关机制**：无人运输网络（`automation-aerial-logistics`，自动化）；传送带路径规划（`automation-belt-routing`，自动化）；分流与产能配比（`automation-flow-splitting`，自动化）；灌溉覆盖布局（`farming-irrigation-layout`，种植与畜牧）

**上手演练**

- 情境：光源被一堵墙挡住，门旁接收器还没亮。
- 行动：你把反射器放到转角，让光线绕过墙照向接收器。
- 结果：接收器亮起，门打开；移走反射器又会断光。
- 下一步：安排一条保持光路的通过路线，再去处理下一扇门。

**小原型**

- 范围：small；交互：solo
- 第一步：在二维格子上实现一个光源、两个可旋转反射器与一个接收器。
- 常见坑：先别增加颜色混合与动态遮挡；基础光路必须能被一眼追踪。
- 可观察的试玩问题：光路断开时，玩家能否指出具体断点并只移动必要的物体。

---

## 从例题归纳视觉规则 · `puzzles-visual-rule-learning`

> 不用说明书，让玩家从反馈中自己学会语法。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/puzzles-visual-rule-learning/
- 标签：information, discovery, planning

**规则**

玩家面对统一输入界面和逐步变化的符号，先从简单题猜测规则，再用复杂题验证。错误说明当前组合不满足条件，玩家需要比较题目并修正假设，而不是盲目尝试。

**核心循环**

1. 比较简单样例
2. 提出规则假设
3. 在新题中验证
4. 用反例修正规则

**设计取舍**

- 哪个差异改变答案，哪些只是视觉装饰？
- 假设能解释所有已解题，还是只碰巧通过上一题？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 示例排序 | 先隔离再组合规则可降低误学；过早混合增加负担。 |
| 错误反馈 | 指出错误位置更友善；只给成败要求更强归纳。 |

**代表案例**

- **见证者**（The Witness）：许多面板使用画线输入，通过区域内题目序列理解符号和环境线索。
  - 观察要点：系统参考图：谜题位于可探索岛屿的环境中；本图没有展开画线面板，不能据此推断符号规则。
  - 来源：[Official Steam store](https://store.steampowered.com/app/210970/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/210970/)（原图：`https://images.loopyhop.com/gameplayatlas/df7da031ada065d92731573f.jpg`）
- **太极**（Taiji）：统一切换格子开关，不同区域通过视觉主题和线索改变需要满足的规律。
  - 观察要点：观察放大的开关格子和多个符号，统一输入界面承载不同约束；本图不是画线谜题。
  - 来源：[Official Steam store](https://store.steampowered.com/app/1141580/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1141580/)（原图：`https://images.loopyhop.com/gameplayatlas/f96b37000ae9a7b652492953.jpg`）

**对比**

共同点是固定操作、逐步学规则；见证者画路径，太极切换格子，搜索空间不同。

**组合建议**

组合提案：生态调查用相同标记界面，从已知物种归纳新物种的栖息条件。

**相关机制**：探索换取地图信息（`exploration-earned-map`，探索）；推箱与不可逆走位（`puzzles-box-pushing`，解谜）；语境推断陌生语言（`puzzles-language-decoding`，解谜）；多线索还原事件（`puzzles-scene-deduction`，解谜）

**上手演练**

- 情境：前三道小题都接受把相同颜色放在一起的答案。
- 行动：你猜测颜色是规则，拿下一道带新符号的题验证。
- 结果：答案被拒绝，提示原假设还漏掉了一个条件。
- 下一步：对照前几题找出差别，修正规则后再试。

**小原型**

- 范围：small；交互：solo
- 第一步：设计一条清晰规则、四道教学例题和两道会排除错误假设的题。
- 常见坑：关键成本在题目安排；规则复杂却没有辨别线索，只会变成猜答案。
- 可观察的试玩问题：不解释规则，让玩家用自己的话描述它，再解一道没见过的新题。

---

## 把视觉关系变成实体 · `puzzles-perspective-reality`

> 改变观看方式，就能改变可行走的空间。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/puzzles-perspective-reality/
- 标签：spatial, creativity, discovery

**规则**

玩家调整视角或摆放图像，让二维看到的关系改变三维场景。随后亲自移动验证尺度、连接和遮挡是否可用；看起来成立与实际走得通的差别构成谜题。

**核心循环**

1. 发现可用视觉关系
2. 调整位置或朝向
3. 让结果实体化
4. 测试能否通过

**设计取舍**

- 连接远处平台的视角会牺牲哪些近处路径？
- 放大物体当楼梯，还是缩小后穿过狭缝？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 结果预览 | 清晰预览减少试错；部分未知增加惊喜但需要便捷撤销。 |
| 可修改对象 | 限制对象便于教学；自由修改扩大解法空间。 |

**代表案例**

- **超阈限空间**（Superliminal）：放下物体后的尺寸受视角关系影响，玩家利用强制透视把物件变成通路。
  - 观察要点：系统参考图：观察方块与门框的相对尺度；单张截图不能证明放下物体时如何改变尺寸。
  - 来源：[Official Steam store](https://store.steampowered.com/app/1049410/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1049410/)（原图：`https://images.loopyhop.com/gameplayatlas/d06c87be8febc53e3e53f5ad.jpg`）
- **取景器**（Viewfinder）：把照片放入世界，图像空间转化为可探索场景，重新连接或覆盖原有几何。
  - 观察要点：观察手持黑白桥梁照片与彩色世界的覆盖关系；这是把图像变成新通路前的构图。
  - 来源：[Official Steam store](https://store.steampowered.com/app/1382070/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1382070/)（原图：`https://images.loopyhop.com/gameplayatlas/e2b9d87205f4d4b5eb86e33f.jpg`）

**对比**

前者改变既有物体尺度；后者把整张图像转换为空间。

**组合建议**

组合提案：用照片补齐微缩城市的桥梁，但照片会覆盖道路，需要先规划角度。

**相关机制**：折叠地形连通（`puzzles-paper-folding`，解谜）；模块吸附拼装（`building-modular-snapping`，建造）；地形塑造（`building-terrain-shaping`，建造）；垂直空间叠建（`building-vertical-stacking`，建造）

**上手演练**

- 情境：两个远处平台错开，手里的一张图却画着连接它们的走道。
- 行动：你移动视角和图像，让画中的走道与眼前边缘对齐后确认。
- 结果：图像变成可走的空间，但也覆盖了原场景的一部分。
- 下一步：亲自走过去验证连接，再选择下一次需要改变的空间关系。

**小原型**

- 范围：large；交互：solo
- 第一步：先做一个固定视角与一张预制桥面图，只验证一次图像变实体的规则。
- 常见坑：任意图像转三维、遮挡与碰撞都很重；最初应严格限制可用视角和素材。
- 可观察的试玩问题：观察玩家能否预测新通路以及会被覆盖的区域，并在变化后辨认自己的位置。

---

## 折叠地形连通 · `puzzles-paper-folding`

> 把远处的两块地形折到一起，再让角色通过。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/puzzles-paper-folding/
- 标签：spatial, planning, creativity

**规则**

玩家沿允许的边缘折叠或展开纸面世界，让分离的路径相接。折叠会遮住区域、改变连接，角色位置与机关状态需要配合；新通路出现后才能继续前进。

**核心循环**

1. 观察可用路径
2. 选择折叠边缘
3. 拼接可走通道
4. 移动角色后调整

**设计取舍**

- 连接终点的折叠会不会遮住必经入口？
- 先站在哪块地形才能完成下一次折叠？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 折叠自由度 | 预设折线便于理解；更多折叠方式增加空间搜索。 |
| 双面信息 | 查看背面降低记忆负担；隐藏背面要求预判。 |

**代表案例**

- **纸间谜迹**（Paper Trail）：折叠纸面改变路径，让主角在重新拼合的地形上行走并解环境谜题。
  - 观察要点：观察纸面边缘折回后，木板路与水面怎样重新拼合；角色仍在可行走的纸面区域。
  - 来源：[Official Steam store](https://store.steampowered.com/app/1889740/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1889740/)（原图：`https://images.loopyhop.com/gameplayatlas/8f48d6e85963e2b01c2688dc.jpg`）
- **纸境**（Tengami）：操作立体书的折叠与展开，改变建筑和路径，使旅人继续前进。
  - 观察要点：系统参考图：多层纸塔与展开的页面展示立体书空间；具体折叠顺序没有在静态图中呈现。
  - 来源：[Official Steam store](https://store.steampowered.com/app/299680/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/299680/)（原图：`https://images.loopyhop.com/gameplayatlas/70eff24e1b62d6af0f04c202.jpg`）

**对比**

纸间谜迹突出平面地形叠合；纸境突出立体书机关的层次展开。

**组合建议**

组合提案：地图同时是折叠背包，收起道路腾出物品位，却暂时切断该地区通行。

**相关机制**：光束路径与接收器（`puzzles-beam-routing`，解谜）；推箱与不可逆走位（`puzzles-box-pushing`，解谜）；重力方向切换（`puzzles-gravity`，解谜）；成对传送门连接（`puzzles-linked-portals`，解谜）

**上手演练**

- 情境：纸面左侧有角色，右侧有出口，两段道路之间断开。
- 行动：你沿允许的折线翻折一角，让两段路的边缘接上。
- 结果：道路连通了，但折过去的纸也遮住原来的一个入口。
- 下一步：先走到合适位置，再决定展开还是继续换一种折法。

**小原型**

- 范围：medium；交互：solo
- 第一步：做两块可折叠区域，使用离散网格连接而非自由纸张物理。
- 常见坑：必须统一角色所在层与可行走边缘；先别支持任意角度和多层交叠。
- 可观察的试玩问题：观察玩家是否先安排角色站位再折纸，并能预测被遮住的路线。

---

## 语境推断陌生语言 · `puzzles-language-decoding`

> 从行为、图像和重复词形推测一句话的含义。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/puzzles-language-decoding/
- 标签：information, discovery, narrative

**规则**

玩家将陌生文字与场景、行为和重复语句对照，提出词义假设。新上下文会支持或推翻判断；翻译使指示或历史变得可理解，再反过来指导下一次调查。

**核心循环**

1. 收集带语境的文字
2. 比较重复符号
3. 填写或选择词义
4. 用新语境检验

**设计取舍**

- 符号是人名、动作还是类别，哪种解释更广？
- 使用不确定译文推进，还是寻找第二条证据？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 验证时机 | 即时确认给进展感；延后确认保留考古式不确定性。 |
| 候选词提示 | 候选词降低门槛；自由输入强调自主归纳。 |

**代表案例**

- **巴别塔圣歌**（Chants of Sennaar）：观察不同群体的行为与文字，在笔记中记录猜测，通过语境建立理解。
  - 观察要点：观察笔记中的人物图像、空白释义位置与右侧符号；词义猜测被做成可回访的记录。
  - 来源：[Official Steam store](https://store.steampowered.com/app/1931770/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1931770/)（原图：`https://images.loopyhop.com/gameplayatlas/299e24bc9b7095e3b870192c.jpg`）
- **天堂之穹**（Heaven’s Vault）：研究遗物上的古代文字，选择翻译假设，用后来发现的铭文逐步检验。
  - 观察要点：观察遗物名称、候选词与符号推断界面；图中保留官方宣传说明覆盖层。
  - 来源：[Official Steam store](https://store.steampowered.com/app/774201/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/774201/)（原图：`https://images.loopyhop.com/gameplayatlas/cd0e668de17327382828120d.jpg`）

**对比**

巴别塔圣歌围绕当下人群交流；天堂之穹把翻译放进不确定的历史重建。

**组合建议**

组合提案：贸易初期凭图示谈价，学会地方语言后才能识别合同隐藏条件。

**相关机制**：多线索还原事件（`puzzles-scene-deduction`，解谜）；从例题归纳视觉规则（`puzzles-visual-rule-learning`，解谜）；识别顾客需求（`commerce-interpret-orders`，商业与贸易）；推箱与不可逆走位（`puzzles-box-pushing`，解谜）

**上手演练**

- 情境：一个陌生符号先出现在水井旁，又出现在递水的对话里。
- 行动：你暂时把它记为“水”，带着这个猜测阅读下一块路牌。
- 结果：新语境能解释得通，猜测更可靠；若矛盾就需要改译。
- 下一步：继续找重复出现的词，把新理解用于选择路线或回应人物。

**小原型**

- 范围：small；交互：solo
- 第一步：设计六个符号、三处互相印证的场景和可修改的个人词典。
- 常见坑：先别写庞大语言；同一个词需要足够上下文，才能支持推理而非记忆配对。
- 可观察的试玩问题：给出未见过但使用已知词的句子，观察玩家能否解释并采取正确行动。

---

## 多线索还原事件 · `puzzles-scene-deduction`

> 把零散可见事实连成一个可以检验的解释。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/puzzles-scene-deduction/
- 标签：information, narrative, discovery

**规则**

玩家检查可回访的场景，收集人物、物件、语言和时间线索，再填写身份、行为或因果关系。系统验证解释是否匹配证据，发现矛盾后可以返回场景继续观察。

**核心循环**

1. 观察并记下事实
2. 跨场景对照线索
3. 提出身份与因果判断
4. 验证并修正矛盾

**设计取舍**

- 先确认少量可靠身份，还是同时提出完整故事？
- 装束与口音只是倾向吗，能否找到另一条支持？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 验证粒度 | 逐项反馈减少卡关；成组确认抑制枚举。 |
| 回访成本 | 快速回访鼓励交叉验证；高成本把推理变成记忆考试。 |

**代表案例**

- **奥伯拉丁的回归**（Return of the Obra Dinn）：从死亡瞬间的场景和声音判断船员身份与命运，在书册填写并由系统成组确认。
  - 观察要点：观察记录页把人物画像和死因判断放在一起，场景线索最终必须转化为明确结论。
  - 来源：[Official Steam store](https://store.steampowered.com/app/653530/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/653530/)（原图：`https://images.loopyhop.com/gameplayatlas/e98233756aa628722fa8caf1.jpg`）
- **黄金偶像案**（The Case of the Golden Idol）：检查案件场景获取词语和线索，填入事件解释，重建人物行为与因果。
  - 观察要点：观察案件中的可检查人物和底部词语收集栏；场景证据进入后续的解释填写。
  - 来源：[Official Steam store](https://store.steampowered.com/app/1677770/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1677770/)（原图：`https://images.loopyhop.com/gameplayatlas/5b1df0b6511a29059a83e63b.jpg`）

**对比**

奥伯拉丁强调跨场景身份关联；黄金偶像案把词语变成可填写的事件解释。

**组合建议**

组合提案：经营侦探所，用有限预算委托取证，允许不同证据组合支持同一结论。

**相关机制**：语境推断陌生语言（`puzzles-language-decoding`，解谜）；从例题归纳视觉规则（`puzzles-visual-rule-learning`，解谜）；识别顾客需求（`commerce-interpret-orders`，商业与贸易）；推箱与不可逆走位（`puzzles-box-pushing`，解谜）

**上手演练**

- 情境：现场有破杯、两个人的证词和一张时间不同的收据。
- 行动：你对照收据时间，排除一个人所说的事件顺序。
- 结果：一条假设出现矛盾，另一个解释能同时符合三处证据。
- 下一步：填入目前确认的关系，再回现场寻找还缺的最后一条证据。

**小原型**

- 范围：small；交互：solo
- 第一步：做一个静态场景、三名人物、六条线索与一组可填写的结论。
- 常见坑：先验证证据能唯一支持答案；增加人物和文本会迅速增加校对成本。
- 可观察的试玩问题：让玩家为每条结论指出依据；靠试遍选项通过的部分需要补充线索。

---
