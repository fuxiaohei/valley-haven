# 钓鱼（fishing）

> 抛竿、咬钩、张力与鱼种搜索。

共 10 条机制。数据来自 [Gameplay Atlas](https://gameplayatlas.loopyhop.com/)，中文内容取自原站 `catalog.json`。

---

## 咬钩时机判断 · `fishing-bite-window`

> 从试探动作中识别真咬钩，在短窗口内提竿。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/fishing-bite-window/
- 标签：timing, information, precision
- 预览案例：`1`

**规则**

玩家抛出鱼钩后等待信号，在真正咬钩时按键提竿。等待时间并不固定，过早或过晚行动可能空竿；浮标、音效或提示符把不可见的水下状态转成可判断的信息。

**核心循环**

1. 把鱼钩投入水中
2. 等待并辨认信号
3. 在窗口内提竿
4. 进入收线或重新抛竿

**设计取舍**

- 浮标只是轻晃，还是已经真正下沉？现在提竿能抢到机会，也可能太早空竿。
- 已经出现咬钩信号，要立即提竿，还是再等一瞬确认并承担错过窗口的风险？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 有效窗口 | 窄窗口强调反应，宽窗口更适合休闲与辅助操作。 |
| 信号差异 | 真假信号越接近越需要注意力，也越容易令人疲劳。 |

**代表案例**

- **星露谷物语**（Stardew Valley）：出现咬钩提示和音效后及时按键，才会进入鱼类的钓鱼小游戏。
  - 观察要点：咬钩后的捕获界面与浮标位置清晰可见；这张图展示下一阶段，不展示咬钩瞬间的提示窗口。
  - 来源：[Stardew Valley Wiki](https://stardewvalleywiki.com/Fishing)
  - 图片出处：[游戏商店/官方页面](https://www.gamesradar.com/stardew-valley-prismatic-shard-farming/)（原图：`https://images.loopyhop.com/gameplayatlas/c6411c596fc9018b514712f4.jpg`）
- **澳洲梦想镇**（Dinkum）：鱼会先靠近并试探浮标，真正下沉时提竿；随后才开始与鱼拉扯。
  - 观察要点：船上人物持有钓竿，可观察钓鱼与水上移动的结合；截图不展示正确提竿时机。
  - 来源：[Neoseeker guide](https://www.neoseeker.com/dinkum/Fishing)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1062520/)（原图：`https://images.loopyhop.com/gameplayatlas/1f6a259276f7ee5762d088ba.jpg`）

**对比**

星露谷使用明确提示引导反应；Dinkum把辨认浮标动作纳入准备阶段。

**组合建议**

设计提案：水面视线被雾遮挡时加强音效，让玩家选择更安静但距离更远的钓位。

**相关机制**：收线与张力控制（`fishing-line-tension`，钓鱼）；追踪鱼标（`fishing-target-tracking`，钓鱼）；分级警觉与潜行绕路（`exploration-stealth-awareness`，潜行）；抛竿落点选择（`fishing-cast-placement`，钓鱼）

**上手演练**

- 情境：浮标轻晃两次，鱼还没有真正吞钩。
- 行动：你继续等，直到浮标明显下沉才按提竿。
- 结果：按在有效窗口内进入收线；抢先按会空竿。
- 下一步：失手后重新抛竿，利用刚才的反馈辨认下一次信号。

**小原型**

- 范围：small；交互：solo
- 第一步：做“等待／试探／真咬钩／逃走”四态和一个按键，让真假信号有可学习差异。
- 常见坑：先别增加鱼种与装备；如果失败原因不清楚，更多内容只会放大猜测感。
- 可观察的试玩问题：试玩几轮后，玩家能否说出自己是按早了还是按晚了，并提高成功率？

---

## 收线与张力控制 · `fishing-line-tension`

> 在鱼挣扎时松手，在停顿时回收距离。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/fishing-line-tension/
- 标签：risk, timing, precision

**规则**

玩家交替收线和放松，以缩短鱼与岸边的距离，同时避免鱼线张力超过上限。持续猛拉可能断线，放手过久则丢失进度；距离与张力反馈让风险始终可读。

**核心循环**

1. 观察鱼是否挣扎
2. 平静时收线
3. 张力升高时松开
4. 重复直到拉近鱼

**设计取舍**

- 再多收一点能更快拉近鱼，但是否还有余量承受下一次突然挣扎？
- 鱼刚平静下来，是立刻收线追进度，还是继续松手把张力降得更低？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 张力恢复速度 | 恢复快允许短促冲刺，恢复慢要求更保守节奏。 |
| 挣扎规律 | 固定节奏可学习，随机变化则强调读反馈。 |

**代表案例**

- **澳洲梦想镇**（Dinkum）：鱼挣扎时持续收线会增加断线风险，玩家应在它平静时拉近距离。
  - 观察要点：观察船上垂钓的站位与鱼线朝向；张力变化属于操作过程，不能由这一帧确认。
  - 来源：[Neoseeker guide](https://www.neoseeker.com/dinkum/Fishing)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1062520/)（原图：`https://images.loopyhop.com/gameplayatlas/1f6a259276f7ee5762d088ba.jpg`）
- **护核纪元**（Core Keeper）：启用 Legacy fishing minigame 时，玩家在鱼休息与挣扎阶段间切换收线；该小游戏为可选设置。
  - 观察要点：旧版钓鱼界面同时显示鱼的位置与下方张力条，观察“接近捕获”和“即将断线”如何分开反馈。
  - 来源：[Core Keeper community wiki](https://core-keeper.fandom.com/wiki/Fishing)
  - 图片出处：[游戏商店/官方页面](https://www.eurogamer.pl/the-core-wedka-lowienie-ryb-fishing-rod)（原图：`https://images.loopyhop.com/gameplayatlas/bc79c479186f28830072fcda.jpg`）

**对比**

Dinkum在场景中的鱼与鱼线传达拉扯；护核纪元的旧版小游戏使用专门的进度与张力显示。

**组合建议**

设计提案：耐久鱼线承受高张力，但占背包更多空间；远征前决定稳定性与携带量。

**相关机制**：瞬间招架（`combat-timed-parry`，战斗）；咬钩时机判断（`fishing-bite-window`，钓鱼）；追踪鱼标（`fishing-target-tracking`，钓鱼）；失衡积累与处决窗口（`combat-posture-break`，战斗）

**上手演练**

- 情境：鱼还很远，张力条接近上限，鱼刚开始猛烈挣扎。
- 行动：你松开收线，等张力下降，再趁鱼平静时拉回。
- 结果：距离缩短，但猛拉会再次抬高断线风险。
- 下一步：在下一次挣扎前保留张力余量，重复收放。

**小原型**

- 范围：small；交互：solo
- 第一步：用距离与张力两条数值、鱼的平静／挣扎两态和收线按钮即可验证。
- 常见坑：若张力变化全靠随机且没有预兆，松手会变成猜测；先做清楚的行为反馈。
- 可观察的试玩问题：检查玩家是否主动在危险前松手，以及更熟悉鱼后能否更快完成捕获。

---

## 追踪鱼标 · `fishing-target-tracking`

> 持续把控制区覆盖在鱼标上，累积捕获进度。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/fishing-target-tracking/
- 标签：dexterity, precision, timing

**规则**

玩家通过按住与松开按钮移动控制条，使鱼标尽量留在条内。重力或惯性阻止瞬间精确定位，鱼又会改变位置；覆盖时进度增长，离开时倒退，考验持续纠偏。

**核心循环**

1. 读取鱼标移动方向
2. 短按或持续按压调整控制条
3. 保持覆盖累积进度
4. 补救偏离并完成捕获

**设计取舍**

- 追着鱼的当前位置跑容易过冲，预判转向更有效。
- 稳定在鱼的常用区域，还是积极追每次跳动，取决于进度损失速度。

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 控制条宽度 | 更宽提高容错，更窄强化精准控制。 |
| 控制惯性 | 惯性越大越需要预判，越小越像直接跟随光标。 |

**代表案例**

- **星露谷物语**（Stardew Valley）：把绿色控制条保持在鱼图标位置，填满捕获进度；鱼种会表现不同移动行为。
  - 观察要点：绿色控制条覆盖鱼标，右侧进度条独立显示捕获进展；可直接理解覆盖目标与累计进度的关系。
  - 来源：[Stardew Valley Wiki](https://stardewvalleywiki.com/Fishing)
  - 图片出处：[游戏商店/官方页面](https://www.gamesradar.com/stardew-valley-prismatic-shard-farming/)（原图：`https://images.loopyhop.com/gameplayatlas/c6411c596fc9018b514712f4.jpg`）
- **守墓人**（Graveyard Keeper）：按键控制有重量感的黄色条覆盖鱼，旁边绿色进度条显示捕获进展。
  - 观察要点：画面展示瀑布钓点、抛投区域与鱼饵选择界面；它是捕获小游戏之前的准备画面。
  - 来源：[Neoseeker guide](https://www.neoseeker.com/graveyard-keeper/appendix/Fishing)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/599140/)（原图：`https://images.loopyhop.com/gameplayatlas/125c661b4c5e64182d6ece5e.jpg`）

**对比**

两个例子共享连续追踪原型，差异主要落在控制手感、鱼行为和外围装备系统。

**组合建议**

设计提案：魔法鱼会制造短暂假鱼标，玩家需要记住真实轨迹，而不只是追随最亮的目标。

**相关机制**：咬钩时机判断（`fishing-bite-window`，钓鱼）；收线与张力控制（`fishing-line-tension`，钓鱼）；连招变化奖励（`combat-combo-variation`，战斗）；无敌帧闪避（`combat-invulnerable-dodge`，战斗）

**上手演练**

- 情境：鱼标开始向上移动，你的控制条仍在下方。
- 行动：你先长按追上，再改成短按，避免控制条冲过头。
- 结果：鱼标留在条内时进度增加，离开后进度下降。
- 下一步：鱼一转向就调整按压节奏，直到捕获条填满。

**小原型**

- 范围：small；交互：solo
- 第一步：做一条纵向轨道、受重力影响的控制条和一种往返鱼标运动，不需要水面场景。
- 常见坑：大量突然反向或高速跳动会掩盖控制学习；先让一种运动模式稳定可读。
- 可观察的试玩问题：同一条鱼重复试玩时，玩家是否减少过冲，并学会用短按维持位置？

---

## 鱼种栖息地搜索 · `fishing-habitat-search`

> 把“去哪钓”做成有证据可推断的探索问题。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/fishing-habitat-search/
- 标签：discovery, information, planning

**规则**

玩家根据鱼种的地点、时间和环境条件寻找合适钓点，再用捕获结果更新认知。只提高操作熟练度无法弥补错误环境；图鉴和线索把反复试探变成知识积累。

**核心循环**

1. 选择目标鱼种
2. 整理环境线索
3. 前往匹配地点试钓
4. 记录结果并缩小范围

**设计取舍**

- 等待已知的正确时间，还是先探查未知水域，形成确定性与发现的取舍。
- 连续没钓到目标时，是继续投入时间，还是根据地点、天气或时段换一个条件试试？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 条件组合数 | 地点、天气、时段叠加越多，规划越复杂，也越需要清晰记录。 |
| 失败信息量 | 明确反馈不符条件可减少盲试，完全随机则更难学习。 |

**代表案例**

- **星露谷物语**（Stardew Valley）：鱼种分布受地点、季节、天气和时间等条件影响；不是每个条件都适用于每条鱼。
  - 观察要点：冬季池塘的环境、日期、时刻与钓鱼界面同时出现；可观察环境线索，不据此推断所有鱼种的出现条件。
  - 来源：[Stardew Valley Wiki](https://stardewvalleywiki.com/Fish)
  - 图片出处：[游戏商店/官方页面](https://www.windowscentral.com/stardew-valley-beginners-guide-how-play-make-money-and-more)（原图：`https://images.loopyhop.com/gameplayatlas/67ab97945a8c9499cead1a95.png`）
- **守墓人**（Graveyard Keeper）：不同钓点、抛投区域、鱼竿、鱼饵与昼夜会改变可捕获鱼种和机会；玩家逐步解锁更多地点。
  - 观察要点：瀑布钓点的准备界面显示不同抛投区域；观察选点如何变成捕获前的明确选择。
  - 来源：[Neoseeker guide](https://www.neoseeker.com/graveyard-keeper/appendix/Fishing)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/599140/)（原图：`https://images.loopyhop.com/gameplayatlas/125c661b4c5e64182d6ece5e.jpg`）

**对比**

星露谷强调季节与天气中的出行安排；守墓人还把同一钓点划分成可选择的抛投区域。

**组合建议**

设计提案：玩家通过修复湿地恢复鱼类栖息地，图鉴完成度来自环境改造，而不只是重复抛竿。

**相关机制**：探索换取地图信息（`exploration-earned-map`，探索）；房间资格判定（`building-room-requirements`，建造）；能力解锁旧路径（`exploration-ability-gates`，探索）；逐步解锁的快速旅行（`exploration-fast-travel-network`，探索）

**上手演练**

- 情境：图鉴说目标鱼喜欢雨天河流，你今天在晴天湖边一直没钓到。
- 行动：你记录本次条件，等下雨后换到河边。
- 结果：新渔获支持或否定猜测，图鉴逐渐补全条件。
- 下一步：带着新的线索规划下一次出行，减少盲目试钓。

**小原型**

- 范围：small；交互：solo
- 第一步：先做3个钓点、2种天气和少量鱼种条件，用地点选择页即可测试。
- 常见坑：不要同时隐藏太多条件；玩家需要能把捕获结果归因到某个可观察变化。
- 可观察的试玩问题：给两次失败记录后，玩家能否提出明确的新钓点或新时段，而非继续原地重复？

---

## 鱼饵选择 · `fishing-bait-loadout`

> 钓鱼前的消耗品选择，改变等待、命中与目标分布。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/fishing-bait-loadout/
- 标签：economy, planning, randomness

**规则**

玩家准备并装上鱼饵，用持续消耗换取更快或更定向的渔获。不同鱼饵作用不同，成本需要按整次出行计算；玩家通过等待时间与捕获构成判断是否值得继续使用。

**核心循环**

1. 确定本次钓鱼目标
2. 挑选并携带鱼饵
3. 试钓并观察效果
4. 更换鱼饵或补充库存

**设计取舍**

- 贵鱼饵能省时间，但普通目标未必值得消耗稀缺材料。
- 这次更需要缩短等待，还是提高目标鱼种的机会？该为哪一种效果付费？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 消耗概率 | 必定消耗便于算成本，概率消耗增加库存不确定性。 |
| 目标选择强度 | 强定向减少无用渔获，弱定向保留意外发现。 |

**代表案例**

- **星露谷物语**（Stardew Valley）：普通鱼饵缩短等待；针对性鱼饵提高对应鱼种出现机会，让用途超过单纯提速。
  - 观察要点：钓鱼界面与季节、时间并排显示，提供出钓场景参考；当前鱼饵类型并未在截图中显示。
  - 来源：[Stardew Valley Wiki](https://stardewvalleywiki.com/Bait)
  - 图片出处：[游戏商店/官方页面](https://www.windowscentral.com/stardew-valley-beginners-guide-how-play-make-money-and-more)（原图：`https://images.loopyhop.com/gameplayatlas/67ab97945a8c9499cead1a95.png`）
- **守墓人**（Graveyard Keeper）：玩家在钓鱼准备界面选择鱼饵；鱼饵与鱼竿、区域及时间共同影响可以遇到的鱼。
  - 观察要点：下方可见鱼饵选择栏，上方显示钓点区域；观察消耗品选择被放在抛竿之前。
  - 来源：[Neoseeker guide](https://www.neoseeker.com/graveyard-keeper/appendix/Fishing)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/599140/)（原图：`https://images.loopyhop.com/gameplayatlas/125c661b4c5e64182d6ece5e.jpg`）

**对比**

星露谷用不同鱼饵区分提速与定向目标；守墓人把鱼饵与鱼竿、区域组合用于选择候选渔获。

**组合建议**

设计提案：各地区昆虫可制成鱼饵，白天采集路线决定夜间能专门寻找哪些鱼。

**相关机制**：鱼塘繁育（`fishing-pond-production`，钓鱼）；抛竿落点选择（`fishing-cast-placement`，钓鱼）；钓具捕获资格（`fishing-equipment-access`，钓鱼）；鱼种栖息地搜索（`fishing-habitat-search`，钓鱼）

**上手演练**

- 情境：你要找一种稀有鱼，背包里有便宜通用饵和昂贵定向饵。
- 行动：先确认钓点合适，再用定向饵减少无关渔获。
- 结果：每次尝试消耗鱼饵，渔获分布显示投入是否有效。
- 下一步：目标到手后换回便宜饵，把稀缺饵留到下次。

**小原型**

- 范围：small；交互：solo
- 第一步：做两种效果清楚的鱼饵、可见库存和一组钓鱼结果记录，先不用操作小游戏。
- 常见坑：只增加成功率容易变成单线升级；不同鱼饵应服务不同目标并有可见成本。
- 可观察的试玩问题：切换“随便赚钱”和“找特定鱼”两个目标，玩家是否会换鱼饵？

---

## 抛竿落点选择 · `fishing-cast-placement`

> 一次出手前，把距离、角度和鱼的位置考虑进去。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/fishing-cast-placement/
- 标签：spatial, precision, planning

**规则**

玩家调整站位或蓄力，把浮标投向有价值的位置。距离过短、落点偏离或靠岸太近可能降低效率；反馈来自落点、水面标记与鱼的接近行为，而非只看是否按下按钮。

**核心循环**

1. 观察岸线与水面
2. 调整站位与抛投力度
3. 确认落点
4. 等待或收回重投

**设计取舍**

- 追求最远距离可能错过近处的特殊水面，远不等于好。
- 移动到更合适的岸边有时间成本，但可能省下多次空等。

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 落点容错 | 大范围有效区适合放松，小范围热点鼓励瞄准。 |
| 重投成本 | 免费重投鼓励练习，消耗体力或时间则增加承诺感。 |

**代表案例**

- **星露谷物语**（Stardew Valley）：抛竿距离与浮标离岸距离有关，水面气泡可提高咬钩效率；玩家可调整抛投。
  - 观察要点：浮标落在码头外侧，鱼线连接角色与水面落点；观察可站立位置和目标水格的空间关系。
  - 来源：[Stardew Valley Wiki](https://stardewvalleywiki.com/Fishing)
  - 图片出处：[游戏商店/官方页面](https://www.gamesradar.com/stardew-valley-prismatic-shard-farming/)（原图：`https://images.loopyhop.com/gameplayatlas/c6411c596fc9018b514712f4.jpg`）
- **澳洲梦想镇**（Dinkum）：先观察水中可见的鱼，把浮标抛到它附近，等待它接近并咬钩。
  - 观察要点：船上钓竿指向周围水面，可比较船只站位与抛投方向；图中未展示浮标最终落点。
  - 来源：[Neoseeker guide](https://www.neoseeker.com/dinkum/Fishing)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1062520/)（原图：`https://images.loopyhop.com/gameplayatlas/1f6a259276f7ee5762d088ba.jpg`）

**对比**

星露谷主要优化水格条件；Dinkum让玩家围绕可见游鱼瞄准。

**组合建议**

设计提案：河流把浮标带向下游，玩家要从上游抛投，利用水流把饵送进遮蔽物后方。

**相关机制**：钓具捕获资格（`fishing-equipment-access`，钓鱼）；鱼饵选择（`fishing-bait-loadout`，钓鱼）；咬钩时机判断（`fishing-bite-window`，钓鱼）；鱼种栖息地搜索（`fishing-habitat-search`，钓鱼）

**上手演练**

- 情境：鱼群在右侧近岸，正前方虽然更远却没有动静。
- 行动：你向右换站位，降低抛投力度，把浮标落到鱼群附近。
- 结果：落点与目标距离可见，投偏后可以选择立即重投。
- 下一步：鱼群位置变化后，再重新选择站位与力度。

**小原型**

- 范围：small；交互：solo
- 第一步：做一块平面水域、可见目标圆和蓄力抛投抛物线，先用静止目标。
- 常见坑：风向、移动鱼群与复杂岸线同时加入，会让玩家不知道哪项造成偏差。
- 可观察的试玩问题：连续三次抛投后，玩家能否有方向地调整力度与站位，让落点更接近目标？

---

## 布置捕捞陷阱 · `fishing-passive-traps`

> 把即时操作换成选点、等待与回收路线。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/fishing-passive-traps/
- 标签：planning, time, optimization

**规则**

玩家把捕捞装置放进水域，在离开期间积累渔获，再回来收取、补充或维修。装置数量与维护成本限制规模；收益取决于布点环境和回访频率。

**核心循环**

1. 选择投放水域
2. 布置装置并满足启动条件
3. 完成其他活动
4. 回收渔获并维护

**设计取舍**

- 高收益远点是否值得绕路，要按整条回收路线计算。
- 放太多陷阱可能把休闲副业变成每日维护工作。

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 容量上限 | 低容量推动高频回访，高容量允许长途探索。 |
| 维护方式 | 补饵消耗资源，维修制造停机，二者会形成不同节奏。 |

**代表案例**

- **星露谷物语**（Stardew Valley）：蟹笼通常需要鱼饵，次日可收取渔获或垃圾，再重新补饵。
  - 观察要点：一圈蟹笼顶端的产物气泡提示待收获内容，其中包含垃圾；观察布置密度与清晰的回收反馈。
  - 来源：[Stardew Valley Wiki](https://stardewvalleywiki.com/Crab_Pot)
  - 图片出处：[游戏商店/官方页面](https://alfabetajuega.com/guia/guia-completa-stardew-valley/stardew-valley-trampas-cangrejo)（原图：`https://images.loopyhop.com/gameplayatlas/efdbf26c0db8bcbe6fc56850.webp`）
- **渔帆暗涌**（DREDGE）：蟹笼在水中被动捕获，玩家需管理位置、容量与使用耐久，并安排回收。
  - 观察要点：蟹笼提示明确列出使用天数、捕获速率和容量，旁边是投放操作；可直接观察维护与空间成本如何呈现。
  - 来源：[DREDGE Wiki](https://dredge.wiki.gg/wiki/Crabs)
  - 图片出处：[游戏商店/官方页面](https://www.gamedeveloper.com/design/deep-dive-the-surprising-depth-of-spatial-inventories-in-dredge)（原图：`https://images.loopyhop.com/gameplayatlas/f8e705babbbead88bd54ebe9.png`）

**对比**

星露谷强调每日补饵循环；渔帆暗涌把布点与航线、耐久管理结合。

**组合建议**

设计提案：捕捞装置还能测水质，玩家在收获与调查污染源之间设计巡回路线。

**相关机制**：限时钓鱼赛事（`fishing-timed-contest`，钓鱼）；无人运输网络（`automation-aerial-logistics`，自动化）；传送带路径规划（`automation-belt-routing`，自动化）；生产模块蓝图复用（`automation-blueprint-reuse`，自动化）

**上手演练**

- 情境：你有3个捕笼，远湾产量高，但一次往返要花很久。
- 行动：你把两个放在日常路线旁，一个放到远湾试产。
- 结果：回访时得到渔获，也付出了路程与维护成本。
- 下一步：比较整趟收益后，把不划算的捕笼转移位置。

**小原型**

- 范围：small；交互：solo
- 第一步：用地图上的3个点、固定往返时间和捕笼库存计时，测试布点与回收安排。
- 常见坑：过多强制日常维护会把自主规划变成打卡；先检查回访频率是否有弹性。
- 可观察的试玩问题：玩家是否按总路程重新分布捕笼，而不只盯着单个点的最高产量？

---

## 鱼塘繁育 · `fishing-pond-production`

> 把一次成功捕获，转化为持续繁育的生产起点。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/fishing-pond-production/
- 标签：economy, progression, planning

**规则**

玩家把捕获的鱼放入鱼塘，等待繁殖或收集鱼卵，再决定提取多少存量。鱼塘空间有限，保留繁殖基础与立即出售之间存在取舍；不同鱼种改变产出价值。

**核心循环**

1. 捕获并选择种鱼
2. 建塘并放入鱼
3. 等待繁殖或产卵
4. 收获并保留生产基础

**设计取舍**

- 稀有鱼直接出售能回笼资金，留下繁殖则可能带来长期收益。
- 每个鱼塘投入哪种鱼，会锁定土地和后续维护方向。

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 繁殖速度 | 慢繁殖强调保护种群，快繁殖容易转成大规模流水线。 |
| 容量扩张条件 | 材料任务增加阶段目标，纯付费升级则更侧重资本积累。 |

**代表案例**

- **星露谷物语**（Stardew Valley）：鱼塘通常容纳同一种鱼，鱼会繁殖并提出扩大容量的物品需求，也可产出鱼卵等物品。
  - 观察要点：多个鱼塘分别标记不同鱼种与数量，角色正在塘边钓取；观察分塘管理和存量反馈。
  - 来源：[Stardew Valley Wiki](https://stardewvalleywiki.com/Fish_Pond)
  - 图片出处：[游戏商店/官方页面](https://www.altchar.com/game-news/stardew-valleys-update-will-let-you-raise-own-fish-afJsc3G5Y3r7)（原图：`https://images.loopyhop.com/gameplayatlas/26db450b25441e8a6555dbdc.jpg`）
- **澳洲梦想镇**（Dinkum）：鱼塘用于繁育鱼和生产鱼卵；玩家可用钓竿取出鱼，为继续繁殖腾出空间。
  - 观察要点：鱼塘界面把鱼群状态与育苗区分开显示；这一帧育苗区为空，不代表繁殖速率或完成结果。
  - 来源：[Dinkum community wiki](https://dinkum.fandom.com/wiki/Fish_Pond)
  - 图片出处：[游戏商店/官方页面](https://www.neoseeker.com/dinkum/Fishing)（原图：`https://images.loopyhop.com/gameplayatlas/524c4cecc7a377ae3c54039d.png`）

**对比**

星露谷强调鱼群的阶段性物品需求；Dinkum把取鱼、留空间与鱼卵生产连在一起。

**组合建议**

设计提案：鱼塘水质受上游农田影响，种植计划同时改变养殖收益，迫使两条产线协调。

**相关机制**：家畜日常照料（`farming-livestock-care`，种植与畜牧）；留种与再投资（`farming-seed-reinvestment`，种植与畜牧）；鱼饵选择（`fishing-bait-loadout`，钓鱼）；钓具捕获资格（`fishing-equipment-access`，钓鱼）

**上手演练**

- 情境：鱼塘快满了，卖掉全部鱼能拿到钱，却会失去生产基础。
- 行动：你只取出一部分，留下足够的种群继续繁育。
- 结果：获得收入并腾出容量，剩余鱼继续支撑后续产出。
- 下一步：下次收取前再看数量、订单和扩容需求。

**小原型**

- 范围：small；交互：solo
- 第一步：做一个有容量上限的鱼塘、繁育计时和“取出几条”的选择，先只用一种鱼。
- 常见坑：别把完整遗传、疾病与多鱼种生态一起塞入第一版；先测试提取与保留的平衡。
- 可观察的试玩问题：遇到紧急订单时，玩家是否理解抽空鱼塘会损失后续收益？

---

## 限时钓鱼赛事 · `fishing-timed-contest`

> 用短暂计分窗口，让熟悉的钓鱼变成路线与效率挑战。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/fishing-timed-contest/
- 标签：time, optimization, planning

**规则**

玩家在规定时间内捕获符合赛事条件的鱼，并按规则结算成绩。练习、装备和路线都在倒计时里变得重要；计分条件决定玩家追求数量、目标鱼种还是稀有度。

**核心循环**

1. 确认计分与截止规则
2. 准备钓具并选择路线
3. 在时限内捕获目标
4. 结算成绩并领取奖励

**设计取舍**

- 远处更好的钓点未必抵得过来回时间，路线要按赛制优化。
- 剩余时间只够少数尝试，要赌一条高分难鱼，还是继续稳定捕获容易的小鱼？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 计分方式 | 按数量鼓励快速目标，按价值则鼓励高风险选择。 |
| 准备期 | 提前公布赛制奖励规划，临场公布更考验适应。 |

**代表案例**

- **星露谷物语**（Stardew Valley）：冰雪节包含限时钓鱼比赛，在冰洞附近抛竿并争取足够数量的鱼。
  - 观察要点：冰洞周围的参赛者与左上角倒计时、鱼数同时可见，直接展示比赛的空间和计分压力。
  - 来源：[Stardew Valley Wiki](https://stardewvalleywiki.com/Festival_of_Ice)
  - 图片出处：[游戏商店/官方页面](https://pinion.jp/ガイド/stardew-valley各季節ごとのイベント-住民の誕生日一覧/)（原图：`https://images.loopyhop.com/gameplayatlas/c2c1c2deb9b5bc1c8ec86c6a.webp`）
- **澳洲梦想镇**（Dinkum）：Max举办钓鱼赛事，以指定赛事目标计分，玩家需要在结束前登记成绩。
  - 观察要点：船上多人钓鱼场景可参照移动和站位，但这不是赛事计分界面。
  - 来源：[Dinkum community wiki](https://dinkum.fandom.com/wiki/Fish_Catching_Comp)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1062520/)（原图：`https://images.loopyhop.com/gameplayatlas/1f6a259276f7ee5762d088ba.jpg`）

**对比**

星露谷把比赛集中在固定节庆场景；Dinkum把活动组织与岛屿上的钓鱼行动相连。

**组合建议**

设计提案：每轮只公布一种生态特征而非鱼名，玩家运用图鉴知识判断最有效的捕获路线。

**相关机制**：布置捕捞陷阱（`fishing-passive-traps`，钓鱼）；限时委托交付（`commerce-timed-contracts`，商业与贸易）；自动贸易路线（`commerce-trade-route-programming`，商业与贸易）；鱼饵选择（`fishing-bait-loadout`，钓鱼）

**上手演练**

- 情境：比赛剩60秒，近处容易钓到小鱼，远处可能有高分大鱼。
- 行动：你估算移动和拉鱼时间，选择继续在近点快速得分。
- 结果：计分条上涨，倒计时也在下降，每次转点都有机会成本。
- 下一步：结算后复盘空等与移动时间，下次改路线。

**小原型**

- 范围：small；交互：solo
- 第一步：做两个钓点、统一倒计时和一种明确计分方式，先让单人挑战自己的成绩。
- 常见坑：不要同时混合数量、重量、稀有度等多个不透明评分，先让玩家看懂为何得分。
- 可观察的试玩问题：剩余时间变少时，玩家是否调整目标，放弃来不及完成的远程选择？

---

## 钓具捕获资格 · `fishing-equipment-access`

> 新装备解锁新的可捕获范围，而不只是让旧任务变快。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/fishing-equipment-access/
- 标签：progression, planning, spatial

**规则**

玩家根据目标水域或鱼种准备兼容钓具，才能开始有效捕获。预算与携带空间限制全能配置；遭遇无法捕捞的地点会暴露下一项研究或采购目标。

**核心循环**

1. 发现尚不能捕获的目标
2. 识别所需钓具能力
3. 研究、购买并装配
4. 返回原地点验证解锁

**设计取舍**

- 为一个稀有目标专门换装，还是携带覆盖广的组合，会改变出行目的。
- 现在花钱解锁一种新水域，还是先用现有装备赚钱，等能兼顾更多目标再升级？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 装备覆盖宽度 | 单一适配促使换装，多类兼容减少回城但容易形成唯一最优解。 |
| 配置占地 | 装备越占空间，越必须在捕获范围与运货容量之间选择。 |

**代表案例**

- **渔帆暗涌**（DREDGE）：钓竿具有海岸、浅海等适配类型，装备要放入船体指定空间；不同捕捞方式覆盖不同鱼类。
  - 观察要点：船匠的钓竿商店与船体装备格位并排显示，可直接比较购买和装配的空间约束。
  - 来源：[DREDGE Wiki](https://dredge.wiki.gg/wiki/Equipment)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1562430/)（原图：`https://images.loopyhop.com/gameplayatlas/43cc8ba020fdc1d31ec5614b.jpg`）
- **守墓人**（Graveyard Keeper）：有三种鱼竿，所用鱼竿会改变可以捕获的鱼种；更换钓竿与鱼饵要服务于本次目标。
  - 观察要点：瀑布钓点的准备界面可用于理解出钓前配置；各鱼竿的鱼种限制不在这一帧完整显示。
  - 来源：[Neoseeker guide](https://www.neoseeker.com/graveyard-keeper/appendix/Fishing)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/599140/)（原图：`https://images.loopyhop.com/gameplayatlas/125c661b4c5e64182d6ece5e.jpg`）

**对比**

渔帆暗涌用水域适配类型与船体格位约束配置；守墓人通过鱼竿与鱼种之间的对应关系改变捕获范围。

**组合建议**

设计提案：船只一次只能装两种环境模块，玩家先收集线索，再决定本次远航放弃哪些水域。

**相关机制**：抛竿落点选择（`fishing-cast-placement`，钓鱼）；鱼塘繁育（`fishing-pond-production`，钓鱼）；逐步解锁的快速旅行（`exploration-fast-travel-network`，探索）；鱼饵选择（`fishing-bait-loadout`，钓鱼）

**上手演练**

- 情境：你发现深水钓点，但当前船上只有浅水钓具，安装位也有限。
- 行动：回港卸下一件旧装备，换上能处理深水目标的钓具。
- 结果：原先不可用的钓点变得可捕获，但其他功能可能被挤掉。
- 下一步：根据下一趟目标决定保留新装，还是换回通用配置。

**小原型**

- 范围：small；交互：solo
- 第一步：用3类钓点和2个装备槽做资格匹配，清楚显示缺少哪种能力。
- 常见坑：资格限制与捕获成功率要区分；不兼容时不应让玩家无意义地反复尝试。
- 可观察的试玩问题：玩家看到新钓点后，能否自行规划换装，并说出牺牲了哪个原有功能？

---
