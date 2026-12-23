# 采集（gathering）

> 资源采集、工具门槛、探测、配额与复访路线。

共 10 条机制。数据来自 [Gameplay Atlas](https://gameplayatlas.loopyhop.com/)，中文内容取自原站 `catalog.json`。

---

## 采集工具门槛 · `gathering-tool-hardness`

> 看得到的资源，不一定能用现在的工具带走。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/gathering-tool-hardness/
- 标签：progression, planning, discovery

**规则**

矿物或植物要求特定工具类别或等级，低级工具无法采得有效材料。玩家记录位置、取得升级材料再回来，成功开采反馈工具升级的实际价值。

**核心循环**

1. 发现新资源
2. 检查工具要求
3. 升级或更换工具
4. 返回开采

**设计取舍**

- 现在为升级绕路，还是先采现有工具能处理的资源？
- 新工具先服务哪条装备或建筑路线？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 门槛跨度 | 跨度大让升级更有冲击力，也可能造成长时间空转。 |
| 失败反馈 | 明确提示缺少工具减少无效敲击；只显示零伤害容易误导。 |

**代表案例**

- **泰拉瑞亚**（Terraria）：不同矿石需要足够的镐力，例如叶绿矿需要达到相应镐力门槛；提升工具会开启新的矿物层级。
  - 观察要点：地下横截面让围岩、通道与资源空间直观可见。系统参考图，不显示镐力门槛。
  - 来源：[Official game wiki](https://terraria.wiki.gg/wiki/Pickaxes)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/105600/)（原图：`https://images.loopyhop.com/gameplayatlas/3b55ff9aa76f1ccce2f6acf7.jpg`）
- **英灵神殿**（Valheim）：矿床有工具等级要求，后期矿物需要更高等级的镐；不同镐也有不同耐久和效率。
  - 观察要点：金属加工设施和角色装备构成工具升级的据点背景。系统参考图，未显示开采硬矿。
  - 来源：[Community game wiki](https://valheim.fandom.com/wiki/Pickaxes)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/892970/)（原图：`https://images.loopyhop.com/gameplayatlas/65c53f8426a9bd7a9d36ed03.jpg`）

**对比**

泰拉瑞亚把门槛映射到镐力数值；英灵神殿将工具等级与生物群系推进和维护成本结合。

**组合建议**

组合创意：新镐能采硬矿但噪声更大，开启资源的同时引来地下生物，使升级保留取舍。

**相关机制**：按矿层选择深度（`gathering-depth-targeting`，采集）；野外资源复访（`gathering-renewable-forage-route`，采集）；采集配额与收手判断（`gathering-gathering-quota`，采集）；埋藏资源线索（`gathering-hidden-deposit-clues`，采集）

**上手演练**

- 情境：你找到铁矿，但石镐无法开采，地图上还有能采的铜矿。
- 行动：你标记铁矿位置，先采铜并制造更合适的镐。
- 结果：回到同一处后，之前无效的攻击开始产出资源。
- 下一步：用新材料推进下一项制作，再寻找更高门槛的资源。

**小原型**

- 范围：small；交互：solo
- 第一步：做两种工具和两种矿点，显示不能开采的原因，并允许标记位置。
- 常见坑：工具层级太多会造成反复刷同样材料；先让每次升级带来清楚的新用途。
- 可观察的试玩问题：玩家遇到不可采矿点后，是否能自行找到升级目标并愿意回来？

---

## 资源探测高亮 · `gathering-resource-detection`

> 花费道具或基础设施，把寻找资源从盲搜变成定位。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/gathering-resource-detection/
- 标签：information, discovery, optimization

**规则**

玩家启动探测效果，使范围内某类资源被标记。标记减少搜索时间，却不自动解决路程、地形或危险；玩家仍要规划到达路线并采集。

**核心循环**

1. 确定缺少的资源
2. 启动探测
3. 规划到标记的路线
4. 采集并寻找下一点

**设计取舍**

- 先投入探测设施，还是凭地形经验直接找？
- 近处低产点和远处富集点，哪个更值得？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 覆盖范围 | 范围大节省盲搜，但过大时容易抹掉发现地形的乐趣。 |
| 使用成本 | 消耗品鼓励关键时刻使用；常驻设施促使建立采集据点。 |

**代表案例**

- **泰拉瑞亚**（Terraria）：洞穴探险药水让周围宝物和矿石高亮，效果有持续时间，适合把一次采矿安排在增益窗口内。
  - 观察要点：洞穴里的矿点与曲折通路说明定位后仍须规划接近路线。系统参考图，未显示洞穴探险药水效果。
  - 来源：[Official game wiki](https://terraria.wiki.gg/wiki/Spelunker_Potion)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/105600/)（原图：`https://images.loopyhop.com/gameplayatlas/3b55ff9aa76f1ccce2f6acf7.jpg`）
- **深海迷航**（Subnautica）：扫描室按选定资源搜索周围区域，玩家可结合 HUD 芯片显示目标位置；需要设施与能源支持。
  - 观察要点：海底基地设施体现固定据点与周围探索范围的关系。系统参考图，未显示扫描室资源高亮。
  - 来源：[Community game wiki](https://subnautica.fandom.com/wiki/Scanner_Room_(Subnautica))
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/264710/)（原图：`https://images.loopyhop.com/gameplayatlas/9489d1e568f2164713658905.jpg`）

**对比**

泰拉瑞亚让检测能力随角色短时移动；深海迷航让探测依附在基地与服务范围上。

**组合建议**

组合创意：探测器每次只显示矿脉方向，玩家在两个地点测量后交叉定位，再决定钻探路线。

**相关机制**：埋藏资源线索（`gathering-hidden-deposit-clues`，采集）；能力解锁旧路径（`exploration-ability-gates`，探索）；探索换取地图信息（`exploration-earned-map`，探索）；按矿层选择深度（`gathering-depth-targeting`，采集）

**上手演练**

- 情境：你缺铜矿，只剩一次探测机会；最近的山洞已经搜过。
- 行动：你到未知区域启动探测，查看亮起的矿点与通路。
- 结果：位置变明确了，但远处矿点仍可能被危险地形挡住。
- 下一步：先选可达且划算的点，采完后再决定是否补充探测资源。

**小原型**

- 范围：small；交互：solo
- 第一步：用遮蔽网格、固定探测半径和少量障碍，比较探测前后的路径选择。
- 常见坑：探测若同时自动寻路和自动采集，会抹去定位之后的判断空间。
- 可观察的试玩问题：探测给出多个点时，玩家是否比较路线成本，而非永远选画面上最近的一点？

---

## 体积式挖掘 · `gathering-volumetric-excavation`

> 资源不是一个按钮，而是埋在可改变地形里的体积。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/gathering-volumetric-excavation/
- 标签：spatial, creativity, precision

**规则**

玩家以工具移除一部分地形，逐步暴露或收取资源。工具影响的形状与大小决定开口、坡道和挖掘精度；挖掘也会改变之后的通行路线。

**核心循环**

1. 定位埋藏区域
2. 选择挖掘形状
3. 逐步移除地形
4. 收集并整理出口

**设计取舍**

- 大范围快速挖开，还是细挖保护通路与目标？
- 从上方直挖，还是多花时间做可返回的坡道？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 工具作用范围 | 大范围提高吞吐量但降低精确度；小范围强化空间规划。 |
| 地形回填能力 | 能回填鼓励试验；不可逆地形让玩家更谨慎。 |

**代表案例**

- **无人深空**（No Man's Sky）：地形操纵器可以挖掘埋藏资源，并有多种地形编辑模式；开采同时改变地表。
  - 观察要点：行星地表的起伏与资源植被构成挖掘环境。系统参考图，不是挖掘前后对照。
  - 来源：[Developer documentation](https://www.nomanssky.com/atlas-rises-update/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/275850/)（原图：`https://images.loopyhop.com/gameplayatlas/9fa9c8bc9a6d0c3cdbd997dd.jpg`）
- **异星探险家**（ASTRONEER）：地形工具吸取、增加或平整地形，玩家通过塑造空间探索行星和获取资源。
  - 观察要点：地下洞穴、资源与车辆展示需要塑造通路的采集空间。系统参考图。
  - 来源：[Official store](https://store.steampowered.com/app/361420/ASTRONEER/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/361420/)（原图：`https://images.loopyhop.com/gameplayatlas/2f7a59f15816a53f3c19efc9.jpg`）

**对比**

无人深空将挖掘嵌入扫描与矿床开采；异星探险家让造坡、挖洞与日常移动紧密交织。

**组合建议**

组合创意：矿脉旁有脆弱遗迹，玩家需要用小刷头开安全隧道，大刷头虽快却可能损坏考古线索。

**相关机制**：模块吸附拼装（`building-modular-snapping`，建造）；地形塑造（`building-terrain-shaping`，建造）；垂直空间叠建（`building-vertical-stacking`，建造）；埋藏资源线索（`gathering-hidden-deposit-clues`，采集）

**上手演练**

- 情境：一团矿体埋在坡内，直接向下挖虽然快，却可能难以爬回来。
- 行动：你从侧面挖出斜坡通道，再沿矿体逐步扩大开口。
- 结果：资源被取走，留下的空洞也真实改变了通行地形。
- 下一步：检查出口还能走，再继续挖下一段矿体。

**小原型**

- 范围：large；交互：solo
- 第一步：先做一小块可挖体素、单一工具与碰撞更新，验证挖后能通行；暂不做无限世界。
- 常见坑：连续地形重建、碰撞、存档体积和碎块表现都可能成为大工程，应逐项验证。
- 可观察的试玩问题：玩家能否有意挖出可返回的通路，且反复挖掘后不出现穿地或卡住？

---

## 氧气采集预算 · `gathering-oxygen-gathering`

> 每多拿一件东西，都在压缩安全返程时间。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/gathering-oxygen-gathering/
- 标签：risk, time, planning

**规则**

水下或无空气区域的采集持续消耗氧气。玩家在目标价值、往返距离和剩余氧气之间权衡，必须及时回到补给点；升级供氧装备改变能触及的采集半径。

**核心循环**

1. 补满氧气并选路线
2. 沿路采集
3. 预留返程余量
4. 返回补氧

**设计取舍**

- 继续搜一个角落，还是带着已有收获安全返回？
- 多带氧气设备，是否挤占其他装备选择？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 消耗速度 | 快消耗制造短促往返；慢消耗允许长路线但降低紧迫感。 |
| 补氧点密度 | 密集补给降低迷路惩罚；稀疏补给强调路线记忆。 |

**代表案例**

- **深海迷航**（Subnautica）：离开空气环境后氧气会下降，玩家必须返回水面、载具或供氧设施；氧气瓶扩展潜水活动时间。
  - 观察要点：角色在海底持工具活动，周围地形决定回到安全供氧点的路线。系统参考图，未显示氧气减少过程。
  - 来源：[Community game wiki](https://subnautica.fandom.com/wiki/Oxygen)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/264710/)（原图：`https://images.loopyhop.com/gameplayatlas/a2c1b573f51b8daefcbfb462.jpg`）
- **潜水员戴夫**（DAVE THE DIVER）：潜水期间氧气既限制探索也会受到攻击影响，玩家需要携带收获及时返回；装备升级扩展探索能力。
  - 观察要点：水下断崖和高差让一次潜水需要在多个深度间往返。系统参考图，未显示氧气结算。
  - 来源：[Official store](https://store.steampowered.com/app/1868140/DAVE_THE_DIVER/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1868140/)（原图：`https://images.loopyhop.com/gameplayatlas/c6c8a00795e9d700b74588c7.jpg`）

**对比**

深海迷航强调三维返程导航与移动供氧点；戴夫把氧气同时接到受伤压力与单次出海收获上。

**组合建议**

组合创意：海藻能临时补氧但也是订单材料，采下后吃掉保命还是带回出售成为途中决策。

**相关机制**：按矿层选择深度（`gathering-depth-targeting`，采集）；采集配额与收手判断（`gathering-gathering-quota`，采集）；野外资源复访（`gathering-renewable-forage-route`，采集）；拆解环境回收（`gathering-salvage-dismantling`，采集）

**上手演练**

- 情境：氧气还剩40秒，回补给点要20秒，旁边一处矿要花10秒采。
- 行动：你只采这一处，放弃更远的资源，并立刻返程。
- 结果：带回了材料，也留下少量余量应对绕路。
- 下一步：补满氧气后，用已知路线重新安排下一趟半径。

**小原型**

- 范围：small；交互：solo
- 第一步：先做节点地图、固定行动耗氧和一个补给点，把返程消耗清楚显示。
- 常见坑：隐藏返程成本或氧气变化会制造突兀死亡；先让玩家能判断自己为何冒险。
- 可观察的试玩问题：剩余氧气变少时，玩家是否主动放弃眼前收益，且能解释安全余量？

---

## 采集配额与收手判断 · `gathering-gathering-quota`

> 数量目标已经达成，接下来这一镐还值不值得？

- 原站：https://gameplayatlas.loopyhop.com/mechanic/gathering-gathering-quota/
- 标签：risk, planning, optimization

**规则**

采集目标以所需数量和进度计数器明确反馈。达标后玩家可以停止采集、返程交付或启动撤离，也可以继续获取额外材料；关键取舍是下一份收获是否值得剩余时间与补给。

**核心循环**

1. 确定目标数量
2. 采集并观察计数
3. 确认配额达成
4. 继续采集或收手返程

**设计取舍**

- 达标后，眼前额外资源的价值能抵偿绕路和消耗吗？
- 剩余时间与补给够拿下一处资源再返回吗？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 配额大小 | 小配额让玩家频繁决定是否收手；大配额强调连续采集路线与补给规划。 |
| 额外资源价值 | 超额收获仍有用会鼓励继续采集；价值低则促使达标后尽快返回。 |

**代表案例**

- **深岩银河**（Deep Rock Galactic）：采矿远征要求收集规定数量的墨菱石（Morkite），达标后可以启动撤离；返回空降舱的途中仍要应对危险。
  - 观察要点：矿物分布在洞壁与洞穴路径旁，团队需要决定先采哪一区。系统参考图，未显示墨菱石配额。
  - 来源：[Official game wiki](https://deeprockgalactic.wiki.gg/wiki/Mining_Expedition)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/548430/)（原图：`https://images.loopyhop.com/gameplayatlas/e4a00a31581330fef2016e14.jpg`）
- **星露谷物语**（Stardew Valley）：资源收集委托记录接单后新获得的矿石等数量；达标后可停采并找委托人完成任务，也可继续为自己的需求收集材料。
  - 观察要点：矿井里的矿点、岩石与敌人共享有限空间。系统参考图，未显示采集委托计数器。
  - 来源：[Official game wiki](https://stardewvalleywiki.com/Quests#Help_Wanted_Quests)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/413150/)（原图：`https://images.loopyhop.com/gameplayatlas/16f2832912b9bffa03d6a3e6.jpg`）

**对比**

深岩银河达标后要决定何时呼叫撤离，再穿越洞穴返回；星露谷的采集计数达标后可结束这项工作，把剩余体力用于别的日程。

**组合建议**

组合创意：探险队要带回三种矿各一份，达标后地图仍留有可见富矿；玩家选择安全回营，或消耗备用氧气带回升级材料。

**相关机制**：按矿层选择深度（`gathering-depth-targeting`，采集）；氧气采集预算（`gathering-oxygen-gathering`，采集）；拆解环境回收（`gathering-salvage-dismantling`，采集）；采集反哺续航（`gathering-supply-mining`，采集）

**上手演练**

- 情境：任务要10块矿，你刚好集齐，但岔路里还有一处高价值矿。
- 行动：你比较剩余补给与返程距离，决定先带着已完成的任务撤回。
- 结果：任务能稳定兑现，额外收益则被主动放弃。
- 下一步：下次准备更多补给，再决定是否尝试超额采集。

**小原型**

- 范围：small；交互：solo
- 第一步：做一个明确数量目标、两个额外资源点和不断缩减的行动预算。
- 常见坑：若达标后继续采没有任何风险或成本，“是否收手”就只剩假选择。
- 可观察的试玩问题：用两种不同返程风险测试，看玩家是否会在同样达标时做出不同选择。

---

## 采集反哺续航 · `gathering-supply-mining`

> 途中补充继续采集所需的弹药、能源或生命。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/gathering-supply-mining/
- 标签：economy, risk, optimization

**规则**

部分资源不直接作为最终目标，而是转化为持续行动所需的补给。玩家在推进目标与维持工具、队伍续航之间切换；补给过少会迫使行动提前结束。

**核心循环**

1. 检查续航缺口
2. 寻找补给资源
3. 消耗资源恢复能力
4. 继续目标采集

**设计取舍**

- 眼前就有目标资源，要不要先绕路补给？
- 备用补给攒到多少才足够，何时变成无效囤积？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 补给转换率 | 高转换率降低维护频率；低转换率可能让玩家一直在为采集而采集。 |
| 资源分布重叠 | 补给与目标重叠使流程顺滑；分离分布制造明确路线取舍。 |

**代表案例**

- **深岩银河**（Deep Rock Galactic）：硝石可用于呼叫补给舱，恢复队伍弹药与状态；即使不是本次任务的目标矿物，也需要关注。
  - 观察要点：不同矿物分布在通行空间周围，补给资源与目标资源都需要绕路采集。系统参考图，未显示补给兑换。
  - 来源：[Official game wiki](https://deeprockgalactic.wiki.gg/wiki/Nitra)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/548430/)（原图：`https://images.loopyhop.com/gameplayatlas/e4a00a31581330fef2016e14.jpg`）
- **无人深空**（No Man's Sky）：采矿光束需要能源，碳等材料可用于补充其能量；采集工具因此依赖沿途资源维持工作。
  - 观察要点：可采集植被与地表资源是行星工具续航的物资背景。系统参考图，未显示采矿光束充能。
  - 来源：[Community game wiki](https://nomanssky.fandom.com/wiki/Mining_Beam)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/275850/)（原图：`https://images.loopyhop.com/gameplayatlas/9fa9c8bc9a6d0c3cdbd997dd.jpg`）

**对比**

深岩银河让补给资源服务整个团队的战斗续航；无人深空让燃料直接闭合采矿工具的能量循环。

**组合建议**

组合创意：采矿车用低级矿作燃料，高级矿负责收益；玩家可以临时烧掉货物自救，但会压低利润。

**相关机制**：采集配额与收手判断（`gathering-gathering-quota`，采集）；拆解环境回收（`gathering-salvage-dismantling`，采集）；副产物消纳与回流（`automation-byproduct-loop`，自动化）；电力供需平衡（`automation-power-budget`，自动化）

**上手演练**

- 情境：工具电量快用完，目标矿在前方，旁边能找到充电材料。
- 行动：你暂时绕去采充电材料，补满工具后再回到目标。
- 结果：这次没有直接推进任务，却延长了可持续工作的时间。
- 下一步：每隔一段路检查余量，避免到目标面前才断电。

**小原型**

- 范围：small；交互：solo
- 第一步：做目标矿与能源矿两类节点、一个电量条和明确的采矿耗能。
- 常见坑：补能过程若消耗比产出还大又没有替代路径，会形成无法恢复的死循环。
- 可观察的试玩问题：玩家能否提前补能，并根据距离选择带多少储备，而非总被耗尽提示赶着走？

---

## 埋藏资源线索 · `gathering-hidden-deposit-clues`

> 读懂地表痕迹，再挖出藏在下面的收获。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/gathering-hidden-deposit-clues/
- 标签：information, discovery, spatial

**规则**

埋藏物会在地面或岩壁留下可见痕迹，例如虫纹、碎晶或透出的光。玩家先识别线索，再用合适工具挖掘；线索可能精确指向一格，也可能只圈定一块需要试挖的区域，物品在出土后揭晓。

**核心循环**

1. 发现表面痕迹
2. 判断位置与适用工具
3. 挖开标记处或周围岩层
4. 取出并确认收获

**设计取舍**

- 是否为这条线索偏离当前路线，尤其在时间或背包余量有限时？
- 线索指向精确一格，还是需要根据光和碎屑重新判断挖掘方向？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 线索精度 | 精确标记偏效率；散布线索要求玩家形成空间判断。 |
| 试挖成本 | 低成本鼓励探索；高成本让每次定位更慎重。 |

**代表案例**

- **深岩银河**（Deep Rock Galactic）：点位萃取的水晶藏在岩壁内部，外部的蓝色碎晶与光线帮助定位；挖出后还要把大块矿物送回。
  - 观察要点：观察矿晶与岩壁的空间关系；本图是采集系统参考，不声称显示水晶埋藏线索。
  - 来源：[Official game wiki](https://deeprockgalactic.wiki.gg/wiki/Point_Extraction)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/548430/)（原图：`https://images.loopyhop.com/gameplayatlas/e4a00a31581330fef2016e14.jpg`）
- **星露谷物语**（Stardew Valley）：远古斑点以像虫子、茎或细枝的地表痕迹出现，用锄头挖掘保证获得物品；可能产物取决于地点等条件，并非每次都是古物。
  - 观察要点：铁路区域的地面与路径提供巡视可挖点的户外场景。系统参考图，未标示或确认画面中的远古斑点。
  - 来源：[Official game wiki](https://stardewvalleywiki.com/Artifact_Spot)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/413150/)（原图：`https://images.loopyhop.com/gameplayatlas/28a3e2464918160ce464222e.jpg`）

**对比**

深岩银河用一簇碎晶与光圈定埋藏区域，还要判断向内挖多深；星露谷的痕迹精确指向一格，主要悬念变成挖出什么。

**组合建议**

组合创意：矿物会改变附近植物颜色，玩家先学习对应关系，再用植被分布反推地下矿脉。

**相关机制**：资源探测高亮（`gathering-resource-detection`，采集）；能力解锁旧路径（`exploration-ability-gates`，探索）；探索换取地图信息（`exploration-earned-map`，探索）；按矿层选择深度（`gathering-depth-targeting`，采集）

**上手演练**

- 情境：岩壁有一片发亮碎晶，附近其他墙面没有类似痕迹。
- 行动：你朝碎晶较密的位置试挖一层，再看线索如何变化。
- 结果：矿物出土或光线更明显，告诉你方向是否正确。
- 下一步：取出矿物后记住这类痕迹，继续识别下一个目标。

**小原型**

- 范围：small；交互：solo
- 第一步：先用二维格子做表面痕迹、埋藏目标与逐格挖开，让线索和距离有稳定关系。
- 常见坑：线索和奖励若没有稳定关系，玩家会退回全图乱挖。
- 可观察的试玩问题：看过一次示例后，玩家能否在新区域指出值得挖的位置并说明线索？

---

## 拆解环境回收 · `gathering-salvage-dismantling`

> 把已经有用途的物件拆成材料，获得资源也失去设施。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/gathering-salvage-dismantling/
- 标签：economy, risk, planning

**规则**

玩家拆解家具、建筑或废弃设备，获得其中一部分材料。拆解耗时并移除原物件；要比较眼前材料需求与对象未来用途，而不能把所有东西视为免费矿点。

**核心循环**

1. 检查可拆对象
2. 比较材料与原用途
3. 选择工具并拆解
4. 把材料投入新用途

**设计取舍**

- 拆掉庇护所的家具换燃料，是否破坏了以后返回的价值？
- 保留设施等待使用，还是立即回收解燃眉之急？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 材料返还比例 | 高返还鼓励迁移和重建；低返还让拆除更有重量。 |
| 拆解耗时 | 长耗时把天气与敌人风险带进决策；瞬间拆解更偏建设便利。 |

**代表案例**

- **漫漫长夜**（The Long Dark）：家具、衣物等物品可拆为木料、布料等材料；部分对象需要工具并消耗时间，期间仍有生存压力。
  - 观察要点：陈旧家具和室内物资提示回收的环境来源；并非所有可见物件都能拆解。系统参考图。
  - 来源：[Community game wiki](https://thelongdark.fandom.com/wiki/Harvesting)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/305620/)（原图：`https://images.loopyhop.com/gameplayatlas/dee91c6bdc19a4f7f055c5b1.jpg`）
- **饥荒联机版**（Don't Starve Together）：锤子能拆除许多建筑并回收部分材料，也会失去该建筑的功能；适合搬迁或重整营地。
  - 观察要点：围墙、营火与营地设施是玩家已投入的建设资源；拆解意味着重新分配。系统参考图，未显示锤击。
  - 来源：[Community game wiki](https://dontstarve.wiki.gg/wiki/Hammer/DST)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/322330/)（原图：`https://images.loopyhop.com/gameplayatlas/5914ea5e818f273420f48390.jpg`）

**对比**

漫漫长夜侧重有限环境存量与应急物资；饥荒把回收放进玩家自己建造和搬迁的循环。

**组合建议**

组合创意：废船的门能拆成钢板，但拆门会打通怪物路线；每次回收同时重写关卡安全性。

**相关机制**：按矿层选择深度（`gathering-depth-targeting`，采集）；采集配额与收手判断（`gathering-gathering-quota`，采集）；氧气采集预算（`gathering-oxygen-gathering`，采集）；采集反哺续航（`gathering-supply-mining`，采集）

**上手演练**

- 情境：避难屋里有一张可睡觉的床，你急需木材修好门。
- 行动：你先检查其他可拆物，只在材料仍不足时考虑拆床。
- 结果：拆下的材料能修门，但原物件的功能随之失去。
- 下一步：危机解除后，重新安排失去的休息或储物功能。

**小原型**

- 范围：small；交互：solo
- 第一步：做3件用途不同的设施、固定拆解收益和一个急迫材料需求，先不用破碎物理。
- 常见坑：如果所有可拆物都是无用垃圾，取舍会退化为清场收集；保留一部分真实用途。
- 可观察的试玩问题：材料不足时，玩家是否比较被拆物未来用途，而不只按产出最高排序？

---

## 野外资源复访 · `gathering-renewable-forage-route`

> 记住资源何时回来，把地图变成有节奏的采集路线。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/gathering-renewable-forage-route/
- 标签：time, planning, discovery

**规则**

野外资源被采集后会在规则允许时再生，位置或刷新范围可被玩家记住。玩家根据再生周期和移动成本安排复访，避免过早空跑或错过季节性的高产期。

**核心循环**

1. 记录有效采集点
2. 收集当前产出
3. 等待或做其他事
4. 按周期复访

**设计取舍**

- 固定巡回路线可靠，还是去未探索区域寻找更好点位？
- 现在去少拿一点，还是等多个点同时成熟再出发？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 再生周期 | 固定周期容易形成计划；波动周期增加路线冗余需求。 |
| 季节依赖 | 强季节性迫使换路线和储备；常年刷新更适合稳定日常。 |

**代表案例**

- **饥荒联机版**（Don't Starve Together）：浆果丛采摘后需要时间重新生长，季节条件影响产出；玩家可以把野外点位或移植丛纳入补给路线。
  - 观察要点：资源密集的植被区域说明记住地点可以降低下次采集的搜索成本。系统参考图，未显示野生浆果再生。
  - 来源：[Community game wiki](https://dontstarve.wiki.gg/wiki/Berry_Bush/DST)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/322330/)（原图：`https://images.loopyhop.com/gameplayatlas/821aa48e0bea2aae34714e4a.jpg`）
- **星露谷物语**（Stardew Valley）：野外拾取物会按季节和区域出现，玩家可安排巡回采集；并非每件物品都在原位置按固定天数复活。
  - 观察要点：冬季场景显示季节会改变环境与可寻找的资源背景。系统参考图，未显示刷新过程。
  - 来源：[Official game wiki](https://stardewvalleywiki.com/Foraging)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/413150/)（原图：`https://images.loopyhop.com/gameplayatlas/ada871a0428421bfa10bed4f.jpg`）

**对比**

饥荒有容易记住的持久资源节点；星露谷更多是对区域刷新与季节品种的巡查。

**组合建议**

组合创意：商人每三天经过一次，野果两天成熟一次；玩家调整巡回路线让鲜果恰好赶上收购日。

**相关机制**：按矿层选择深度（`gathering-depth-targeting`，采集）；氧气采集预算（`gathering-oxygen-gathering`，采集）；采集工具门槛（`gathering-tool-hardness`，采集）；限时委托交付（`commerce-timed-contracts`，商业与贸易）

**上手演练**

- 情境：林中三个采集点恢复时间不同，其中一个昨天刚采过。
- 行动：你先去已恢复的两个点，把第三个留到明天顺路拜访。
- 结果：减少一次空跑，采集记录更新了下次可用时间。
- 下一步：结合新任务调整巡回路线，避免固定路线变成惯性。

**小原型**

- 范围：small；交互：solo
- 第一步：用三个地图节点、不同恢复周期和行程成本，给玩家简单的上次采集记录。
- 常见坑：所有节点同周期同产量时容易只剩每日打卡，先制造路线与周期的交叉。
- 可观察的试玩问题：改变一个点的恢复周期后，玩家是否调整访问顺序并减少空跑？

---

## 按矿层选择深度 · `gathering-depth-targeting`

> 去更深不一定更好，先确定你缺哪一种矿。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/gathering-depth-targeting/
- 标签：planning, risk, discovery

**规则**

不同深度或地层有不同资源分布与危险组合。玩家根据配方缺口选目标层，再在时间、补给与撤退距离约束下开采；层级信息把单纯深入变成有目的的路线选择。

**核心循环**

1. 确定所需矿物
2. 选择对应地层
3. 抵达并开采
4. 按剩余补给返回

**设计取舍**

- 为稀有矿深入，还是留在浅层完成当前升级？
- 寻找通往下一层的入口，会不会错过当前最需要的矿？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 分布重叠度 | 重叠少使地层知识更重要；重叠多允许随意探索也有收获。 |
| 返程便利度 | 快捷返回降低深入风险；长距离回撤要求提前留余量。 |

**代表案例**

- **星露谷物语**（Stardew Valley）：矿井不同楼层段的矿石与敌人有所区别，玩家可用已解锁电梯层返回特定区域，针对铜、铁或金等需求安排采集。
  - 观察要点：矿井中的围岩、矿点与木质通道给出目标地层的实际场景。系统参考图，未显示楼层分布表。
  - 来源：[Official game wiki](https://stardewvalleywiki.com/The_Mines)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/413150/)（原图：`https://images.loopyhop.com/gameplayatlas/16f2832912b9bffa03d6a3e6.jpg`）
- **泰拉瑞亚**（Terraria）：地下、洞穴与不同生物群系中的资源分布不同，硬模式矿物还受生成条件影响；玩家需要选择适合目标矿的区域。
  - 观察要点：地底熔岩环境与上层洞穴形成明显区别，深入会改变危险与资源背景。系统参考图。
  - 来源：[Official game wiki](https://terraria.wiki.gg/wiki/Ores)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/105600/)（原图：`https://images.loopyhop.com/gameplayatlas/60d2c6e96e95975f2976ab87.jpg`）

**对比**

星露谷用编号楼层与电梯降低重复抵达成本；泰拉瑞亚让玩家在连续地形里自己建立通道和深度认知。

**组合建议**

组合创意：电梯只能设三个停靠层，玩家依据近期制造计划选择固定物流站，换站又需要时间成本。

**相关机制**：采集配额与收手判断（`gathering-gathering-quota`，采集）；氧气采集预算（`gathering-oxygen-gathering`，采集）；野外资源复访（`gathering-renewable-forage-route`，采集）；拆解环境回收（`gathering-salvage-dismantling`，采集）

**上手演练**

- 情境：你缺铜做当前升级，铜在浅层；深层虽更贵，却主要产铁。
- 行动：你留在浅层采够铜，暂时放弃继续向下找入口。
- 结果：这一趟满足了配方缺口，还节省了深层返程补给。
- 下一步：升级完成后，按下一份材料需求重新选层。

**小原型**

- 范围：small；交互：solo
- 第一步：做三层矿区选择页，列出主要资源、危险与返程成本，用目标配方驱动选择。
- 常见坑：若深层对所有目标都更优，选层会失去意义；不同材料需要保留各自目的地。
- 可观察的试玩问题：把目标配方从铜改成铁，玩家是否能据此换层，而非一直追求最深处？

---
