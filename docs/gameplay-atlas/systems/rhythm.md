# 节奏（rhythm）

> 节奏提示与节拍响应。

共 5 条机制。数据来自 [Gameplay Atlas](https://gameplayatlas.loopyhop.com/)，中文内容取自原站 `catalog.json`。

---

## 踩着拍点移动或出手 · `rhythm-onbeat-actions`

> 同一招什么时候出手，也会决定它能否奏效。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/rhythm-onbeat-actions/
- 标签：timing, planning, dexterity

**规则**

系统持续给出拍点，玩家要把移动、攻击等操作放在允许的时间窗口内。做对动作但时机偏离，可能无法执行或失去效果加成；下一拍到来前还要重新判断站位和目标。本条关注每次行动的时机，连续多次成功如何累积倍率属于另一条规则。

**核心循环**

1. 听出稳定拍点
2. 决定下一拍做什么
3. 在窗口内按下操作
4. 根据新位置与敌情接下一拍

**设计取舍**

- 下一拍用来靠近目标，还是先退开避开攻击？
- 现在抢着出手，还是等到合拍窗口再打得更有效？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 拍速 | 拍速越快，留给观察和选动作的时间越少。 |
| 允许误差 | 窗口变宽能降低操作门槛；过窄则容易让设备延迟掩盖策略判断。 |
| 离拍后果 | 不执行动作与只取消加成会产生不同压力，反馈应立即说明是哪一种。 |

**代表案例**

- **节奏地牢**（Crypt of the NecroDancer）：常规节拍角色随音乐移动或攻击；敌人也按各自规律逐拍行动，玩家要同时读懂节奏与安全站位。
  - 观察要点：系统参考图：地牢格子、敌人和底部节拍标记可见；单张图不展示按拍操作或金币倍率怎样变化。
  - 来源：[Official Steam store — Brace Yourself Games](https://store.steampowered.com/app/247080/)
  - 图片出处：[游戏商店/官方页面](https://www.nintendo.com/us/store/products/crypt-of-the-necrodancer-nintendo-switch-edition-switch/)（原图：`https://images.loopyhop.com/gameplayatlas/f5e17b241fb6c6a3c56da19a.avif`）
- **重金属：地狱歌手**（Metal: Hellsinger）：射击、冲刺和终结技可以跟随节拍；武器的出手节奏不同，玩家要把瞄准和行动时机配合起来。
  - 观察要点：系统参考图：第一人称武器和敌群呈现战斗背景；图中没有可读的节拍判定或狂怒倍率变化。
  - 来源：[Developer article — Xbox Wire](https://news.xbox.com/en-us/2022/09/07/fuel-the-music-in-metal-hellsinger/?ver=3.7.1)
  - 图片出处：[游戏商店/官方页面](https://www.playstation.com/en-us/games/metal-hellsinger/)（原图：`https://images.loopyhop.com/gameplayatlas/2991ec58514357a6e21e5090.avif`）

**对比**

节奏地牢把拍点变成格子移动与敌人行动的共同节奏；Hellsinger 把合拍操作放进持续瞄准的战斗。

**组合建议**

组合提案：敌人在下一拍前亮出攻击格，玩家每拍只能选一步移动或一次攻击，用固定节奏制造短促而清楚的战术决策。

**相关机制**：按住跨过整段长音（`rhythm-sustain-notes`，节奏）；连招变化奖励（`combat-combo-variation`，战斗）；无敌帧闪避（`combat-invulnerable-dodge`，战斗）；攻防共用耐力（`combat-stamina-budget`，战斗）

**上手演练**

- 情境：教学示例：三格走廊每秒一拍，敌人将在下一拍攻击中间格。
- 行动：玩家等到拍点，从中间格移到侧格。
- 结果：移动成功，敌人的攻击落在原位置，界面显示合拍。
- 下一步：下一拍敌人露出空当，要选择反击还是继续拉开。

**小原型**

- 范围：small；交互：solo
- 第一步：做五格小地图、一名按两拍循环的敌人、移动和攻击两个动作；用节拍声与闪光共同提示。
- 常见坑：输入、音频与画面时钟不一致，会让正确按拍也被判错；先提供校准与清楚的早晚反馈。
- 可观察的试玩问题：玩家失败后能否说清是选错方向，还是按早或按晚？

---

## 按住跨过整段长音 · `rhythm-sustain-notes`

> 按准开头只是开始，还要把输入保持到指定终点。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/rhythm-sustain-notes/
- 标签：timing, precision, dexterity

**规则**

长音标出开始和持续区段，玩家到点按下后必须维持对应输入。过早松开会丢失后续判定或收益；若同时出现别的提示，还要在保持长按的同时处理它。结束时是否另判一次松手，应由具体规则明确。

**核心循环**

1. 读出长音起点与长度
2. 到点按下并持续保持
3. 兼顾长音期间的新提示
4. 结束长音并准备下一个输入

**设计取舍**

- 长音还没结束时，怎样分配手指去处理另一条输入？
- 两个输入来不及兼顾时，要保住正在持续的长音，还是提前松开争取下一次命中？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 持续长度 | 更长会占用手指更久，只有搭配清楚的节奏变化才不容易变成单纯等待。 |
| 长按期间的并行输入 | 加入另一轨的短音能测试协调；应逐步增加，避免第一次就要求复杂指法。 |
| 松手判定 | 只要求按够时长更易理解；额外判定松手时刻会增加一个独立的精准操作。 |

**代表案例**

- **Spin Rhythm XD**（Spin Rhythm XD）：谱面包含需要持续保持的长音；开发者说明部分长音末端还有松手提示，更高难度也会引入节拍键长按。
  - 观察要点：系统参考图：音符轨道、转盘、连击与得分可见；此图不能证明长按从开始到结束的判定。
  - 来源：[Developer FAQ — Super Spin Digital](https://steamcommunity.com/app/1058830/discussions/0/1635292137562541494/)
  - 图片出处：[游戏商店/官方页面](https://www.nintendo.com/us/store/products/spin-rhythm-xd-switch/)（原图：`https://images.loopyhop.com/gameplayatlas/736a0beca59a8ae1778d11fc.avif`）
- **喵斯快跑**（Muse Dash）：谱面有上下轨长音，玩家保持对应输入；部分段落还要求在持续长音时击退其他敌人，形成一边按住、一边处理短音的协调。
  - 观察要点：系统参考图：战斗画面、连击数和生命状态可见；本图没有展示长按音符的完整持续区段。
  - 来源：[Community wiki — Muse Dash achievements](https://musedash.fandom.com/wiki/Achievements)
  - 图片出处：[游戏商店/官方页面](https://www.nintendo.com/us/store/products/muse-dash-switch/)（原图：`https://images.loopyhop.com/gameplayatlas/329680ff27485166e5935101.avif`）

**对比**

Spin Rhythm XD 可进一步检查长音末端的松手；Muse Dash 的典型变化是持续长音时还要处理另一组攻击。

**组合建议**

组合提案：用长按维持蒸汽阀门四拍，再在出锅窗口松手；另一口锅的提示穿插其中，形成保持与切换的取舍。

**相关机制**：听完提示，在指定拍回应（`rhythm-cue-response`，节奏）；提示消失后仍然接准拍子（`rhythm-hidden-beats`，节奏）；踩着拍点移动或出手（`rhythm-onbeat-actions`，节奏）；定量配料（`cooking-measurement-precision`，烹饪）

**上手演练**

- 情境：教学示例：左键长音持续四拍，第三拍另有一次右键短音。
- 行动：玩家左手一直按住，第三拍用右手点一下。
- 结果：长音的持续段被完整点亮，右侧短音也获得命中反馈。
- 下一步：下一组长音换到右键，需要提前调整两手分工。

**小原型**

- 范围：small；交互：solo
- 第一步：只做两个键、四个长音和两个穿插短音；显示长音起止以及保持是否中断。
- 常见坑：只在起点判定会让长按变成装饰；每帧乱扣分又会让一次误松被重复惩罚。
- 可观察的试玩问题：玩家能否指出自己是开头没按准，还是中途松开导致丢分？

---

## 听完提示，在指定拍回应 · `rhythm-cue-response`

> 不是听到声音就按，而是认出提示后等到该你回应的那一拍。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/rhythm-cue-response/
- 标签：timing, information, precision

**规则**

系统先给声音或动作提示，玩家根据已学会的规则推算回应时机，再用简短操作接上节奏。不同提示可以要求不同间隔；判定后立即反馈早了、晚了或正好。本条关注提示与回应的对应关系，不要求每拍都做动作。

**核心循环**

1. 辨认刚出现的提示
2. 按提示规则等待或数拍
3. 在目标拍执行回应
4. 利用反馈接住下一次提示

**设计取舍**

- 这段提示要求立刻接上，还是留出几拍再回应？
- 两个提示接连出现时，哪一次回应先到，怎样避免被后一个提示带乱？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 提示到回应的间隔 | 间隔越长，越依赖保持节拍；间隔变化应先用清楚提示教会。 |
| 提示种类 | 一种提示适合建立规则，多种提示会增加识别与切换负担。 |
| 提示重叠量 | 前一个回应还未结束就给新提示，会把简单反应变成多条节奏的协调。 |

**代表案例**

- **节奏医生**（Rhythm Doctor）：经典心跳先给出脉冲序列，玩家在第七拍按键完成治疗；重点是读懂节拍位置后准确补上回应。
  - 观察要点：系统参考图：心跳线、数字提示与病人状态可见；图中不展示完整数拍过程或静音拍点。
  - 来源：[Community wiki — Classic Beats](https://rhythm-doctor.fandom.com/wiki/Classic_Beats)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/774181/Rhythm_Doctor/)（原图：`https://images.loopyhop.com/gameplayatlas/b0855eb405f2dd03bdcd787b.jpg`）
- **节奏天国：精选合集**（Rhythm Heaven Megamix）：小游戏用声音与画面提示引导玩家在合适的拍子按键或触屏，例如按节奏回击乒乓球；先练习提示，再在歌曲中回应。
  - 观察要点：系统参考图：变色龙伸舌接取目标的小游戏场景；静态画面不含声音，也不能说明提示何时消失。
  - 来源：[Official Nintendo game page](https://www.nintendo.com/en-gb/Games/Nintendo-3DS-games/Rhythm-Paradise-Megamix-1091313.html)
  - 图片出处：[游戏商店/官方页面](https://www.nintendo.com/au/games/nintendo-3ds/rhythm-paradise-megamix/)（原图：`https://images.loopyhop.com/gameplayatlas/1171940aea6aaa6938f59b7a.jpg`）

**对比**

节奏医生的经典拍以第七拍为明确目标；节奏天国把提示与回应包装成不同的短动作场景。

**组合建议**

组合提案：三种机器图案搭配提示音，分别代表隔一拍、隔两拍或连续两次敲击；先给可反复试的短例子，再让玩家识别并回应混合提示。

**相关机制**：提示消失后仍然接准拍子（`rhythm-hidden-beats`，节奏）；按住跨过整段长音（`rhythm-sustain-notes`，节奏）；时间回拨与因果调整（`puzzles-time-scrubbing`，解谜）；踩着拍点移动或出手（`rhythm-onbeat-actions`，节奏）

**上手演练**

- 情境：教学示例：两声短铃代表“再等两拍后敲击”，每拍相隔一秒。
- 行动：玩家听完后默数两拍，再按空格。
- 结果：机器亮绿灯并回放正确时点，确认这次回应没有抢早。
- 下一步：下一次换成一声长铃，玩家需要套用另一种等待规则。

**小原型**

- 范围：small；交互：solo
- 第一步：用一个键、两种音色提示和两个固定等待间隔，提供可重复的练习段与早晚反馈。
- 常见坑：用几乎相同的音色表示完全不同的回应，会让失误来自辨认困难，而非节奏挑战。
- 可观察的试玩问题：不看说明重试时，玩家能否预测下一次应该在哪一拍按？

---

## 提示消失后仍然接准拍子 · `rhythm-hidden-beats`

> 先让玩家听懂节奏，再拿掉一部分提示，检验能否自己把拍子续下去。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/rhythm-hidden-beats/
- 标签：timing, information, precision

**规则**

一段稳定节奏先建立参照，随后部分声音或画面提示暂时消失，但判定时间仍照常前进。玩家要在心里保持间隔，在不可见或无声的目标拍回应；提示回来后可以重新校准。本条新增的约束是缺少外部参照，而不是多记一串按钮。

**核心循环**

1. 用完整提示建立拍感
2. 发现哪些提示被拿掉
3. 在空白段继续计拍并输入
4. 对照回来的提示修正节奏

**设计取舍**

- 画面干扰与原节奏不一致时，要跟着变化追赶，还是守住原来的间隔？
- 空白段结束后发现偏快，要从哪个新提示重新对齐，避免越按越乱？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 空白段长度 | 空白越长，微小误差越容易积累；短空白更适合第一次教学。 |
| 保留的参照 | 保留音乐、动画或部分拍点会提供不同程度的帮助，不能把全部关闭当成唯一加难方法。 |
| 重新对齐的机会 | 规律出现的强提示能让一次漂移有机会恢复，不必失败到段落结束。 |

**代表案例**

- **节奏医生**（Rhythm Doctor）：经典心跳上的 Row Xs 会让指定拍静音，拍序仍继续，玩家需要在心里数过缺声的位置再完成回应。
  - 观察要点：系统参考图：心跳线、数字提示与病人状态可见；图中不展示完整数拍过程或静音拍点。
  - 来源：[Community wiki — Row Xs](https://wiki.rhythm.cafe/page/Row_Xs)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/774181/Rhythm_Doctor/)（原图：`https://images.loopyhop.com/gameplayatlas/b0855eb405f2dd03bdcd787b.jpg`）
- **节奏天国：精选合集**（Rhythm Heaven Megamix）：部分小游戏会改变或移除声音、画面提示，甚至让音乐消失；玩家仍需依靠已经建立的节奏完成操作。
  - 观察要点：系统参考图：变色龙伸舌接取目标的小游戏场景；静态画面不含声音，也不能说明提示何时消失。
  - 来源：[Official Nintendo game page](https://www.nintendo.com/en-gb/Games/Nintendo-3DS-games/Rhythm-Paradise-Megamix-1091313.html)
  - 图片出处：[游戏商店/官方页面](https://www.nintendo.com/au/games/nintendo-3ds/rhythm-paradise-megamix/)（原图：`https://images.loopyhop.com/gameplayatlas/1171940aea6aaa6938f59b7a.jpg`）

**对比**

节奏医生以指定拍静音制造缺口；节奏天国会用多种提示变化或消失打乱外部参照。

**组合建议**

组合提案：黑暗走廊的机关按固定节奏开合，点亮灯具才能看到拍点提示，但灯油有限；玩家可熄灯靠内在节拍通过，或消耗灯油重新对齐。

**相关机制**：听完提示，在指定拍回应（`rhythm-cue-response`，节奏）；按住跨过整段长音（`rhythm-sustain-notes`，节奏）；踩着拍点移动或出手（`rhythm-onbeat-actions`，节奏）；连续合拍，保住收益倍率（`rhythm-streak-multiplier`，节奏）

**上手演练**

- 情境：教学示例：先响四次等间隔鼓点，接下来四拍静音，第八拍仍要求敲击。
- 行动：玩家在静音段继续默数五、六、七、八，并在八时按键。
- 结果：系统显示晚了半拍，并在下一组首拍重新给出强鼓点。
- 下一步：玩家用新的首拍重建间隔，再挑战下一段静音。

**小原型**

- 范围：small；交互：solo
- 第一步：做八拍循环，只隐藏中间两拍，仍给出命中目标与误差；熟悉后再扩大缺口。
- 常见坑：提示消失时若实际拍速也偷偷变化，玩家无法从已有信息推算正确答案。
- 可观察的试玩问题：玩家是否能在提示回来时主动校正，而不是只能重新开始整关？

---

## 连续合拍，保住收益倍率 · `rhythm-streak-multiplier`

> 一连串稳定表现会让后面的行动更值钱，也让下一次失误更可惜。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/rhythm-streak-multiplier/
- 标签：timing, risk, progression

**规则**

系统记录一段连续合格的行动，达到条件就提高伤害、得分或资源收益；失误会降低或重置这份奖励。玩家不只要完成眼前动作，还要决定是否为了额外收益冒着断连风险。本条关注累积成果的保留，不以每招不同或单次踩准拍点作为完整玩法。

**核心循环**

1. 连续完成合格行动
2. 看到倍率逐步提高
3. 选择稳住连锁或挑战更难目标
4. 保住奖励，或失误后重新积累

**设计取舍**

- 倍率已经很高时，先处理容易命中的目标，还是冒险追击更高收益的目标？
- 当前局面容易受伤断连，要绕路维持节奏，还是接受掉倍率换一个更好位置？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 升级门槛与上限 | 门槛低能快速建立正反馈；上限高会让高手与新手的收益差距变大。 |
| 断连惩罚 | 掉一级比全清零更容易恢复；惩罚应与玩家投入的连续时间相称。 |
| 奖励的用途 | 只加分主要服务挑战成绩；提高伤害或收入会进一步改变之后的战斗与购买能力。 |

**代表案例**

- **重金属：地狱歌手**（Metal: Hellsinger）：合拍射击、冲刺与终结等行动推动 Fury 倍率；倍率越高，伤害越高，音乐层次也更完整，最高状态会加入人声。
  - 观察要点：系统参考图：第一人称武器和敌群呈现战斗背景；图中没有可读的节拍判定或狂怒倍率变化。
  - 来源：[Developer article — Xbox Wire](https://news.xbox.com/en-us/2022/09/07/fuel-the-music-in-metal-hellsinger/?ver=3.7.1)
  - 图片出处：[游戏商店/官方页面](https://www.playstation.com/en-us/games/metal-hellsinger/)（原图：`https://images.loopyhop.com/gameplayatlas/2991ec58514357a6e21e5090.avif`）
- **节奏地牢**（Crypt of the NecroDancer）：击败敌人会提升 Groove Chain，影响金币收益；漏拍、离拍或通常的受伤会让连锁回到基础水平，部分装备会改变保护规则。
  - 观察要点：系统参考图：地牢格子、敌人和底部节拍标记可见；单张图不展示按拍操作或金币倍率怎样变化。
  - 来源：[Community wiki — Crypt of the NecroDancer Groove Chain](https://crypt-of-the-necrodancer.fandom.com/wiki/Groove_Chain)
  - 图片出处：[游戏商店/官方页面](https://www.nintendo.com/us/store/products/crypt-of-the-necrodancer-nintendo-switch-edition-switch/)（原图：`https://images.loopyhop.com/gameplayatlas/f5e17b241fb6c6a3c56da19a.avif`）

**对比**

Hellsinger 用伤害和音乐层次立即奖励连贯表现；节奏地牢把稳定表现转换成金币收益，影响地牢内的购买选择。

**组合建议**

组合提案：配装容量只够选择“断连只掉一级”或“最高倍率更高”其中一件，玩家在容易保住与收益更高之间选自己的风险。

**相关机制**：听完提示，在指定拍回应（`rhythm-cue-response`，节奏）；提示消失后仍然接准拍子（`rhythm-hidden-beats`，节奏）；踩着拍点移动或出手（`rhythm-onbeat-actions`，节奏）；按住跨过整段长音（`rhythm-sustain-notes`，节奏）

**上手演练**

- 情境：教学示例：连续命中三次升到两倍奖励，漏拍会降回一倍；面前有一个近目标和一个远目标。
- 行动：玩家已连中两次，先选更容易把握的近目标。
- 结果：第三次命中让倍率亮到两倍，下一次成功会拿到更多奖励。
- 下一步：现在追击远目标更有价值，但一旦失手也会失去刚攒出的倍率。

**小原型**

- 范围：small；交互：solo
- 第一步：用一个键、两档奖励和一个可见连中计数；只设一种断连原因，先测试玩家是否看懂收益变化。
- 常见坑：倍率掉落若没有指出原因，会让玩家把正常失误误解为系统随意扣奖。
- 可观察的试玩问题：倍率快升级或已经很高时，玩家是否会主动改变目标选择来保住它？

---
