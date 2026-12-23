# 放置与增量（incremental）

> 数值增长、短时加成与永久加速。

共 11 条机制。数据来自 [Gameplay Atlas](https://gameplayatlas.loopyhop.com/)，中文内容取自原站 `catalog.json`。

---

## 留住资金换下一轮利息 · `allocation-savings-interest`

> 少买一次强化，可能让以后每轮都多一笔收入。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/allocation-savings-interest/
- 标签：economy, risk

**规则**

每轮按结算时持有的资金计算额外收入，通常以整数门槛分档并设上限。玩家在即时强化与未来增长之间取舍；购买后是否跌破利息档位、当前战力能否撑住，决定存钱的代价。

**核心循环**

1. 检查余额与下一档门槛
2. 选择消费或保留资金
3. 结算战果与利息
4. 用新收入再次分配

**设计取舍**

- 为保住一档利息少买单位，可能多输一轮，能承受吗？
- 接近出局时继续存钱，还是把积蓄一次花掉换即时强度？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 利息档位 | 台阶式收入让接近门槛的每枚钱更有分量。 |
| 利息上限 | 上限提供开始消费的明确时点，也控制领先者滚雪球速度。 |

**代表案例**

- **云顶之弈**（Teamfight Tactics）：保留金币能产生额外利息，玩家可为经济成长暂缓购买、刷新或升级；具体门槛与上限应依规则版本查看。
  - 观察要点：系统参考图：棋盘上的单位与备战席可见；商店、利息与公共选秀面板没有显示。
  - 来源：[Official developer retrospective — Riot Games](https://teamfighttactics.leagueoflegends.com/en-us/news/dev/dev-teamfight-tactics-dragonlands-learnings/)
  - 图片出处：[游戏商店/官方页面](https://teamfighttactics.leagueoflegends.com/en-au/news/dev/dev-design-pillars-of-tft/)（原图：`https://images.loopyhop.com/gameplayatlas/8767fc69084fcbecfbc642db.jpg`）
- **刀塔霸业**（Dota Underlords）：存款按规则增加回合收入，官方更新曾调整利息上限，说明存钱优势需要与即时投入保持平衡。
  - 观察要点：系统参考图：战斗棋盘旁显示联盟与伤害信息；这张图没有打开商店。
  - 来源：[Official update archive — Valve](https://store.steampowered.com/news/posts/?appids=1046930&enddate=1576696070)
  - 图片出处：[游戏商店/官方页面](https://www.linuxgame.net/post/194)（原图：`https://images.loopyhop.com/gameplayatlas/bfcc4a2de70dccb94e450f17.jpg`）

**对比**

两作都用金币存量产生利息，但收入组成、计算时点与版本上限不同，不宜把某一版数值当作通用规则。

**组合建议**

组合提案：商店经营中同时存在存款利息与到期贷款，保留现金能增收，却可能让库存不足以赶上还款日。

**相关机制**：稳定刷取，还是继续推进（`incremental-farm-or-push`，放置与增量）；竞拍与止损报价（`commerce-auction-bidding`，商业与贸易）；债务与现金流压力（`commerce-debt-pressure`，商业与贸易）；供需驱动价格（`commerce-dynamic-market`，商业与贸易）

**上手演练**

- 情境：示例规则每存十币多得一币利息，你有二十币，下一场需要补强。
- 行动：只花两币购买小强化。
- 结果：余额十八币，下一次利息从两币降为一币。
- 下一步：判断小强化是否足以扭转战斗；否则考虑干脆继续花到更有效的强度。

**小原型**

- 范围：small；交互：competitive
- 第一步：做三轮数字战斗、两件强化和可见的利息预览，不需要英雄库。
- 常见坑：结算时点不清会让玩家觉得系统吞钱；花费前就展示收入变化。
- 可观察的试玩问题：玩家能否解释这次消费会少拿多少利息，以及为何仍值得？

---

## 先亲手赚，再买自动收益 · `incremental-manual-to-passive`

> 把第一笔劳动换成持续收入，重新决定时间该花在哪里。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/incremental-manual-to-passive/
- 标签：economy, progression, time

**规则**

玩家先用点击等直接动作取得资源，再花资源买持续产出的单位。自动收入开始后，手动操作仍可补充收益；玩家在继续操作、购买更多产出和攒钱买下一项之间循环取舍。这里关注手动与自动收入的交接，不涉及复杂生产线。

**核心循环**

1. 亲手取得启动资源
2. 买下第一份自动产出
3. 观察收入与等待时间
4. 决定补点收入还是继续投资

**设计取舍**

- 现在买便宜的自动产出，还是再操作一会儿买更有效率的一项？
- 自动收入足够后，继续操作带来的额外收益还值得注意力吗？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 自动收入回本时间 | 回本短会很快把重心移到投资；回本长让手动操作保留更久的作用。 |
| 手动收益随成长变化 | 手动收益完全不增长会迅速失去意义；同步增长则保留随时介入的理由。 |

**代表案例**

- **饼干点点乐**（Cookie Clicker）：点击大饼干取得饼干，用饼干购买游标等建筑，建筑持续提供每秒产量。
  - 观察要点：系统参考图：饼干和购买栏呈现基础增长界面；截图不能证明本条玩法随时间变化的完整过程。
  - 来源：[Community game wiki](https://cookieclicker.wiki.gg/wiki/Cookies_per_Click)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1454400/)（原图：`https://images.loopyhop.com/gameplayatlas/99c4a3931d85082aa20b115b.jpg`）
- **点击英雄**（Clicker Heroes）：起初点击怪物造成伤害并取得金币，再雇用会自动攻击的英雄；手动点击与英雄伤害可共同推进。
  - 观察要点：系统参考图：英雄升级、金币和敌人展示推进背景；本条所述的奖励结算与长期变化需结合规则来源阅读。
  - 来源：[Official store / developer description](https://store.steampowered.com/app/363970/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/363970/)（原图：`https://images.loopyhop.com/gameplayatlas/6254a39c4fea29f6a4bf06ca.jpg`）

**对比**

饼干点点乐直接把资源投入每秒产量；点击英雄先把投入变成伤害，再通过击败敌人转成金币。

**组合建议**

组合提案：第一台自动机器可以贷款购买，但每轮要还固定费用，迫使玩家判断现在自动化是否真的负担得起。

**相关机制**：稳定刷取，还是继续推进（`incremental-farm-or-push`，放置与增量）；离开前安排收益，回来后结算（`incremental-offline-window`，放置与增量）；凑到数量门槛，产出突然跃升（`incremental-quantity-milestones`，放置与增量）；消耗道具，把未来收益提前结算（`incremental-spend-time-advance`，放置与增量）

**上手演练**

- 情境：每次手工制作得1枚币，已有10枚币，机器售价10枚且每轮产2枚。
- 行动：玩家买机器，再手工做两次。
- 结果：下一轮得到机器的2枚和手工的2枚，已有4枚。
- 下一步：下一台机器更贵，玩家决定继续手做还是等待机器攒够。

**小原型**

- 范围：small；交互：solo
- 第一步：做一个手动按钮、一种货币和一个可购买的自动计时器。
- 常见坑：不要先堆几十种升级，先让玩家看懂手动收益与每秒收益的区别。
- 可观察的试玩问题：玩家买到自动产出后，是否会主动改变操作频率？

---

## 离开前安排收益，回来后结算 · `incremental-offline-window`

> 离线收益取决于离开时的安排，也可能受到时间上限约束。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/incremental-offline-window/
- 标签：time, planning, economy

**规则**

玩家离开前选择持续执行的动作或产出配置。返回时按有效离线时长结算，耗材、容量或时间上限可能使后续时间不再产生同等收益。下一次离开前，玩家会依据停工原因重新准备。

**核心循环**

1. 查看本次要离开多久
2. 选择可持续执行的安排
3. 回来查看离线结算
4. 补足限制再安排下一次

**设计取舍**

- 离开很久时，选择收益高但很快耗尽材料的任务，还是低收益却能持续的任务？
- 先提高产出速度，还是先延长有效离线时间？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 有效离线时长 | 上限越短，配置与实际离开时间越容易不匹配；应清楚显示何时停止结算。 |
| 离线效率 | 与在线相同便于理解；不同时应同时显示速率和损失原因。 |

**代表案例**

- **梅尔沃放置**（Melvor Idle）：关闭游戏后，当前活动可以按离线进度规则继续结算经验和物品；离线时长有上限，具体能力还受活动条件影响。
  - 观察要点：系统参考图：钓鱼地点、技能与当前进度可见；这张图没有显示离线收益上限。
  - 来源：[Official-hosted community wiki](https://wiki.melvoridle.com/index.php?title=Beginners_Guide)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1267910/)（原图：`https://images.loopyhop.com/gameplayatlas/369e803b1134d55022a3c708.jpg`）
- **饼干点点乐**（Cookie Clicker）：PC版通过天堂升级获得并强化离线生产；升级影响离线产量比例与高效生产时长，不能把移动版规则直接套过来。
  - 观察要点：系统参考图：饼干和购买栏呈现基础增长界面；截图不能证明本条玩法随时间变化的完整过程。
  - 来源：[Community game wiki](https://cookieclicker.wiki.gg/wiki/Offline_Cookie_Production)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1454400/)（原图：`https://images.loopyhop.com/gameplayatlas/99c4a3931d85082aa20b115b.jpg`）

**对比**

梅尔沃保留正在执行的活动及其条件；饼干点点乐PC版把离线产量和持续时间本身做成可升级能力。

**组合建议**

组合提案：离线采集先写入有限格数的仓库，离开前可预留空格或选择已有堆叠的资源，回来解释哪种材料最先塞满。

**相关机制**：消耗道具，把未来收益提前结算（`incremental-spend-time-advance`，放置与增量）；把有限产能分给持续项目（`incremental-allocate-progress-capacity`，放置与增量）；同一种买得越多，下一份越贵（`incremental-escalating-copy-price`，放置与增量）；派出有限队伍，等待任务回报（`incremental-limited-team-dispatch`，放置与增量）

**上手演练**

- 情境：采矿每小时得10块矿，有效离线窗口是4小时；玩家准备离开6小时。
- 行动：先把离线窗口升级到6小时，再开始采矿。
- 结果：回来结算60块矿，并显示6小时都有效。
- 下一步：下次离开更久，要重新比较延长窗口和提高速度。

**小原型**

- 范围：small；交互：solo
- 第一步：保存退出时间与一种任务，返回时结算带上限的时间差，并展示计算明细。
- 常见坑：设备时间变化、重复结算和材料不足都要有确定规则。
- 可观察的试玩问题：玩家能否从结算报告解释为什么少赚了一部分？

---

## 把有限产能分给持续项目 · `incremental-allocate-progress-capacity`

> 投入不会立刻消失，但被一个项目占用，就不能同时加速另一个。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/incremental-allocate-progress-capacity/
- 标签：planning, optimization, time

**规则**

玩家把有限的可分配资源投入多个持续推进的项目。投入越多通常越快，但单项可能存在速度上限；资源可抽回再分配。玩家比较进度条和收益，决定集中冲完一项，还是让多项同时推进。

**核心循环**

1. 查看可分配总量
2. 分给几个持续项目
3. 观察速度和进度上限
4. 抽回多余投入重新分配

**设计取舍**

- 把所有资源投给短期急需的项目，还是让长期项目也不停工？
- 某项已经达到最快速度，继续留资源是省操作，还是浪费机会？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 投入与速度曲线 | 线性关系容易估计；有上限或递减收益会鼓励重新分配。 |
| 调配成本 | 自由调配支持随时优化；冷却或进度损失会让承诺更重要。 |

**代表案例**

- **NGU IDLE**（NGU IDLE）：Energy和Magic可分配到不同训练、增强和NGU等功能中，让相应进度推进；分配到一处的资源暂时不能用于别处。
  - 观察要点：系统参考图：冒险战斗与角色数值可见；这张图没有打开能量分配面板。
  - 来源：[Community game wiki](https://ngu-idle.fandom.com/wiki/Energy)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1147690/)（原图：`https://images.loopyhop.com/gameplayatlas/006f0d74ddc2b3d237f79fe9.jpg`）
- **放置成神**（Idling to Rule the Gods）：影分身可分派到身体训练与技能训练；每项训练有达到最快速度所需的分身数量，玩家可用Cap辅助分配。
  - 观察要点：系统参考图：战斗画面与角色数值可见；这张图没有展示容量重新分配。
  - 来源：[Official publisher guide](https://itrtg.r2games.com/content/interfaces_12522.html)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/466170/)（原图：`https://images.loopyhop.com/gameplayatlas/fa714dc893da85f3167b5a20.jpg`）

**对比**

NGU把可分配能力用于多种长期功能；放置成神把它表现成可派遣分身，并用训练速度上限提示多余投入。

**组合建议**

组合提案：允许设置“此项目完成后，把产能转到下一项”的条件，先让玩家手动理解分配，再解锁自动交接。

**相关机制**：同一种买得越多，下一份越贵（`incremental-escalating-copy-price`，放置与增量）；派出有限队伍，等待任务回报（`incremental-limited-team-dispatch`，放置与增量）；离开前安排收益，回来后结算（`incremental-offline-window`，放置与增量）；花掉资源，也会失去持有加成（`incremental-spend-held-bonus`，放置与增量）

**上手演练**

- 情境：有10点产能，项目A差20进度完成，项目B刚开始；每点产能每轮加1进度。
- 行动：先把10点都投给A。
- 结果：两轮后A完成，10点产能释放。
- 下一步：把产能转给B，或为新解锁的项目C留一部分。

**小原型**

- 范围：small；交互：solo
- 第一步：做两条进度条、一个总量固定的资源池和加减分配按钮。
- 常见坑：要清楚区分“消耗掉”和“暂时占用”，否则玩家不敢调整。
- 可观察的试玩问题：玩家是否会在项目接近上限或完成时主动回收多余产能？

---

## 花掉资源，也会失去持有加成 · `incremental-spend-held-bonus`

> 同一份资源既是购买力，也是当前收益的一部分。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/incremental-spend-held-bonus/
- 标签：economy, planning, optimization

**规则**

玩家持有某种资源时会得到持续加成，也能把它花掉换取特定升级。购买会减少余额，从而降低原有加成；新升级只有补回这部分损失才真正划算。玩家需要比较交易前后的总效果，而不是只看升级说明。

**核心循环**

1. 查看持有量带来的加成
2. 比较升级收益和失去的加成
3. 选择花多少或继续保留
4. 用总产出判断是否划算

**设计取舍**

- 一次强升级是否值得花掉大半积蓄，让原有加成明显下降？
- 分几次小额投入观察效果，还是攒到一次关键购买？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 持有加成曲线 | 余额越少损失越敏感，会鼓励保留底仓；平缓曲线更容易大胆花费。 |
| 购买前后预览 | 展示净变化能让取舍来自策略，而不是心算或误读。 |

**代表案例**

- **点击英雄**（Clicker Heroes）：未花掉的英雄之魂会提供伤害加成，也可以用于召唤或升级古代者；花费后要同时考虑余额减少与新能力收益。
  - 观察要点：系统参考图：英雄升级、金币和敌人展示推进背景；本条所述的奖励结算与长期变化需结合规则来源阅读。
  - 来源：[Community game wiki](https://clickerheroes.fandom.com/wiki/Currencies)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/363970/)（原图：`https://images.loopyhop.com/gameplayatlas/6254a39c4fea29f6a4bf06ca.jpg`）
- **冒险资本家**（AdVenture Capitalist）：天使投资者提供利润加成，也能被牺牲来购买天使升级；被花掉的天使不再贡献原来的利润加成。
  - 观察要点：系统参考图：官方商店宣传合成图中可见产业购买与收益界面；不是完整操作截图。
  - 来源：[Community game wiki](https://adventure-capitalist.fandom.com/wiki/Angel_Upgrades)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/346900/)（原图：`https://images.loopyhop.com/gameplayatlas/58a6cff5ba296cc36aad862d.jpg`）

**对比**

点击英雄用余额伤害和古代者能力进行比较；冒险资本家在通用利润加成与天使升级之间做类似净收益判断。

**组合建议**

组合提案：让未装备的能量碎片提供全局小加成，装进技能槽后转为局部强效果，玩家同时比较槽位和失去的持有收益。

**相关机制**：同一种买得越多，下一份越贵（`incremental-escalating-copy-price`，放置与增量）；把有限产能分给持续项目（`incremental-allocate-progress-capacity`，放置与增量）；离开前安排收益，回来后结算（`incremental-offline-window`，放置与增量）；让短时加成在同一窗口重叠（`incremental-overlap-income-bursts`，放置与增量）

**上手演练**

- 情境：持有10颗宝石时产出为每轮20；花4颗买升级后，余额加成使基础产出降到16，升级再乘1.5。
- 行动：玩家查看净产出预览后购买。
- 结果：最终每轮产24，比原来多4。
- 下一步：下一项更贵，不能照搬这次购买的判断。

**小原型**

- 范围：small；交互：solo
- 第一步：只做一种既可持有加成又可消费的货币和两种升级，提供购买前后预览。
- 常见坑：不能只显示升级百分比而隐藏被扣掉的原有加成。
- 可观察的试玩问题：玩家能否解释为什么有的升级现在买反而变弱？

---

## 凑到数量门槛，产出突然跃升 · `incremental-quantity-milestones`

> 临近门槛的最后几次投入，可能比平时更有价值。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/incremental-quantity-milestones/
- 标签：progression, economy, planning

**规则**

购买或升级会增加数量，达到公开门槛时额外解锁速度或产量奖励。门槛之间的增幅较平缓，跨过门槛会出现一次跃升。玩家因此会比较离门槛的距离，而不只是比较当前单次购买回报。

**核心循环**

1. 查看每项距离下一门槛多远
2. 计算凑齐还需投入多少
3. 集中补齐或分散投资
4. 获得跃升后重排优先级

**设计取舍**

- 把钱投给当前效率最高的一项，还是补齐差一点就翻倍的另一项？
- 为了全体达标奖励，是否值得补齐最弱的一项？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 门槛间距 | 间隔短形成频繁小目标；间隔长需要更明显的进度和下一次收益预告。 |
| 局部与全局奖励 | 只奖励该项鼓励集中；全体达标奖励会拉动落后的项目。 |

**代表案例**

- **点击英雄**（Clicker Heroes）：许多英雄达到特定等级后获得额外伤害倍率，因此接近倍率节点时，继续升级该英雄的价值会改变。不同英雄和后期区间存在例外。
  - 观察要点：系统参考图：英雄升级、金币和敌人展示推进背景；本条所述的奖励结算与长期变化需结合规则来源阅读。
  - 来源：[Community game wiki](https://clickerheroes.fandom.com/wiki/Heroes)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/363970/)（原图：`https://images.loopyhop.com/gameplayatlas/6254a39c4fea29f6a4bf06ca.jpg`）
- **冒险资本家**（AdVenture Capitalist）：企业数量达到解锁节点会获得速度或利润奖励，也有要求多个企业共同达标的奖励，推动玩家调整购买顺序。
  - 观察要点：系统参考图：官方商店宣传合成图中可见产业购买与收益界面；不是完整操作截图。
  - 来源：[Community game wiki](https://adventure-capitalist.fandom.com/wiki/Businesses)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/346900/)（原图：`https://images.loopyhop.com/gameplayatlas/58a6cff5ba296cc36aad862d.jpg`）

**对比**

点击英雄的节点主要改变特定英雄的伤害；冒险资本家的数量节点还能跨企业形成共同目标。

**组合建议**

组合提案：三条产线都达到每轮5件时解锁整体速度奖励，玩家需要把原料从强线分给落后线。

**相关机制**：同一种买得越多，下一份越贵（`incremental-escalating-copy-price`，放置与增量）；稳定刷取，还是继续推进（`incremental-farm-or-push`，放置与增量）；先亲手赚，再买自动收益（`incremental-manual-to-passive`，放置与增量）；离开前安排收益，回来后结算（`incremental-offline-window`，放置与增量）

**上手演练**

- 情境：A生产器已有9台，凑10台会翻倍；B目前每台回报略高。
- 行动：玩家先买第10台A。
- 结果：A整组产出翻倍，超过刚才购买B的短期收益。
- 下一步：A的下一门槛较远，重新比较是否改买B。

**小原型**

- 范围：small；交互：solo
- 第一步：做两类生产器，每类一个数量门槛，购买按钮显示距奖励还差几次。
- 常见坑：阈值奖励不能藏在长列表里，否则只剩盲目点购买。
- 可观察的试玩问题：接近不同门槛时，玩家是否改变购买对象？

---

## 同一种买得越多，下一份越贵 · `incremental-escalating-copy-price`

> 旧选择的价格会改变，逼着玩家反复比较下一笔投资。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/incremental-escalating-copy-price/
- 标签：economy, optimization, planning

**规则**

同一种产出单位每买一份，下一份价格就提高，而单份基础收益可以保持不变。玩家比较“增加多少收益、要等多久回本”，在多种单位间切换。这里的取舍来自连续涨价，不依赖跨门槛奖励。

**核心循环**

1. 查看下一份的实际价格
2. 比较新增收益与回本时间
3. 购买或攒钱换一种
4. 价格上涨后重新比较

**设计取舍**

- 继续买熟悉的低价单位，还是等到能买更贵但回报更高的新单位？
- 一次买很多是否省事，但也错过了中途应该换投资对象的时点？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 每次涨价幅度 | 涨价快会更早推动换线；涨价慢让同一选择维持更久。 |
| 收益展示方式 | 同时显示新增产量和下一份价格，比只显示总产量更能支持比较。 |

**代表案例**

- **饼干点点乐**（Cookie Clicker）：同类建筑的下一份基础价格随拥有数量递增，玩家需要持续比较不同建筑与升级的新增产量。
  - 观察要点：系统参考图：饼干和购买栏呈现基础增长界面；截图不能证明本条玩法随时间变化的完整过程。
  - 来源：[Community game wiki](https://cookieclicker.wiki.gg/wiki/Buildings)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1454400/)（原图：`https://images.loopyhop.com/gameplayatlas/99c4a3931d85082aa20b115b.jpg`）
- **冒险资本家**（AdVenture Capitalist）：企业每增加一份投资，后续购买成本按该企业的增长系数提高；不同企业系数不同，原本便宜的选项未必一直划算。
  - 观察要点：系统参考图：官方商店宣传合成图中可见产业购买与收益界面；不是完整操作截图。
  - 来源：[Community game wiki](https://adventure-capitalist.fandom.com/wiki/Businesses)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/346900/)（原图：`https://images.loopyhop.com/gameplayatlas/58a6cff5ba296cc36aad862d.jpg`）

**对比**

饼干点点乐的同类建筑基础涨价规律较统一；冒险资本家让不同企业采用不同成本增长速度。

**组合建议**

组合提案：订单截止前可以持续加购工人，但下一名更贵；玩家只买足以赶上交付的数量，避免订单结束后回不了本。

**相关机制**：花掉资源，也会失去持有加成（`incremental-spend-held-bonus`，放置与增量）；自动贸易路线（`commerce-trade-route-programming`，商业与贸易）；把有限产能分给持续项目（`incremental-allocate-progress-capacity`，放置与增量）；离开前安排收益，回来后结算（`incremental-offline-window`，放置与增量）

**上手演练**

- 情境：A每台加1产量，下台要10币，再下台要15币；B加2产量需要24币。
- 行动：玩家先买10币的A。
- 结果：下一台A涨到15币，此时两台A的连续采购不再像刚才便宜。
- 下一步：玩家重新比较B，而非一直点击同一按钮。

**小原型**

- 范围：small；交互：solo
- 第一步：用两种单位、一种货币和可见的递增价格，展示下一份而非历史均价。
- 常见坑：避免大数直接溢出或四舍五入后显示相同价格，令决策失真。
- 可观察的试玩问题：玩家能否发现最优的下一笔购买会随已有数量改变？

---

## 让短时加成在同一窗口重叠 · `incremental-overlap-income-bursts`

> 两个加成一起生效的短时间，可能比各自开满更值钱。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/incremental-overlap-income-bursts/
- 标签：timing, economy, planning

**规则**

玩家拥有持续时间有限的增产效果，有些可主动触发，有些来自随机机会。不同加成同时存在时，收益规则可能相乘或放大特定动作。玩家在等待重叠与立刻兑现之间取舍，并在窗口结束后重新积累触发条件。

**核心循环**

1. 观察已有加成与剩余时间
2. 准备另一种可兼容加成
3. 在重叠窗口集中操作
4. 结算后准备下一次窗口

**设计取舍**

- 现在使用技能拿确定收益，还是等一个可能错过的搭配机会？
- 窗口很短时，是继续配置，还是立即执行能吃到倍率的动作？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 加成叠加规则 | 相乘会放大时机价值；相加更平缓；互斥关系要明确提示。 |
| 重叠窗口长度 | 窗口短强调准备和执行，窗口长更侧重资源配置。 |

**代表案例**

- **饼干点点乐**（Cookie Clicker）：黄金饼干的Frenzy与Click Frenzy等可兼容效果能形成重叠收益窗口，但并非所有效果都可任意叠加。
  - 观察要点：系统参考图：饼干和购买栏呈现基础增长界面；截图不能证明本条玩法随时间变化的完整过程。
  - 来源：[Community game wiki](https://cookieclicker.wiki.gg/wiki/Frenzy)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1454400/)（原图：`https://images.loopyhop.com/gameplayatlas/99c4a3931d85082aa20b115b.jpg`）
- **王国放置**（Realm Grinder）：增产法术有持续时间，Tax Collection则按产出即时给钱；玩家可以在增产法术生效时使用即时收益法术。
  - 观察要点：系统参考图：产业、收益倍率、法术和法力同屏显示。
  - 来源：[Community game wiki](https://realm-grinder.fandom.com/wiki/Spells)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/610080/)（原图：`https://images.loopyhop.com/gameplayatlas/5285e4f26218e14f8aed6184.jpg`）

**对比**

饼干点点乐常围绕随机出现的黄金饼干机会安排点击；王国放置更多围绕法力储备和可主动施放的法术顺序。

**组合建议**

组合提案：厨房的“所有订单双倍收益”与“某台炉子加速”可重叠，玩家提前备料并优先完成最匹配的订单。

**相关机制**：同一种买得越多，下一份越贵（`incremental-escalating-copy-price`，放置与增量）；离开前安排收益，回来后结算（`incremental-offline-window`，放置与增量）；凑到数量门槛，产出突然跃升（`incremental-quantity-milestones`，放置与增量）；花掉资源，也会失去持有加成（`incremental-spend-held-bonus`，放置与增量）

**上手演练**

- 情境：一个加成持续3轮，使产量翻倍；另一个从下一轮起可以使用，只在启用的那一轮使产量变为3倍。
- 行动：玩家现在开启长加成，下一轮开启短加成。
- 结果：若规则相乘，重叠的那轮得到6倍产量。
- 下一步：加成结束后，要再攒触发资源而不能无限连开。

**小原型**

- 范围：small；交互：solo
- 第一步：做两个定时加成和一个产出按钮，把同时生效的计算过程显示出来。
- 常见坑：别让玩家必须靠外部计算器才知道哪些效果互斥。
- 可观察的试玩问题：玩家是否会主动等待一个可解释的重叠机会，而不是看到亮起就按？

---

## 消耗道具，把未来收益提前结算 · `incremental-spend-time-advance`

> 同一张时间券，配置更好时使用会得到不同结果。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/incremental-spend-time-advance/
- 标签：time, economy, planning

**规则**

玩家拥有数量有限的时间推进道具，使用后按当前可生效的产出或进度规则立即结算一段时间。先升级再使用通常会改变收益，而等待升级也有机会成本。应明确它推进哪些系统，以及临时效果是否被计入。

**核心循环**

1. 查看道具的预计结算
2. 判断是否先调整产出
3. 使用道具推进允许的进度
4. 用收益投入下一轮

**设计取舍**

- 现在用道具跨过卡点，还是再等一个产量升级让它更值钱？
- 一次用完多个，还是每次结算后重新投资再用下一张？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 结算依据 | 按当前速率结算易于预测；模拟过程则要解释中途停工与解锁。 |
| 作用范围 | 只影响一个产线或地区会增加选择；全局推进则需要统一边界提示。 |

**代表案例**

- **冒险资本家**（AdVenture Capitalist）：Time Warp直接提供一段时间的利润，界面会预览收益；官方帮助说明它作用于购买时所在星球。
  - 观察要点：系统参考图：官方商店宣传合成图中可见产业购买与收益界面；不是完整操作截图。
  - 来源：[Official support documentation](https://screenzilla.helpshift.com/hc/en/5-adventure-capitalist/faq/34-what-s-the-deal-with-all-these-time-warps/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/346900/)（原图：`https://images.loopyhop.com/gameplayatlas/58a6cff5ba296cc36aad862d.jpg`）
- **点击英雄**（Clicker Heroes）：Timelapse以红宝石换取时间推进和相应金币收益；它的结算有自身规则，不能假定所有手动点击收益都会被模拟。
  - 观察要点：系统参考图：英雄升级、金币和敌人展示推进背景；本条所述的奖励结算与长期变化需结合规则来源阅读。
  - 来源：[Community game wiki](https://clickerheroes.fandom.com/wiki/Currencies)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/363970/)（原图：`https://images.loopyhop.com/gameplayatlas/6254a39c4fea29f6a4bf06ca.jpg`）

**对比**

冒险资本家突出某个星球的即时利润预览；点击英雄还把时间推进放进英雄、技能和任务等进度语境。

**组合建议**

组合提案：用限量时间券提前结算工坊产出，但本轮到期的债务也随之结算，玩家必须先确认净收入。

**相关机制**：离开前安排收益，回来后结算（`incremental-offline-window`，放置与增量）；限时委托交付（`commerce-timed-contracts`，商业与贸易）；把有限产能分给持续项目（`incremental-allocate-progress-capacity`，放置与增量）；同一种买得越多，下一份越贵（`incremental-escalating-copy-price`，放置与增量）

**上手演练**

- 情境：每轮产5币，有一张推进10轮的券；花20币升级后每轮产8币。
- 行动：玩家先升级，再使用券。
- 结果：券结算80币而非50币，但升级已经花掉20币。
- 下一步：拿到钱后重新比较下一张券的使用时机。

**小原型**

- 范围：small；交互：solo
- 第一步：只推进一种资源，使用前明确显示时间长度、预计收入和排除项。
- 常见坑：不要把本机制的原型验证绑定真实付费；先用关卡奖励发券。
- 可观察的试玩问题：玩家是否会先检查当前产出，再决定用券或保留？

---

## 派出有限队伍，等待任务回报 · `incremental-limited-team-dispatch`

> 长任务占住名额，更高奖励要和错过其他任务一起计算。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/incremental-limited-team-dispatch/
- 标签：planning, time, risk

**规则**

玩家把有限的队伍或角色派到有时长与回报的任务中。被派出的单位暂时不可参加其他任务，能力匹配和风险影响结果；任务完成后再回收队伍与奖励。关键是名额被占用的时间，不是玩家亲自完成订单。

**核心循环**

1. 查看队伍与可选任务
2. 按能力与时长分配
3. 等待并承担期间机会成本
4. 回收队伍后重新派遣

**设计取舍**

- 把最强队伍锁进高回报长任务，还是留着应对可能出现的新机会？
- 用不完全匹配的队伍冒险，还是让一个名额暂时空着？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 并行任务名额 | 名额少会突出优先级；名额太多容易只剩全派出去。 |
| 时长与风险的关系 | 长任务不应只按比例放大奖励，还可改变风险、稀缺产物或准备需求。 |

**代表案例**

- **点击英雄**（Clicker Heroes）：佣兵可被派去不同奖励类型和时长的任务，任务会占用该佣兵；还存在任务中的死亡与复活取舍。
  - 观察要点：系统参考图：英雄升级、金币和敌人展示推进背景；本条所述的奖励结算与长期变化需结合规则来源阅读。
  - 来源：[Community game wiki](https://clickerheroes.fandom.com/wiki/Mercenaries)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/363970/)（原图：`https://images.loopyhop.com/gameplayatlas/6254a39c4fea29f6a4bf06ca.jpg`）
- **无人深空**（No Man's Sky）：玩家组织护卫舰远征，按任务需要组合舰队并等待回报；航程中还可能收到需要回应的事件。
  - 观察要点：系统参考图：太空中可见货船舰队；派遣排期面板没有打开。
  - 来源：[Official developer update](https://www.nomanssky.com/orbital-update/)
  - 图片出处：[游戏商店/官方页面](https://www.nomanssky.com/orbital-update/)（原图：`https://images.loopyhop.com/gameplayatlas/c1ce29fae4cd5bd116c916bc.jpg`）

**对比**

点击英雄主要围绕单个佣兵的时长与奖励类型；无人深空加入舰队组成、能力匹配和航程中的事件选择。

**组合建议**

组合提案：出发前给队伍配一份饭，耐力餐缩短任务时间，防护餐降低损伤风险，同一份食材只能用在一队。

**相关机制**：限时订单排序（`cooking-order-triage`，烹饪）；把有限产能分给持续项目（`incremental-allocate-progress-capacity`，放置与增量）；离开前安排收益，回来后结算（`incremental-offline-window`，放置与增量）；消耗道具，把未来收益提前结算（`incremental-spend-time-advance`，放置与增量）

**上手演练**

- 情境：只有两支队伍，面前有一个3轮任务和两个1轮任务。
- 行动：派强队去长任务，另一队先做一个短任务。
- 结果：一轮后只有短任务队伍空闲，长任务仍占用强队。
- 下一步：玩家决定继续短任务，还是为新出现的任务保留名额。

**小原型**

- 范围：small；交互：solo
- 第一步：做两个队伍槽、三个定时任务和一次完成结算，不需要真实多人或后台服务器。
- 常见坑：任务完成、领取奖励和释放队伍必须是清楚且不会重复领取的状态。
- 可观察的试玩问题：玩家是否会为预计出现的任务保留队伍，而不总是立刻全派出去？

---

## 稳定刷取，还是继续推进 · `incremental-farm-or-push`

> 下一关更诱人，但当前目标可能更适合积累下一次突破的资源。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/incremental-farm-or-push/
- 标签：economy, risk, progression

**规则**

玩家可以重复处理已经能稳定完成的目标来积累资源，也可以尝试更高门槛的新目标。推进可能解锁更好收益，但耗时、失败或补给消耗会拖慢积累。玩家根据实际表现退回刷取、升级，再次尝试突破。

**核心循环**

1. 估计新目标的门槛
2. 选择刷取或挑战
3. 观察单位时间收益与损耗
4. 升级后重新判断能否推进

**设计取舍**

- 能勉强打赢的新敌人，收益是否真的高过快速重复旧敌人？
- 为了新掉落接受低效率，还是先积累稳定提升再来？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 失败成本 | 只损失时间便于试探；再损失补给或装备会让准备更重要。 |
| 收益可读性 | 同时显示完成时间、掉落和消耗，帮助玩家理解“更难”不一定“更划算”。 |

**代表案例**

- **点击英雄**（Clicker Heroes）：玩家可在Farm Mode停留于当前区域重复赚金币，也可开启Progression Mode自动推进，直到遇到无法及时击败的首领。
  - 观察要点：系统参考图：英雄升级、金币和敌人展示推进背景；本条所述的奖励结算与长期变化需结合规则来源阅读。
  - 来源：[Community game wiki](https://clickerheroes.fandom.com/wiki/Hotkeys)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/363970/)（原图：`https://images.loopyhop.com/gameplayatlas/6254a39c4fea29f6a4bf06ca.jpg`）
- **梅尔沃放置**（Melvor Idle）：玩家选择怪物区域或地下城持续作战，既可重复熟悉敌人取得材料，也可挑战更难的目标；生存能力和补给会影响能否持续。
  - 观察要点：系统参考图：战斗、装备、任务与掉落信息同屏显示。
  - 来源：[Official-hosted community wiki](https://wiki.melvoridle.com/index.php?title=Beginners_Guide)
  - 图片出处：[游戏商店/官方页面](https://www.instant-gaming.com/en/13978-buy-melvor-idle-throne-of-the-herald-pc-mac-game-steam/)（原图：`https://images.loopyhop.com/gameplayatlas/2f42c3c88fd45092eb64cebb.jpg`）

**对比**

点击英雄把刷取与推进直接做成模式切换；梅尔沃通过玩家选择目标区域、装备和补给形成类似循环。

**组合建议**

组合提案：高难目标会更快磨损工具，界面同时显示净收入与维修成本，让返回低难区刷资源成为合理选择。

**相关机制**：留住资金换下一轮利息（`allocation-savings-interest`，放置与增量）；先亲手赚，再买自动收益（`incremental-manual-to-passive`，放置与增量）；凑到数量门槛，产出突然跃升（`incremental-quantity-milestones`，放置与增量）；同一种买得越多，下一份越贵（`incremental-escalating-copy-price`，放置与增量）

**上手演练**

- 情境：旧目标每轮掉4币，新目标要3轮才能打倒、掉10币。
- 行动：玩家先刷旧目标3轮，再花积蓄提升攻击。
- 结果：升级后新目标只需2轮，其每轮平均收益反而更高。
- 下一步：现在转去新目标，下一次卡点再比较。

**小原型**

- 范围：small；交互：solo
- 第一步：做两个目标、一个自动处理计时器和一项影响速度的升级。
- 常见坑：不要只显示敌人等级；让玩家看到用时与净收益，避免无法判断为什么停滞。
- 可观察的试玩问题：玩家失败后是否知道该回哪里积累什么，再回来验证？

---
