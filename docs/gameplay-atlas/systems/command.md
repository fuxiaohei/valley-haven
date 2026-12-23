# 指挥与管理（command）

> 人员分工、阵型、优先级与团队目标拆分。

共 10 条机制。数据来自 [Gameplay Atlas](https://gameplayatlas.loopyhop.com/)，中文内容取自原站 `catalog.json`。

---

## 调整速度安排出手先后 · `command-initiative-order`

> 让先手留给铺垫者，再让收割者接上。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/command-initiative-order/
- 标签：planning, timing

**规则**

玩家通过配装、属性或状态改变单位的出手先后，让减防、治疗与攻击按需要衔接。速度不一定增加行动次数；还要看敌我是否交替、每轮是否重排。行动队列或实际出手结果给出反馈。

**核心循环**

1. 观察当前出手顺序
2. 调整关键单位速度
3. 执行铺垫与后续行动
4. 根据敌方先手重新安排

**设计取舍**

- 让治疗者抢先保命，还是让控制者先压住危险敌人？
- 为抢先手牺牲伤害，能否换来少挨一次攻击？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 速度随机幅度 | 随机越大，精确连招越不稳定，更需要备用计划。 |
| 重排时点 | 每轮重排方便局间调整；实时重排会让加速效果更难预测。 |

**代表案例**

- **暗黑地牢**（Darkest Dungeon）：每轮以速度加随机值决定行动先后，高速度提高先动机会，但不是绝对保证。
  - 观察要点：系统参考图：复用已收录的本作截图提供场景语境，不能单凭画面确认本条的完整规则。
  - 来源：[Official community wiki — Darkest Dungeon](https://darkestdungeon.wiki.gg/wiki/Glossary)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/262060/)（原图：`https://images.loopyhop.com/gameplayatlas/1bb66dda01a0c2b13c4481bd.jpg`）
- **神界：原罪2**（Divinity: Original Sin 2）：先攻值决定队伍内谁先行动，敌我通常交替出手；堆高全队先攻并不意味着全队连续行动。
  - 观察要点：系统参考图：复用已收录的本作截图提供场景语境，不能单凭画面确认本条的完整规则。
  - 来源：[Community wiki / rules reference](https://www.divinitywiki.com/index.php/DOS2%3AInitiative)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/435150/)（原图：`https://images.loopyhop.com/gameplayatlas/9c16782f50116c31b87641ef.jpg`）

**对比**

暗黑地牢加入每轮随机性；神界原罪2还用敌我交替限制连续先手。

**组合建议**

组合提案：将敌人意图与队列放在一起，玩家发现敌人下一次将放大招后，再给打断者换上加速装备。

**相关机制**：攻防共用耐力（`combat-stamina-budget`，战斗）；集中火力先减掉一个威胁（`command-focus-fire`，指挥与管理）；把耐打单位放到前面（`command-frontline-shielding`，指挥与管理）；趁准备阶段打断行动（`command-interrupt-action`，指挥与管理）

**上手演练**

- 情境：敌人将在第三位释放大范围攻击，我方治疗者第二位、控制者第四位。
- 行动：把加速饰品从治疗者换给控制者。
- 结果：控制者提前行动，先压住敌人。
- 下一步：面对持续失血的下一战，再考虑恢复治疗者先手。

**小原型**

- 范围：small；交互：solo
- 第一步：做四个单位和一条排序队列，只提供一件改变速度的装备。
- 常见坑：别把速度、行动点与行动次数混成一个难读数值。
- 可观察的试玩问题：玩家能否在开战前说出调整后谁会先动，以及这样做的目的？

---

## 趁准备阶段打断行动 · `command-interrupt-action`

> 放弃眼前伤害，换掉敌人即将完成的大动作。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/command-interrupt-action/
- 标签：timing, information

**规则**

部分行动先准备再生效，期间玩家能用指定攻击或控制把它打断或延后。玩家看准备条、姿势和冷却安排打断时机；用太早可能被无关动作消耗，用太晚则敌人已经完成行动。

**核心循环**

1. 辨认敌人的准备动作
2. 保留或使用打断手段
3. 确认动作取消或延后
4. 等下一次危险准备

**设计取舍**

- 现在打断普通攻击，还是等更危险的法术？
- 打断者要靠近目标，值不值得承担途中伤害？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 准备时间 | 窗口越短越考验反应；较长窗口更适合指挥多个单位。 |
| 打断后的处理 | 完全取消奖励抓时机；只延后则要求其他单位跟进。 |

**代表案例**

- **龙腾世纪：起源**（Dragon Age: Origins）：法师准备法术时受到伤害可能被打断，施法稳定性影响能否顶住干扰。
  - 观察要点：系统参考图：复用已收录的本作截图提供场景语境，不能单凭画面确认本条的完整规则。
  - 来源：[Official manual — Electronic Arts](https://eaassets-a.akamaihd.net/eahelp/manuals/dragon-age-origins-manuals_Sony%20Playstation%203.pdf)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/47810/)（原图：`https://images.loopyhop.com/gameplayatlas/d82c80e86f84d35cfff1da0d.jpg`）
- **暴君**（Tyranny）：打断是特定能力附带的效果，会延迟目标行动；玩家可以主动选用带打断的招式。
  - 观察要点：系统参考图：复用已收录的本作截图提供场景语境，不能单凭画面确认本条的完整规则。
  - 来源：[Community wiki / rules reference](https://tyranny.fandom.com/wiki/Recovery)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/362960/)（原图：`https://images.loopyhop.com/gameplayatlas/c192d2a6a9fb834eddab2afe.jpg`）

**对比**

龙腾世纪把打断与施法受击联系起来；暴君将它做成更明确的能力效果。

**组合建议**

组合提案：打断消耗与闪避共用的耐力，玩家要决定把最后一点体力用来阻止施法还是自保。

**相关机制**：调整速度安排出手先后（`command-initiative-order`，指挥与管理）；派人侦察，换取眼前信息（`command-scout-current-vision`，指挥与管理）；连招变化奖励（`combat-combo-variation`，战斗）；敌人下一步提前公开（`combat-intent-preview`，战斗）

**上手演练**

- 情境：敌人读条两秒，我方重击还有一次可用。
- 行动：先停止普通连击，等读条出现再重击。
- 结果：法术被打断，但重击进入冷却。
- 下一步：另一名敌人开始准备，必须换人处理或躲开。

**小原型**

- 范围：medium；交互：solo
- 第一步：只做一名读条敌人、一种普通攻击和一个打断按钮。
- 常见坑：打断成功与目标免疫必须有不同反馈。
- 可观察的试玩问题：玩家会不会主动停手，把打断留给危险动作？

---

## 把敌人的注意力拉到自己身上 · `command-threat-redirection`

> 让能承伤的人接管危险，给脆弱队友腾出空间。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/command-threat-redirection/
- 标签：cooperation, planning

**规则**

敌人按威胁或目标规则选择攻击对象，玩家用嘲讽、挑衅或其他手段改变这个选择。拉住敌人后还要安排距离、防护和治疗；目标指示线或转身动作说明谁正在承压。

**核心循环**

1. 发现脆弱队友被盯上
2. 让承伤单位提高威胁
3. 承接攻击并稳住位置
4. 检查目标是否再次转移

**设计取舍**

- 把所有敌人拉来可能保护队友，也可能超过自己的承伤能力。
- 立即拉走敌人，还是等队友用完位移后再接手？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 威胁持续时间 | 持续短需要反复维护，持续长则更依赖一次正确选人。 |
| 目标切换提示 | 明确显示目标变化，让玩家能判断保护是否生效。 |

**代表案例**

- **龙腾世纪：起源**（Dragon Age: Origins）：战士的嘲讽提升附近敌人对自己的威胁关注，用来把敌人从队友身边拉开。
  - 观察要点：系统参考图：复用已收录的本作截图提供场景语境，不能单凭画面确认本条的完整规则。
  - 来源：[Community wiki / rules reference](https://dragonage.fandom.com/wiki/Taunt_%28Origins%29)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/47810/)（原图：`https://images.loopyhop.com/gameplayatlas/d82c80e86f84d35cfff1da0d.jpg`）
- **恐怖黎明**（Grim Dawn）：士兵的战吼带有嘲讽效果，除了削弱敌人，还能将注意力引向施放者。
  - 观察要点：系统参考图：复用已收录的本作截图提供场景语境，不能单凭画面确认本条的完整规则。
  - 来源：[Official community wiki — Grim Dawn](https://grimdawn.fandom.com/wiki/War_Cry_%28Skill%29)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/219990/)（原图：`https://images.loopyhop.com/gameplayatlas/94e2dc555814529f6b30a33d.jpg`）

**对比**

龙腾世纪的队伍更容易形成专门承伤分工；恐怖黎明把引敌附在可用于个人构筑的战吼上。

**组合建议**

组合提案：救援需要连续读条，另一位玩家可用挑衅把敌人拉开，但要承担这段时间全部追击。

**相关机制**：集中火力先减掉一个威胁（`command-focus-fire`，指挥与管理）；把耐打单位放到前面（`command-frontline-shielding`，指挥与管理）；调整速度安排出手先后（`command-initiative-order`，指挥与管理）；开打之前布阵，开打之后观察（`command-prebattle-formation`，指挥与管理）

**上手演练**

- 情境：治疗者被两名敌人追击，护卫还有护盾。
- 行动：护卫靠近后使用挑衅。
- 结果：敌人改打护卫，治疗者能恢复施法。
- 下一步：护盾快破时决定撤退还是再次挑衅。

**小原型**

- 范围：medium；交互：solo
- 第一步：做两个友方单位、两个敌人和一种强制换目标效果。
- 常见坑：别让嘲讽变成永远安全的按钮；承伤与位置要产生后果。
- 可观察的试玩问题：玩家是否能看出敌人换了目标，并据此移动或治疗？

---

## 把耐打单位放到前面 · `command-frontline-shielding`

> 用队列顺序决定谁先挨打。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/command-frontline-shielding/
- 标签：spatial, planning

**规则**

攻击通常优先落在一排最前方的单位身上，玩家把耐打者放前面，把输出者放后面。前排倒下会暴露后排；穿透或特殊目标规则又可能绕过保护，因此站位要随敌人变化。

**核心循环**

1. 查看敌人的攻击对象
2. 排列承伤与输出位置
3. 观察前排消耗
4. 替换或补充保护

**设计取舍**

- 前排更厚能多打几轮，但会占掉输出位置。
- 是否把残血前排撤下，让另一人承接下一击？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 每排容量 | 容量小让保护与输出直接争位置。 |
| 绕过前排的频率 | 少量穿透敌人可打破固定答案，过多则会让前排规则失去意义。 |

**代表案例**

- **怪物火车**（Monster Train）：同一层的单位有前后次序，通常前方单位先承受敌人的普通攻击，后排因此能持续输出。
  - 观察要点：系统参考图：复用已收录的本作截图提供场景语境，不能单凭画面确认本条的完整规则。
  - 来源：[Community wiki / rules reference](https://monster-train.fandom.com/wiki/Battle)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1102190/)（原图：`https://images.loopyhop.com/gameplayatlas/c88fa601f0769026c9460d77.jpg`）
- **雪居之地**（Wildfrost）：普通攻击通常命中对应排最前方的敌人，玩家可以移动友方卡牌调整谁来承受下一击，特殊关键词会改变目标。
  - 观察要点：系统参考图：复用已收录的本作截图提供场景语境，不能单凭画面确认本条的完整规则。
  - 来源：[Community wiki — Wildfrost](https://wildfrostwiki.com/Getting_Started)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1811990/)（原图：`https://images.loopyhop.com/gameplayatlas/d48f6795649d3f6acc768cca.jpg`）

**对比**

怪物火车强调每层的布置与容量；雪居之地允许更频繁地移动卡牌分担伤害。

**组合建议**

组合提案：受伤会降低单位的移动能力，保护者必须在伤势恶化前决定是否换位。

**相关机制**：开打之前布阵，开打之后观察（`command-prebattle-formation`，指挥与管理）；把队伍拆开处理不同目标（`command-split-objectives`，指挥与管理）；集中火力先减掉一个威胁（`command-focus-fire`，指挥与管理）；调整速度安排出手先后（`command-initiative-order`，指挥与管理）

**上手演练**

- 情境：前排盾兵剩三点血，后排弓手仍然满血。
- 行动：把另一名耐打单位移到最前。
- 结果：下一击由新前排承受，盾兵存活。
- 下一步：后排输出位置减少，下一轮要重算能否清敌。

**小原型**

- 范围：small；交互：solo
- 第一步：一条双方各三格的队列，普通攻击只打最前目标。
- 常见坑：必须解释特殊攻击为何能绕过保护。
- 可观察的试玩问题：玩家是否主动换位分伤，而不是只把最高血量永久放第一格？

---

## 开打之前布阵，开打之后观察 · `command-prebattle-formation`

> 把操作重点放在开战前的一次布置。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/command-prebattle-formation/
- 标签：planning, spatial

**规则**

玩家在准备阶段调整单位位置和装备，开战后单位按自动规则行动。结果会暴露谁先接敌、谁被包围、谁没来得及输出；下一轮再通过布阵修正，而不是在战斗中逐个下指令。

**核心循环**

1. 观察对手与上一轮失败点
2. 调整初始阵型
3. 让战斗自动结算
4. 把结果用于下一次布阵

**设计取舍**

- 集中保护核心单位，还是分散防止一起吃范围伤害？
- 针对眼前对手调整，会不会暴露给另一种阵容？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 准备时间 | 时间短强调快速识别，时间长允许仔细比较阵型。 |
| 战斗回放信息 | 显示目标与伤害去向，才能把失败转成下一轮可执行的调整。 |

**代表案例**

- **云顶之弈**（Teamfight Tactics）：玩家在准备阶段摆放英雄，战斗自动进行；阵型影响接敌位置和关键单位的存活。
  - 观察要点：系统参考图：棋盘上的单位与备战席可见；商店、利息与公共选秀面板没有显示。
  - 来源：[Official developer overview — Riot Games](https://teamfighttactics.leagueoflegends.com/en-gb/news/game-updates/what-is-teamfight-tactics/)
  - 图片出处：[游戏商店/官方页面](https://teamfighttactics.leagueoflegends.com/en-au/news/dev/dev-design-pillars-of-tft/)（原图：`https://images.loopyhop.com/gameplayatlas/8767fc69084fcbecfbc642db.jpg`）
- **刀塔霸业**（Dota Underlords）：招募的英雄先摆在棋盘上，再自动与对手作战；近战与远程角色的位置会改变战斗展开。
  - 观察要点：系统参考图：战斗棋盘旁显示联盟与伤害信息；这张图没有打开商店。
  - 来源：[Official App Store editorial](https://apps.apple.com/sa/iphone/story/id1478176873)
  - 图片出处：[游戏商店/官方页面](https://www.linuxgame.net/post/194)（原图：`https://images.loopyhop.com/gameplayatlas/bfcc4a2de70dccb94e450f17.jpg`）

**对比**

两者都把决策放在准备期，但英雄技能、棋盘规则与阵营搭配让有效站位不同，不能照搬同一阵型。

**组合建议**

组合提案：场景里的油、水与火也在开战前布置，自动战斗时观察单位是否把敌人引进连锁区域。

**相关机制**：把耐打单位放到前面（`command-frontline-shielding`，指挥与管理）；把队伍拆开处理不同目标（`command-split-objectives`，指挥与管理）；移动攻击共用行动点（`combat-action-points`，战斗）；掩体与侧翼包抄（`combat-cover-flanking`，战斗）

**上手演练**

- 情境：上一轮弓手站前面，很快倒下。
- 行动：把盾兵放前排，弓手退到角落。
- 结果：弓手多攻击几次，但被绕后的敌人威胁。
- 下一步：下一轮给角落留一个保护单位。

**小原型**

- 范围：medium；交互：solo
- 第一步：四个自动攻击单位，一块小棋盘，先只做布置与开战两个阶段。
- 常见坑：路径与选目标规则若不可理解，玩家只能盲猜阵型。
- 可观察的试玩问题：只换站位不换数值，玩家能否解释结果为何变化？

---

## 凑够不同成员触发团队加成 · `command-trait-thresholds`

> 让一个较弱成员也可能成为阵容缺少的最后一块。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/command-trait-thresholds/
- 标签：planning, optimization

**规则**

单位带有阵营或职业标签，场上符合条件的不同成员达到门槛时触发团队效果。玩家在个人强度、标签数量和上场名额间取舍；界面应说明缺谁、差几个，以及换人会失去哪档效果。

**核心循环**

1. 检查已有标签人数
2. 选择补标签或补强度
3. 触发或失去门槛效果
4. 按战况重组成员

**设计取舍**

- 换上弱单位凑出团队加成，是否比单独的强单位更值？
- 追求一条高档加成，还是多条低档加成？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 门槛梯度 | 间隔大意味着更长的投入期，成型前可能更弱。 |
| 加成覆盖对象 | 只惠及同类更强调专精，惠及全队更鼓励混搭。 |

**代表案例**

- **云顶之弈**（Teamfight Tactics）：英雄特质按上场的相关成员激活不同档位效果，选人时要同时考虑单体能力与特质组合。
  - 观察要点：系统参考图：棋盘上的单位与备战席可见；商店、利息与公共选秀面板没有显示。
  - 来源：[Official developer design article — Riot Games](https://teamfighttactics.leagueoflegends.com/en-au/news/dev/dev-design-pillars-of-tft/)
  - 图片出处：[游戏商店/官方页面](https://teamfighttactics.leagueoflegends.com/en-au/news/dev/dev-design-pillars-of-tft/)（原图：`https://images.loopyhop.com/gameplayatlas/8767fc69084fcbecfbc642db.jpg`）
- **刀塔霸业**（Dota Underlords）：英雄的联盟标签形成搭配，满足人数要求后获得联盟加成；招募方向会随当前英雄改变。
  - 观察要点：系统参考图：战斗棋盘旁显示联盟与伤害信息；这张图没有打开商店。
  - 来源：[Official game site — Valve](https://www.underlords.com/?l=english)
  - 图片出处：[游戏商店/官方页面](https://www.linuxgame.net/post/194)（原图：`https://images.loopyhop.com/gameplayatlas/bfcc4a2de70dccb94e450f17.jpg`）

**对比**

云顶之弈用特质组织阵容，刀塔霸业用联盟组织；具体门槛与奖励不同，核心共同点是用有限席位凑规则条件。

**组合建议**

组合提案：能力槽位同样有限，玩家必须在装备强力单体能力与携带补足团队标签的徽章之间选择。

**相关机制**：集中火力先减掉一个威胁（`command-focus-fire`，指挥与管理）；把耐打单位放到前面（`command-frontline-shielding`，指挥与管理）；调整速度安排出手先后（`command-initiative-order`，指挥与管理）；开打之前布阵，开打之后观察（`command-prebattle-formation`，指挥与管理）

**上手演练**

- 情境：场上已有两名工匠，三名可让全队获得护盾。
- 行动：换下高伤害佣兵，放入第三名工匠。
- 结果：护盾生效，但单体输出下降。
- 下一步：若敌人伤害很低，就考虑换回佣兵加快结束。

**小原型**

- 范围：small；交互：solo
- 第一步：六名单位、两个标签、一个人数门槛，用数字结算战斗即可。
- 常见坑：标签与例外太多会把决策变成记忆考试。
- 可观察的试玩问题：玩家会不会为补门槛保留看似较弱的单位？

---

## 派人侦察，换取眼前信息 · `command-scout-current-vision`

> 地图上去过，不等于现在知道敌人在哪。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/command-scout-current-vision/
- 标签：information, risk

**规则**

未探索区域或视野外敌人被隐藏，玩家派单位前进获得信息，再决定主力是否跟上。侦察占用人员和时间，也可能暴露侦察者；静态地形记忆与当前敌情要分开显示。

**核心循环**

1. 识别信息盲区
2. 派出侦察单位
3. 读取新出现的威胁
4. 据此推进或撤回

**设计取舍**

- 让快单位独自深入，还是让主力靠近保护它？
- 为了提前知道侧路情况，是否放弃正面一部分力量？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 视野范围 | 范围小更紧张，但也更容易出现无法预判的遭遇。 |
| 信息保持方式 | 保留地形但隐藏移动敌人，可区分探索记忆与当前侦察。 |

**代表案例**

- **北境之地**（Northgard）：侦察兵探索尚未发现的区域，揭示地块和可调查地点；需要安排人口去执行侦察职责。
  - 观察要点：系统参考图：选中部队、燃烧的建筑与周围地形同屏显示。
  - 来源：[Official community wiki — Northgard](https://northgard.fandom.com/wiki/Scout_Camp)
  - 图片出处：[游戏商店/官方页面](https://www.gamestar.de/galerien/northgard,100868.html)（原图：`https://images.loopyhop.com/gameplayatlas/5b7b2620a47beeb11739bf5c.jpg`）
- **幽浮2**（XCOM 2）：小队视野决定能发现哪些敌人，向前移动可能揭露新的敌群，因此侦察路线会影响接敌风险。
  - 观察要点：系统参考图：复用已收录的本作截图提供场景语境，不能单凭画面确认本条的完整规则。
  - 来源：[Official manual — Feral Interactive](https://www.feralinteractive.com/en/manuals/xcom2/latest/steam/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/268500/)（原图：`https://images.loopyhop.com/gameplayatlas/7cabbe8c7af78ee453daa891.jpg`）

**对比**

北境之地把侦察做成经济人口的专职工作；幽浮2让小队推进直接承担揭露敌人的风险。

**组合建议**

组合提案：资源探测器只报告矿物，侦察单位负责确认附近敌情，两种信息结合后才安排采集队。

**相关机制**：趁准备阶段打断行动（`command-interrupt-action`，指挥与管理）；集中火力先减掉一个威胁（`command-focus-fire`，指挥与管理）；把耐打单位放到前面（`command-frontline-shielding`，指挥与管理）；调整速度安排出手先后（`command-initiative-order`，指挥与管理）

**上手演练**

- 情境：两条通路都通向矿点，右侧地形还没看见。
- 行动：派一个快单位绕右侧探路。
- 结果：发现一支巡逻队，主力暂时没有暴露。
- 下一步：决定绕左路，或等巡逻离开后再前进。

**小原型**

- 范围：medium；交互：solo
- 第一步：用格子地图、一个侦察点和一个隐藏移动目标验证视野刷新。
- 常见坑：过期敌情不能仍像实时信息一样可靠。
- 可观察的试玩问题：玩家会不会先探路，再让高价值单位进入未知区域？

---

## 把队伍拆开处理不同目标 · `command-split-objectives`

> 同一批人无法同时守住每个地方。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/command-split-objectives/
- 标签：planning, spatial

**规则**

多个目标同时需要人员，玩家把有限单位分组分别移动、守点或执行任务。分兵扩大覆盖范围，也让每组更脆弱；距离和到达时间决定是否来得及相互支援。

**核心循环**

1. 比较同时发生的需求
2. 给各目标分配人数
3. 分别执行并观察压力
4. 调回援军或放弃一处

**设计取舍**

- 守住所有入口但每处都薄弱，还是集中守一个关键点？
- 派精锐救远端目标，会不会让本阵失守？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 目标间距离 | 越远越难临时改派，分兵决策更接近承诺。 |
| 失败后果差异 | 不同损失让优先级成立，而非只比较最近哪个点。 |

**代表案例**

- **全面战争：三国**（Total War: THREE KINGDOMS）：玩家可分别选择部队并下达移动或攻击命令，让不同兵力牵制正面、绕行或守住区域。
  - 观察要点：系统参考图：复用已收录的本作截图提供场景语境，不能单凭画面确认本条的完整规则。
  - 来源：[Official game manual, archived by Sega Retro](https://segaretro.org/images/f/fd/TW3K_Steam_manual.pdf)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/779340/)（原图：`https://images.loopyhop.com/gameplayatlas/cb768e3a55a81773171482f5.jpg`）
- **环世界**（RimWorld）：征召后的殖民者可被分别指派位置与攻击目标；袭击多处发生时，玩家在防守、救援和撤回间分配人手。
  - 观察要点：系统参考图：复用已收录的本作截图提供场景语境，不能单凭画面确认本条的完整规则。
  - 来源：[Community wiki — RimWorld](https://rimworldwiki.com/wiki/Controls)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/294100/)（原图：`https://images.loopyhop.com/gameplayatlas/3c244c3c6e003889e534751f.jpg`）

**对比**

全面战争主要分配成队兵力；环世界分配的是兼有生产价值与个人伤势的殖民者。

**组合建议**

组合提案：两处目标都要同步触发，玩家先派人到位，又必须留下足够护卫抵挡到达前的威胁。

**相关机制**：把耐打单位放到前面（`command-frontline-shielding`，指挥与管理）；开打之前布阵，开打之后观察（`command-prebattle-formation`，指挥与管理）；集中火力先减掉一个威胁（`command-focus-fire`，指挥与管理）；调整速度安排出手先后（`command-initiative-order`，指挥与管理）

**上手演练**

- 情境：六名守卫面对仓库失火和北门来敌。
- 行动：两人去灭火，四人守门。
- 结果：仓库保住，但门口队伍开始吃力。
- 下一步：让灭火的人赶回，或先撤门口队伍保存力量。

**小原型**

- 范围：medium；交互：solo
- 第一步：两个倒计时目标、六个可拖动人员标记和固定旅行时间。
- 常见坑：别一开始就做复杂寻路；先验证分配是否有取舍。
- 可观察的试玩问题：玩家是否会根据目标价值改变人数，而不是始终平均分配？

---

## 集中火力先减掉一个威胁 · `command-focus-fire`

> 打伤所有敌人，与让一个敌人停止攻击，是两种收益。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/command-focus-fire/
- 标签：planning, optimization

**规则**

玩家让多个单位攻击同一目标，争取先让它失去战斗能力，减少敌方持续输出。集中火力也可能让剩余伤害溢出、远程弹丸浪费或其他威胁无人处理，因此需要及时换目标。

**核心循环**

1. 挑选优先消灭的目标
2. 让多个单位共同攻击
3. 确认击倒与剩余伤害
4. 转向下一个威胁

**设计取舍**

- 先杀脆弱输出者，还是先处理正在突破防线的重甲者？
- 还有弹丸在飞，是否提前切换目标避免溢出？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 过量伤害浪费 | 高单发伤害会提高分配最后一击的价值。 |
| 目标切换成本 | 切换会移动或重置准备时，需要预先规划顺序。 |

**代表案例**

- **帝国时代 II：决定版**（Age of Empires II: Definitive Edition）：选中多名部队后可以对同一敌人下达攻击命令；玩家需要兼顾射程、移动与兵种作用。
  - 观察要点：系统参考图：城镇建筑与部队可见；这张图没有显示集火指令或职业切换界面。
  - 来源：[Official tutorial — World’s Edge](https://www.ageofempires.com/learn-to-play/control-resources-aoe2/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/813780/)（原图：`https://images.loopyhop.com/gameplayatlas/e347d77c8884b3a7055d0a09.jpg`）
- **幽浮2**（XCOM 2）：小队成员逐次选择射击目标，先合力消灭一个敌人能使它失去之后的行动机会，但命中率和行动资源限制计划。
  - 观察要点：系统参考图：复用已收录的本作截图提供场景语境，不能单凭画面确认本条的完整规则。
  - 来源：[Official manual — Feral Interactive](https://www.feralinteractive.com/en/manuals/xcom2/latest/steam/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/268500/)（原图：`https://images.loopyhop.com/gameplayatlas/7cabbe8c7af78ee453daa891.jpg`）

**对比**

帝国时代要实时处理弹道与移动；幽浮2可以逐次观察命中结果，再决定后续成员是否补枪。

**组合建议**

组合提案：击破某个部位会停止敌人的一种攻击，集中火力既可追求击杀，也可优先拆掉最危险的武器。

**相关机制**：凑够不同成员触发团队加成（`command-trait-thresholds`，指挥与管理）；战斗牌库循环（`combat-combat-deck-cycle`，战斗）；把耐打单位放到前面（`command-frontline-shielding`，指挥与管理）；调整速度安排出手先后（`command-initiative-order`，指挥与管理）

**上手演练**

- 情境：两个敌人各有六点血，我方三人各能打三点。
- 行动：让前两人攻击同一个敌人。
- 结果：一个敌人倒下，第三人可以打另一人。
- 下一步：下轮少承受一个敌人的攻击，继续判断谁最危险。

**小原型**

- 范围：small；交互：solo
- 第一步：三名友方、两名敌人，显示血量与即将落下的伤害。
- 常见坑：命中与弹道如果不透明，玩家难以判断何时换目标。
- 可观察的试玩问题：玩家是否能解释为何集中攻击比平均削血更合适，何时又该分火？

---

## 在人口中分配生产与作战 · `command-workers-or-soldiers`

> 多一个作战单位，可能就少一个持续创造资源的人。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/command-workers-or-soldiers/
- 标签：economy, planning

**规则**

生产者提供未来收入，战斗者提供眼前保护或扩张，两者争用人口、训练资源或同一批人员。玩家根据外部压力调整比例；生产变化和战斗结果共同反馈这次选择是否可持续。

**核心循环**

1. 查看收入与外部威胁
2. 增加生产者或战斗者
3. 承受短期强弱变化
4. 按新资源与威胁再分配

**设计取舍**

- 现在多训练工人让以后更强，是否来得及抵挡下一次进攻？
- 打完仗后保留军队威慑，还是让更多人口恢复生产？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 转职或训练成本 | 成本低允许临时应急；成本高让扩军变成长期承诺。 |
| 压力到达时间 | 提前预告让玩家能规划，完全随机容易让经济选择沦为猜运气。 |

**代表案例**

- **帝国时代 II：决定版**（Age of Empires II: Definitive Edition）：村民和军事单位都占人口并消耗资源，持续训练村民能扩大经济，但军事建设也需要及时投入。
  - 观察要点：系统参考图：城镇建筑与部队可见；这张图没有显示集火指令或职业切换界面。
  - 来源：[Official tutorial — World’s Edge](https://www.ageofempires.com/learn-to-play/expanding-your-empire-aoe2/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/813780/)（原图：`https://images.loopyhop.com/gameplayatlas/e347d77c8884b3a7055d0a09.jpg`）
- **北境之地**（Northgard）：村民进入军事建筑后可被训练成士兵，转换直接减少能够采集和工作的民用人手。
  - 观察要点：系统参考图：选中部队、燃烧的建筑与周围地形同屏显示。
  - 来源：[Official community wiki — Northgard](https://northgard.fandom.com/wiki/How_to_play_guide_for_Northgard)
  - 图片出处：[游戏商店/官方页面](https://www.gamestar.de/galerien/northgard,100868.html)（原图：`https://images.loopyhop.com/gameplayatlas/5b7b2620a47beeb11739bf5c.jpg`）

**对比**

帝国时代更多通过并行训练争夺资源和人口；北境之地可以直接把已有村民转换成战斗人员。

**组合建议**

组合提案：白天先安排生产与训练，夜晚敌人到来后无法临时补人，迫使玩家提前留出防守余量。

**相关机制**：集中火力先减掉一个威胁（`command-focus-fire`，指挥与管理）；把耐打单位放到前面（`command-frontline-shielding`，指挥与管理）；调整速度安排出手先后（`command-initiative-order`，指挥与管理）；开打之前布阵，开打之后观察（`command-prebattle-formation`，指挥与管理）

**上手演练**

- 情境：有八名工人，收入充足，但下一波敌人快来了。
- 行动：抽三人去训练成守卫。
- 结果：防守变强，食物收入降低。
- 下一步：敌人退去后决定留几名守卫，避免下次缺粮。

**小原型**

- 范围：medium；交互：solo
- 第一步：用人口标记切换工人和守卫，配一条收入条和定时威胁。
- 常见坑：初版不要同时加入复杂科技、补给和多资源市场。
- 可观察的试玩问题：玩家会不会因预告中的敌情改变人口分配？

---
