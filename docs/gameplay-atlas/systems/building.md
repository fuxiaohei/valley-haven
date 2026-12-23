# 建造（building）

> 建筑摆放、连通、施工、地形与温控等空间建造规则。

共 10 条机制。数据来自 [Gameplay Atlas](https://gameplayatlas.loopyhop.com/)，中文内容取自原站 `catalog.json`。

---

## 结构支撑与坍塌 · `building-structural-support`

> 建得高、伸得远之前，先找到能够承受结构的支点。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/building-structural-support/
- 标签：spatial, risk, planning

**规则**

玩家搭建墙、梁和地板，结构必须满足支撑规则。悬挑或远离稳固支点会降低安全余量，失去支撑可能坍塌；根据提示加固后继续扩建。

**核心循环**

1. 建立稳固支点
2. 向外扩展结构
3. 读取稳定性提示
4. 加固或改变形状

**设计取舍**

- 更多柱子更安全，却占据活动空间。
- 更强材料允许大胆形状，但需要额外探索或加工。

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 支撑距离 | 更长跨度放松工程约束，鼓励造型。 |
| 坍塌损失 | 材料可回收鼓励试验，连锁损坏会要求先做小原型。 |

**代表案例**

- **英灵神殿**（Valheim）：建筑部件按与地基和其他部件的连接获得稳定性，并用颜色提示。
  - 观察要点：观察建筑部件与跨度；此图不是稳定性高亮视图。
  - 来源：[Community wiki](https://valheim.fandom.com/wiki/Building_stability)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/892970/)（原图：`https://images.loopyhop.com/gameplayatlas/a5c38caf0ab01f69e5d0dfbd.jpg`）
- **环世界**（RimWorld）：屋顶需要墙体或柱子支撑；移除支点可能导致屋顶坍塌，砸伤下方角色。
  - 观察要点：观察房间墙体与大空间的分隔；屋顶被隐藏，支撑范围并未直接展示。
  - 来源：[Community wiki](https://rimworldwiki.com/wiki/Roof)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/294100/)（原图：`https://images.loopyhop.com/gameplayatlas/7f9bf898a5567cd57e5307b3.jpg`）

**对比**

Valheim沿部件连接传播稳定性；RimWorld以屋顶与墙柱的支持关系限制大房间。

**组合建议**

设计可撤退的山谷桥梁，既承担队伍通行，也可切断指定支点阻止追兵。

**相关机制**：蓄水结构与水位管理（`building-water-engineering`，建造）；道路与入口连通（`building-access-network`，建造）；房间资格判定（`building-room-requirements`，建造）；设施覆盖选址（`building-service-coverage`，建造）

**上手演练**

- 情境：你正在搭长廊，最远一块地板已离承重柱太远。
- 行动：你在下方补一根柱，再继续向外搭。
- 结果：稳定性提示改善；拆掉关键支点则会让依赖它的部分失稳。
- 下一步：每次扩建或拆改前，重新检查支撑路径。

**小原型**

- 范围：medium；交互：solo
- 第一步：先用二维格子与“离地基的连接距离”判定支撑，不用真实刚体坍塌。
- 常见坑：结构分析、破坏传播和物理碎块是不同成本，先把安全提示与规则做一致。
- 可观察的试玩问题：看到危险提示后，玩家能否推断该加固哪里，并预测拆除某支点的影响？

---

## 房间资格判定 · `building-room-requirements`

> 用围合空间和指定设施，把普通地块变成有功能的房间。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/building-room-requirements/
- 标签：spatial, planning, information

**规则**

玩家围出空间、设置入口并放置设施。系统按面积、封闭状态和内容判定用途或资格；不达标时无法获得预期功能。

**核心循环**

1. 查看要求
2. 围合并留入口
3. 配置设施
4. 检查判定并修正

**设计取舍**

- 紧凑布局便宜，却挤压后续扩容。
- 合用房间省空间，但可能改变识别用途。

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 规则透明度 | 显示缺失条件可减少盲目拆改。 |
| 资格梯度 | 二元达标容易理解，多级品质提供持续优化目标。 |

**代表案例**

- **泰拉瑞亚**（Terraria）：NPC住房需满足封闭、空间和家具等条件，住房查询可检查有效性。
  - 观察要点：观察横向建筑和房间分隔；可见房间未必都满足入住条件。
  - 来源：[Official wiki](https://terraria.wiki.gg/wiki/House)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/105600/)（原图：`https://images.loopyhop.com/gameplayatlas/2d87f640da5802848f7b4d2f.jpg`）
- **环世界**（RimWorld）：围合空间与物件决定房间类型，空间、美观等统计影响居民反馈。
  - 观察要点：观察房间分区和家具；具体房间统计不在此图中验证。
  - 来源：[Community wiki](https://rimworldwiki.com/wiki/Rooms)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/294100/)（原图：`https://images.loopyhop.com/gameplayatlas/dc230064ab79ceb0dcf9530d.jpg`）

**对比**

Terraria重在能否入住；RimWorld还把用途和品质纳入居民反馈。

**组合建议**

开一家旅馆，每位客人的要求不同，玩家在固定建筑内重新分隔和布置家具。

**相关机制**：道路与入口连通（`building-access-network`，建造）；设施覆盖选址（`building-service-coverage`，建造）；结构支撑与坍塌（`building-structural-support`，建造）；地形塑造（`building-terrain-shaping`，建造）

**上手演练**

- 情境：你造了卧室，床和灯都有，却因为墙上缺一格而不被识别。
- 行动：你查看缺失条件，补上墙并保留合法入口。
- 结果：房间状态从“不合格”变为“可用”，相关功能开始生效。
- 下一步：扩建房间或移动家具后，再确认资格有没有改变。

**小原型**

- 范围：medium；交互：solo
- 第一步：做封闭区域识别、一个入口和两件必需家具，逐条显示达标条件。
- 常见坑：房间用途冲突、嵌套空间与多层识别会增加边界情况，先限定一个简单平面。
- 可观察的试玩问题：给一个只缺一项条件的房间，玩家能否凭提示修好，并理解原因？

---

## 地形塑造 · `building-terrain-shaping`

> 直接改动高低与地面形状，为建筑和水流创造条件。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/building-terrain-shaping/
- 标签：spatial, creativity, planning

**规则**

玩家抬高、削低或填补地形，取得可用空间和通路。工具与材料限制改造，结果改变可建造位置、坡度和水路。

**核心循环**

1. 识别地形问题
2. 选择挖除或填筑
3. 局部施工
4. 检查改造结果

**设计取舍**

- 顺应地形省成本，平整后更便于布局。
- 局部改造快，却可能把水路问题推到邻区。

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 改造成本 | 高成本鼓励适应自然，低成本鼓励造型。 |
| 可逆性 | 容易恢复适合实验，不可逆改造需要更清楚的预览。 |

**代表案例**

- **英灵神殿**（Valheim）：锄头可整平或抬高地形，用于准备房屋地基和路径。
  - 观察要点：观察建筑与自然地表交界；系统图不展示整平操作。
  - 来源：[Community wiki](https://valheim.fandom.com/wiki/Hoe)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/892970/)（原图：`https://images.loopyhop.com/gameplayatlas/3fa93b55e976213858394eb5.jpg`）
- **海狸浮生记**（Timberborn）：炸药移除地形块，可用于开挖渠道或改变聚落布局。
  - 观察要点：观察阶梯地形与水道；不能据此断言某处由爆破形成。
  - 来源：[Official wiki](https://timberborn.wiki.gg/wiki/Dynamite)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1062090/)（原图：`https://images.loopyhop.com/gameplayatlas/584c8986862c63b1bbfa68e3.jpg`）

**对比**

Valheim从脚下局部整平入手；Timberborn将块状改造接入水利和聚落规划。

**组合建议**

给悬崖村落有限填土量，在耕地、道路和蓄水池之间分配工程额度。

**相关机制**：道路与入口连通（`building-access-network`，建造）；模块吸附拼装（`building-modular-snapping`，建造）；房间资格判定（`building-room-requirements`，建造）；设施覆盖选址（`building-service-coverage`，建造）

**上手演练**

- 情境：房屋预览放不下，前半块地是斜坡，后半块被水沟隔开。
- 行动：你只平整房屋需要的范围，保留旁边水沟作为排水通道。
- 结果：可建造区域扩大，但填土消耗材料并改变原有地面。
- 下一步：检查道路和排水是否仍通，再安排下一栋建筑。

**小原型**

- 范围：medium；交互：solo
- 第一步：先做格子高度、填挖成本和建筑平整条件，暂不加入真实地形网格变形。
- 常见坑：若地形变化还联动水流、导航与植被，每次修改都会触发更多系统，需逐层扩展。
- 可观察的试玩问题：玩家是否愿意局部改造以节省材料，并能预见哪条通路会受到影响？

---

## 设施覆盖选址 · `building-service-coverage`

> 让关键设施覆盖更多需求，同时减少无效重叠。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/building-service-coverage/
- 标签：spatial, planning, optimization

**规则**

玩家查看设施作用范围，把需要服务的对象安排在有效区域。边界、路径和容量限制收益；覆盖提示与未服务对象引导下一轮选址。

**核心循环**

1. 找出缺口
2. 预览覆盖
3. 放置设施
4. 检查边缘与扩张

**设计取舍**

- 中心位置覆盖广，却占据宝贵地块。
- 边缘站点减少盲区，却增加重复建设。

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 范围形状 | 圆形易理解，沿路传播强调路网配合。 |
| 服务容量 | 容量有限时，已覆盖区域也可能需要新设施。 |

**代表案例**

- **英灵神殿**（Valheim）：工作台支持一定范围内的建造和维修，扩展基地可能需要额外工作台。
  - 观察要点：观察基地空间分布；工作台边界不在图中显示。
  - 来源：[Community wiki](https://valheim.fandom.com/wiki/Workbench)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/892970/)（原图：`https://images.loopyhop.com/gameplayatlas/65c53f8426a9bd7a9d36ed03.jpg`）
- **城市：天际线**（Cities: Skylines）：服务需要结合范围、道路可达性与处理能力规划，距离近不代表需求都能满足。
  - 观察要点：观察道路和城区关系；系统图不是服务覆盖层。
  - 来源：[Official game manual](https://cdn.akamai.steamstatic.com/steam/apps/255710/manuals/CitiesSkylines-UserManual_EN.pdf)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/255710/)（原图：`https://images.loopyhop.com/gameplayatlas/83a4c954acdce6952a347044.jpg`）

**对比**

工作台提供局部建造支持；城市服务还要应对通行与容量限制。

**组合建议**

设计每天只驻扎一个位置的流动兽医营地，覆盖不同农场并处理有限诊疗量。

**相关机制**：道路与入口连通（`building-access-network`，建造）；施工顺序与优先级（`building-construction-sequencing`，建造）；房间资格判定（`building-room-requirements`，建造）；结构支撑与坍塌（`building-structural-support`，建造）

**上手演练**

- 情境：四间房需要服务，一个设施放中心能覆盖三间，放边缘只能覆盖两间。
- 行动：你先放中心，再用剩余预算考虑最远那间房。
- 结果：覆盖预览与未服务标记显示选址效果，重叠区没有自动多一份收益。
- 下一步：住宅扩展后重新看缺口，再决定新增或迁移设施。

**小原型**

- 范围：small；交互：solo
- 第一步：做有限地图、几个需求点和一个可移动覆盖圆，显示覆盖数量与建造成本。
- 常见坑：覆盖范围、服务容量和道路可达是三种限制，首版先清楚区分再逐项加入。
- 可观察的试玩问题：在新增需求点后，玩家是否会重新评估旧设施位置，而不只是继续堆数量？

---

## 道路与入口连通 · `building-access-network`

> 建筑摆下去不等于能工作，还要让人和货到达入口。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/building-access-network/
- 标签：spatial, planning, optimization

**规则**

玩家把建筑入口接入道路或步行网络。断路、朝向和绕行距离影响使用；观察不可达提示与移动路线后重新布局。

**核心循环**

1. 确认入口
2. 接入主路径
3. 检查可达性
4. 缩短高频行程

**设计取舍**

- 密集地块能多放建筑，却容易绕行。
- 多开道路增加连通性，也挤占生产空间。

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 路径成本 | 移动越耗时，近邻选址越重要。 |
| 入口数量 | 多入口减少死角，单入口强调朝向。 |

**代表案例**

- **海狸浮生记**（Timberborn）：路径连接建筑入口，阶梯将不同高度的通行网络连起来。
  - 观察要点：观察建筑、路径与高差；图中建筑未必全部连通。
  - 来源：[Official wiki](https://timberborn.wiki.gg/wiki/Path)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1062090/)（原图：`https://images.loopyhop.com/gameplayatlas/b265e4860c304f8392470b04.jpg`）
- **城市：天际线**（Cities: Skylines）：多数建筑依赖道路连接，路网结构影响服务和车辆流动。
  - 观察要点：观察街区与道路连接；实时车速不是静态画面能证明的。
  - 来源：[Official game manual](https://cdn.akamai.steamstatic.com/steam/apps/255710/manuals/CitiesSkylines-UserManual_EN.pdf)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/255710/)（原图：`https://images.loopyhop.com/gameplayatlas/ee2e1d227b733a28ed0ee613.jpg`）

**对比**

Timberborn强调步行与高差；城市天际线还把路网用于车辆交通。

**组合建议**

港口仓库必须同时连接码头与市场，玩家权衡短路和高容量通道的效率。

**相关机制**：设施覆盖选址（`building-service-coverage`，建造）；无人运输网络（`automation-aerial-logistics`，自动化）；传送带路径规划（`automation-belt-routing`，自动化）；分流与产能配比（`automation-flow-splitting`，自动化）

**上手演练**

- 情境：仓库离工坊很近，但门朝向错误，工人需要绕一大圈。
- 行动：你调整入口方向并补一段道路，连接高频往返路线。
- 结果：可达提示恢复，实际步行距离缩短，运输等待减少。
- 下一步：扩建时继续检查入口，避免新建筑把旧通路堵掉。

**小原型**

- 范围：medium；交互：solo
- 第一步：做小网格寻路、两个带入口的建筑和一名搬运者，同时显示路径长度。
- 常见坑：大量单位避让与复杂交通可以另做；先验证入口和道路断开时的反馈。
- 可观察的试玩问题：玩家能否区分直线距离与真实路线，并通过改入口减少搬运时间？

---

## 垂直空间叠建 · `building-vertical-stacking`

> 平面放不下时，把功能层叠起来，再解决上下连接。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/building-vertical-stacking/
- 标签：spatial, creativity, optimization

**规则**

玩家在可承载的平台或结构上继续建设，把同一地块用于多层功能。可叠建资格与上下通路限制布局；通过可用面积和运输便利检验成果。

**核心循环**

1. 选择有效底座
2. 分配楼层功能
3. 建设竖向通路
4. 检验通行供料

**设计取舍**

- 向上扩建省土地，却增加层间移动。
- 预留竖井方便扩张，但降低当前空间利用率。

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 高度限制 | 低上限强调楼层分配，高上限容许复杂竖向城市。 |
| 竖向运输成本 | 上下运输昂贵时，相邻工序更值得放在同层。 |

**代表案例**

- **海狸浮生记**（Timberborn）：平台上方可建造，下方也能容纳路径或满足高度条件的小结构。
  - 观察要点：观察层叠结构和高架通路；具体承载规则以来源为准。
  - 来源：[Official wiki](https://timberborn.wiki.gg/wiki/Platforms)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1062090/)（原图：`https://images.loopyhop.com/gameplayatlas/d930cc1c66bf945857d9d7f5.jpg`）
- **幸福工厂**（Satisfactory）：多层工厂使用地基、坡道与输送升降机组织跨层生产。
  - 观察要点：观察多层厂房与立体物流；这是一张整体空间参考。
  - 来源：[Community wiki](https://store.steampowered.com/app/526870/Satisfactory/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/526870/)（原图：`https://images.loopyhop.com/gameplayatlas/b40013c853368b85334023a2.jpg`）

**对比**

Timberborn依赖有效表面与居民路径；Satisfactory围绕设备和物流接口组织楼层。

**组合建议**

在固定地块内建设垂直市场，将加工、零售和配送层按物流需求排列。

**相关机制**：道路与入口连通（`building-access-network`，建造）；模块吸附拼装（`building-modular-snapping`，建造）；设施覆盖选址（`building-service-coverage`，建造）；地形塑造（`building-terrain-shaping`，建造）

**上手演练**

- 情境：地面只剩一块空地，但你还需要储物区和加工区。
- 行动：你在底层放储物，在上层放工坊，并预留楼梯连接。
- 结果：同一地块容纳更多功能，不过搬运增加了一段上下楼路程。
- 下一步：看哪种搬运最频繁，再调整楼层用途。

**小原型**

- 范围：medium；交互：solo
- 第一步：先做两层固定网格、可承载标记和一个楼梯节点，用层切换代替复杂3D。
- 常见坑：楼层遮挡、承重、跨层寻路与输入选择容易互相干扰，先用清楚的层视图。
- 可观察的试玩问题：玩家是否会为楼梯预留位置，并因搬运路线调整某层用途？

---

## 模块吸附拼装 · `building-modular-snapping`

> 把墙、地板等部件对齐接口，快速拼出可编辑结构。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/building-modular-snapping/
- 标签：spatial, creativity, precision

**规则**

玩家选择、旋转并吸附部件，用有限模块组合建筑。尺寸与接口方向限制拼接；预览和碰撞反馈帮助修正位置。

**核心循环**

1. 选择模块
2. 预览接口
3. 旋转放置
4. 检查连接外形

**设计取舍**

- 用现成模块快速拼好，还是多转几次方向，为门洞和通路留出更合适的位置？
- 沿用手头部件会占更多空间，是否值得换另一种模块来减少接缝和绕路？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 吸附强度 | 强吸附更快，弱吸附适合细调但容易错位。 |
| 模块尺寸 | 小部件支持细节，大部件减少重复操作。 |

**代表案例**

- **英灵神殿**（Valheim）：部件吸附到现有结构的连接点，也可临时关闭吸附自由放置。
  - 观察要点：观察重复部件与接缝；此图未展示吸附预览操作。
  - 来源：[Community wiki](https://valheim.fandom.com/wiki/Building)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/892970/)（原图：`https://images.loopyhop.com/gameplayatlas/d2ab990e881b335bbe8ac32e.jpg`）
- **幸福工厂**（Satisfactory）：地基提供网格和对齐基准，帮助设备与结构规整摆放。
  - 观察要点：观察楼板与设备排列；系统图不展示所有吸附控制。
  - 来源：[Official wiki](https://satisfactory.wiki.gg/wiki/Foundations)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/526870/)（原图：`https://images.loopyhop.com/gameplayatlas/1db8e2c9a0e5c892be3371b8.jpg`）

**对比**

Valheim用部件接点构造外形；Satisfactory常以地基网格统一工业布局。

**组合建议**

探险者只携带少数模块，遇到不同断桥要重新组合，而不是不断解锁更长桥梁。

**相关机制**：地形塑造（`building-terrain-shaping`，建造）；垂直空间叠建（`building-vertical-stacking`，建造）；道路与入口连通（`building-access-network`，建造）；房间资格判定（`building-room-requirements`，建造）

**上手演练**

- 情境：你要接上一面墙，但门洞朝向与现有走廊不一致。
- 行动：你旋转模块，观察吸附预览，再确认落位。
- 结果：接口对齐后墙体连上；碰撞或接口不合时显示无法放置。
- 下一步：检查通路没有被堵，再挑选下一块模块。

**小原型**

- 范围：medium；交互：solo
- 第一步：做墙、地板和门3种模块，固定几个吸附点，并让预览与实际落位完全一致。
- 常见坑：任意角度、自由缩放和大量接口会增加组合测试，先限制尺寸与旋转档位。
- 可观察的试玩问题：玩家能否不靠反复撤销就把门接到预期位置，并知道某次放置为何无效？

---

## 施工顺序与优先级 · `building-construction-sequencing`

> 先画计划，再让工人按资源、通路和紧急程度落地。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/building-construction-sequencing/
- 标签：planning, time, optimization

**规则**

玩家下达施工任务而非立刻生成成品。工人搬运材料并建造，缺料或不可达会阻塞；分阶段施工和优先级避免任务卡死。

**核心循环**

1. 放置施工计划
2. 确保材料通路
3. 安排优先级
4. 检查阻塞任务

**设计取舍**

- 同时开很多项目会分散工人和材料。
- 先修应急设施更稳，但可能需要后续拆改。

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 施工耗时 | 长工期让顺序影响生存，短工期更偏布局创作。 |
| 优先级粒度 | 细分可精确调度，也可能变成繁琐排队。 |

**代表案例**

- **环世界**（RimWorld）：有建造工作安排的殖民者向蓝图送材料并施工，操作空间不足可阻碍完成。
  - 观察要点：观察房间与施工空间；系统图不展示完整工作队列。
  - 来源：[Community wiki](https://rimworldwiki.com/wiki/Colony_Building_Guide)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/294100/)（原图：`https://images.loopyhop.com/gameplayatlas/9eb458a908ecac8ba192a214.jpg`）
- **缺氧**（Oxygen Not Included）：任务优先级与复制人工作偏好共同影响施工，仍要满足材料和通路条件。
  - 观察要点：观察基地层级与梯道；此图不展示全部优先级。
  - 来源：[Community wiki](https://oxygennotincluded.wiki.gg/wiki/Priority)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/457140/)（原图：`https://images.loopyhop.com/gameplayatlas/f3a7ee8a10af5551a879803f.jpg`）

**对比**

两者都把设计交给角色施工；RimWorld强调工作分工，缺氧的紧凑空间让通路规划尤其重要。

**组合建议**

暴风前扩建避难所，先保留撤离通道，再决定抢修屋顶还是供暖。

**相关机制**：道路与入口连通（`building-access-network`，建造）；设施覆盖选址（`building-service-coverage`，建造）；房间资格判定（`building-room-requirements`，建造）；结构支撑与坍塌（`building-structural-support`，建造）

**上手演练**

- 情境：你同时下了墙和室内设备的订单，先建墙可能把材料路线堵住。
- 行动：你把室内设备设为优先，最后再补封闭墙段。
- 结果：工人能先送进材料，施工顺利完成，最后再封好房间。
- 下一步：遇到缺料或应急任务时，重新排序而不必删掉全部计划。

**小原型**

- 范围：medium；交互：solo
- 第一步：做一名工人、材料堆、三项施工任务和优先级，显示任务等待原因。
- 常见坑：多工人抢任务、搬运预约和中途改计划都需要状态处理，先让单工人完整跑通。
- 可观察的试玩问题：出现因封路卡住的施工时，玩家能否通过改顺序或留通道自行恢复？

---

## 蓄水结构与水位管理 · `building-water-engineering`

> 通过阻挡与放流改变水位，把水变成可管理的地形资源。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/building-water-engineering/
- 标签：spatial, risk, planning

**规则**

玩家修建阻水结构，让水在指定区域积累或排出。来水、高差和出口能力决定水位；持续观察漫溢与干涸，再调整控制。

**核心循环**

1. 评估上下游
2. 建设阻水和出口
3. 观察水位
4. 调整放流防护

**设计取舍**

- 多蓄水能应对旱期，也增加上游淹水风险。
- 大坝集中控制，小型分段更容易逐步验证。

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 来水波动 | 季节变化强化提前蓄水和安全溢流的价值。 |
| 反馈速度 | 慢变化鼓励预测，快变化要求即时补救。 |

**代表案例**

- **海狸浮生记**（Timberborn）：可调高度闸门控制挡水高度，供玩家蓄水与放流。
  - 观察要点：观察水体与堤坝的关系；图片不展示一次完整开闸过程。
  - 来源：[Official wiki](https://timberborn.wiki.gg/wiki/Floodgate)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1062090/)（原图：`https://images.loopyhop.com/gameplayatlas/d930cc1c66bf945857d9d7f5.jpg`）
- **缺氧**（Oxygen Not Included）：玩家围出液池并用液泵排水；泵的处理能力有限，可把高处的泵作为溢水应急，但不能保证应付所有来水。
  - 观察要点：观察基地底部液体与隔间的关系；此系统图不展示正在运行的溢水保护。
  - 来源：[Community wiki](https://oxygennotincluded.wiki.gg/wiki/Liquid_Pump)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/457140/)（原图：`https://images.loopyhop.com/gameplayatlas/7f890132ccd1f25ef932f89f.jpg`）

**对比**

Timberborn用闸门控制河道蓄水；缺氧在格子空间内用池体边界和主动抽水管理积液。

**组合建议**

上下游村庄共用水系，在农田灌溉、工厂取水和洪水缓冲之间分配放流时间。

**相关机制**：结构支撑与坍塌（`building-structural-support`，建造）；道路与入口连通（`building-access-network`，建造）；房间资格判定（`building-room-requirements`，建造）；设施覆盖选址（`building-service-coverage`，建造）

**上手演练**

- 情境：雨季进水增多，水库快满；下游农田还需要持续供水。
- 行动：你适度开闸，既给下游补水，也保留旱期储备。
- 结果：水位变化直观显示进出差额，放太少会漫溢，放太多会耗尽储备。
- 下一步：进入旱期后按余量调整放水节奏。

**小原型**

- 范围：medium；交互：solo
- 第一步：先做两个相连水池、固定容量和可调闸门，以总体积计算水位，不做完整水流模拟。
- 常见坑：真实水流、可变地形与多闸门网络会显著增加计算和调试，应先验证蓄放取舍。
- 可观察的试玩问题：给雨季和旱期两段变化，玩家是否会预留容量或储备，而非一直把闸门开到底？

---

## 隔热分区与温控 · `building-thermal-zoning`

> 把热源、冷库和生活区分开，让布局参与温度管理。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/building-thermal-zoning/
- 标签：spatial, optimization, risk

**规则**

玩家利用墙、门、通风和温控设备改变区域温度。热源持续工作，开口与材料影响热交换；观察温度后调整边界和设备。

**核心循环**

1. 定位热源和目标
2. 划分冷热区
3. 配置隔离与温控
4. 观察温差调整

**设计取舍**

- 共享温控省设备，却难满足不同房间。
- 严密隔离减少热交换，也增加走路和施工成本。

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 热惯性 | 变化慢可提前预冷储热，变化快需要及时控制。 |
| 材料差异 | 明显导热差异使材料选择成为布局之外的决策层。 |

**代表案例**

- **环世界**（RimWorld）：室内用加热器和制冷器控温，门墙与通风口影响相邻房间的温度关系。
  - 观察要点：观察围合房间与相邻关系；此图不显示温度层。
  - 来源：[Community wiki](https://rimworldwiki.com/wiki/Temperature)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/294100/)（原图：`https://images.loopyhop.com/gameplayatlas/7f9bf898a5567cd57e5307b3.jpg`）
- **缺氧**（Oxygen Not Included）：材料导热、隔热砖与设备产热影响基地温度，需要安排热量流向。
  - 观察要点：观察设备与基地隔间；图中不能验证某区域的具体温度。
  - 来源：[Community wiki](https://oxygennotincluded.wiki.gg/wiki/Guide/Temperature_Management)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/457140/)（原图：`https://images.loopyhop.com/gameplayatlas/7f890132ccd1f25ef932f89f.jpg`）

**对比**

RimWorld以房间和居民用途为直观单位；缺氧进一步模拟材料与热传导。

**组合建议**

设计冷热共生温室，厨房废热供热带作物，同时保护旁边冷藏区不升温。

**相关机制**：道路与入口连通（`building-access-network`，建造）；设施覆盖选址（`building-service-coverage`，建造）；结构支撑与坍塌（`building-structural-support`，建造）；垂直空间叠建（`building-vertical-stacking`，建造）

**上手演练**

- 情境：炉房挨着冷库，门长期开着，制冷机一直满负荷仍不够冷。
- 行动：你把冷热区分开，补隔热墙，并减少门口的频繁通行。
- 结果：冷库温度更稳定，代价是搬运路线变长或多占空间。
- 下一步：新增热源或扩大房间后，再查看温度曲线并调整设备。

**小原型**

- 范围：medium；交互：solo
- 第一步：做两个房间的温度值、相连门、热源和制冷器，用简单热交换规则即可。
- 常见坑：每格传热、气体流动和材料相变会迅速扩大范围，先保持房间级计算。
- 可观察的试玩问题：让制冷一直不达标，玩家能否找到漏热连接，而非只不断加制冷机？

---
