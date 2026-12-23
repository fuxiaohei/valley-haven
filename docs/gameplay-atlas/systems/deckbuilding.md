# 卡组构筑（deckbuilding）

> 卡组、删牌与一次性爆发。

共 12 条机制。数据来自 [Gameplay Atlas](https://gameplayatlas.loopyhop.com/)，中文内容取自原站 `catalog.json`。

---

## 奖励选牌与跳过 · `deckbuilding-reward-choice`

> 赢了以后选一张牌，也可以为了稳定抽牌什么都不拿。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/deckbuilding-reward-choice/
- 标签：planning, randomness, optimization

**规则**

每次过关给出少量候选牌，玩家选一张加入现有牌库，也可以跳过。新牌能补足短板，但会占用以后抽牌的位置；反馈来自下一战是否更容易抽到需要的牌。

**核心循环**

1. 发现牌组缺口
2. 比较本次奖励
3. 选一张或跳过
4. 在下一战验证

**设计取舍**

- 现在缺防守，还是只想追求一张更强的攻击？奖励必须解决真实问题。
- 选一张以后可能有用的牌，还是保留当前抽牌的稳定性？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 候选数量 | 越多越容易补齐需求，也越容易每局重复同一种组合。 |
| 初始牌库大小 | 牌越少，新加入的一张越容易改变抽牌节奏。 |

**代表案例**

- **杀戮尖塔**（Slay the Spire）：战斗奖励通常从三张牌里选一张，也能跳过，拿牌并非必须。
  - 观察要点：系统参考图：事件提供接受卡牌并付代价、或拒绝的选项；这不是常规战斗奖励的三选一画面。
  - 来源：[Community wiki](https://slay-the-spire.fandom.com/wiki/Card_Rewards)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/646570/)（原图：`https://images.loopyhop.com/gameplayatlas/b7cbb9f8f9c2de804fa8137f.jpg`）
- **怪物火车**（Monster Train）：战斗后的选牌让玩家继续补充单位与法术，选择要结合已有楼层阵容。
  - 观察要点：系统参考图：底部手牌和分层战场同时可见；奖励、升级与复制操作需参照文字来源。
  - 来源：[Community wiki](https://monster-train.fandom.com/wiki/Cards)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1102190/)（原图：`https://images.loopyhop.com/gameplayatlas/09df738a9ea850e3924dab42.jpg`）

**对比**

《杀戮尖塔》主要补足角色的出牌计划；《怪物火车》还要考虑单位与分层战场的配合。

**组合建议**

设计提案：每个钓鱼赛段后给三张技巧牌，允许跳过，让下一段手牌反映玩家的取舍。

**相关机制**：把掷出的结果分配给行动（`deckbuilding-dice-allocation`，卡组构筑）；战斗牌库循环（`combat-combat-deck-cycle`，战斗）；挑出不要的牌换一手（`deckbuilding-discard-redraw`，卡组构筑）；复制已经养好的牌（`deckbuilding-duplicate-investment`，卡组构筑）

**上手演练**

- 情境：编辑示例：十张牌里只有一张防守牌，下一关会连续攻击。
- 行动：奖励是两张攻击与一张护盾；玩家拿护盾。
- 结果：牌库变成十一张，防守牌增至两张。
- 下一步：下一战观察能否及时抽到护盾，再决定是否继续加牌。

**小原型**

- 范围：small；交互：solo
- 第一步：先做六张起始牌、六种奖励和三场固定战斗，奖励界面保留跳过按钮。
- 常见坑：不要先扩成上百张牌；先验证奖励中是否经常存在有理由的取舍。
- 可观察的试玩问题：试玩者能说出至少一次拿牌理由与一次跳过理由，而不是永远点稀有牌。

---

## 把资源投给已有卡牌 · `deckbuilding-card-upgrade`

> 不扩大牌库，而是挑一张值得反复使用的牌进行强化。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/deckbuilding-card-upgrade/
- 标签：progression, economy, optimization

**规则**

玩家花金币、休息机会或升级材料强化已有卡牌，增强数值或改变费用与效果。升级机会有限，因此需要判断哪张牌最常发挥作用；收益在之后每次抽到它时重复出现。

**核心循环**

1. 找到经常使用的牌
2. 预览升级前后
3. 支付机会成本
4. 重复享受强化收益

**设计取舍**

- 升级主力输出，还是把一张昂贵牌降费以便整回合顺畅？
- 现在升级，还是用同一次休息机会恢复生命？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 升级幅度 | 小幅数值提升适合稳定累积，改变费用更容易重塑组合。 |
| 升级上限 | 限制单牌强化次数，能促使投资分散到不同功能。 |

**代表案例**

- **杀戮尖塔**（Slay the Spire）：营火的锻造选项可升级一张牌，通常与休息回血竞争同一次机会。
  - 观察要点：系统参考图：画面可见手牌、费用与正在打出的 Zap+；未展示本条所述的具体选择过程。
  - 来源：[Community wiki](https://slay-the-spire.fandom.com/wiki/Rest_Site)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/646570/)（原图：`https://images.loopyhop.com/gameplayatlas/c17f51c280502584fd54e78a.jpg`）
- **怪物火车**（Monster Train）：商店提供单位或法术升级，卡牌升级槽限制同一张牌能装多少强化。
  - 观察要点：系统参考图：底部手牌和分层战场同时可见；奖励、升级与复制操作需参照文字来源。
  - 来源：[Community wiki](https://monster-train.fandom.com/wiki/Upgrades)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1102190/)（原图：`https://images.loopyhop.com/gameplayatlas/09df738a9ea850e3924dab42.jpg`）

**对比**

前者把升级与当下生存放在同一选择里；后者更强调购买不同升级并分配有限槽位。

**组合建议**

设计提案：让旅行商人对不同卡牌强化收取不同价格，玩家在维修主力与等待折扣之间选择。

**相关机制**：复制已经养好的牌（`deckbuilding-duplicate-investment`，卡组构筑）；债务与现金流压力（`commerce-debt-pressure`，商业与贸易）；供需驱动价格（`commerce-dynamic-market`，商业与贸易）；自动贸易路线（`commerce-trade-route-programming`，商业与贸易）

**上手演练**

- 情境：编辑示例：火球耗两点能量，每回合只有三点。
- 行动：玩家花本次升级机会，把火球费用降为一点。
- 结果：下一次抽到火球时，还能同时打出两张一点费用牌。
- 下一步：玩家开始寻找能利用剩余能量的配合牌。

**小原型**

- 范围：small；交互：solo
- 第一步：做四张牌，每张只有一个明确升级；用两场战斗对比升级前后。
- 常见坑：同时加入随机词缀和多层强化会让玩家看不出这次投资改变了什么。
- 可观察的试玩问题：玩家能在升级前预测下一回合多做哪一步，升级后观察到它。

---

## 这一战只用一次的强牌 · `deckbuilding-exhaust-for-burst`

> 先打出强力效果，代价是这场战斗后面再也抽不到它。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/deckbuilding-exhaust-for-burst/
- 标签：risk, timing, planning

**规则**

带有消耗标记的牌打出后进入本场战斗的移除区，不跟弃牌一起洗回。玩家必须判断当前危机是否值得花掉它；战斗结束后恢复到原牌库，和永久删牌分开处理。

**核心循环**

1. 识别最危险回合
2. 决定是否消耗强牌
3. 结算一次性效果
4. 用剩余牌撑到结束

**设计取舍**

- 现在保命，还是留给已经预告的首领大招？
- 消耗一张辅助牌后牌库更精简，但还能应付后续变化吗？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 单次效果强度 | 越强越有救场感，也越容易让普通牌失去作用。 |
| 预计战斗长度 | 战斗越长，失去重复使用机会的代价越明显。 |

**代表案例**

- **杀戮尖塔**（Slay the Spire）：Exhaust 把牌移出当前战斗的普通循环；一些卡牌也会主动消耗其他牌。
  - 观察要点：系统参考图：画面可见手牌、费用与正在打出的 Zap+；未展示本条所述的具体选择过程。
  - 来源：[Community wiki](https://slaythespire.wiki.gg/wiki/Keywords)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/646570/)（原图：`https://images.loopyhop.com/gameplayatlas/c17f51c280502584fd54e78a.jpg`）
- **怪物火车**（Monster Train）：带 Consume 的法术在本场战斗使用后被消耗，不能像普通弃牌那样循环。
  - 观察要点：系统参考图：分层敌我单位与底部手牌同时可见，适合观察法术和单位的关系。
  - 来源：[Community wiki](https://monster-train.fandom.com/wiki/Spells)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1102190/)（原图：`https://images.loopyhop.com/gameplayatlas/96820c2de4c6c3ccacd7b7a4.jpg`）

**对比**

《杀戮尖塔》可围绕消耗其他牌建立连锁；《怪物火车》把一次性法术放进持续多波的防守。

**组合建议**

设计提案：把一次性震击留给敌人即将失衡的回合，让爆发牌与破防时机互相配合。

**相关机制**：攻防共用耐力（`combat-stamina-budget`，战斗）；挑出不要的牌换一手（`deckbuilding-discard-redraw`，卡组构筑）；同一张牌，两种用途（`deckbuilding-dual-use-cards`，卡组构筑）；掩体与侧翼包抄（`combat-cover-flanking`，战斗）

**上手演练**

- 情境：编辑示例：敌人本回合打十点，手里有普通三点护盾和一次性十点护盾。
- 行动：玩家用十点护盾挡住攻击。
- 结果：伤害被挡住，但这张牌进入本战消耗区。
- 下一步：之后必须靠普通护盾或尽快击败敌人。

**小原型**

- 范围：small；交互：solo
- 第一步：只做抽牌、弃牌和消耗三个区，再加一张明显值得保留的救命牌。
- 常见坑：不要把永久删牌和本战消耗放在同一个按钮或同一种提示中。
- 可观察的试玩问题：玩家首次使用后能准确说出它何时回来，并会为了未来威胁保留它。

---

## 指定开局必到的牌 · `deckbuilding-opening-hand-control`

> 把最关键的准备步骤放进首回合，换取开局的稳定性。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/deckbuilding-opening-hand-control/
- 标签：planning, optimization

**规则**

给少量牌附加开局保证，使它们必定出现在首手或专门的开局阶段。玩家在战前选择先保证哪个环节，同时承担占用首手位置、金币或稀缺标记的成本。

**核心循环**

1. 找出开局依赖
2. 分配开局标记
3. 稳定启动组合
4. 按新需求重新安排

**设计取舍**

- 保证防守能降低翻车风险，保证引擎牌能更快滚起优势，先选哪一个？
- 首手全是准备牌时，是否还留得下立即应对敌人的牌？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 保证数量 | 数量过多会让每场开局变成固定脚本。 |
| 附加行动成本 | 只保证抽到与额外免费打出，会产生很不同的强度。 |

**代表案例**

- **杀戮尖塔**（Slay the Spire）：Innate 让牌出现在首手，并占用正常首手抽牌位置。
  - 观察要点：系统参考图：画面可见手牌、费用与正在打出的 Zap+；未展示本条所述的具体选择过程。
  - 来源：[Community wiki](https://slay-the-spire.fandom.com/wiki/Innate)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/646570/)（原图：`https://images.loopyhop.com/gameplayatlas/c17f51c280502584fd54e78a.jpg`）
- **雪居之地**（Wildfrost）：皇冠牌在开局阶段保证出现，并可在正常回合开始前打出而不消耗回合。
  - 观察要点：系统参考图：雪地战场上排列着单位与状态数字，下方是手牌。
  - 来源：[Official wiki](https://wildfrostwiki.com/Getting_Started)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1811990/)（原图：`https://images.loopyhop.com/gameplayatlas/d48f6795649d3f6acc768cca.jpg`）

**对比**

Innate 主要解决抽不到的问题；皇冠还改变行动时机，允许先完成部署。

**组合建议**

设计提案：允许玩家指定一张自动装置卡开局出现，再用条件控制决定它何时启动。

**相关机制**：把掷出的结果分配给行动（`deckbuilding-dice-allocation`，卡组构筑）；复制已经养好的牌（`deckbuilding-duplicate-investment`，卡组构筑）；奖励选牌与跳过（`deckbuilding-reward-choice`，卡组构筑）；战斗中临时生出新牌（`deckbuilding-temporary-generation`，卡组构筑）

**上手演练**

- 情境：编辑示例：八张牌里有一张发电机，其他机器需要它供电。
- 行动：玩家把唯一的开局标记给发电机。
- 结果：第一回合必定能先建发电机，但少抽一张随机牌。
- 下一步：后续再按抽到的机器决定生产方向。

**小原型**

- 范围：small；交互：solo
- 第一步：做八张牌和一个可移动的开局标记，让玩家连续试三次开局。
- 常见坑：首版不要同时支持免费打出、额外抽牌和任意排序，以免分不清稳定性的价值。
- 可观察的试玩问题：玩家能察觉开局更可靠，也能指出为它牺牲了哪个首手选项。

---

## 挑出不要的牌换一手 · `deckbuilding-discard-redraw`

> 保留快要成形的组合，用有限换牌次数修补缺口。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/deckbuilding-discard-redraw/
- 标签：randomness, risk, planning

**规则**

玩家从当前手牌中挑出暂时无用的牌，丢弃后按规则补抽。换牌次数、费用或触发条件有限，所以不是每次都该追求完美手牌；丢弃本身还可能触发别的效果。

**核心循环**

1. 判断现有手牌潜力
2. 选定要保留的部分
3. 支付换牌成本
4. 用新手牌完成行动

**设计取舍**

- 留下接近成形的大组合，还是接受眼前更稳的小收益？
- 把仅剩一次换牌用在现在，还是留给后面更差的手牌？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 可丢弃张数 | 一次能换越多，寻找特定组合越容易。 |
| 每战换牌预算 | 次数越少，当前收益和未来保险之间的取舍越强。 |

**代表案例**

- **小丑牌**（Balatro）：玩家可消耗弃牌次数换掉选中的手牌，尝试凑出更合适的扑克组合。
  - 观察要点：系统参考图：塔罗牌效果与可选择的扑克牌同时显示。
  - 来源：[Official store](https://store.steampowered.com/app/2379780/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/2379780/)（原图：`https://images.loopyhop.com/gameplayatlas/c05b09c45a93c43df70c3f17.jpg`）
- **杀戮尖塔**（Slay the Spire）：Prepared 通过抽牌再弃牌筛选当前手牌；弃牌也能与其他卡的条件配合。
  - 观察要点：系统参考图：画面可见手牌、费用与正在打出的 Zap+；未展示本条所述的具体选择过程。
  - 来源：[Community wiki](https://slaythespire.wiki.gg/wiki/Prepared)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/646570/)（原图：`https://images.loopyhop.com/gameplayatlas/c17f51c280502584fd54e78a.jpg`）

**对比**

《小丑牌》给整轮统一的弃牌预算；《杀戮尖塔》的筛牌通常由具体卡牌提供，并占用出牌机会。

**组合建议**

设计提案：钓鱼前允许换掉手里的部分技巧牌，但换牌会推进鱼群离开的倒计时。

**相关机制**：把掷出的结果分配给行动（`deckbuilding-dice-allocation`，卡组构筑）；同一张牌，两种用途（`deckbuilding-dual-use-cards`，卡组构筑）；这一战只用一次的强牌（`deckbuilding-exhaust-for-burst`，卡组构筑）；凑牌型来支付行动（`deckbuilding-poker-hand-requirements`，卡组构筑）

**上手演练**

- 情境：编辑示例：手里有三张红色牌和两张杂色牌，还能换牌一次。
- 行动：玩家保留三张红牌，只换掉两张杂色牌。
- 结果：补进一张红牌和一张蓝牌，得到四红组合但已无换牌机会。
- 下一步：现在必须用这手牌选择可完成的得分目标。

**小原型**

- 范围：small；交互：solo
- 第一步：用三种颜色、一个四张同色目标和每轮两次换牌做纸面原型。
- 常见坑：先别加入弃牌连锁收益，否则难以判断基础换牌决策是否成立。
- 可观察的试玩问题：玩家会保留部分牌，而不是每次全换；并能解释为什么停止追牌。

---

## 复制已经养好的牌 · `deckbuilding-duplicate-investment`

> 复制不只是多一张牌，也能把此前的强化一起复制出去。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/deckbuilding-duplicate-investment/
- 标签：planning, progression, optimization

**规则**

在稀有机会中，玩家从已有牌中挑一张，生成保留其允许属性的副本。复制提高该功能的出现频率，也可能放大之前的升级投入；副本仍会增加牌库体积和使用成本。

**核心循环**

1. 先集中资源养牌
2. 找到复制机会
3. 选择复制目标
4. 调整重复功能的比例

**设计取舍**

- 复制最强攻击，还是复制唯一能让整套组合启动的辅助牌？
- 要先升级再复制，还是立即复制以保证接下来的生存？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 继承属性范围 | 若副本继承强化，早期集中投资更有价值。 |
| 复制机会频率 | 越频繁越容易形成重复牌组，需要关注费用与功能覆盖。 |

**代表案例**

- **杀戮尖塔**（Slay the Spire）：Dolly’s Mirror 在取得时复制一张选定牌，保留其升级及相关已积累数值。
  - 观察要点：系统参考图：画面可见手牌、费用与正在打出的 Zap+；未展示本条所述的具体选择过程。
  - 来源：[Community wiki](https://slay-the-spire.fandom.com/wiki/Dolly%27s_Mirror)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/646570/)（原图：`https://images.loopyhop.com/gameplayatlas/c17f51c280502584fd54e78a.jpg`）
- **怪物火车**（Monster Train）：Hellvent 路线节点允许复制已有牌，冠军不能作为普通复制目标。
  - 观察要点：系统参考图：地图显示分岔路线和不同节点；截图不证明任一节点的具体复制规则。
  - 来源：[Community wiki](https://monster-train.fandom.com/wiki/Overworld_Events)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1102190/)（原图：`https://images.loopyhop.com/gameplayatlas/c88fa601f0769026c9460d77.jpg`）

**对比**

前者通过获得一个特定遗物触发；后者把复制机会摆在路线规划中，玩家可以提前为它准备。

**组合建议**

设计提案：把强化过的生产机器写成卡牌蓝图，复制它能加速扩建，也会重复耗能问题。

**相关机制**：多级生产链（`automation-production-chain`，自动化）；把资源投给已有卡牌（`deckbuilding-card-upgrade`，卡组构筑）；把掷出的结果分配给行动（`deckbuilding-dice-allocation`，卡组构筑）；指定开局必到的牌（`deckbuilding-opening-hand-control`，卡组构筑）

**上手演练**

- 情境：编辑示例：玩家把护盾牌从挡三点升级到了挡五点。
- 行动：到达复制节点时，选择这张强化护盾。
- 结果：牌库出现第二张挡五点的护盾，而非未强化版本。
- 下一步：下一次奖励优先补攻击，避免护盾过多。

**小原型**

- 范围：small；交互：solo
- 第一步：做六张可升级牌和一次复制节点，明确显示副本继承的属性。
- 常见坑：不要允许复制过程再次触发自身复制；先限定一次操作产生一个普通副本。
- 可观察的试玩问题：玩家会因未来复制机会改变当前升级对象，且知道副本仍需支付出牌费用。

---

## 战斗中临时生出新牌 · `deckbuilding-temporary-generation`

> 用一张牌或一个单位，在这一战里制造额外的行动材料。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/deckbuilding-temporary-generation/
- 标签：planning, optimization

**规则**

部分效果把原牌库没有的牌加入手牌或弃牌区，只影响当前战斗。玩家要安排生成时机、手牌空间和后续出牌费用；生成牌可能马上消耗，也可能继续参与本战循环。

**核心循环**

1. 启动造牌效果
2. 检查手牌和费用
3. 使用新生成的牌
4. 让造牌节奏配合战况

**设计取舍**

- 先开增益再造小攻击，还是先造牌确保本回合能清场？
- 持续造牌的单位占了战场位置，产出的牌是否值得这个位置？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 每次产牌数 | 数量越多越能触发连击，也越容易挤满手牌。 |
| 生成牌去向 | 直接入手立即见效；进弃牌区则要等待下一轮洗牌。 |

**代表案例**

- **杀戮尖塔**（Slay the Spire）：刀舞等牌可以生成零费小刀，小刀打出后消耗；这些不是永久加入牌库的奖励。
  - 观察要点：系统参考图：画面可见手牌、费用与正在打出的 Zap+；未展示本条所述的具体选择过程。
  - 来源：[Community wiki](https://slay-the-spire.fandom.com/wiki/Shiv)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/646570/)（原图：`https://images.loopyhop.com/gameplayatlas/c17f51c280502584fd54e78a.jpg`）
- **怪物火车**（Monster Train）：Vinemother 的 Resolve 效果持续向手牌加入 Sting 法术，单位因此兼具造牌功能。
  - 观察要点：系统参考图：分层敌我单位与底部手牌同时可见，适合观察法术和单位的关系。
  - 来源：[Community wiki](https://monster-train.fandom.com/wiki/Cards)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1102190/)（原图：`https://images.loopyhop.com/gameplayatlas/96820c2de4c6c3ccacd7b7a4.jpg`）

**对比**

小刀强调短时间内连续出牌；Vinemother 把持续产牌能力绑定在要保护的单位身上。

**组合建议**

设计提案：让一座临时工坊每回合生成一张支撑卡，工坊垮塌后停止供给，形成保设施还是抢建造的取舍。

**相关机制**：把掷出的结果分配给行动（`deckbuilding-dice-allocation`，卡组构筑）；复制已经养好的牌（`deckbuilding-duplicate-investment`，卡组构筑）；指定开局必到的牌（`deckbuilding-opening-hand-control`，卡组构筑）；奖励选牌与跳过（`deckbuilding-reward-choice`，卡组构筑）

**上手演练**

- 情境：编辑示例：手中一张备料牌能生成两张零费木板卡。
- 行动：玩家先用备料，再把两张木板分别补到断桥的两个缺口。
- 结果：这一回合多完成两次修补，但木板用完就消耗。
- 下一步：下一回合需要再次抽到备料或改用其他建材。

**小原型**

- 范围：small；交互：solo
- 第一步：先做一种生成牌、一个产牌效果和明确的手牌上限。
- 常见坑：生成牌再生成自身会造成无限链；首版禁止递归造牌。
- 可观察的试玩问题：玩家会为了产牌提前清出手牌空间，并理解战后这些牌不会留下。

---

## 同样的效果，换顺序结果不同 · `deckbuilding-trigger-order`

> 先加再乘，或先挂弱点再攻击，把顺序本身变成决策。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/deckbuilding-trigger-order/
- 标签：planning, optimization

**规则**

让效果按可理解的顺序逐个结算，而不是同时生效。玩家调整卡牌顺序或出牌先后，使前一步为后一步创造条件；界面应展示每次触发和当前结果，方便核对。

**核心循环**

1. 查看各效果的条件
2. 安排先后顺序
3. 逐步观察结算
4. 比较并修正顺序

**设计取舍**

- 先加固定数值再翻倍，还是先翻倍再加？要看它们在哪个结算阶段生效。
- 把能量先花在弱点上，剩下的攻击是否足以收回这笔准备成本？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 顺序可编辑范围 | 只让玩家排同一阶段的效果，较容易预测和解释。 |
| 中间结果可见度 | 逐步显示计算能把试错变成理解，减少只查攻略的情况。 |

**代表案例**

- **小丑牌**（Balatro）：同一结算阶段的小丑牌通常按位置从左往右触发，先加倍率再乘倍率会改变最终分数。
  - 观察要点：系统参考图：塔罗牌效果与可选择的扑克牌同时显示。
  - 来源：[Community wiki](https://balatrogame.fandom.com/wiki/Guide%3A_Activation_Sequence)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/2379780/)（原图：`https://images.loopyhop.com/gameplayatlas/c05b09c45a93c43df70c3f17.jpg`）
- **杀戮尖塔**（Slay the Spire）：易伤提高之后受到的攻击伤害，因此先施加易伤再打其他攻击，会影响这一回合的伤害。
  - 观察要点：系统参考图：画面可见手牌、费用与正在打出的 Zap+；未展示本条所述的具体选择过程。
  - 来源：[Community wiki](https://slay-the-spire.fandom.com/wiki/Vulnerable)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/646570/)（原图：`https://images.loopyhop.com/gameplayatlas/c17f51c280502584fd54e78a.jpg`）

**对比**

《小丑牌》让玩家整理持续效果的位置；《杀戮尖塔》主要通过手动出牌先后控制状态与伤害。

**组合建议**

设计提案：把分数处理做成流水线：先清洗材料加价值，再用精加工倍率放大，玩家拖动工序比较收益。

**相关机制**：把掷出的结果分配给行动（`deckbuilding-dice-allocation`，卡组构筑）；复制已经养好的牌（`deckbuilding-duplicate-investment`，卡组构筑）；指定开局必到的牌（`deckbuilding-opening-hand-control`，卡组构筑）；奖励选牌与跳过（`deckbuilding-reward-choice`，卡组构筑）

**上手演练**

- 情境：编辑示例：基础倍率为三，有一个加二效果和一个乘二效果。
- 行动：玩家把加二放在乘二之前。
- 结果：倍率先变五，再变十；反过来只有八。
- 下一步：下一次拿到新效果时，再检查它应该插入哪一步。

**小原型**

- 范围：small；交互：solo
- 第一步：做三种效果和一条可拖动结算队列，每一步显示前后数值。
- 常见坑：不要一开始就混合多套隐藏优先级；无法解释的例外会破坏学习。
- 可观察的试玩问题：玩家能在点击结算前预测两种排列的差别，并用动画验证。

---

## 同一张牌，两种用途 · `deckbuilding-dual-use-cards`

> 把攻击和移动放在同一张牌上，选一个用途就放弃另一个。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/deckbuilding-dual-use-cards/
- 标签：spatial, planning, risk

**规则**

每张牌提供两种互相竞争的用途，例如射击或移动、攻击或防守。玩家决定用哪一面，并按规则消耗或暂时失去另一面的机会；场景要经常同时需要这两种功能。

**核心循环**

1. 观察行动与位置需求
2. 比较一张牌的两种用途
3. 执行其中一种
4. 用其他牌补剩余缺口

**设计取舍**

- 用枪消灭敌人，还是丢掉枪换一次越过障碍的移动？
- 把强攻击牌用于普通移动，能否换来更好的下一回合位置？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 两用途强度差 | 一面长期明显更强时，二选一会退化成假选择。 |
| 使用后的恢复规则 | 永久失去、休息取回和下轮抽回，会改变玩家舍不得用的程度。 |

**代表案例**

- **霓虹白客**（Neon White）：Soul Cards 可作为武器射击，也可弃掉来触发移动能力，把枪械资源与跑酷路线绑定。
  - 观察要点：系统参考图：第一人称路线与 Elevate 武器卡同时可见；弃卡后的移动过程没有在静态图中展示。
  - 来源：[Official store](https://store.steampowered.com/app/1533420/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1533420/)（原图：`https://images.loopyhop.com/gameplayatlas/d3b9d796cab916a0d17e1208.jpg`）
- **幽港迷城**（Gloomhaven）：每名佣兵一回合选两张牌，执行一张的上半部与另一张的下半部。
  - 观察要点：系统参考图：六边形战场旁显示行动牌与回合顺序。
  - 来源：[Official store](https://store.steampowered.com/app/780290/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/780290/)（原图：`https://images.loopyhop.com/gameplayatlas/94faa28be19579e133ada71e.jpg`）

**对比**

《霓虹白客》把选择放进即时跑酷；《幽港迷城》先选两张，再在回合中分配上下半部行动。

**组合建议**

设计提案：在小型遗迹里让火焰卡既能烧敌人也能点燃机关，玩家要带着有限用途安排路线。

**相关机制**：挑出不要的牌换一手（`deckbuilding-discard-redraw`，卡组构筑）；这一战只用一次的强牌（`deckbuilding-exhaust-for-burst`，卡组构筑）；把掷出的结果分配给行动（`deckbuilding-dice-allocation`，卡组构筑）；复制已经养好的牌（`deckbuilding-duplicate-investment`，卡组构筑）

**上手演练**

- 情境：编辑示例：一张风牌可以射击，也可以弃掉后跳过沟壑。
- 行动：玩家选择弃牌跨沟，绕到守卫背后。
- 结果：位置变好，但手里少了一次射击手段。
- 下一步：玩家用剩余近战牌收尾，再找下一张移动资源。

**小原型**

- 范围：medium；交互：solo
- 第一步：做一个网格小房间，两种卡各有攻击和移动用途；先用回合制验证取舍。
- 常见坑：同时制作高速跑酷、复杂敌人和大量卡牌会掩盖核心二选一。
- 可观察的试玩问题：同一张牌在不同布局中被用于不同用途，玩家能解释放弃了什么。

---

## 把掷出的结果分配给行动 · `deckbuilding-dice-allocation`

> 骰子先告诉你这回合有什么，再由你决定把它们用在哪里。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/deckbuilding-dice-allocation/
- 标签：randomness, planning, optimization

**规则**

每回合先掷出一组结果，再由玩家分配给可接受的行动或目标。行动可能要求特定点数、奇偶或效果类型；可用结果有限，玩家要把不理想的骰子也安排出用途。

**核心循环**

1. 掷出本回合骰子
2. 查看能用的槽位或目标
3. 分配与修正结果
4. 结算后准备下一轮

**设计取舍**

- 把高点数给大伤害，还是留给最低点数有要求的辅助行动？
- 先重掷坏结果，还是接受它并利用一个有代价的效果？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 结果可调次数 | 重掷和改面越多，随机性越低，但计算选择会增多。 |
| 行动限制的交叉程度 | 多个行动争用同一类结果时，分配才会产生取舍。 |

**代表案例**

- **骰子地下城**（Dicey Dungeons）：骰子被放进装备的槽位来发动效果，槽位会要求偶数、最低点数或最高点数。
  - 观察要点：机制图：装备上明确写着偶数、最小四与最大三等骰子条件，底部是待分配骰子。
  - 来源：[Official store + inspected screenshot](https://store.steampowered.com/app/861540/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/861540/)（原图：`https://images.loopyhop.com/gameplayatlas/ee6ec1f60f5fac8f96d1e68f.jpg`）
- **Astrea: Six-Sided Oracles**（Astrea: Six-Sided Oracles）：骰面提供净化或腐化等效果，玩家选择目标；净化与腐化作用在自己或敌人身上会产生不同后果。
  - 观察要点：系统参考图：战斗角色、状态图标与待分配的骰子同屏显示。
  - 来源：[Official store](https://store.steampowered.com/app/1755830/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1755830/)（原图：`https://images.loopyhop.com/gameplayatlas/0f07ca350c732b329b324b11.jpg`）

**对比**

《骰子地下城》侧重数字与装备槽位的匹配；《Astrea》侧重效果种类及其目标，不是所有骰子构筑都靠点数大小。

**组合建议**

设计提案：用骰子代表当日食材状态，把合适的点数分给切、煮、烤步骤，坏点数也可转成备料。

**相关机制**：奖励选牌与跳过（`deckbuilding-reward-choice`，卡组构筑）；挑出不要的牌换一手（`deckbuilding-discard-redraw`，卡组构筑）；复制已经养好的牌（`deckbuilding-duplicate-investment`，卡组构筑）；指定开局必到的牌（`deckbuilding-opening-hand-control`，卡组构筑）

**上手演练**

- 情境：编辑示例：掷出二、四、六；盾牌收偶数，重击至少要五。
- 行动：玩家把六给重击，四给盾牌。
- 结果：攻击与防守都成功，剩下的二还能支付一个小治疗。
- 下一步：下一轮重新掷骰，不能照抄这一轮分配。

**小原型**

- 范围：small；交互：solo
- 第一步：用三颗六面骰和四件带简单条件的装备做单场战斗。
- 常见坑：首版只做一种改点能力；大量重掷、复制和锁骰会让穷举变成负担。
- 可观察的试玩问题：玩家能找到高点数之外的用途，并会为紧缺槽位保留合适骰子。

---

## 凑牌型来支付行动 · `deckbuilding-poker-hand-requirements`

> 同一手扑克可以凑成不同组合，用哪一组决定你能做什么。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/deckbuilding-poker-hand-requirements/
- 标签：planning, randomness

**规则**

行动或得分要求由对子、同花、连续数字等牌型定义，玩家从手牌中选出满足条件的一组。使用这些牌后，可留给其他行动的组合会改变，因此强牌型不一定总是最合适。

**核心循环**

1. 观察手牌关系
2. 列出可达成的牌型
3. 按目标分配牌组
4. 更新剩余组合

**设计取舍**

- 用对子完成眼前的小收益，还是消耗更多牌去凑更强效果？
- 同一张牌能补两种组合，把它给攻击还是防守？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 牌型条件难度 | 条件越难，成功越有成就感，但需要更多抽牌或修牌支持。 |
| 小牌型保底收益 | 给普通组合可靠用途，能减少坏手牌直接失去一回合。 |

**代表案例**

- **小丑牌**（Balatro）：打出的扑克组合决定基础筹码与倍率，再由卡牌及小丑牌效果继续加成。
  - 观察要点：系统参考图：牌型、计分倍率、手牌与剩余弃牌次数同屏显示。
  - 来源：[Community wiki](https://balatrogame.fandom.com/wiki/Poker_Hands)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/2379780/)（原图：`https://images.loopyhop.com/gameplayatlas/da065969a1295607d29f52db.jpg`）
- **扑克任务**（Poker Quest）：标准扑克牌被用来启动装备，较大或较好的牌组可以触发更强装备能力。
  - 观察要点：系统参考图：手牌与双方装备的用牌条件同屏显示。
  - 来源：[Official store](https://store.steampowered.com/app/1184820/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1184820/)（原图：`https://images.loopyhop.com/gameplayatlas/0ce7f0bca76013b21e8caff9.jpg`）

**对比**

《小丑牌》主要把牌型转成通关分数；《扑克任务》把它们作为具体装备行动的输入。

**组合建议**

设计提案：把订单写成牌型要求：对子完成小订单，同花完成大订单，但交货会消耗这些货物牌。

**相关机制**：把掷出的结果分配给行动（`deckbuilding-dice-allocation`，卡组构筑）；挑出不要的牌换一手（`deckbuilding-discard-redraw`，卡组构筑）；奖励选牌与跳过（`deckbuilding-reward-choice`，卡组构筑）；同一张牌，两种用途（`deckbuilding-dual-use-cards`，卡组构筑）

**上手演练**

- 情境：编辑示例：手里有两张七和三张同花牌，盾牌要对子，火球要三张同花。
- 行动：其中一张七也是同花牌；玩家先用对子防守。
- 结果：防守成功，但火球组合因此被拆开。
- 下一步：下一次抽牌优先检查能否补回同花。

**小原型**

- 范围：small；交互：solo
- 第一步：只用两种花色和对子、三张同花两个条件，配一个攻击和一个防守行动。
- 常见坑：别急着实现全部扑克牌型；先保证界面能解释为什么一组牌合法。
- 可观察的试玩问题：玩家能发现一张牌被多个组合争用，并选择牺牲其中一个。

---

## 拿到改规则的被动后重组玩法 · `deckbuilding-rule-changing-passives`

> 新被动不只加数值，还改变哪些组合成立、哪些牌值得留下。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/deckbuilding-rule-changing-passives/
- 标签：discovery, planning, creativity

**规则**

少量被动直接修改基础规则，例如降低组合门槛或改变回合末处理方式。获得它之后，玩家重新评价现有牌和未来奖励；核心不是装满槽位，而是用新的规则组织整套打法。

**核心循环**

1. 理解被改写的规则
2. 检查现有牌的价值变化
3. 补齐适配的新组件
4. 利用新规则形成循环

**设计取舍**

- 这项新规则现在就能利用，还是要先花几场战斗改造牌组？
- 原本有用的抽牌效果会不会因为不再自动弃牌而堵手？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 规则改动范围 | 只改一个明确规则更易理解，连改多条容易让旧经验失效过多。 |
| 适配组件可获得性 | 规则有趣但缺少配套牌时，会变成无从使用的承诺。 |

**代表案例**

- **小丑牌**（Balatro）：Four Fingers 允许用四张牌组成顺子或同花，改变玩家对手牌和弃牌目标的判断。
  - 观察要点：系统参考图：塔罗牌效果与可选择的扑克牌同时显示。
  - 来源：[Community wiki](https://balatrogame.fandom.com/wiki/Four_Fingers)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/2379780/)（原图：`https://images.loopyhop.com/gameplayatlas/c05b09c45a93c43df70c3f17.jpg`）
- **杀戮尖塔**（Slay the Spire）：Runic Pyramid 阻止通常的回合末弃手，可以跨回合攒牌，但手牌上限仍会造成堵塞；它不等同于 Retain 关键字。
  - 观察要点：系统参考图：顶部可见遗物栏、中央是敌方行动；没有展示遗物选择或回合末处理过程。
  - 来源：[Community wiki](https://slay-the-spire.fandom.com/wiki/Runic_Pyramid)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/646570/)（原图：`https://images.loopyhop.com/gameplayatlas/82c30d3444cd2a30d9c25200.jpg`）

**对比**

前者放宽组合成立的条件；后者改变资源何时离开手中，重新塑造抽牌与费用管理。

**组合建议**

设计提案：让一个被动允许仓库隔一格也算相邻，玩家拿到它后必须重新排货以利用新的连线。

**相关机制**：把掷出的结果分配给行动（`deckbuilding-dice-allocation`，卡组构筑）；挑出不要的牌换一手（`deckbuilding-discard-redraw`，卡组构筑）；同一张牌，两种用途（`deckbuilding-dual-use-cards`，卡组构筑）；复制已经养好的牌（`deckbuilding-duplicate-investment`，卡组构筑）

**上手演练**

- 情境：编辑示例：原先必须五张同色才能点亮祭坛，玩家常常只凑到四张。
- 行动：玩家选取把门槛降为四张的被动。
- 结果：原本无法使用的手牌现在可以启动祭坛。
- 下一步：下一次奖励不再盲目加抽牌，而开始补祭坛触发后的收益。

**小原型**

- 范围：small；交互：solo
- 第一步：先做一个基础规则和一个明确例外，让同一手牌在获得被动前后可直接对比。
- 常见坑：不要把各种加伤害词条都叫改规则；首版必须改变至少一种合法行动。
- 可观察的试玩问题：玩家获得被动后会改变下一次选牌，并能指出新规则允许了什么。

---
