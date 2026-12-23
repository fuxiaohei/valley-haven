# 成长与进度（progression）

> 科技树、成长分支、熟练度、继承与重置换。

共 12 条机制。数据来自 [Gameplay Atlas](https://gameplayatlas.loopyhop.com/)，中文内容取自原站 `catalog.json`。

---

## 成长方向二选一 · `progression-specialization-branches`

> 成长到关键节点，只能选一条更擅长的路线。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/progression-specialization-branches/
- 标签：planning, progression, optimization

**规则**

角色成长到指定阶段后，玩家从互斥的方向中选择一个，例如提高单件售价或增加产量。选择会改变之后哪些行动更划算；没选的路线暂时关闭，避免所有能力最终都一样。

**核心循环**

1. 达到分支节点
2. 比较两种收益
3. 确定专长
4. 围绕专长安排下一轮

**设计取舍**

- 选眼下立刻有用的方向，还是为以后准备？未来收益可能要先投入配套资源。
- 继续加强已有长处，还是选能补短板的第二方向？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 分支互斥程度 | 可同时学习的方向越少，选择越有代价，也越需要提前说明效果。 |
| 分支出现时机 | 太早选择时玩家不了解差异；太晚则很久体验不到角色区别。 |

**代表案例**

- **星露谷物语**（Stardew Valley）：技能达到 5 级和 10 级时，玩家从两项职业加成中选择一项；10 级选项受之前选择影响。这里的职业是技能分支，不是更换角色身份。
  - 观察要点：系统参考图：农田、畜舍和生产设施展示不同经营方向；图中没有职业选择菜单。
  - 来源：[Official wiki](https://stardewvalleywiki.com/Skills)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/413150/)（原图：`https://images.loopyhop.com/gameplayatlas/4c4b746d325141a0612a040c.jpg`）
- **恐怖黎明**（Grim Dawn）：角色在 2 级选择第一项专精，10 级可加入第二项，两者组合决定职业。有限的专精选择决定可以投入哪些技能树。
  - 观察要点：系统参考图：桥面战斗与底部动作栏可见；专精选择界面不在图中。
  - 来源：[Official developer guide](https://www.grimdawn.com/guide/character/masteries/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/219990/)（原图：`https://images.loopyhop.com/gameplayatlas/94e2dc555814529f6b30a33d.jpg`）

**对比**

《星露谷物语》在同一工作技能内选收益方向；《恐怖黎明》选择两套可组合的战斗技能树，改变可用手段。

**组合建议**

设计提案：小店升级时二选一，做高价少量商品或低价大量商品，再通过顾客反应测试这次专精是否合适。

**相关机制**：通关后追加难度条件（`progression-challenge-tiers`，成长与进度）；死亡会损失练出的能力（`progression-death-loses-training`，成长与进度）；凑齐条件升级成新武器（`progression-evolution-recipes`，成长与进度）；做什么，就练强什么（`progression-practice-based-growth`，成长与进度）

**上手演练**

- 情境：你的小店升到 3 级，可选每件多卖 2 元，或每天多做 3 件。
- 行动：你每天只有 4 位顾客，于是选择提高单件收益。
- 结果：卖完 4 件后多得 8 元，但产量仍与以前一样。
- 下一步：接下来决定先改善商品，还是引流，让这个专长发挥更大作用。

**小原型**

- 范围：small；交互：solo
- 第一步：做两个互斥加成、一个固定客流的售卖回合，选择前显示一轮预估收益。
- 常见坑：先别铺整棵技能树；两条路线若只是不同名称的加钱，就没有真正取舍。
- 可观察的试玩问题：改变客流后，观察玩家是否会改变选择，并能解释原因。

---

## 做什么，就练强什么 · `progression-practice-based-growth`

> 成长跟随实际行为，常做的事情自然变成特长。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/progression-practice-based-growth/
- 标签：progression, planning, time

**规则**

行动成功时，相关技能获得经验，达到门槛后提高效率或开放新做法。经验不能任意分给别的技能，玩家需要在完成当前目标和练习薄弱能力之间分配时间。

**核心循环**

1. 选择要做的事情
2. 完成行动获得对应经验
3. 跨过技能门槛
4. 利用新效率或改练别项

**设计取舍**

- 用最熟练的办法快速完成任务，还是换不熟悉的办法顺便练习？
- 专练一项提高产出，还是分散练习以应对更多任务？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 经验触发条件 | 只奖励有效行动可减少原地刷按钮，但条件必须容易看懂。 |
| 成长带来的变化 | 只涨小数字容易无感；更省资源或新增做法更容易察觉。 |

**代表案例**

- **星露谷物语**（Stardew Valley）：耕种、采矿、钓鱼等活动分别积累对应技能经验；技能提升会带来工具熟练度、制作配方等收益。
  - 观察要点：系统参考图：人物在农场进行日常活动；此图没有显示经验结算。
  - 来源：[Official wiki](https://stardewvalleywiki.com/Skills)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/413150/)（原图：`https://images.loopyhop.com/gameplayatlas/65643f247f7e32380fa20be0.jpg`）
- **上古卷轴5：天际 特别版**（The Elder Scrolls V: Skyrim Special Edition）：使用某项技能会推动它的成长，技能提升也推动角色等级。玩家通过实际采用的战斗、潜行或制作方式塑造人物。
  - 观察要点：场景参考图：雪山遗迹展示探索环境；不展示技能条或练习过程。
  - 来源：[Official game manual](https://assets.ctfassets.net/rporu91m20dc/1IuJHrbXY8GqSQQM0GuuUM/2a3c85e2d7772c2eb45f996443f320f4/manual_skyrim-le_ps3_en-us.pdf)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/489830/)（原图：`https://images.loopyhop.com/gameplayatlas/27bf0e00b58195f11fd76166.jpg`）

**对比**

《星露谷物语》让日常工作逐渐变熟练；《天际》还把各项技能增长汇入人物等级，练习会影响更广的成长节奏。

**组合建议**

设计提案：工坊订单同时给报酬和对应工艺经验，玩家可以接熟悉订单赚钱，也能接低利润订单练新手艺。

**相关机制**：通关后追加难度条件（`progression-challenge-tiers`，成长与进度）；死亡会损失练出的能力（`progression-death-loses-training`，成长与进度）；凑齐条件升级成新武器（`progression-evolution-recipes`，成长与进度）；主动重置换永久加速（`progression-prestige-reset`，成长与进度）

**上手演练**

- 情境：木工经验为 8/10，缝纫为 1/10；今天只能完成两件工作。
- 行动：你先做木盒，获得 2 点木工经验。
- 结果：木工升级，以后每件木制品少用 1 根木材。
- 下一步：剩下一次工作机会，是继续用优势赚钱，还是练缝纫？

**小原型**

- 范围：small；交互：solo
- 第一步：做两类工作、各自经验条和一个可见的成本下降门槛。
- 常见坑：别先加几十项技能；先确认每项都有值得重复的行动。
- 可观察的试玩问题：玩家能否指出哪次行动带来了成长，并为练习主动换一次工作？

---

## 退点后重新分配 · `progression-respec-investment`

> 保留已有成长，付出代价后换一种能力组合。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/progression-respec-investment/
- 标签：planning, economy, progression

**规则**

玩家可以退回已经投入的技能点，再按规则分配到其他能力。重分配可能收费、限定地点或限制可改内容，让失败的方案能修正，同时保留更换路线的取舍。

**核心循环**

1. 发现当前能力不合需求
2. 查看能退回的投入和代价
3. 重新分配
4. 用同一挑战比较效果

**设计取舍**

- 花钱立即换路线，还是继续用现有方案攒资源？
- 只改一个短板，还是重做整套能力？改动越多，越需要重新适应。

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 退点成本 | 成本太高会让玩家不敢实验；完全免费则更容易每场都换最优解。 |
| 允许修改的范围 | 能改技能但不能改身份，会保留一部分长期承诺。 |

**代表案例**

- **博德之门3**（Baldur’s Gate 3）：在营地找守墓人支付 100 金币，可重新选择职业并分配已有等级的成长选项；种族和背景等不会因此改变。
  - 观察要点：人物参考图：角色外观与装备可见；此图不是守墓人的重设职业界面。
  - 来源：[Community wiki](https://bg3.wiki/wiki/Withers)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1086940/)（原图：`https://images.loopyhop.com/gameplayatlas/118fe18b49ba1f54e8ff9c47.jpg`）
- **恐怖黎明**（Grim Dawn）：灵魂向导可以收取铁币退回技能投入，玩家再把点数分到其他技能；有依赖关系的技能需要按顺序撤回。
  - 观察要点：系统参考图：野外攻击效果和快捷栏可见；退点服务不在图中。
  - 来源：[Official developer guide](https://www.grimdawn.com/guide/character/masteries/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/219990/)（原图：`https://images.loopyhop.com/gameplayatlas/df6beb7bd2d3b34d54dbf90b.jpg`）

**对比**

《博德之门3》可重新整理职业与升级选择；《恐怖黎明》的技能退点强调逐项收费及技能依赖。

**组合建议**

设计提案：工匠可以花钱重选专长，但当天还有贷款要还；让修正能力和保住现金成为同一次预算决策。

**相关机制**：先研究前置，再解锁新技术（`progression-research-prerequisites`，成长与进度）；通关后追加难度条件（`progression-challenge-tiers`，成长与进度）；死亡会损失练出的能力（`progression-death-loses-training`，成长与进度）；凑齐条件升级成新武器（`progression-evolution-recipes`，成长与进度）

**上手演练**

- 情境：你有 6 个技能点，全投在火焰攻击；下一关敌人怕冰，钱包剩 30 元。
- 行动：你花 10 元退回 3 点，改投冰冻能力。
- 结果：伤害不再全靠火焰，但钱包只剩 20 元。
- 下一步：测试是否足够过关，再决定要不要继续付费重配。

**小原型**

- 范围：small；交互：solo
- 第一步：做两条各三级的能力、固定敌人和可撤回的点数界面，先显示费用再确认。
- 常见坑：别先支持所有身份重建；先把点数返还和能力依赖处理清楚。
- 可观察的试玩问题：一次失败后，玩家能否自己找到可修正的点，并准确预判退款和新能力？

---

## 失败也能带回成长资源 · `progression-permanent-run-currency`

> 这一趟没通关，也能为下一趟留下可用的提升。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/progression-permanent-run-currency/
- 标签：progression, economy, risk

**规则**

每次尝试中获得一种能跨局保留的资源，结束后用它购买长期提升。玩家在单次成功之外还有一个较小目标：把资源转成下一次更好的起点；局内临时收益要与永久资源清楚区分。

**核心循环**

1. 进入一次挑战
2. 积累可保留资源
3. 结束后购买长期提升
4. 带着新起点再试

**设计取舍**

- 这次争取过关，还是走更容易拿成长资源的路线？
- 买便宜的即时提升，还是攒钱等待能改变打法的大升级？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 失败时保留比例 | 保留越多，失败越少白费；太高也可能让快速送死变得划算。 |
| 升级对起点的影响 | 提升过大，会让前期挑战变成重复劳动；提升过小又难感到进步。 |

**代表案例**

- **哈迪斯**（Hades）：挑战中获得的黑暗可以带回冥府，用于夜之圣镜的长期能力提升；它与只服务于当次逃脱的资源承担不同作用。
  - 观察要点：系统参考图：房间战斗和当前生命值可见；永久资源与圣镜菜单未展示。
  - 来源：[Community wiki](https://hades.fandom.com/wiki/Artifacts)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1145360/)（原图：`https://images.loopyhop.com/gameplayatlas/0a21e4b7fd5b288879c71257.jpg`）
- **盗贼遗产2**（Rogue Legacy 2）：前一位角色积累的财富能用于发展庄园，长期升级随后帮助新的继承者继续冒险。具体继承者会更换，家族积累仍发挥作用。
  - 观察要点：系统参考图：暗色场景和角色状态栏可见；庄园购买界面未展示。
  - 来源：[Official store description](https://store.steampowered.com/app/1253920/Rogue_Legacy_2/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1253920/)（原图：`https://images.loopyhop.com/gameplayatlas/276bafdcefe6b7a85465ad23.jpg`）

**对比**

《哈迪斯》把永久能力放在圣镜中；《盗贼遗产2》用庄园把多代角色的财富投入串起来。两者都把单次失败接入长期成长。

**组合建议**

设计提案：随机路线同时出现过关捷径和成长资源支路，玩家根据这次目的决定走哪条。

**相关机制**：通关后追加难度条件（`progression-challenge-tiers`，成长与进度）；死亡会损失练出的能力（`progression-death-loses-training`，成长与进度）；主动重置换永久加速（`progression-prestige-reset`，成长与进度）；先研究前置，再解锁新技术（`progression-research-prerequisites`，成长与进度）

**上手演练**

- 情境：你已有 8 枚徽章，永久增加一次治疗要 12 枚。
- 行动：这次没打赢首领，但途中获得 4 枚可保留徽章。
- 结果：回到据点花掉 12 枚，下一次开局多一次治疗。
- 下一步：你可以重试首领，也能继续攒下一个升级。

**小原型**

- 范围：small；交互：solo
- 第一步：做一个短关卡、一种跨局资源和两个永久升级；失败后直接进入购买页。
- 常见坑：先别做无限升级；避免玩家必须刷很多次才能体验基础操作。
- 可观察的试玩问题：失败后玩家是否能说出本次留下了什么，并主动选择下一次目标？

---

## 失败后挑选下一位继承者 · `progression-successor-selection`

> 每次重新出发先换个人，适应新角色的长处与毛病。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/progression-successor-selection/
- 标签：randomness, progression, planning

**规则**

当前角色结束冒险后，系统提供几位带不同职业和特征的后继人选。玩家选择一个开始下一次，既利用已有长期积累，也要适应新限制；重点是从候选人中挑选，不是安排配对繁殖。

**核心循环**

1. 结束当前角色的冒险
2. 查看继承者特征
3. 选一个适合当前目标的人
4. 调整打法再出发

**设计取舍**

- 选自己熟悉的职业，还是接受陌生特征尝试新办法？
- 选更适合当前难关的人，还是选择能探索另一条路线的人？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 候选人数 | 人选多更容易避开不喜欢的特征，但也会降低被迫适应的频率。 |
| 特征影响范围 | 只改数值容易同质化；改移动或感知更鲜明，也更需要可读的说明。 |

**代表案例**

- **盗贼遗产**（Rogue Legacy）：每次死亡后由一位后代继续冒险，候选人带有不同特征。特征会让熟悉的城堡产生不同体验；它们不能简单理解为父母基因的定向培育。
  - 观察要点：系统参考图：角色资料卡列出职业、特征和装备；并未显示多位继承者同时待选。
  - 来源：[Official store description](https://store.steampowered.com/app/241600/Rogue_Legacy/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/241600/)（原图：`https://images.loopyhop.com/gameplayatlas/fb5e1a6848a5f5196c9c8401.jpg`）
- **盗贼遗产2**（Rogue Legacy 2）：死亡后换下一位继承者，职业与个性特征共同影响新一局的体验，家族的长期投入则继续服务这些不同角色。
  - 观察要点：系统参考图：角色面对弹幕首领；可观察行动环境，无法从静态图确认继承者筛选规则。
  - 来源：[Official store description](https://store.steampowered.com/app/1253920/Rogue_Legacy_2/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1253920/)（原图：`https://images.loopyhop.com/gameplayatlas/5e3b39f4639ec8155e2341a7.jpg`）

**对比**

两代都让死亡成为换人入口；第二代进一步把不同职业的动作差异与特征搭配，让选择影响实际操作。

**组合建议**

设计提案：候选人分别有高耐力慢恢复、低耐力快恢复等特点，玩家根据下一场敌人的节奏选人。

**相关机制**：升级时从随机选项中挑一个（`progression-random-level-choices`，成长与进度）；通关后追加难度条件（`progression-challenge-tiers`，成长与进度）；死亡会损失练出的能力（`progression-death-loses-training`，成长与进度）；凑齐条件升级成新武器（`progression-evolution-recipes`，成长与进度）

**上手演练**

- 情境：上一位冒险者失败；候选人甲有 80 耐力但恢复慢，乙只有 50 但恢复快。
- 行动：你准备挑战攻击间隔短的守卫，选择乙。
- 结果：每次只能打一下，但短暂后退就能恢复闪避额度。
- 下一步：过关后判断下一间房是否还适合短打，不再照搬上一位的打法。

**小原型**

- 范围：small；交互：solo
- 第一步：做三个固定候选人，每人只有一个明显长处和一个限制，再接同一短关卡。
- 常见坑：先别随机组合几十种特征；先排除会让关卡完全不可通行的搭配。
- 可观察的试玩问题：换人后玩家是否真的改变一次行动节奏，而不只是读了不同姓名？

---

## 主动重置换永久加速 · `progression-prestige-reset`

> 主动放弃这一轮积累，换下一轮更快起步。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/progression-prestige-reset/
- 标签：progression, economy, time, optimization

**规则**

当本轮增长变慢，玩家可主动重置普通资源和设施，按已达进度领取长期奖励。下一轮从较低阶段重开，却有更强的效率；关键选择是现在重开，还是再推进一点以换取更多奖励。

**核心循环**

1. 积累产能
2. 比较继续推进与重置收益
3. 确认保留与清空的内容
4. 带加成重走早期阶段

**设计取舍**

- 现在重置能很快回本，还是多等一会就能跨过更高奖励门槛？
- 长期奖励用来普遍提速，还是投资一条特定生产路线？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 重置奖励曲线 | 门槛间隔越大，玩家越需要判断继续等待值不值。 |
| 重走早期的时间 | 回到旧进度太慢会显得惩罚；太快则早期升级很快失去意义。 |

**代表案例**

- **饼干点点乐**（Cookie Clicker）：飞升会重置一轮生产进度，换取威望和天堂筹码，并可购买影响以后轮次的天堂升级。玩家主动决定何时结束当前积累。
  - 观察要点：系统参考图：左侧饼干和右侧购买栏展示基础增长；此图没有飞升收益预览。
  - 来源：[Community wiki](https://cookieclicker.wiki.gg/wiki/Heavenly_Chips)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1454400/)（原图：`https://images.loopyhop.com/gameplayatlas/99c4a3931d85082aa20b115b.jpg`）
- **点击英雄**（Clicker Heroes）：飞升把当前推进换成英雄之魂等长期成长资源，英雄等级等本轮进度重置；后续轮次借助保留收益更快推进。
  - 观察要点：系统参考图：英雄升级列表、金币和当前敌人可见；重置确认不在画面中。
  - 来源：[Official publisher guide](https://clickerheroes.com/blog/ascension-in-clicker-heroes-the-ultimate-guide/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/363970/)（原图：`https://images.loopyhop.com/gameplayatlas/6254a39c4fea29f6a4bf06ca.jpg`）

**对比**

《饼干点点乐》重走生产设施的增长曲线；《点击英雄》重走英雄升级与战斗关卡。共同点是用主动清空换长期提速。

**组合建议**

设计提案：店铺完成一季后可重新布置并清空普通货架，换永久展示加成；让下一季尝试不同陈列策略。

**相关机制**：失败也能带回成长资源（`progression-permanent-run-currency`，成长与进度）；做什么，就练强什么（`progression-practice-based-growth`，成长与进度）；先研究前置，再解锁新技术（`progression-research-prerequisites`，成长与进度）；退点后重新分配（`progression-respec-investment`，成长与进度）

**上手演练**

- 情境：你的工坊每分钟赚 10 元；现在重置可得 1 枚徽记，再赚 100 元可得 2 枚。
- 行动：你选择现在重置，用 1 枚徽记购买永久产出加成。
- 结果：机器清空，但重新买到第一台后，每分钟产出从 1 提高到 2。
- 下一步：用更快的起步冲到新门槛，再决定下一次何时重置。

**小原型**

- 范围：small；交互：solo
- 第一步：做三档生产设施、一个清楚显示清空和保留内容的重置按钮，以及一个永久倍率。
- 常见坑：别先堆超大数字；先验证重置后的几分钟仍有选择，而不是机械补买。
- 可观察的试玩问题：让玩家说明为什么此刻重置，并观察第二轮是否主动改变购买顺序。

---

## 通关后追加难度条件 · `progression-challenge-tiers`

> 熟悉规则后，给同一套挑战再加一道限制。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/progression-challenge-tiers/
- 标签：progression, risk, planning

**规则**

玩家完成基础挑战后，解锁更难的层级或自行挑选限制条件，例如更少治疗或更强敌人。新一轮沿用熟悉内容，却要求调整策略；界面应明确本轮额外改变了什么。

**核心循环**

1. 完成当前挑战
2. 查看新增限制
3. 调整方案再次挑战
4. 记录完成条件并继续加难

**设计取舍**

- 提升难度争取新目标，还是停留在熟悉层级练习薄弱环节？
- 如果能自选限制，削减补给和加强敌人，哪一种更能由当前能力承担？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 限制是否累积 | 累积限制更考验整体熟练度；独立限制更便于练习单一问题。 |
| 新增条件的可见性 | 开局列清改变，能让失败归因于具体限制，而不是感觉游戏突然不公平。 |

**代表案例**

- **杀戮尖塔**（Slay the Spire）：进阶模式通过逐级增加限制让同一套爬塔规则更难，玩家需要适应累积的条件，而不是每次学习完全不同的游戏。
  - 观察要点：系统参考图：事件显示获得卡牌与失去生命上限的取舍；画面不是进阶层级列表。
  - 来源：[Community wiki](https://slaythespire.wiki.gg/wiki/Ascension)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/646570/)（原图：`https://images.loopyhop.com/gameplayatlas/b7cbb9f8f9c2de804fa8137f.jpg`）
- **哈迪斯**（Hades）：惩罚契约让玩家挑选额外困难条件并提高热度，例如改变敌人或资源条件；不同条件组合可以达到相近的总体难度。
  - 观察要点：系统参考图：首领交战场景可见；截图不能确认使用了哪项契约条件。
  - 来源：[Community wiki](https://hades.fandom.com/wiki/Pact_of_Punishment)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1145360/)（原图：`https://images.loopyhop.com/gameplayatlas/e52c7a48405b5a280603ebeb.jpg`）

**对比**

《杀戮尖塔》主要沿固定层级逐步累加；《哈迪斯》让玩家自己拼出难度条件，更强调选择哪种压力。

**组合建议**

设计提案：洞穴通关后开放“照明燃料减半”条件；路线仍相同，但玩家必须改带物资和折返时机。

**相关机制**：死亡会损失练出的能力（`progression-death-loses-training`，成长与进度）；凑齐条件升级成新武器（`progression-evolution-recipes`，成长与进度）；失败也能带回成长资源（`progression-permanent-run-currency`，成长与进度）；做什么，就练强什么（`progression-practice-based-growth`，成长与进度）

**上手演练**

- 情境：你已通过三间房；下一级新增“每次治疗只能恢复 1 点”，原本是 3 点。
- 行动：你放弃依赖治疗的道具，改选能挡一次伤害的护盾。
- 结果：同一个敌人仍按旧节奏攻击，但失误更难补回。
- 下一步：通关后再决定接受下一个条件，或留在这里练稳定性。

**小原型**

- 范围：small；交互：solo
- 第一步：做一个已经能通关的短挑战，再加两项可分别开关的明确限制。
- 常见坑：别只无限加血量；优先让限制改变选择，而不是延长重复操作。
- 可观察的试玩问题：开启限制后，玩家是否改变了一项准备或行动，而非只是多打几次？

---

## 升级时从随机选项中挑一个 · `progression-random-level-choices`

> 每次升级给几项候选，玩家边打边决定成长方向。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/progression-random-level-choices/
- 标签：randomness, progression, planning

**规则**

积累经验达到门槛后，系统给出少量随机升级，玩家只能取一个。候选可能加强已有能力，也可能加入新能力；不能保证想要的选项马上出现，所以要在立即解决问题和等待组合之间取舍。

**核心循环**

1. 收集经验
2. 达到升级门槛
3. 比较少量随机候选
4. 选择后用新能力继续

**设计取舍**

- 现在拿防御保命，还是选以后能配成组合的攻击？
- 强化已经稳定的能力，还是占一个位置引入新能力？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 候选数量 | 候选多时更容易按计划成长，少时更需要临时应变。 |
| 重抽代价 | 有限重抽给玩家补救机会，也让“现在花还是以后用”成为资源选择。 |

**代表案例**

- **吸血鬼幸存者**（Vampire Survivors）：角色升级时暂停行动，并出现若干武器或被动能力的候选；玩家选择一项取得或升级，在一局中逐步形成组合。
  - 观察要点：系统参考图：经验条、地面经验物和大量敌人可见；升级候选窗口尚未打开。
  - 来源：[Community wiki](https://vampire-survivors.fandom.com/wiki/Level_up)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1794680/)（原图：`https://images.loopyhop.com/gameplayatlas/f16ed24c66ff2196178bffcb.jpg`）
- **土豆兄弟**（Brotato）：角色积累经验升级后，在波次结束时从四项属性提升中选一项，也可付费重抽。成长决策集中在战斗间歇。
  - 观察要点：系统参考图：波次倒计时、经验条和地面材料可见；四选一升级菜单未显示。
  - 来源：[Community wiki](https://brotato.wiki.spellsandguns.com/Upgrades)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1942280/)（原图：`https://images.loopyhop.com/gameplayatlas/ef51d47983492fd228662e1d.jpg`）

**对比**

《吸血鬼幸存者》在升级瞬间打断战斗做选择；《土豆兄弟》把属性选择放到波次间，让一段战斗保持连续。

**组合建议**

设计提案：随机升级同时提供新工具和旧工具强化，但工具总共只能装三件，促使玩家考虑已有位置。

**相关机制**：失败后挑选下一位继承者（`progression-successor-selection`，成长与进度）；通关后追加难度条件（`progression-challenge-tiers`，成长与进度）；死亡会损失练出的能力（`progression-death-loses-training`，成长与进度）；凑齐条件升级成新武器（`progression-evolution-recipes`，成长与进度）

**上手演练**

- 情境：你有两把武器，剩一个空位；升级提供护盾、新弓或现有短剑伤害加 2。
- 行动：下一波有远处敌人，你占用最后空位拿弓。
- 结果：现在能隔远攻击，但下次出现新工具时已无空位。
- 下一步：之后优先强化已有武器，或寻找允许替换工具的机会。

**小原型**

- 范围：small；交互：solo
- 第一步：做六张升级卡、每次随机三选一，以及一个能显示升级效果的短波次。
- 常见坑：别先做上百升级；先保证随机抽出的三项不会全都无用。
- 可观察的试玩问题：玩家能否根据下一波或当前缺口改变选择，而非永远只看最高数字？

---

## 凑齐条件升级成新武器 · `progression-evolution-recipes`

> 一路保留配套零件，等条件满足后把武器变成新形态。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/progression-evolution-recipes/
- 标签：planning, progression, discovery

**规则**

某件武器达到要求后，还要持有指定搭配并触发合成，才能变成新形态。玩家要为未来的组合预留位置，也要承受配套零件暂时不够有用的阶段；合成成功应明显改变攻击方式。

**核心循环**

1. 确认目标配方
2. 收集并升级必要部件
3. 满足条件后触发合成
4. 用新形态调整战斗

**设计取舍**

- 拿眼下更强的零件，还是留下能完成未来配方的位置？
- 继续等缺少的配件，还是放弃已投入的路线解决当前危险？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 配方提示程度 | 提前知道条件能规划；只给线索会增加发现感，也可能让失败像浪费。 |
| 部件独立价值 | 配件越弱，完成组合前的风险越大，成型收益也要更清楚。 |

**代表案例**

- **吸血鬼幸存者**（Vampire Survivors）：许多常规武器进化要求基础武器升满、持有指定被动道具，再开启符合条件的宝箱。不同武器和关卡存在例外，不能把一种条件当作所有进化的通则。
  - 观察要点：系统参考图：图书馆战斗与已持有物品栏可见；静态画面不展示宝箱触发的进化过程。
  - 来源：[Community wiki](https://vampire-survivors.fandom.com/wiki/Evolution)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1794680/)（原图：`https://images.loopyhop.com/gameplayatlas/d54cc86b04053a5b6c17a4db.jpg`）
- **HoloCure - Save the Fans!**（HoloCure - Save the Fans!）：联动武器由两件兼容且升满的武器，在金砧处合成；配方要求玩家提前同时发展两条武器成长线。
  - 观察要点：系统参考图：角色商店展示游戏的角色与成长界面风格；不展示武器联动或金砧。
  - 来源：[Community wiki](https://holocure.wiki.gg/wiki/Collaborations)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/2420510/)（原图：`https://images.loopyhop.com/gameplayatlas/8746b49d8cf9d8e0d85e1aba.jpg`）

**对比**

《吸血鬼幸存者》的许多配方是武器加被动道具，再由宝箱触发；HoloCure 的联动把两件升满武器带到金砧合成。

**组合建议**

设计提案：武器栏仅三格，两把普通武器合成后变成一把并空出一格，让收集配方也改变后续装备空间。

**相关机制**：通关后追加难度条件（`progression-challenge-tiers`，成长与进度）；死亡会损失练出的能力（`progression-death-loses-training`，成长与进度）；懂了规则，就能跨过障碍（`progression-knowledge-gates`，成长与进度）；做什么，就练强什么（`progression-practice-based-growth`，成长与进度）

**上手演练**

- 情境：你拿着 3 级火棒，配方要求 4 级火棒加风轮，背包只剩一格。
- 行动：你先拿风轮，再把火棒升到 4 级。
- 结果：到合成台后两件变成火旋风，攻击由直线变成环绕。
- 下一步：腾出的空位可以做下一个组合，但要先观察新攻击哪里还有盲区。

**小原型**

- 范围：small；交互：solo
- 第一步：做四件部件、两条固定配方和一个合成台，每种成品有明显不同的攻击轨迹。
- 常见坑：先别做复杂配方百科；如果成品只是数值更高，等待过程很难形成期待。
- 可观察的试玩问题：玩家是否会为尚未完成的配方保留位置，并在合成后改变站位？

---

## 先研究前置，再解锁新技术 · `progression-research-prerequisites`

> 研究不是单独等进度条，而是安排一条解锁路线。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/progression-research-prerequisites/
- 标签：planning, progression, economy

**规则**

新技术要求先完成指定研究，再投入研究资源或人员时间。玩家从多个目标中选当前最值得解锁的一项，研究完成后用新能力改善生产或生活，再支持下一轮研究。

**核心循环**

1. 从目标倒查前置条件
2. 分配研究资源与人手
3. 完成研究获得新做法
4. 利用新能力支持后续研究

**设计取舍**

- 先做立刻缓解问题的技术，还是先完成通向远期目标的前置？
- 把材料和人手给研究，还是维持眼前生产？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 前置链长度 | 链条越长，长期规划越重要，但目标收益必须足够清楚。 |
| 研究与生产的资源重叠 | 两者争用同一种材料时，研发速度会变成可见的生产取舍。 |

**代表案例**

- **异星工厂**（Factorio）：科技需要满足前置条件，并由实验室消耗相应科技包推进。更高阶段的研究要求生产并供应新的科技包，把研发路线接到工厂建设。
  - 观察要点：系统参考图：矿机、传送带与冶炼设施展示研究所依赖的生产基础；科技树未打开。
  - 来源：[Official wiki](https://wiki.factorio.com/Research)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/427520/)（原图：`https://images.loopyhop.com/gameplayatlas/5114ae433f33e6c6f4672ca5.jpg`）
- **环世界**（RimWorld）：许多研究项目有前置要求，殖民者在研究台工作产生进度。研究会占用本可用于照护、建设或其他工作的人员时间。
  - 观察要点：系统参考图：殖民地、人物状态与工作环境可见；研究项目进度未展示。
  - 来源：[Community wiki](https://rimworldwiki.com/wiki/Research)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/294100/)（原图：`https://images.loopyhop.com/gameplayatlas/dc230064ab79ceb0dcf9530d.jpg`）

**对比**

《异星工厂》突出连续供应研究材料；《环世界》突出安排有限人员工作。两者都需要先完成前置，再取得关键解锁。

**组合建议**

设计提案：工坊接到三天后的订单，要先研究染料再研究印花；玩家可接近单赚钱，也可把时间投入这条解锁路线。

**相关机制**：退点后重新分配（`progression-respec-investment`，成长与进度）；通关后追加难度条件（`progression-challenge-tiers`，成长与进度）；死亡会损失练出的能力（`progression-death-loses-training`，成长与进度）；凑齐条件升级成新武器（`progression-evolution-recipes`，成长与进度）

**上手演练**

- 情境：你想做冷藏箱，但先要学会金属加工；研究员每天只能完成一个项目。
- 行动：今天先研究金属加工，把冷藏箱排到明天。
- 结果：新金属配方今天就能用，但食物保鲜仍要再等一天。
- 下一步：判断是否继续冷藏箱，还是临时插入紧急的防御研究。

**小原型**

- 范围：medium；交互：solo
- 第一步：做六个研究节点、两种资源和一名研究员；完成节点后立刻开放可操作的新生产按钮。
- 常见坑：别先画上百节点；需要先验证前置、资源消耗和新产出的关系确实互相影响。
- 可观察的试玩问题：玩家能否从目标技术说出下一步缺什么，并因生产压力改变研究顺序？

---

## 死亡会损失练出的能力 · `progression-death-loses-training`

> 失败不只丢物品，还会损失一部分练习成果。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/progression-death-loses-training/
- 标签：risk, progression, planning

**规则**

角色死亡后，已练出的熟练度下降，或新角色不再拥有前一人的训练成果。玩家因此要衡量继续冒险的收益与重新练习的成本；找回装备和找回能力是两回事。

**核心循环**

1. 靠行动练出能力
2. 评估危险与撤退时机
3. 失败后查看损失
4. 重新训练并调整路线

**设计取舍**

- 带着已经练强的角色去冒险，还是暂时撤退保住训练成果？
- 损失后先练回原本优势，还是趁机会改练另一种生存方法？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 损失幅度 | 损失大时撤退更有意义，也更容易让玩家反复做低风险练习。 |
| 恢复途径 | 重新练习若能换路线，就比强迫重复同一段动作更有选择。 |

**代表案例**

- **英灵神殿**（Valheim）：死亡通常会降低技能熟练度，装备回收不等于恢复全部训练成果；实际惩罚力度会受世界设置影响。
  - 观察要点：系统参考图：角色面对巨魔，展示冒险风险；画面没有死亡后技能变化。
  - 来源：[Community wiki](https://valheim.fandom.com/wiki/Skills)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/892970/)（原图：`https://images.loopyhop.com/gameplayatlas/72ba9ac6d36741355505ef43.jpg`）
- **僵尸毁灭工程**（Project Zomboid）：角色死亡后，可在仍保留的世界中建立新角色，但前一人练出的技能经验不会随之继承。新角色仍有由职业与特征带来的初始技能。
  - 观察要点：场景参考图：夜间住宅区与道路可见；此图不显示人物死亡或技能重建。
  - 来源：[Community wiki](https://projectzomboid.fandom.com/wiki/Skills_and_Leveling_Up)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/108600/)（原图：`https://images.loopyhop.com/gameplayatlas/82b8278985f458c08af81dca.jpg`）

**对比**

《英灵神殿》通常削减同一人物的熟练度；《僵尸毁灭工程》让旧人物死亡，新人物重新建立自己的技能成长。

**组合建议**

设计提案：死亡后工具留在原地可取回，但工具使用经验下降；玩家要决定立即冒险取回，还是先用备用工具练习。

**相关机制**：通关后追加难度条件（`progression-challenge-tiers`，成长与进度）；凑齐条件升级成新武器（`progression-evolution-recipes`，成长与进度）；失败也能带回成长资源（`progression-permanent-run-currency`，成长与进度）；做什么，就练强什么（`progression-practice-based-growth`，成长与进度）

**上手演练**

- 情境：你的攀爬熟练度为 10，远处有奖励，但体力只剩一半。
- 行动：你继续攀爬却跌落；本例规定死亡扣除 2 点熟练度。
- 结果：重新出发时装备能找回，攀爬熟练度却只剩 8。
- 下一步：下一次先走安全路线练回能力，或承担更低熟练度继续挑战。

**小原型**

- 范围：small；交互：solo
- 第一步：做一条安全练习路线和一条高风险路线，只有一个熟练度数值与清楚的死亡扣减。
- 常见坑：先别让大量技能一起掉；玩家若不知道失去什么，惩罚只会变成模糊挫败。
- 可观察的试玩问题：临近危险时玩家是否主动撤退，死亡后又能准确说明需要恢复什么？

---

## 懂了规则，就能跨过障碍 · `progression-knowledge-gates`

> 角色没有变强，是玩家知道了一种原本就能用的做法。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/progression-knowledge-gates/
- 标签：information, discovery, progression

**规则**

一个障碍不检查等级或新道具，而是要求玩家知道特定规律、时机或操作。通过探索线索形成理解，再回到旧地点验证；一旦理解，就可以更快走过同样的流程。

**核心循环**

1. 遇到暂时不懂的障碍
2. 在别处找到线索
3. 形成可验证的猜想
4. 返回应用知识继续前进

**设计取舍**

- 继续在原地尝试，还是去别处寻找能解释现象的线索？
- 已经有一个猜想，要现在验证，还是多找证据避免一次高成本尝试？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 线索距离 | 线索与障碍相隔越远，越需要清楚的记录和地标帮助玩家联系。 |
| 验证成本 | 验证快会鼓励猜想；重跑很久才知道对错，会压低实验意愿。 |

**代表案例**

- **星际拓荒**（Outer Wilds）：玩家在时间循环中探索星系，发现地点、规律与秘密；跨越循环真正积累的是对世界的理解，许多路线因此从不可能变成可执行。
  - 观察要点：场景参考图：环形地平线、村落与天体展示探索环境；此图不揭示关键解法。
  - 来源：[Official store description](https://store.steampowered.com/app/753640/Outer_Wilds/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/753640/)（原图：`https://images.loopyhop.com/gameplayatlas/af8c5df33c6da23985a57e16.jpg`）
- **TUNIC**（TUNIC）：收集说明书页面会教会玩家部分隐藏操作和秘密，使此前不理解的线索变得可用。这里分析其中的知识门槛；游戏也有装备等其他成长。
  - 观察要点：系统参考图：角色、光带和敌人展示观察环境与行动空间；手册页面和隐藏操作不在图中。
  - 来源：[Official store description](https://store.steampowered.com/app/553420/TUNIC/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/553420/)（原图：`https://images.loopyhop.com/gameplayatlas/b36d6e3ad2a22a8e3973f6be.jpg`）

**对比**

《星际拓荒》把理解世界接到时间循环探索；TUNIC 的部分秘密把理解接到收集说明书。两者的知识门槛都可被玩家记住，而不必反复购买能力。

**组合建议**

设计提案：地图上的门看似要钥匙，翻译古文后才知道敲击节奏；记住规则的人可在下一次直接通过。

**相关机制**：能力解锁旧路径（`exploration-ability-gates`，探索）；凑齐条件升级成新武器（`progression-evolution-recipes`，成长与进度）；探索换取地图信息（`exploration-earned-map`，探索）；逐步解锁的快速旅行（`exploration-fast-travel-network`，探索）

**上手演练**

- 情境：一扇门上只有三盏灯，你没有钥匙，也没有新技能。
- 行动：你在另一处读懂提示：“亮一次就敲一次”，回去照灯光敲门。
- 结果：门打开，背包和人物数值都没有改变。
- 下一步：记下这条规律，寻找其他使用同样灯光的机关。

**小原型**

- 范围：small；交互：solo
- 第一步：做一个三步输入机关、一条远处线索和一条返回捷径；开始时所有操作已可用。
- 常见坑：不要把解法只藏在无法推理的暗号里；线索要让玩家能解释为什么有效。
- 可观察的试玩问题：玩家读到线索后能否自己返回解开机关，并在重开后直接通过？

---
