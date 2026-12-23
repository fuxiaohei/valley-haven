# 战斗（combat）

> 战斗资源、连招、姿态与闪避。

共 18 条机制。数据来自 [Gameplay Atlas](https://gameplayatlas.loopyhop.com/)，中文内容取自原站 `catalog.json`。

---

## 攻防共用耐力 · `combat-stamina-budget`

> 每多打一刀，都在花掉下一次闪避的余量。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/combat-stamina-budget/
- 标签：timing, risk, planning

**规则**

攻击、翻滚和受击格挡消耗同一资源；停止消耗后恢复。玩家既要打出伤害，也要为敌人的下一轮反击留下行动额度，耐力条直接暴露透支风险。

**核心循环**

1. 观察敌人收招
2. 分配攻击与防守余量
3. 出手后撤或格挡
4. 恢复后再进场

**设计取舍**

- 追击残血还是保留翻滚？击杀收益与被反打风险直接冲突。
- 举盾安全但恢复较慢时，何时放下盾成为主动决策。

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 恢复延迟 | 延迟越长，连续贪刀后的空窗越危险。 |
| 动作成本差 | 重击成本高，玩家更重视命中把握和敌人的硬直。 |

**代表案例**

- **黑暗之魂3**（Dark Souls III）：普通攻击、重击、翻滚和冲刺都使用耐力；重击一般更贵，负重又影响翻滚表现。
  - 观察要点：系统参考图：观察交战距离与武器动作；静态图不能说明耐力恢复速度。
  - 来源：[Game guide / analysis](https://www.gamerguides.com/dark-souls-iii/guide/basics/gameplay-2824/combat-basics/stamina)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/374320/)（原图：`https://images.loopyhop.com/gameplayatlas/ee9c468a9f9c3b72a4109494.jpg`）
- **艾尔登法环**（Elden Ring）：战斗中攻击、闪避等行动消耗耐力；非战斗状态不消耗耐力，长途移动与战斗预算分开。
  - 观察要点：系统参考图：观察敌我距离和武器长度；耐力规则见文字来源。
  - 来源：[Official developer guide](https://en.bandainamcoent.eu/elden-ring/news/elden-ring-starter-guide-tips-know-playing-the-game)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1245620/)（原图：`https://images.loopyhop.com/gameplayatlas/142b567ac946b9328b7b709a.jpg`）

**对比**

两者都限制连续进攻；《艾尔登法环》明确放宽非战斗移动成本，降低赶路负担。

**组合建议**

设计提案：把重型采矿工具也接入耐力预算，遭遇敌人时可选择放弃挖掘以保留防御余量。

**相关机制**：掩体与侧翼包抄（`combat-cover-flanking`，战斗）；炸开掩体重画战场（`combat-destructible-cover`，战斗）；推拉敌人改变站位（`combat-forced-movement`，战斗）；范围攻击也会伤到队友（`combat-friendly-fire`，战斗）

**上手演练**

- 情境：你有 60 点耐力，攻击花 20，翻滚花 25。
- 行动：敌人刚收招，你砍一刀后停手，留下 40 点。
- 结果：敌人反击时，你仍能翻滚；如果砍两刀就只剩 20。
- 下一步：退开恢复，再判断下次空当能安全打几刀。

**小原型**

- 范围：small；交互：solo
- 第一步：做一个固定节奏敌人、攻击和翻滚两个按钮，以及会恢复的耐力条。
- 常见坑：先别加武器库；动作成本与敌人节奏没配好，更多武器只会放大问题。
- 可观察的试玩问题：观察玩家是否会在耐力没空时主动停手，并能说出保留耐力的原因。

---

## 瞬间招架 · `combat-timed-parry`

> 把防御从持续按住，变成一次有风险的时机判断。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/combat-timed-parry/
- 标签：timing, precision, risk

**规则**

观察攻击前摇，在命中前的短窗口输入招架。成功改变双方优势或返还进攻机会；过早可能只是普通格挡，过晚则受伤，具体结果由游戏规则决定。

**核心循环**

1. 识别来招
2. 等待命中窗口
3. 输入招架
4. 利用反击机会

**设计取舍**

- 招架可换取优势，但躲开往往更稳；对陌生招式要不要冒险？
- 连续攻击要求分辨节奏，不能用一次成功代替整串判断。

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 判定宽度 | 窗口越窄，熟练度差异越大，也更依赖清楚的音画提示。 |
| 失败保底 | 过早输入仍能格挡，可鼓励新手尝试；完全失防则提高赌博感。 |

**代表案例**

- **只狼：影逝二度**（Sekiro: Shadows Die Twice）：攻击即将命中时按防御可弹开，并对敌人架势施压；许多连续攻击需要逐次弹开。
  - 观察要点：系统参考图：观察近距离刀剑交锋；不能从单帧判断弹开是否成功。
  - 来源：[Official manual](https://www.fromsoftware.jp/manual/sekiroshadowsdietwice/stadia/mechanics.html)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/814380/)（原图：`https://images.loopyhop.com/gameplayatlas/469ce80eebc34ec4233508d1.jpg`）
- **死亡细胞**（Dead Cells）：盾牌在敌人攻击到达时举起可招架，近战与弹丸产生不同反馈；弹丸可以被反射。
  - 观察要点：系统参考图：观察横向来敌与防守朝向；招架窗口以规则来源为准。
  - 来源：[Community wiki](https://deadcells.wiki.gg/wiki/Shields)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/588650/)（原图：`https://images.loopyhop.com/gameplayatlas/5570ded11394e20d79d7ea31.jpg`）

**对比**

《只狼》把弹开串成持续对攻；《死亡细胞》的盾牌招架还承担弹丸反射与装备效果触发。

**组合建议**

设计提案：节拍机关也使用同一招架输入，先在无伤场景教会节奏，再在战斗中测试识别能力。

**相关机制**：失衡积累与处决窗口（`combat-posture-break`，战斗）；攻防共用耐力（`combat-stamina-budget`，战斗）；部位弱点瞄准（`combat-weakpoint-aim`，战斗）；连招变化奖励（`combat-combo-variation`，战斗）

**上手演练**

- 情境：敌人举刀蓄力；你可以后退，也可以等刀落下时招架。
- 行动：你观察刀的动作，在将要命中时按下防御。
- 结果：成功会让敌人露出破绽，按晚则受伤；声音与特效立即区分结果。
- 下一步：趁破绽反击，再观察下一招是否仍是相同节奏。

**小原型**

- 范围：medium；交互：solo
- 第一步：先做一名敌人的两种可辨认招式、招架判定和明确的成功反馈。
- 常见坑：动画、命中时刻和输入判定必须对齐；先别用随机延迟增加难度。
- 可观察的试玩问题：失败后让玩家说明按早还是按晚，检查他们能否凭反馈修正下一次操作。

---

## 无敌帧闪避 · `combat-invulnerable-dodge`

> 不只离开危险区，也能在正确瞬间穿过攻击。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/combat-invulnerable-dodge/
- 标签：timing, dexterity, spatial

**规则**

闪避动作在部分时间内不受特定伤害，动作结束后仍可能落在危险位置。玩家需要同时判断按键时机、移动方向和落点，反馈来自擦身而过与反击窗口。

**核心循环**

1. 读取攻击轨迹
2. 选定安全落点
3. 对齐闪避窗口
4. 回到可进攻距离

**设计取舍**

- 向外撤退更安全，穿过敌人可能更快进入背后反击位置。
- 连续闪避能脱险，却可能把自己送进下一组危险。

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 无敌时段占比 | 占比增大会降低精确时机要求，但落点仍可保持挑战。 |
| 冷却与连用次数 | 更长冷却迫使玩家预判，短冷却适合密集弹幕。 |

**代表案例**

- **哈迪斯**（Hades）：冲刺提供短暂无敌；可用升级改变冲刺次数。冲刺攻击与纯冲刺的安全性并不完全相同。
  - 观察要点：系统参考图：观察俯视战场中敌人与弹幕的分布；不能用截图测量无敌帧。
  - 来源：[Game guide / analysis](https://www.leereamsnyder.com/hades-build-guide)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1145360/)（原图：`https://images.loopyhop.com/gameplayatlas/e52c7a48405b5a280603ebeb.jpg`）
- **死亡细胞**（Dead Cells）：翻滚能躲过多数攻击、穿过敌人，还会缩小角色高度以通过狭窄通道；并非所有危险都可翻滚无视。
  - 观察要点：系统参考图：观察桥面、首领与攻击特效的横向关系；单帧不能测量翻滚无敌时间。
  - 来源：[Community wiki](https://deadcells.wiki.gg/wiki/Mechanics)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/588650/)（原图：`https://images.loopyhop.com/gameplayatlas/192561581df7fb557365c85c.jpg`）

**对比**

《哈迪斯》重视俯视空间中的连续位移；《死亡细胞》还让同一动作兼任穿过敌人和钻洞。

**组合建议**

设计提案：让安全落点激活短时压力板，闪避不仅用于保命，还决定下一次环境连锁的起点。

**相关机制**：连招变化奖励（`combat-combo-variation`，战斗）；移动攻击共用行动点（`combat-action-points`，战斗）；掩体与侧翼包抄（`combat-cover-flanking`，战斗）；炸开掩体重画战场（`combat-destructible-cover`，战斗）

**上手演练**

- 情境：一道横扫正在逼近，你背后是墙，敌人身后有空位。
- 行动：你迎着攻击翻滚，在短暂无伤时段穿过横扫。
- 结果：横扫没有造成伤害，但翻滚结束的位置决定你是否会挨下一击。
- 下一步：从新位置选择反击或继续拉开距离。

**小原型**

- 范围：medium；交互：solo
- 第一步：用一个圆形角色、一种横扫和可显示的闪避保护时段做测试场。
- 常见坑：先解决角色碰撞与落点，避免玩家明明躲过攻击却卡在敌人身体里。
- 可观察的试玩问题：观察玩家是否同时改变翻滚时机和方向，而非只反复按闪避。

---

## 失衡积累与处决窗口 · `combat-posture-break`

> 先持续施压制造破绽，再把破绽兑换成高价值攻击。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/combat-posture-break/
- 标签：timing, risk, progression

**规则**

除了生命值，再设一条可被攻击或防守互动累积的失衡状态。达到阈值后敌人暴露弱点；玩家需要在其恢复前赶到并执行奖励动作。

**核心循环**

1. 选择高失衡手段
2. 连续维持压力
3. 识别破防反馈
4. 兑现处决或重击

**设计取舍**

- 保持压力可以阻止恢复，但继续贴身也扩大受伤风险。
- 低伤害高失衡招式，让最优输出不再只看单次伤害。

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 自然恢复速度 | 恢复越快，系统越鼓励贴身连续互动。 |
| 破防收益 | 高收益让铺垫更有价值，低收益更像短暂控场。 |

**代表案例**

- **只狼：影逝二度**（Sekiro: Shadows Die Twice）：架势被攻击与弹开累积；敌人生命值降低会削弱其架势恢复，打满后可忍杀。
  - 观察要点：系统参考图：观察敌人与主角的贴身关系；架势恢复变化无法由单帧证明。
  - 来源：[Official manual](https://www.fromsoftware.jp/manual/sekiroshadowsdietwice/stadia/mechanics.html)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/814380/)（原图：`https://images.loopyhop.com/gameplayatlas/99c5d3e11c983520f297f2e1.jpg`）
- **艾尔登法环**（Elden Ring）：跳跃攻击、蓄力攻击、防御反击等手段可削弱敌人架势；破势后可对合适的敌人打出致命一击。
  - 观察要点：系统参考图：观察重型敌人的体型与攻击距离；破势规则由链接说明。
  - 来源：[Official developer guide](https://en.bandainamcoent.eu/elden-ring/news/elden-ring-starter-guide-tips-know-playing-the-game)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1245620/)（原图：`https://images.loopyhop.com/gameplayatlas/f7a60e1929c9d4ecca2057e1.jpg`）

**对比**

《只狼》架势条是持续可读的核心目标；《艾尔登法环》将破势嵌入不同武器与攻击选择中。

**组合建议**

设计提案：双人合作中，一人制造失衡、另一人收网捕获；击杀与活捉的收益不同。

**相关机制**：攻防共用耐力（`combat-stamina-budget`，战斗）；瞬间招架（`combat-timed-parry`，战斗）；连招变化奖励（`combat-combo-variation`，战斗）；掩体与侧翼包抄（`combat-cover-flanking`，战斗）

**上手演练**

- 情境：敌人还很健康，但失衡条已经接近满格。
- 行动：你冒险补一次重击，把失衡条推到上限。
- 结果：敌人跪倒，短时间内出现可执行强力攻击的提示。
- 下一步：赶到面前兑现奖励；错过窗口就要重新积累失衡。

**小原型**

- 范围：small；交互：solo
- 第一步：做生命与失衡两条数值、轻重两种攻击，以及固定长度的破绽窗口。
- 常见坑：如果失衡只是第二条血条，玩家不会改变打法；需要恢复或时机约束。
- 可观察的试玩问题：比较敌人残血与失衡将满两种局面，玩家是否选择不同攻击。

---

## 部位弱点瞄准 · `combat-weakpoint-aim`

> 同一个敌人，不同命中位置会改变攻击价值。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/combat-weakpoint-aim/
- 标签：precision, information, risk

**规则**

玩家识别弱点，选择角度和武器，把攻击打到高收益部位。弱点可能移动、被遮挡或要求特定伤害类型；命中特效与伤害差异帮助验证判断。

**核心循环**

1. 识别弱点
2. 创造射角或站位
3. 瞄准并命中
4. 根据反馈调整

**设计取舍**

- 容易命中的躯干和收益更高的小目标之间，需要权衡命中率。
- 绕到弱点一侧能提高伤害，但可能进入更危险的攻击范围。

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 弱点面积 | 面积越小，越强调精度；移动越快，越强调预判。 |
| 弱点提示 | 扫描提示降低记忆负担，隐藏弱点则鼓励实验。 |

**代表案例**

- **地平线：零之曙光**（Horizon Zero Dawn）：Focus 扫描可识别机器部件与弱点；不同部位和元素应对使瞄准位置比单纯射中更重要。
  - 观察要点：系统参考图：观察机器轮廓和部件分区；未标亮的截图不代表完成了弱点扫描。
  - 来源：[Game guide / analysis](https://www.neoseeker.com/horizon-zero-dawn/faqs/2678830-horizon-zd-a.html)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1151640/)（原图：`https://images.loopyhop.com/gameplayatlas/1fd2e743a64e71eb37412b1e.jpg`）
- **怪物猎人：世界**（Monster Hunter: World）：不同部位对斩击、打击、弹药和元素的耐受不同；部位弱点与可破坏部位不是同一个概念。
  - 观察要点：系统参考图：观察猎人与怪物头、翼、尾的相对位置；命中倍率无法从画面直接读出。
  - 来源：[Community reference](https://gamefaqs.gamespot.com/boards/211368-monster-hunter-world/76275137)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/582010/)（原图：`https://images.loopyhop.com/gameplayatlas/a568819f54fef0a33193c055.jpg`）

**对比**

《地平线》强调扫描后的远程精准射击；《怪物猎人》把部位选择与武器类型、贴身站位联系起来。

**组合建议**

设计提案：侦察记录可在下一次远征中标注弱点，但标注不会替玩家瞄准，把知识收益和操作挑战分开。

**相关机制**：敌人下一步提前公开（`combat-intent-preview`，战斗）；瞬间招架（`combat-timed-parry`，战斗）；掩体与侧翼包抄（`combat-cover-flanking`，战斗）；炸开掩体重画战场（`combat-destructible-cover`，战斗）

**上手演练**

- 情境：敌人躯干很大，侧面的小核心却能承受更高伤害。
- 行动：你绕到侧面，等核心露出来再瞄准开火。
- 结果：命中核心显示不同反馈；绕路期间你也进入了另一种攻击范围。
- 下一步：根据剩余生命和安全距离，决定继续找角度还是打大目标。

**小原型**

- 范围：medium；交互：solo
- 第一步：做一个带大、小两个命中区域的敌人，让弱点按固定动作露出。
- 常见坑：别先增加大量枪械；瞄准辅助、遮挡和弱点可读性已经需要反复调整。
- 可观察的试玩问题：检查玩家能否说明何时值得追求弱点，并在压力大时合理放弃。

---

## 部位破坏改写战局 · `combat-part-destruction`

> 攻击局部目标，永久削减敌人的能力或取得专属掉落。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/combat-part-destruction/
- 标签：planning, precision, progression

**规则**

敌人的部分身体拥有独立破坏条件。集中攻击触发断裂、武器脱落或奖励变化；部位目标可能不等于最快击杀路线，且并非每个部位都会削弱招式。

**核心循环**

1. 选定有价值部位
2. 调整武器与站位
3. 集中伤害触发破坏
4. 利用战局变化

**设计取舍**

- 先拆危险武器更安全，先打生命弱点更快，玩家可选击杀顺序。
- 为了素材追打难够到的部位，可能延长整场战斗。

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 部位耐久 | 耐久过高会让拆解失去实用性，过低则缺少铺垫。 |
| 功能损失程度 | 明确禁用一项攻击，比只掉一块装甲更容易让玩家读懂收益。 |

**代表案例**

- **地平线：零之曙光**（Horizon Zero Dawn）：部分机器武器可用撕裂伤害拆下，改变机器的攻击能力；某些掉落重武器还能被玩家使用。
  - 观察要点：系统参考图：观察机器口部与背部的独立组件；画面未展示拆除过程。
  - 来源：[Game guide / analysis](https://www.neoseeker.com/horizon-zero-dawn/faqs/2678830-horizon-zd-a.html)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1151640/)（原图：`https://images.loopyhop.com/gameplayatlas/d560bae4447fb0378fcc157d.jpg`）
- **怪物猎人：世界**（Monster Hunter: World）：可破坏或切断的部位提供特定素材机会；部分破坏还影响行为，例如眩鸟头部破坏会削弱其闪光能力。
  - 观察要点：系统参考图：观察可接近的头部和肢体；不同怪物的破坏效果需查对应规则。
  - 来源：[Community reference](https://steamcommunity.com/app/582010/discussions/0/3007808519559550578/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/582010/)（原图：`https://images.loopyhop.com/gameplayatlas/658f2efeea978cffe5004f93.jpg`）

**对比**

《地平线》让拆下来的武器立即变成工具；《怪物猎人》常把破坏收益延伸到素材获取与后续制作。

**组合建议**

设计提案：拆下机器人冷却器会让它过热，但冷却器也正是任务需要的完好零件，迫使玩家权衡安全与交付质量。

**相关机制**：多级生产链（`automation-production-chain`，自动化）；移动攻击共用行动点（`combat-action-points`，战斗）；战斗牌库循环（`combat-combat-deck-cycle`，战斗）；掩体与侧翼包抄（`combat-cover-flanking`，战斗）

**上手演练**

- 情境：敌人装有远程炮台和护甲，炮台有独立耐久。
- 行动：你先集中攻击炮台，暂时放慢对主体的伤害。
- 结果：炮台被拆掉后，敌人失去这一攻击方式，但仍然活着。
- 下一步：利用减少的威胁重新选位，决定拆下一部位还是结束战斗。

**小原型**

- 范围：medium；交互：solo
- 第一步：做一个主体加两个独立部位，破坏其中一个就关闭对应攻击。
- 常见坑：部位越多，动画、受击和残骸状态组合越多；先保证破坏结果看得懂。
- 可观察的试玩问题：给两种部位不同威胁，观察玩家是否改变拆除顺序。

---

## 掩体与侧翼包抄 · `combat-cover-flanking`

> 安全不是一个地点，而是相对于敌人射线的关系。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/combat-cover-flanking/
- 标签：spatial, planning, risk

**规则**

单位借助掩体降低被命中的风险，再移动到敌人没有掩护的一侧。移动花费行动机会，且新站位可能被其他敌人反包抄；界面用掩体与命中信息反馈风险。

**核心循环**

1. 读取双方射线
2. 寻找侧翼路线
3. 付出行动移动
4. 攻击后重建保护

**设计取舍**

- 绕远路取得好角度，还是在原地低命中率射击？
- 一个掩体能防正面，却未必能防第二名敌人。

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 掩体强度 | 保护越强，绕侧和破坏掩体的价值越高。 |
| 移动行动成本 | 低成本鼓励机动，高成本让一次冲刺更需要团队配合。 |

**代表案例**

- **幽浮2**（XCOM 2）：半掩体与全掩体提供不同保护；敌人绕过掩体方向时形成侧翼威胁，黄色盾牌提示该风险。
  - 观察要点：系统参考图：观察小队与场景障碍的关系；实际侧翼状态以游戏界面为准。
  - 来源：[Official manual](https://www.feralinteractive.com/en/manuals/xcom2/latest/steam/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/268500/)（原图：`https://images.loopyhop.com/gameplayatlas/7cabbe8c7af78ee453daa891.jpg`）
- **战争机器：战术小队**（Gears Tactics）：围绕掩体推进并用侧翼创造射击机会；单位每回合的行动点可分配给移动、攻击等行动。
  - 观察要点：系统参考图：观察战术视角中的障碍与走位空间；画面不保证某一射线构成侧翼。
  - 来源：[Official developer guide](https://www.gearsofwar.com/en-us/news/dev-blog-gameplay/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1184050/)（原图：`https://images.loopyhop.com/gameplayatlas/2fc4d57d9ab95fde6ed546db.jpg`）

**对比**

《幽浮2》的回合行动约束让移动后出手很关键；《战争机器：战术小队》用更灵活的行动点分配鼓励连续进攻。

**组合建议**

设计提案：让玩家在战前搬动少量家具作为掩体，战斗验证布置，但敌人也能绕侧。

**相关机制**：炸开掩体重画战场（`combat-destructible-cover`，战斗）；推拉敌人改变站位（`combat-forced-movement`，战斗）；范围攻击也会伤到队友（`combat-friendly-fire`，战斗）；留守警戒与反应射击（`combat-overwatch`，战斗）

**上手演练**

- 情境：敌人躲在矮墙后，你有两次行动，可以射击或移动。
- 行动：你花一次行动绕到侧面，再从没有遮挡的方向开火。
- 结果：这次射击更有利，但新位置暴露在第二名敌人面前。
- 下一步：下回合决定撤回掩体，还是继续推进争取先击倒威胁。

**小原型**

- 范围：small；交互：solo
- 第一步：先做小格子地图、两名敌人、方向性掩体和每回合两点行动。
- 常见坑：先把侧翼判定画清楚，再考虑复杂地形和多层建筑。
- 可观察的试玩问题：让玩家预判移动后的安全性，检查图标是否足以解释不同射线的风险。

---

## 地表元素连锁 · `combat-surface-reactions`

> 技能不仅打人，还能改写脚下的战场。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/combat-surface-reactions/
- 标签：planning, creativity, spatial

**规则**

先铺设或发现水、油等地表，再用火、冰、电等效果改变其状态。变换后的区域影响敌我走位和状态；施放顺序与覆盖范围比单个技能伤害更重要。

**核心循环**

1. 检查地表与站位
2. 铺设可反应介质
3. 施加元素触发变化
4. 利用或避开新区域

**设计取舍**

- 连锁会波及友军，最强组合未必适合当前站位。
- 先造地表再攻击要付出两步，何时值得提前布置？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 反应持续时间 | 持续越久，战斗越像改造地形；短持续更偏即时连招。 |
| 友方影响 | 友军也受影响时，范围规划的重要性明显提高。 |

**代表案例**

- **神界：原罪2**（Divinity: Original Sin 2）：油可被点燃，水与火可产生蒸汽，水也能带电；不同地表与云层构成可变化的战场。
  - 观察要点：系统参考图：观察战场地表与角色站位；具体反应需要前后过程而非单帧。
  - 来源：[Community wiki](https://divinity.fandom.com/wiki/Environmental_Effects_%28Original_Sin_2%29)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/435150/)（原图：`https://images.loopyhop.com/gameplayatlas/9c16782f50116c31b87641ef.jpg`）
- **博德之门3**（Baldur’s Gate 3）：水面可冻结或带电，火与水会改变地表；角色处于潮湿等状态时还会改变元素伤害应对。
  - 观察要点：系统参考图：观察火焰效果、角色站位与战斗界面；此图不证明水与火的反应前后过程。
  - 来源：[Community wiki](https://bg3.wiki/wiki/Water_%28surface%29)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1086940/)（原图：`https://images.loopyhop.com/gameplayatlas/d430f490d988e9e19c08a9be.jpg`）

**对比**

《原罪2》把地表变化密集嵌入战斗；《博德之门3》还需结合移动、回合动作与角色状态理解收益。

**组合建议**

设计提案：地牢的蒸汽既可遮挡射线，也可推动机关；一次灭火能同时改变战斗和通路。

**相关机制**：移动攻击共用行动点（`combat-action-points`，战斗）；掩体与侧翼包抄（`combat-cover-flanking`，战斗）；炸开掩体重画战场（`combat-destructible-cover`，战斗）；推拉敌人改变站位（`combat-forced-movement`，战斗）

**上手演练**

- 情境：敌人与队友站在相邻地块，你手上有铺油和点火两种能力。
- 行动：你先把油铺在敌人的路线，再选择不波及队友的位置点火。
- 结果：地面变成火区，敌人受威胁，友军原来的近路也可能被封住。
- 下一步：根据新地表调整走位，寻找下一次能利用的环境状态。

**小原型**

- 范围：medium；交互：solo
- 第一步：只实现水、油、火三种地表和一张格子地图，用规则表明确转换结果。
- 常见坑：每增加一种元素都会增加交互组合；先限制传播范围和持续时间。
- 可观察的试玩问题：观察玩家是否为地表效果改变施放顺序，并能预测友军受到的影响。

---

## 连招变化奖励 · `combat-combo-variation`

> 不仅要求打赢，还用即时评价推动玩家尝试不同招式。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/combat-combo-variation/
- 标签：dexterity, creativity, timing

**规则**

将不同招式连在一起，维持命中与节奏，得到评价或分数。重复安全招式通常不如变化组合有价值；受击或断连可能损失累积收益。

**核心循环**

1. 寻找起手空档
2. 串接不同招式
3. 应对敌人反击
4. 完成连招结算

**设计取舍**

- 继续炫技能提高评价，提前收手却更安全。
- 继续使用熟悉的招式，还是冒衔接失误的风险换一套动作？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 重复惩罚 | 惩罚越明显，玩家越有动力使用整个招式库。 |
| 断连宽限 | 更宽松的时间允许观察敌人，更严格的时间鼓励持续进攻。 |

**代表案例**

- **鬼泣5**（Devil May Cry 5）：风格评价鼓励动作变化；但丁可通过武器与战斗风格切换扩展连招选择。
  - 观察要点：系统参考图：观察敌人空间与武器动作；单张截图不能证明一整段连招。
  - 来源：[Game guide / analysis](https://www.gamesradar.com/devil-may-cry-5-weapons-combo-sss-rank-how-to/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/601150/)（原图：`https://images.loopyhop.com/gameplayatlas/3f4b6ca9ec43221861d9292f.jpg`）
- **猎天使魔女**（Bayonetta）：拳脚输入形成不同连招，Dodge Offset 允许通过保持攻击输入在闪避后延续连招顺序。
  - 观察要点：系统参考图：观察人物与敌人的相对高度；连招保持需要动态过程解释。
  - 来源：[Official manual](https://cdn.akamai.steamstatic.com/steam/apps/460790/manuals/BAYO_STEAM_MANUAL_HR.pdf)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/460790/)（原图：`https://images.loopyhop.com/gameplayatlas/62af11f0c7fd623089182702.jpg`）

**对比**

《鬼泣5》突出自由切换和招式多样性；《猎天使魔女》把预定连段与闪避续段紧密连接。

**组合建议**

设计提案：两名角色接力时，前一人的击飞方向决定后一人的可用招式，评价奖励真正的配合。

**相关机制**：无敌帧闪避（`combat-invulnerable-dodge`，战斗）；失衡积累与处决窗口（`combat-posture-break`，战斗）；攻防共用耐力（`combat-stamina-budget`，战斗）；地表元素连锁（`combat-surface-reactions`，战斗）

**上手演练**

- 情境：连续使用同一招很安全，但评价增长已经变慢。
- 行动：你把轻击接到挑空，再换招式追击。
- 结果：评价上升；如果继续追打时受击，就会失去部分累积优势。
- 下一步：看敌人动作决定延长连招，或收手保住当前成果。

**小原型**

- 范围：medium；交互：solo
- 第一步：做三个可衔接动作、重复动作衰减和一条即时评价条。
- 常见坑：大量招式并不能替代顺畅衔接；输入缓冲和动作取消规则要先统一。
- 可观察的试玩问题：比较有无评价奖励的试玩，观察玩家是否主动尝试不同衔接。

---

## 战斗牌库循环 · `combat-combat-deck-cycle`

> 每次出牌既解决眼前问题，也改变下一轮抽牌结构。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/combat-combat-deck-cycle/
- 标签：planning, randomness, optimization

**规则**

从牌库抽取手牌，在能量限制内出牌；使用或未保留的牌进入弃牌区。抽牌堆耗尽后弃牌堆重新洗入，玩家通过过牌、保留和移除改变关键牌出现的频率。

**核心循环**

1. 查看手牌与敌情
2. 分配能量与出牌顺序
3. 弃牌并结束回合
4. 抽取或重洗下一手

**设计取舍**

- 本回合防守与快速过牌冲突：能否承受一点伤害换下一手关键组合？
- 一张强牌只有被抽到才有价值，精简与冗余各有代价。

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 手牌与能量比 | 牌多能量少强调取舍，能量宽松则强调排序。 |
| 重洗节奏 | 小牌库更稳定，大牌库更需要搜索与冗余。 |

**代表案例**

- **杀戮尖塔**（Slay the Spire）：用攻击、防御与技能回应敌方意图；抽牌堆耗尽时把弃牌堆洗回，消耗牌进入独立区域。
  - 观察要点：画面正在进行敌方回合，可见角色、敌人和状态图标，底部没有可操作手牌；用于说明战斗场景，牌库调整规则请看文字来源。
  - 来源：[Community wiki](https://slaythespire.wiki.gg/wiki/Mechanics)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/646570/)（原图：`https://images.loopyhop.com/gameplayatlas/82c30d3444cd2a30d9c25200.jpg`）
- **怪物火车**（Monster Train）：手牌循环同时服务法术和单位部署；部署后的单位留在列车楼层作战，未打出的牌与法术仍影响后续抽牌。
  - 观察要点：系统参考图：观察楼层单位与手牌之间的关系；抽牌重洗过程需参见规则。
  - 来源：[Community wiki](https://monster-train.fandom.com/wiki/Battle)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1102190/)（原图：`https://images.loopyhop.com/gameplayatlas/09df738a9ea850e3924dab42.jpg`）

**对比**

《杀戮尖塔》常把手牌直接兑换为当回合攻防；《怪物火车》还有持续驻场单位，让早期部署影响多轮战斗。

**组合建议**

设计提案：把维修动作做成循环牌库，机器故障会加入临时故障牌；修理不仅恢复设备，也清理未来抽牌。

**相关机制**：删除卡牌与抽取密度（`inventory-deck-thinning`，物品与背包）；无人运输网络（`automation-aerial-logistics`，自动化）；传送带路径规划（`automation-belt-routing`，自动化）；生产模块蓝图复用（`automation-blueprint-reuse`，自动化）

**上手演练**

- 情境：本回合有 3 点能量，手里有攻击、防御和抽牌三种牌。
- 行动：你先花 1 点抽牌，再用剩余能量应对敌人即将发动的攻击。
- 结果：打出的牌进入弃牌区；抽牌堆空后，这些牌会重新回到循环。
- 下一步：下一手到来时，重新判断眼前的攻防与后续抽牌机会。

**小原型**

- 范围：small；交互：solo
- 第一步：做十张固定卡、一名显示意图的敌人、抽牌堆与弃牌堆。
- 常见坑：先确认抽牌、弃牌、洗牌的时序；特殊效果太早加入会掩盖循环问题。
- 可观察的试玩问题：观察玩家是否会为了下一轮少打一张牌，并能解释抽牌堆与弃牌堆的区别。

---

## 敌人下一步提前公开 · `combat-intent-preview`

> 先知道威胁，再用有限行动改变将要发生的事。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/combat-intent-preview/
- 标签：information, planning, risk

**规则**

敌人行动前显示下一次攻击的目标、范围或伤害。玩家据此选择防御、击杀、移动或打断，回合结算后检查危险是否解除。可见的信息必须可靠；不公开的部分也要明确标示，才会形成能推理的局面。

**核心循环**

1. 读出即将发生的攻击
2. 比较可用应对
3. 花行动改变局面
4. 结算并读取新威胁

**设计取舍**

- 挡住伤害，还是先消灭威胁最大的敌人？
- 救自己，还是保护这一回合受到攻击的目标？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 预告精度 | 只给攻击类型会保留猜测；给出目标和数值更适合精确解题。 |
| 应对行动数量 | 行动越少，越需要挑选真正值得解除的威胁。 |

**代表案例**

- **陷阵之志**（Into the Breach）：敌人的攻击在玩家回合前预告，玩家可通过击退、击杀等方式保护建筑。
  - 观察要点：网格上有攻击箭头和红色目标格，右下地形提示说明地面单位被推入深渊会被消灭。
  - 来源：[Official store description](https://store.steampowered.com/app/590380/Into_The_Breach/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/590380/)（原图：`https://images.loopyhop.com/gameplayatlas/5e09714eafae8966d55c32dd.jpg`）
- **杀戮尖塔**（Slay the Spire）：敌人头顶的意图告诉玩家下一回合是攻击、防御还是其他动作，攻击通常还给出伤害数值。
  - 观察要点：敌人上方可见带数字的攻击意图，底部是手牌；这一张还正在播放出牌效果。
  - 来源：[Community wiki](https://slay-the-spire.fandom.com/wiki/Intent)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/646570/)（原图：`https://images.loopyhop.com/gameplayatlas/c17f51c280502584fd54e78a.jpg`）

**对比**

《陷阵之志》强调空间中的目标与推拉；《杀戮尖塔》把预告转成出牌时的攻防预算。

**组合建议**

把敌人意图接到推箱子：箱子既能挡炮，也会占用撤退空间。

**相关机制**：掩体与侧翼包抄（`combat-cover-flanking`，战斗）；炸开掩体重画战场（`combat-destructible-cover`，战斗）；推拉敌人改变站位（`combat-forced-movement`，战斗）；范围攻击也会伤到队友（`combat-friendly-fire`，战斗）

**上手演练**

- 情境：两个敌人分别准备打你3点和打村民5点，你只有两次行动。
- 行动：先把攻击村民的敌人推离射线，再用一次防御挡自己的伤害。
- 结果：结算后村民没受伤，你的护盾吸收了3点伤害。
- 下一步：下一回合敌人换了目标，你重新判断哪一个威胁最急。

**小原型**

- 范围：small；交互：solo
- 第一步：用一张小网格、两类敌人和“移动／攻击／防御”做三回合战斗。
- 常见坑：预告与实际结果不一致，会让玩家觉得自己被规则欺骗。
- 可观察的试玩问题：观察试玩者能否在结算前说出自己为什么安全，失败后能否解释原因。

---

## 推拉敌人改变站位 · `combat-forced-movement`

> 把敌人送到不该站的位置，有时比直接扣血更有效。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/combat-forced-movement/
- 标签：spatial, planning, risk

**规则**

攻击除了伤害，还会把目标沿方向推走或拉近。新位置会改变攻击目标、障碍关系和危险地形的作用。玩家先预估落点，再选择施力方向；位移后的局面成为下一步行动的起点。

**核心循环**

1. 找出危险落点
2. 调整施力位置
3. 推开或拉近目标
4. 利用新站位

**设计取舍**

- 直接打伤害，还是用位移让敌人的攻击落空？
- 把敌人推出战场，是否也会失去可回收的战利品？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 位移距离 | 距离改变可达落点；过长会让站位准备失去意义。 |
| 碰撞规则 | 撞墙、撞人和落坑的结果必须分别清楚，玩家才能预判。 |

**代表案例**

- **陷阵之志**（Into the Breach）：多种机甲武器能推开敌人；移动攻击者的位置可改变攻击落点，地面敌人被推入深渊还会被消灭。
  - 观察要点：网格上有攻击箭头和红色目标格，右下地形提示说明地面单位被推入深渊会被消灭。
  - 来源：[Official store and inspected screenshot](https://store.steampowered.com/app/590380/Into_The_Breach/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/590380/)（原图：`https://images.loopyhop.com/gameplayatlas/5e09714eafae8966d55c32dd.jpg`）
- **博德之门3**（Baldur’s Gate 3）：推撞会显示成功率与预计落点，距离受力量和目标重量影响；深渊可能直接杀死目标，也可能让战利品无法取得。
  - 观察要点：画面正在播放大范围火焰效果，顶部有战斗顺序、底部有行动栏；不能凭这一帧确认推落或误伤结果。
  - 来源：[Community wiki](https://bg3.wiki/wiki/Shove)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1086940/)（原图：`https://images.loopyhop.com/gameplayatlas/d430f490d988e9e19c08a9be.jpg`）

**对比**

《陷阵之志》多用确定的格子位移解局；《博德之门3》还需要权衡成功判定、地形高度和战利品损失。

**组合建议**

让推拉同时改变光束机关：敌人挡住光路，也能被推到开关上。

**相关机制**：掩体与侧翼包抄（`combat-cover-flanking`，战斗）；炸开掩体重画战场（`combat-destructible-cover`，战斗）；范围攻击也会伤到队友（`combat-friendly-fire`，战斗）；留守警戒与反应射击（`combat-overwatch`，战斗）

**上手演练**

- 情境：怪物血量很高，身后一格是深坑，你站在它侧面。
- 行动：先绕到它正前方，再用只造成1点伤害的推击。
- 结果：怪物被推入坑中，低伤害动作解决了高血量目标。
- 下一步：下一只怪物背后是墙，你要重新寻找可利用的方向。

**小原型**

- 范围：small；交互：solo
- 第一步：只做四方向推一格、墙和坑；先不用真实物理模拟。
- 常见坑：落点不可见或碰撞结算顺序含糊，会让空间决策变成试错。
- 可观察的试玩问题：给出同一敌人的三种站位，看试玩者能否提出不同解法。

---

## 移动攻击共用行动点 · `combat-action-points`

> 每回合预算有限，走近一点就可能少打一次。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/combat-action-points/
- 标签：planning, economy, spatial

**规则**

回合开始给角色固定行动点，移动、攻击和辅助动作消耗这份预算。玩家选择动作顺序，并在资源耗尽前完成目的；下一回合恢复预算。各动作是否结束回合必须明确，不能只靠点数暗示。

**核心循环**

1. 查看本回合预算
2. 估算位置和动作成本
3. 按顺序执行
4. 结束回合恢复预算

**设计取舍**

- 多走一步换更好的射角，还是原地多攻击一次？
- 先装填保证下一轮，还是把最后一点留给当前攻击？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 每回合点数 | 点数少时取舍明显；点数多时组合丰富，但每回合思考更长。 |
| 动作结束规则 | 统一消费更易理解，特殊结束回合的动作需要醒目标识。 |

**代表案例**

- **幽浮2**（XCOM 2）：普通单位通常有两次行动；蓝色移动区消耗一次、黄色冲刺消耗两次，普通射击通常结束该单位回合。
  - 观察要点：射击界面显示命中率和伤害预估；它用于说明战术界面，不直接展示本条规则。
  - 来源：[Official manual](https://www.feralinteractive.com/en/manuals/xcom2/latest/steam/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/268500/)（原图：`https://images.loopyhop.com/gameplayatlas/7cabbe8c7af78ee453daa891.jpg`）
- **战争机器：战术小队**（Gears Tactics）：单位回合开始有三点行动，移动、射击、装填等共享预算；同回合可以把多点都花在射击或移动上。
  - 观察要点：俯视战场中可见小队、掩体与底部行动按钮；图中没有完整展示本条的结算过程。
  - 来源：[Official manual](https://www.gearsofwar.com/en-us/game-guide/actions/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1184050/)（原图：`https://images.loopyhop.com/gameplayatlas/2fc4d57d9ab95fde6ed546db.jpg`）

**对比**

《幽浮2》让动作顺序和结束回合规则很重要；《战争机器：战术小队》允许更自由地重复动作。

**组合建议**

把背包中装备的重量转成移动成本，让配装直接影响每回合可用的行动组合。

**相关机制**：掩体与侧翼包抄（`combat-cover-flanking`，战斗）；炸开掩体重画战场（`combat-destructible-cover`，战斗）；推拉敌人改变站位（`combat-forced-movement`，战斗）；范围攻击也会伤到队友（`combat-friendly-fire`，战斗）

**上手演练**

- 情境：你有3点行动，走到掩体花1点，射击花1点，弹匣只剩一发。
- 行动：先移动，再射击，最后用1点装填。
- 结果：这一轮只打了一次，但结束在掩体里且弹药充足。
- 下一步：下一轮可以留在原地连续攻击，或把预算用于撤退。

**小原型**

- 范围：small；交互：solo
- 第一步：先做一名角色、三个动作和三个行动点；用数字显示执行后的余额。
- 常见坑：不同动作暗藏结束回合效果，容易让玩家误操作。
- 可观察的试玩问题：观察玩家能否在点击前准确说出还能做几个动作。

---

## 留守警戒与反应射击 · `combat-overwatch`

> 把当前机会留到敌人行动时，用一片危险区域限制它。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/combat-overwatch/
- 标签：planning, spatial, risk

**规则**

角色放弃立即攻击，进入警戒状态。敌人满足移动、进入射程等触发条件时自动遭到反应攻击；没有敌人触发就可能白等一轮。玩家要选择守哪里、留多少资源，以及是否值得诱使敌人进入。

**核心循环**

1. 预测敌人路线
2. 设置警戒区域
3. 等待条件触发
4. 射击后重新部署

**设计取舍**

- 现在有一次低命中攻击，要不要换成守住必经路线？
- 守窄入口提高效果，还是扩大范围覆盖更多可能？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 触发条件 | 按移动、入区或开火触发，会鼓励完全不同的诱敌方式。 |
| 警戒次数与精度 | 次数和精度决定封锁力度；过强会让主动进攻总是吃亏。 |

**代表案例**

- **幽浮2**（XCOM 2）：警戒保留射击机会，在敌人移动进入视线时反应射击；普通警戒射击有命中惩罚。
  - 观察要点：射击界面显示命中率和伤害预估；它用于说明战术界面，不直接展示本条规则。
  - 来源：[Official manual](https://www.feralinteractive.com/en/manuals/xcom2/latest/steam/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/268500/)（原图：`https://images.loopyhop.com/gameplayatlas/7cabbe8c7af78ee453daa891.jpg`）
- **战争机器：战术小队**（Gears Tactics）：玩家设置锥形警戒范围，剩余行动影响反应射击次数；较窄的锥形区域有更好的精度。
  - 观察要点：俯视战场中可见小队、掩体与底部行动按钮；图中没有完整展示本条的结算过程。
  - 来源：[Official manual](https://www.gearsofwar.com/en-us/game-guide/abilities/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1184050/)（原图：`https://images.loopyhop.com/gameplayatlas/2fc4d57d9ab95fde6ed546db.jpg`）

**对比**

《幽浮2》侧重视线和移动触发；《战争机器：战术小队》让玩家直接调整锥形区域和投入的行动。

**组合建议**

让探索中的高低差或短路通道成为绕过警戒的方法，路线发现就会改变战斗。

**相关机制**：掩体与侧翼包抄（`combat-cover-flanking`，战斗）；炸开掩体重画战场（`combat-destructible-cover`，战斗）；推拉敌人改变站位（`combat-forced-movement`，战斗）；范围攻击也会伤到队友（`combat-friendly-fire`，战斗）

**上手演练**

- 情境：敌人躲在墙后，下回合可能从左侧门口冲出来。
- 行动：你不射击墙边目标，改为把警戒区对准门口。
- 结果：敌人穿门触发反应射击；如果它原地不动，你就失去这次进攻机会。
- 下一步：根据敌人这次选择，下一轮改守另一个入口或主动推进。

**小原型**

- 范围：medium；交互：solo
- 第一步：用小网格实现一条入口和一次移动触发射击，再加入第二名单位。
- 常见坑：多个警戒同时触发时，射击顺序和目标死亡后的处理容易混乱。
- 可观察的试玩问题：观察进攻方是否能看懂危险区域并找到至少一种绕行或诱发办法。

---

## 双方先排指令再同时执行 · `combat-simultaneous-orders`

> 先排好几秒动作，再观看双方计划撞在一起。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/combat-simultaneous-orders/
- 标签：planning, time, information

**规则**

战斗分成规划与执行两段。规划时为单位安排移动、瞄准或攻击；确认后双方在同一时间段一起执行，过程中不能随时改令。执行完重新观察，再规划下一段。敌方计划可隐藏，也可部分公开，难点随之变化。

**核心循环**

1. 观察当前局面
2. 安排动作及时间
3. 确认后同时执行
4. 复盘再规划

**设计取舍**

- 先停下瞄准，还是抢先穿过对手射线？
- 按最可能的敌方计划下注，还是牺牲效率防住多个可能？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 执行片段长度 | 片段越长，承诺越重，也越难看懂失误发生在哪一刻。 |
| 敌方计划可见度 | 隐藏计划偏预测博弈，公开计划偏时间和空间排程。 |

**代表案例**

- **冰封触点**（Frozen Synapse）：双方分别规划和模拟指令，提交后同时执行；试演是对假设的检查，不等于知道对手真正的计划。
  - 观察要点：俯视地图中可见绿色人物、白色规划路径与路径点；静态画面不能展示双方同时执行的全过程。
  - 来源：[Official store description](https://store.steampowered.com/app/98200/Frozen_Synapse/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/98200/)（原图：`https://images.loopyhop.com/gameplayatlas/dc549700860b26275b87e941.jpg`）
- **幻影旅团**（Phantom Brigade）：时间轴让玩家读取敌方即将发生的行动，再排入己方移动和攻击，执行后进入下一轮规划。
  - 观察要点：系统参考图：战场上的预测路线与时间轴同屏显示。
  - 来源：[Official store description](https://store.steampowered.com/app/553540/Phantom_Brigade/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/553540/)（原图：`https://images.loopyhop.com/gameplayatlas/dc741ea8f150a73b3097675f.jpg`）

**对比**

《冰封触点》侧重对手计划未知时的预测；《幻影旅团》把可见未来变成时间轴上的避让和反击。

**组合建议**

加入有限次数的时间回退，让玩家修正一次计划，同时保留其他单位已经发生的结果。

**相关机制**：暂停战斗再分配指令（`combat-pause-orders`，战斗）；敌人下一步提前公开（`combat-intent-preview`，战斗）；移动攻击共用行动点（`combat-action-points`，战斗）；战斗牌库循环（`combat-combat-deck-cycle`，战斗）

**上手演练**

- 情境：两名队员需要穿过同一条射线，敌人会在第2秒开火。
- 行动：安排第一人第1秒通过，第二人等到第3秒再走。
- 结果：执行时两人避开射击窗口，等待也成为有效动作。
- 下一步：下一段敌人转向，你要根据新时间表再次排动作。

**小原型**

- 范围：large；交互：solo
- 第一步：先用两名单位、离散时间格和固定敌方计划做一个房间，不做自由物理或联网。
- 常见坑：规划预览与实际执行若使用不同规则，玩家无法信任时间轴。
- 可观察的试玩问题：检查玩家能否从回放指出哪一秒出错，并修改那一段获得不同结果。

---

## 暂停战斗再分配指令 · `combat-pause-orders`

> 事情同时发生太多时，暂停一下，把队伍安排明白。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/combat-pause-orders/
- 标签：planning, information, time

**规则**

战斗平时实时进行，玩家随时暂停观察局面，并给不同角色或系统下令。解除暂停后命令在实时环境中执行；出现新的伤情、目标或故障，再暂停调整。暂停不自动解决问题，关键是它允许玩家处理并行任务。

**核心循环**

1. 发现同时发生的问题
2. 暂停并确定优先级
3. 分配多个指令
4. 继续时间检查效果

**设计取舍**

- 先救危险队员，还是先打断敌人的下一次攻击？
- 指令已经够用，要继续时间验证，还是还要调整其他角色？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 自动暂停事件 | 关键事件自动暂停能降低漏看风险，过多则会切碎节奏。 |
| 指令队列深度 | 一次只能给一条更直观；多条队列提升规划能力也增加修改成本。 |

**代表案例**

- **超越光速**（FTL: Faster Than Light）：玩家可在船战中暂停，检查船舱状态、给船员下令、调整供电和武器目标，再恢复战斗。
  - 观察要点：可见船舱、船员、敌船与武器界面，未显示暂停字样；用作船战系统参考。
  - 来源：[Official store description](https://store.steampowered.com/app/212680/FTL_Faster_Than_Light/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/212680/)（原图：`https://images.loopyhop.com/gameplayatlas/1a47ae8ce1f39f0e20098ad4.jpg`）
- **龙腾世纪：起源**（Dragon Age: Origins）：PC版允许暂停战斗，为不同队员安排目标和技能，再恢复实时战斗；高难度更依赖这种战术调度。
  - 观察要点：角色在户外与巨龙交战，画面没有指令界面；用于辨认游戏场景，暂停与误伤规则以手册为准。
  - 来源：[Official manual](https://eaassets-a.akamaihd.net/eahelp/manuals/dragon-age-origins-manuals_PC.pdf)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/47810/)（原图：`https://images.loopyhop.com/gameplayatlas/f592b9242dbf3e0279b645c0.jpg`）

**对比**

《超越光速》调度的是船员与整艘船的系统；《龙腾世纪：起源》主要协调小队角色的位置和能力。

**组合建议**

把船内供电预算接入暂停调度：切断生产设备，短暂把电力转给护盾。

**相关机制**：双方先排指令再同时执行（`combat-simultaneous-orders`，战斗）；敌人下一步提前公开（`combat-intent-preview`，战斗）；按物料筛选运输（`automation-item-filtering`，自动化）；移动攻击共用行动点（`combat-action-points`，战斗）

**上手演练**

- 情境：船舱着火，同时敌方武器即将蓄能完成。
- 行动：暂停：派一人灭火，另一人维修护盾，并把自己的武器瞄准敌方武器室。
- 结果：恢复后各任务一起执行，你观察哪处问题仍未解决。
- 下一步：有人受伤时再暂停，把他换到安全位置继续修理。

**小原型**

- 范围：medium；交互：solo
- 第一步：用三个房间、两名角色、火灾和维修两类任务，先验证暂停下令到恢复执行。
- 常见坑：暂停期间的目标变化或旧指令覆盖不清，会让玩家以为命令没生效。
- 可观察的试玩问题：让试玩者处理两个同时发生的事件，检查他能否说清每个人恢复后会做什么。

---

## 范围攻击也会伤到队友 · `combat-friendly-fire`

> 威力大的范围技能，需要先替自己人留出安全位置。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/combat-friendly-fire/
- 标签：spatial, risk, planning

**规则**

部分范围攻击对区域里的友军同样生效。玩家选施放位置前，要同时检查敌人收益和己方损失，也可以先移动队友再攻击。结算后受伤和站位变化会影响下一步；哪些技能、难度或天赋免疫误伤需要明确说明。

**核心循环**

1. 检查敌我站位
2. 预览攻击覆盖区
3. 移开友军或接受代价
4. 施放后重整队伍

**设计取舍**

- 少命中一个敌人保全队友，还是承担误伤尽快结束战斗？
- 花一次行动让队友撤开，是否值得换取更好的范围攻击？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 友军伤害比例 | 较低比例便于学习，完全伤害会让站位更重要但容错更低。 |
| 范围预览精度 | 明确标出将受影响的友军，玩家才是在选择风险而非猜测判定。 |

**代表案例**

- **博德之门3**（Baldur’s Gate 3）：火球术作用于爆炸区域内的目标，并非默认只打敌人；需要结合友军位置和相关职业保护能力决定落点。
  - 观察要点：画面正在播放大范围火焰效果，顶部有战斗顺序、底部有行动栏；不能凭这一帧确认推落或误伤结果。
  - 来源：[Community wiki](https://bg3.wiki/wiki/Fireball)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1086940/)（原图：`https://images.loopyhop.com/gameplayatlas/d430f490d988e9e19c08a9be.jpg`）
- **龙腾世纪：起源**（Dragon Age: Origins）：PC版中多种范围法术会误伤；手册规定简单难度友军免疫、普通减半，困难不再降低误伤伤害。
  - 观察要点：角色在户外与巨龙交战，画面没有指令界面；用于辨认游戏场景，暂停与误伤规则以手册为准。
  - 来源：[Official manual](https://eaassets-a.akamaihd.net/eahelp/manuals/dragon-age-origins-manuals_PC.pdf)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/47810/)（原图：`https://images.loopyhop.com/gameplayatlas/f592b9242dbf3e0279b645c0.jpg`）

**对比**

《博德之门3》把误伤与技能范围、队友站位和职业能力联系起来；《龙腾世纪：起源》还用难度设置调节惩罚。

**组合建议**

与地表连锁结合：先把队友移出水面，再用电击影响聚集的敌人。

**相关机制**：掩体与侧翼包抄（`combat-cover-flanking`，战斗）；炸开掩体重画战场（`combat-destructible-cover`，战斗）；推拉敌人改变站位（`combat-forced-movement`，战斗）；留守警戒与反应射击（`combat-overwatch`，战斗）

**上手演练**

- 情境：三个敌人围着你的战士，火球半径能把四人一起罩住。
- 行动：先让战士撤开一格，再把火球中心放在敌群后方。
- 结果：两名敌人中招，队友安全；你主动放弃了第三个目标。
- 下一步：余下敌人追过来后，再决定单体攻击还是重新聚拢敌群。

**小原型**

- 范围：small；交互：solo
- 第一步：用圆形或格子范围、两名友军和三个敌人；先做准确预览再加特效。
- 常见坑：画面范围和实际受击范围不一致，会把有意取舍变成挫败。
- 可观察的试玩问题：检查玩家能否在施放前指出谁会受伤，以及是否愿意为了某次收益接受误伤。

---

## 炸开掩体重画战场 · `combat-destructible-cover`

> 拆掉挡路或挡枪的东西，让原本安全的位置变危险。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/combat-destructible-cover/
- 标签：spatial, planning, risk

**规则**

墙和掩体不是永久边界，特定攻击能把它们破坏。玩家可以先花稀缺资源开洞或清除保护，再让其他单位利用新的视线和路线；同一次破坏也可能暴露自己的队员，因此要按改变后的地图继续行动。

**核心循环**

1. 识别保护和阻挡
2. 选择破坏目标
3. 结算新视线与路线
4. 利用缺口重新部署

**设计取舍**

- 现在用掉爆炸物消除掩体，还是留给后面的敌人？
- 开出射线是否也会让自己的后排被敌人看见？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 可破坏范围 | 只破坏指定格子容易预测；复杂建筑坍塌会扩大制作和理解成本。 |
| 破坏资源稀缺度 | 次数越少，开哪一个口越重要；无限破坏可能让掩体失去价值。 |

**代表案例**

- **幽浮2**（XCOM 2）：破片手榴弹可以破坏掩体和墙体，队友随后可攻击暴露的敌人；较坚固的地形不一定能被一发摧毁。
  - 观察要点：射击界面显示命中率和伤害预估；它用于说明战术界面，不直接展示本条规则。
  - 来源：[Community wiki](https://xcom.fandom.com/wiki/Frag_Grenade_%28XCOM_2%29)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/268500/)（原图：`https://images.loopyhop.com/gameplayatlas/7cabbe8c7af78ee453daa891.jpg`）
- **冰封触点**（Frozen Synapse）：火箭能破坏墙体并改变路线与视线，手榴弹的爆炸则不会像火箭一样拆墙。
  - 观察要点：俯视地图中可见绿色人物、白色规划路径与路径点；静态画面不能展示双方同时执行的全过程。
  - 来源：[Archived game manual](https://manualzz.com/doc/23919638/frozen-synapse-video-game-user-manual)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/98200/)（原图：`https://images.loopyhop.com/gameplayatlas/dc549700860b26275b87e941.jpg`）

**对比**

《幽浮2》常用破坏掩体为后续射击创造条件；《冰封触点》拆墙还直接改变之后同时执行指令的可走路线。

**组合建议**

把战前建造接到可破坏掩体：玩家自己布置的防线，也可能在战斗中被打开缺口。

**相关机制**：掩体与侧翼包抄（`combat-cover-flanking`，战斗）；推拉敌人改变站位（`combat-forced-movement`，战斗）；范围攻击也会伤到队友（`combat-friendly-fire`，战斗）；留守警戒与反应射击（`combat-overwatch`，战斗）

**上手演练**

- 情境：敌人躲在一段矮墙后，你有一枚炸弹和一名还没行动的射手。
- 行动：先炸掉矮墙，再让射手对暴露的敌人开火。
- 结果：射击条件改善，但这片区域之后也不能保护你的队员。
- 下一步：你重新挑选下一回合的落脚点，避免站在刚炸开的空地。

**小原型**

- 范围：medium；交互：solo
- 第一步：用格子地图中可切换“完整／摧毁”的矮墙，重算通路和视线；不做真实碎裂模拟。
- 常见坑：画面已经炸开但寻路仍然绕墙，或看似完整却不再挡枪，会破坏理解。
- 可观察的试玩问题：破坏同一堵墙前后，让试玩者指出新增路线、暴露目标和自己失去的保护。

---
