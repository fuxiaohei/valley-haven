# 分配与博弈（allocation）

> 公共资源、行动位、区域控制与先后手分配。

共 8 条机制。数据来自 [Gameplay Atlas](https://gameplayatlas.loopyhop.com/)，中文内容取自原站 `catalog.json`。

---

## 按顺序从公共池选走一个 · `allocation-public-pick`

> 自己拿走的东西，也会从别人的选择里消失。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/allocation-public-pick/
- 标签：planning, information

**规则**

所有人面对同一批公开物品，轮到自己时选走一个，再从剩下的内容继续选择。玩家既考虑自身需要，也观察别人最缺什么；先选的优势、后选时的剩余物与补货时机共同改变价值。

**核心循环**

1. 查看公共选项
2. 比较自己与他人的需要
3. 选走一个并更新余量
4. 根据剩余内容调整计划

**设计取舍**

- 先拿最适合自己的，还是先拿对手只差的那一件？
- 某个普通选项很多，是否可以留到下一次再拿？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 补货频率 | 每人选择后立即补货减弱抢夺，整轮结束才补货强化先后顺序。 |
| 选择约束 | 放置或使用条件会让同一件物品对不同玩家价值不同。 |

**代表案例**

- **璀璨玻璃**（Sagrada）：轮到玩家时从公共骰池选一个骰子，放进自己符合颜色、点数与相邻限制的位置；被取走的骰子不再供别人选择。
  - 观察要点：系统参考图：彩色骰子、公共骰池、彩窗盘面与轮次轨道同屏显示。
  - 来源：[Official rulebook — Floodgate Games](https://floodgategames.com/Sagrada/Sagrada-Rules-Floodgate-Games-SA01.pdf)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/965590/Sagrada/)（原图：`https://images.loopyhop.com/gameplayatlas/b31019bcaaa24c937cd30975.jpg`）
- **云顶之弈**（Teamfight Tactics）：共享选秀让玩家从公共英雄中取得一个，英雄附带的装备也参与取舍；被领走的目标不再留给后续选择者。
  - 观察要点：系统参考图：棋盘上的单位与备战席可见；商店、利息与公共选秀面板没有显示。
  - 来源：[Official developer design article — Riot Games](https://teamfighttactics.leagueoflegends.com/en-au/news/dev/dev-design-pillars-of-tft/)
  - 图片出处：[游戏商店/官方页面](https://teamfighttactics.leagueoflegends.com/en-au/news/dev/dev-design-pillars-of-tft/)（原图：`https://images.loopyhop.com/gameplayatlas/8767fc69084fcbecfbc642db.jpg`）

**对比**

璀璨玻璃是逐个回合选骰并立即放置；云顶之弈的共享选秀按释放顺序竞争，价值还包含英雄与装备的组合。

**组合建议**

组合提案：战斗奖励改为全队公开轮选，选到的牌进入个人牌组；需要提前判断队友会拿走哪张，保留第二方案。

**相关机制**：我选行动，其他人也能跟着做（`allocation-follow-phase`，分配与博弈）；用人数争夺区域控制（`allocation-area-majority`，分配与博弈）；抢先拿到公共目标奖励（`allocation-public-goal-race`，分配与博弈）；从共享库存购买单位（`allocation-shared-stock`，分配与博弈）

**上手演练**

- 情境：三人面对两把剑和一面盾，你的队伍缺防护，对手也只有攻击装备。
- 行动：先拿唯一的盾。
- 结果：自己补足防护，对手只能从两把剑中选择。
- 下一步：下一轮对手可能优先抢防具，你要观察新池再决定。

**小原型**

- 范围：small；交互：competitive
- 第一步：用三名本地玩家、六张公开牌与两个不同收集目标做一轮轮选。
- 常见坑：不要让所有玩家永远按同一张强度表拿牌。
- 可观察的试玩问题：玩家是否会查看别人的需求，并因此改变自己的选择？

---

## 派人占住一次行动位置 · `allocation-worker-placement`

> 先去的位置能做事，也会暂时挡住别人。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/allocation-worker-placement/
- 标签：planning, economy

**规则**

玩家把有限工人放到公开行动位，支付要求并获得效果；多数位置被占后本轮不能再放人。玩家要安排先后顺序，既完成自己的计划，也判断哪个位置等不到下一次；轮末收回工人后重新争夺。

**核心循环**

1. 查看空位与行动条件
2. 派一个工人执行行动
3. 位置被占，更新备选方案
4. 收回工人开始下一轮

**设计取舍**

- 先拿资源再建造，还是先抢快被占的关键行动？
- 为阻止对手占一个自己收益较低的位置，划算吗？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 每轮工人数 | 工人越少，每次占位越像不可回头的承诺。 |
| 位置容量 | 允许多人但提高后续成本，可缓和完全被堵死的挫败。 |

**代表案例**

- **沙丘：帝国**（Dune: Imperium）：打出的牌决定特工可去哪些地点，特工通常不能进入已有特工的地点；手牌限制与占位竞争一起决定行动顺序。
  - 观察要点：系统参考图：共享棋盘上可见行动地点、资源与阵营影响力信息。
  - 来源：[Official rulebook — Dire Wolf Digital](https://www.direwolfdigital.com/assets/dune/DUNE_IMPERIUM_Rules_2020_10_26.pdf)
  - 图片出处：[游戏商店/官方页面](https://www.pcgamer.com/games/board-games/much-loved-board-game-dune-imperium-has-a-digital-version-now-and-its-getting-rave-response/)（原图：`https://images.loopyhop.com/gameplayatlas/bfe930ebb27773abdd537450.jpg`）
- **深水城领主**（D&D Lords of Waterdeep）：玩家把特工派往建筑的行动格获得收益，已占用格通常不能重复进入；部分任务或卡牌明确提供例外。
  - 观察要点：系统参考图：城市棋盘上打开了阴谋牌窗口；这张图没有展示完整的工人放置过程。
  - 来源：[Official rules FAQ — Wizards of the Coast](https://dnd-support.wizards.com/hc/en-us/articles/360000998123-Lords-of-Waterdeep)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/644390/DD_Lords_of_Waterdeep/)（原图：`https://images.loopyhop.com/gameplayatlas/3eeca496c3454179542f63c5.jpg`）

**对比**

沙丘还用手牌限制可去地点；深水城的建筑与特殊效果改变可用位置和占位例外。

**组合建议**

组合提案：建筑材料与施工许可分别占行动位，玩家须先排好施工顺序，同时准备关键位置被抢后的替代工程。

**相关机制**：用人数争夺区域控制（`allocation-area-majority`，分配与博弈）；我选行动，其他人也能跟着做（`allocation-follow-phase`，分配与博弈）；抢先拿到公共目标奖励（`allocation-public-goal-race`，分配与博弈）；按顺序从公共池选走一个（`allocation-public-pick`，分配与博弈）

**上手演练**

- 情境：你有两名工人，建桥需要木材；伐木位和造桥位都只剩一个空位。
- 行动：先占伐木位。
- 结果：得到木材，但对手随后占了造桥位。
- 下一步：改做仓库，或把木材留到下轮抢先造桥。

**小原型**

- 范围：small；交互：competitive
- 第一步：三名本地玩家各两枚工人，五个固定行动位，只做一轮占位与回收。
- 常见坑：过多访问条件和例外会掩盖占位的基本冲突。
- 可观察的试玩问题：关键位置被占后，玩家能否马上理解原因并找到备选行动？

---

## 用人数争夺区域控制 · `allocation-area-majority`

> 多放一个单位，可能就改变一整片区域的归属。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/allocation-area-majority/
- 标签：spatial, planning

**规则**

各方往同一区域投入可计数的单位或标记，在指定时点比较数量决定控制权或奖励。玩家要在多个区域分配有限力量，避免过量投入，也防止领先被刚好超过；平局如何处理必须明确。

**核心循环**

1. 比较各区的投入数量
2. 增援或连接到目标区域
3. 结算领先与归属
4. 根据新局势转移投入

**设计取舍**

- 把领先从一人扩大到两人，还是去争另一个空区？
- 继续追赶已落后的地区，还是放弃并保住其他收益？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 结算时点 | 持续判定强化即时控制，阶段结算强化临近结算的反超。 |
| 平局规则 | 无人控制、共享奖励与特定阵营胜出会产生不同争夺门槛。 |

**代表案例**

- **茂林源记**（Root）：通常由战士与建筑合计最多的一方统治空地；一般平局无人统治，飞鹰王朝等明确规则会改变平局结果。
  - 观察要点：系统参考图：选中的林地空地中可见建筑与单位，手牌位于画面下方。
  - 来源：[Official rules — Leder Games](https://rules.ledergames.com/?locale=en-US&printing=p1&product=root)
  - 图片出处：[游戏商店/官方页面](https://www.direwolfdigital.com/root/)（原图：`https://images.loopyhop.com/gameplayatlas/6b85bcaea08c0ed8947d17aa.webp`）
- **卡卡颂**（Carcassonne - Tiles & Tactics）：不同玩家先分别占据的城市可以随着板块连接而合并，完成时按随从多数结算；人数并列最多者都得到该地形的完整分数。
  - 观察要点：系统参考图：拼接地图上可见城市、道路、草地与随从。
  - 来源：[Community rules reference — Carcassonne](https://carcassonne.fandom.com/wiki/City)
  - 图片出处：[游戏商店/官方页面](https://pixelcard.gg/product/carcassonne-2/)（原图：`https://images.loopyhop.com/gameplayatlas/2b72da72d089cc78f43bd11c.jpg`）

**对比**

茂林源记的统治还影响移动与行动资格；卡卡颂把多数竞争与地形合并、完工结算联系起来。

**组合建议**

组合提案：设施的服务范围产生影响力，但同一区域的服务名额归覆盖最多的一方，迫使玩家比较巩固旧区与开拓新区。

**相关机制**：我选行动，其他人也能跟着做（`allocation-follow-phase`，分配与博弈）；抢先拿到公共目标奖励（`allocation-public-goal-race`，分配与博弈）；按顺序从公共池选走一个（`allocation-public-pick`，分配与博弈）；抢占路段改变对手通路（`allocation-route-denial`，分配与博弈）

**上手演练**

- 情境：北区双方各两枚标记，南区你有一枚、对手没有。
- 行动：把新标记投到北区。
- 结果：以三比二获得北区领先。
- 下一步：对手还能增援，决定下一枚用于守北区还是扩大南区。

**小原型**

- 范围：small；交互：competitive
- 第一步：三个区域、每人六枚标记和一个固定结算回合，用颜色块即可。
- 常见坑：必须让当前数量、领先者与结算时点同时可见。
- 可观察的试玩问题：玩家是否会停止给已稳占的区域加人，转去争新的区域？

---

## 抢占路段改变对手通路 · `allocation-route-denial`

> 一段路既能帮自己连接，也能让别人被迫绕远。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/allocation-route-denial/
- 标签：spatial, risk

**规则**

地图上的路段或路口具有排他占用规则，玩家抢先建立连接或据点后，别人不能再用同一位置延伸。玩家在完成自己的路线与封住关键通路之间取舍；绕行距离、剩余入口和建设成本给出后果。

**核心循环**

1. 寻找必要通路与替代路径
2. 支付资源抢占路段或节点
3. 更新双方可延伸范围
4. 绕行或抢下一处缺口

**设计取舍**

- 先铺最短路线，还是先拿对手也需要的狭窄连接？
- 绕路成本已经很高，还要完成原目标吗？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 替代路线数量 | 只有一条通路会放大先手，多个绕行选择更利于补救。 |
| 占用持续时间 | 永久占用强调提前判断，临时封锁更强调时机。 |

**代表案例**

- **铁路环游：经典版**（Ticket to Ride: Classic Edition）：每条具体路段只能被一名玩家占据，抢先铺车会使别人无法再使用该路段完成自己的连接；平行路线另有玩家人数限制。
  - 观察要点：系统参考图：地图上标出不同颜色的铁路，旁边显示车票与手牌。
  - 来源：[Primary research — formal model of Ticket to Ride route rules](https://arxiv.org/abs/2511.08441)
  - 图片出处：[游戏商店/官方页面](https://hot.game/en/game/Ticket-to-Ride)（原图：`https://images.loopyhop.com/gameplayatlas/a15c4300f9be1e10843fa444.jpg`）
- **卡坦岛宇宙**（Catan Universe）：每条边只能建一条道路，且对手的定居点会阻止自己的道路从该路口继续延伸，抢占位置会改变可扩张空间。
  - 观察要点：系统参考图：六边形地图上可见道路、村落与资源信息。
  - 来源：[Official base-game rules — CATAN](https://www.catan.com/sites/default/files/2021-06/catan_base_rules_2020_200707.pdf)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/544730/Catan_Universe/)（原图：`https://images.loopyhop.com/gameplayatlas/1930628c1802af93f177d6d4.jpg`）

**对比**

铁路环游主要排他占用边；卡坦岛还通过定居点封住路口，因此节点与路段的价值不同。

**组合建议**

组合提案：自动贸易车队只能沿己方连接运行，对手抢占要道后必须重新编排路线，比较绕路运费与开辟新口岸。

**相关机制**：用人数争夺区域控制（`allocation-area-majority`，分配与博弈）；我选行动，其他人也能跟着做（`allocation-follow-phase`，分配与博弈）；抢先拿到公共目标奖励（`allocation-public-goal-race`，分配与博弈）；按顺序从公共池选走一个（`allocation-public-pick`，分配与博弈）

**上手演练**

- 情境：矿山与港口之间有一条两段捷径和一条四段绕路。
- 行动：花资源先占捷径中的唯一桥段。
- 结果：自己的短线被保住，对手必须走长线。
- 下一步：剩余资源变少，下一步决定继续连接还是储备资金。

**小原型**

- 范围：small；交互：competitive
- 第一步：画六个节点、八条可独占边，两名玩家轮流花代币连线。
- 常见坑：别让一次开局抢路就永久失去参与机会。
- 可观察的试玩问题：路被抢后，玩家是否能读出替代路线及额外代价？

---

## 抢先拿到公共目标奖励 · `allocation-public-goal-race`

> 进度够了还要赶得上，奖励可能先被别人拿走。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/allocation-public-goal-race/
- 标签：planning, timing

**规则**

多人能争取同一公开目标，但奖励名额有限或先到者先持有。玩家观察彼此进度，决定为抢先完成投入多少；有人得手后，其他人需要换目标，或按规则继续追赶争回奖励。

**核心循环**

1. 比较公开目标与双方进度
2. 集中资源加快完成
3. 领取或失去争夺机会
4. 切换目标或继续追赶

**设计取舍**

- 花额外资源抢这一轮完成，还是冒着被抢的风险慢慢积累？
- 落后时继续追这个目标，还是转向竞争较少的目标？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 奖励名额 | 名额越少，观察对手进度越重要；名额过少可能让后来者无事可做。 |
| 是否能被夺回 | 永久领取鼓励冲刺，可夺回奖励还需要后续维护。 |

**代表案例**

- **殖民火星**（Terraforming Mars）：里程碑需要先满足条件再支付费用宣告，基础规则只允许有限个里程碑被认领，其他人不能重复领取已认领的目标。
  - 观察要点：系统参考图：火星六边形地图、资源栏与里程碑及奖励标签同屏显示。
  - 来源：[Official rulebook — FryxGames](https://fryxgames.se/wp-content/uploads/2023/04/TMRULESFINAL.pdf)
  - 图片出处：[游戏商店/官方页面](https://www.pcgamer.com/terraforming-mars-digital-is-a-quick-playing-alternative-to-tabletop/)（原图：`https://images.loopyhop.com/gameplayatlas/9d0e1664917de295d658014c.jpg`）
- **沙丘：帝国**（Dune: Imperium）：某阵营影响力先达到联盟要求可取得联盟标记，后来者若影响力更高又能夺走，因此抢先后仍需关注追赶。
  - 观察要点：系统参考图：共享棋盘上可见行动地点、资源与阵营影响力信息。
  - 来源：[Official designer diary — Dire Wolf Digital](https://news.direwolfdigital.com/dune-imperium-designer-diary-2-power-economics-and-politics/)
  - 图片出处：[游戏商店/官方页面](https://www.pcgamer.com/games/board-games/much-loved-board-game-dune-imperium-has-a-digital-version-now-and-its-getting-rave-response/)（原图：`https://images.loopyhop.com/gameplayatlas/bfe930ebb27773abdd537450.jpg`）

**对比**

殖民火星的已认领里程碑不会被后来者抢走；沙丘的联盟奖励可以转手，抢先与守住是两个阶段。

**组合建议**

组合提案：商会公开一批限时交付委托，每单只付给首位交货者，玩家据库存与路程选择抢近单还是改做低竞争远单。

**相关机制**：用人数争夺区域控制（`allocation-area-majority`，分配与博弈）；我选行动，其他人也能跟着做（`allocation-follow-phase`，分配与博弈）；按顺序从公共池选走一个（`allocation-public-pick`，分配与博弈）；第二轮倒着选补偿后手（`allocation-snake-order`，分配与博弈）

**上手演练**

- 情境：三人都能争五件货物的首单奖励，你有四件，对手也有四件。
- 行动：加钱购买最后一件并立即交付。
- 结果：抢到奖励，但现金减少。
- 下一步：下一份目标需要不同货物，决定是否转型或先恢复资金。

**小原型**

- 范围：small；交互：competitive
- 第一步：给两名本地玩家三个公开目标，先只做一次领取、立即移除的奖励。
- 常见坑：必须区分达到条件与真正领取，避免玩家觉得奖励被无故抢走。
- 可观察的试玩问题：玩家会不会因对手接近完成而加速、改目标或及时止损？

---

## 从共享库存购买单位 · `allocation-shared-stock`

> 别人买走的同类单位，会减少你继续补齐的机会。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/allocation-shared-stock/
- 标签：information, economy

**规则**

每种单位的可用副本来自所有玩家共用的有限库存，商店从剩余库存抽取。玩家观察他人持有量来判断是否继续追同一种单位，或改选竞争较少的方向；出售等规则可能让副本回流。

**核心循环**

1. 查看自己与他人的持有量
2. 购买或放弃竞争中的单位
3. 共享余量改变后续出现机会
4. 转向较少人使用的选择

**设计取舍**

- 已经投入很多，却发现多人也在买同一种单位，还要继续刷新吗？
- 买下对手急需的单位会占用资金与格子，阻断收益是否够大？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 每类副本数 | 数量越少，观察他人阵容越重要，也更容易被迫改方向。 |
| 回流规则 | 出售或淘汰后的回流会让紧缺单位重新出现，形成等待窗口。 |

**代表案例**

- **云顶之弈**（Teamfight Tactics）：所有玩家从共享英雄池招募，其他人的选择会影响你能继续找到哪些英雄，因此观察场上阵容有经济价值。
  - 观察要点：系统参考图：棋盘上的单位与备战席可见；商店、利息与公共选秀面板没有显示。
  - 来源：[Official developer overview — Riot Games](https://teamfighttactics.leagueoflegends.com/en-gb/news/game-updates/what-is-teamfight-tactics/)
  - 图片出处：[游戏商店/官方页面](https://teamfighttactics.leagueoflegends.com/en-au/news/dev/dev-design-pillars-of-tft/)（原图：`https://images.loopyhop.com/gameplayatlas/8767fc69084fcbecfbc642db.jpg`）
- **刀塔霸业**（Dota Underlords）：英雄副本也来自公共库存，已被其他玩家购买的副本会减少可供商店抽取的数量；不同费用层级的库存不同。
  - 观察要点：系统参考图：战斗棋盘旁显示联盟与伤害信息；这张图没有打开商店。
  - 来源：[Community wiki — Dota Underlords](https://dotaunderlords.fandom.com/wiki/Heroes_Pool)
  - 图片出处：[游戏商店/官方页面](https://www.linuxgame.net/post/194)（原图：`https://images.loopyhop.com/gameplayatlas/bfcc4a2de70dccb94e450f17.jpg`）

**对比**

两作都把招募变成间接资源争夺；英雄费用、库存容量与上场规则不同，所以不能照搬同一套追牌概率。

**组合建议**

组合提案：背包格数限制临时囤货，抢走稀缺单位需要先腾出位置，玩家必须比较阻断对手与保留实用工具。

**相关机制**：我选行动，其他人也能跟着做（`allocation-follow-phase`，分配与博弈）；按顺序从公共池选走一个（`allocation-public-pick`，分配与博弈）；派人占住一次行动位置（`allocation-worker-placement`，分配与博弈）；用人数争夺区域控制（`allocation-area-majority`，分配与博弈）

**上手演练**

- 情境：公共池某单位只有六份，你已有两份，对手合计持有三份。
- 行动：检查对手后，停止为最后一份连续刷新。
- 结果：资金保住，但原来的组合尚未成型。
- 下一步：改买库存较充足的替代单位，或等有人出售后再追。

**小原型**

- 范围：small；交互：competitive
- 第一步：两名本地玩家共用三类单位库存，让每次购买立即更新公共余量。
- 常见坑：只告诉玩家概率下降却不解释共享来源，会把对抗误读成纯运气。
- 可观察的试玩问题：玩家是否因对手持有量改变刷新或转型决定？

---

## 第二轮倒着选补偿后手 · `allocation-snake-order`

> 前面先挑，后面则有机会连着挑两次。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/allocation-snake-order/
- 标签：planning, optimization

**规则**

每人需要选择多次时，第一遍按顺序进行，第二遍反向返回，减少同一人总是先选的优势。玩家不仅看单件价值，也要考虑距离下次选择还有几个人；转折位置可连续选择，适合拿互相配合的两件。

**核心循环**

1. 查看完整选择顺序
2. 拿最怕被抢走的选项
3. 顺序反转后再次选择
4. 根据两次所得形成方案

**设计取舍**

- 先手拿单件最强，还是拿必须配另一件才有用的部分？
- 最后一位能连选两次，要凑组合还是抢两个通用强项？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 往返次数 | 一次往返便于理解，多轮反转需要持续提示顺序。 |
| 组合强度 | 成对收益越大，连续两次选择就越有价值。 |

**代表案例**

- **璀璨玻璃**（Sagrada）：每轮按玩家顺序各选一次骰子，再从最后一位反向各选一次，所以末位玩家的两次选择相邻。
  - 观察要点：系统参考图：彩色骰子、公共骰池、彩窗盘面与轮次轨道同屏显示。
  - 来源：[Official rulebook — Floodgate Games](https://floodgategames.com/Sagrada/Sagrada-Rules-Floodgate-Games-SA01.pdf)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/965590/Sagrada/)（原图：`https://images.loopyhop.com/gameplayatlas/b31019bcaaa24c937cd30975.jpg`）
- **卡坦岛宇宙**（Catan Universe）：标准自由开局放置中，每人先依顺序放第一组定居点和道路，再由末位玩家起反向放第二组；这不是常规回合的行动顺序。
  - 观察要点：系统参考图：六边形地图上可见道路、村落与资源信息。
  - 来源：[Official base-game rules — CATAN](https://www.catan.com/sites/default/files/2021-06/catan_base_rules_2020_200707.pdf)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/544730/Catan_Universe/)（原图：`https://images.loopyhop.com/gameplayatlas/1930628c1802af93f177d6d4.jpg`）

**对比**

璀璨玻璃每轮重复往返选骰；卡坦岛将往返主要用于开局选址，之后回到通常的回合顺序。

**组合建议**

组合提案：玩家蛇形轮选双用途卡，先手优先保住通用牌，末位则可连续拿到互相支持的生产与行动两张牌。

**相关机制**：用人数争夺区域控制（`allocation-area-majority`，分配与博弈）；我选行动，其他人也能跟着做（`allocation-follow-phase`，分配与博弈）；抢先拿到公共目标奖励（`allocation-public-goal-race`，分配与博弈）；按顺序从公共池选走一个（`allocation-public-pick`，分配与博弈）

**上手演练**

- 情境：三人选六件工具，顺序为甲、乙、丙、丙、乙、甲。
- 行动：丙连续拿走锯子和木工夹。
- 结果：丙凑齐组合，甲最先拿的强工具却没有配件。
- 下一步：甲最后一次选择要改拿通用工具，或保留未来再补配件的计划。

**小原型**

- 范围：small；交互：competitive
- 第一步：三名本地玩家、六张工具牌和两种成对奖励，把六次顺序一直显示在屏幕上。
- 常见坑：蛇形顺序只能补偿部分先手差异，不能保证任意奖励结构都公平。
- 可观察的试玩问题：先手与末位是否形成不同的拿牌策略，且都能说清原因？

---

## 我选行动，其他人也能跟着做 · `allocation-follow-phase`

> 自己开启的机会，也可能帮对手推进计划。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/allocation-follow-phase/
- 标签：information, planning

**规则**

玩家各自选择希望发生的行动阶段，公布后只执行有人选择的阶段，其他玩家也可在符合条件时参与。玩家要判断别人会选什么，借对方开启的阶段完成自己的计划；自己选择则确保阶段发生，或获得选择者奖励。

**核心循环**

1. 观察大家当前需要什么
2. 选择自己必须确保的阶段
3. 揭示并共同执行已选阶段
4. 利用结果预测下一轮

**设计取舍**

- 相信别人会选生产，自己去选出售，还是亲自确保生产发生？
- 某个阶段对自己有利，但会让对手更快得分，还要开启吗？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 选择是否隐藏 | 同时暗选强化预测，公开顺选则强化回应与让利判断。 |
| 选择者优势 | 额外收益能补偿开启公共机会，也不能大到让跟随没有意义。 |

**代表案例**

- **银河竞逐**（Race for the Galaxy）：玩家同时选择行动牌，本轮执行被选中的阶段；所有人可参与对应阶段，选择该阶段的人获得相应奖励。
  - 观察要点：系统参考图：个人卡牌区域、资源与阶段选择栏同屏显示。
  - 来源：[Official rulebook — Rio Grande Games](https://www.riograndegames.com/wp-content/uploads/2013/02/RFTG_2e_rules.pdf)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/579940/Race_for_the_Galaxy/)（原图：`https://images.loopyhop.com/gameplayatlas/845417f74f621a681e5ef94b.jpg`）
- **银河骰子**（Roll for the Galaxy）：玩家用一枚骰子选择确保发生的阶段，并把工人骰分配到各阶段；别人选择的阶段也会执行，但自己要已分配工人才有相应行动。
  - 观察要点：系统参考图：骰子与工人分配区域、行动栏和卡牌同屏显示。
  - 来源：[Official rulebook — Rio Grande Games](https://www.riograndegames.com/wp-content/uploads/2013/02/Roll-for-the-Galaxy-Rules.pdf)
  - 图片出处：[游戏商店/官方页面](https://www.iphonelife.com/content/roll-galaxy-game-review)（原图：`https://images.loopyhop.com/gameplayatlas/fc6b79e83ff4580cdbe3c669.webp`）

**对比**

银河竞逐用行动牌和选择者奖励安排阶段；银河骰子还要求预先分配骰子工人，猜对阶段却没派人也无法充分利用。

**组合建议**

组合提案：多个工厂各选一道公共生产工序，只执行被选中的工序；玩家可借对手开启的加工阶段，把自己的选择留给运输环节。

**相关机制**：按顺序从公共池选走一个（`allocation-public-pick`，分配与博弈）；用人数争夺区域控制（`allocation-area-majority`，分配与博弈）；抢先拿到公共目标奖励（`allocation-public-goal-race`，分配与博弈）；从共享库存购买单位（`allocation-shared-stock`，分配与博弈）

**上手演练**

- 情境：你有原料，对手有待加工材料，双方都可能选择加工。
- 行动：判断对手会加工，自己选择运输。
- 结果：对手果然选加工，两道工序都发生，你完成加工后接着出货。
- 下一步：下轮对手库存变空，不能再默认他会选相同阶段。

**小原型**

- 范围：small；交互：competitive
- 第一步：两名本地玩家轮流遮屏选三种阶段，生产、加工、出售按固定顺序执行。
- 常见坑：必须区分选阶段与在阶段中有资格行动，避免用户觉得跟随被漏算。
- 可观察的试玩问题：玩家是否会根据对手库存预测阶段，且猜错后能解释原因？

---
