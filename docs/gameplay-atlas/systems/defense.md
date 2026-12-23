# 防守（defense）

> 塔防、波次、克制与资源分配。

共 9 条机制。数据来自 [Gameplay Atlas](https://gameplayatlas.loopyhop.com/)，中文内容取自原站 `catalog.json`。

---

## 造迷宫延长敌人路线 · `defense-maze-routing`

> 花有限的建筑资源，让敌人多走几步、多挨几轮攻击。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/defense-maze-routing/
- 标签：spatial, planning, optimization

**规则**

玩家在允许建造的地面放置障碍或防御塔，改变地面敌人前往目标的路线。既要留下可通行的道路，又要让敌人尽量多次经过火力覆盖区；路径预览和实际行军轨迹告诉玩家布局是否有效。

**核心循环**

1. 查看入口与出口
2. 放障碍拉长路线
3. 让敌人经过火力区
4. 根据漏怪位置改布局

**设计取舍**

- 用钱增加路程，还是直接买火力？路再长，伤害不足也守不住。
- 把所有敌人汇到一个窄口很省塔，但也更依赖这一个位置。

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 障碍成本 | 成本低时鼓励反复改路；成本高时每个拐弯都要证明价值。 |
| 允许的通路宽度 | 宽通路减少极端绕路，更强调火力覆盖；窄通路更强调迷宫布局。 |

**代表案例**

- **防御阵型：觉醒**（Defense Grid: The Awakening）：在可建造区域放塔能改变地面敌人路线，玩家利用弯路增加塔的射击时间；不能把可行通路完全封死。
  - 观察要点：系统参考图：防御塔沿通道排列并向敌人开火。
  - 来源：[Official store / developer documentation](https://store.steampowered.com/app/18500/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/18500/)（原图：`https://images.loopyhop.com/gameplayatlas/ee19193de49dc9ec93ea37f4.jpg`）
- **幽闭圣地2**（Sanctum 2）：先摆放塔基组织迷宫，再在部分塔基上建塔；战斗时玩家还会亲自射击，因此路线也影响自己的站位。
  - 观察要点：系统参考图：俯视画面展示围墙、炮塔与弯曲的通路。
  - 来源：[Official store / developer documentation](https://store.steampowered.com/app/210770/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/210770/)（原图：`https://images.loopyhop.com/gameplayatlas/eb21c7908bc94f50c219a781.jpg`）

**对比**

前者主要通过塔阵延长敌人的受击时间；后者还要留出玩家移动和射击的位置。

**组合建议**

组合提案：把迷宫墙接入模块拼装，同一堵墙可以旋转成两种走向，让玩家用少量部件修补漏洞。

**相关机制**：道路与入口连通（`building-access-network`，建造）；设施覆盖选址（`building-service-coverage`，建造）；给炮塔持续送弹药（`defense-ammunition-supply`，防守）；设置自动攻击优先级（`defense-target-priority`，防守）

**上手演练**

- 情境：一个入口和出口之间只有直路，敌人很快跑出去。
- 行动：用三块墙围出一个U形弯，在弯心放一座箭塔。
- 结果：同一批敌人在射程内停留更久，但三块墙花掉了买第二座塔的钱。
- 下一步：观察是路程不够还是伤害不够，再决定下一笔钱投哪里。

**小原型**

- 范围：medium；交互：solo
- 第一步：用二维方格、一个入口、一个出口、两种建筑做出可预览的寻路。
- 常见坑：先不做多层地图和飞行敌人；必须先处理彻底堵路时的反馈。
- 可观察的试玩问题：测试者能否说清一块墙为何值得放在这里，并根据漏怪主动改路？

---

## 设置自动攻击优先级 · `defense-target-priority`

> 塔会自己开火，玩家决定它先解决哪一种威胁。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/defense-target-priority/
- 标签：information, planning, optimization

**规则**

玩家为防御单位选择目标规则，例如优先打最前面的敌人或最强的敌人。规则持续生效，直到玩家更改；射线、目标标记和漏怪结果帮助判断分工。目标选择仍受射程、攻击类型和是否能发现目标限制。

**核心循环**

1. 观察队列里的不同威胁
2. 给塔设置目标规则
3. 查看火力实际分配
4. 按漏怪情况调整分工

**设计取舍**

- 先清掉出口前的小怪，还是让重火力持续打高血量敌人？
- 所有塔打同一个强敌可能浪费伤害，分工又可能让强敌活着走出射程。

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 切换成本 | 免费切换鼓励临场指挥；有冷却时更重视波次前的判断。 |
| 优先级种类 | 先给少量能看出差异的规则，过多细分会增加理解和操作负担。 |

**代表案例**

- **气球塔防6**（Bloons TD 6）：许多猴塔可在 First、Last、Close、Strong 等目标模式间切换，用同一套攻击能力改变优先攻击的气球。
  - 观察要点：系统参考图：塔防战场和升级信息可见，但没有显示完整的目标选择过程。
  - 来源：[Community wiki — Bloons Wiki](https://bloons.fandom.com/wiki/Targeting_Priority)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/960090/)（原图：`https://images.loopyhop.com/gameplayatlas/87f0a25aca9e438495d20ade.jpg`）
- **宝石争霸：追逐暗影**（GemCraft - Chasing Shadows）：塔中的宝石可以调整目标优先级；宝石的不同效果让“先打谁”与“用什么效果打”一起决定防线表现。
  - 观察要点：系统参考图：宝石塔、敌人路线、波次栏和资源栏同屏显示。
  - 来源：[Developer instructions — Game in a Bottle on Kongregate](https://www.kongregate.com/en/games/gameinabottle/gemcraft-chasing-shadows)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/296490/)（原图：`https://images.loopyhop.com/gameplayatlas/04f15bd8959e787bca3f6e94.jpg`）

**对比**

气球塔防把优先级叠在猴塔的既有升级上；宝石争霸还把它与宝石效果搭配，使控制效果的投放对象也很重要。

**组合建议**

组合提案：让库存传感器控制塔的策略，弹药少时优先拦截出口附近的敌人，库存恢复后再处理重甲目标。

**相关机制**：按物料筛选运输（`automation-item-filtering`，自动化）；给炮塔持续送弹药（`defense-ammunition-supply`，防守）；造迷宫延长敌人路线（`defense-maze-routing`，防守）；为不同敌人准备克制手段（`defense-resistance-counters`，防守）

**上手演练**

- 情境：一只慢速大怪在后面，三只小怪快到出口。
- 行动：让速射塔打最前面的敌人，让重炮继续打大怪。
- 结果：小怪被及时清理，重炮没有浪费大伤害去补最后一点血。
- 下一步：下一波换成成群小怪，再检查这套分工是否还合适。

**小原型**

- 范围：small；交互：solo
- 第一步：先做一条路、两座塔和“最前/最高血量”两个规则。
- 常见坑：目标标记和射程必须清楚，否则玩家会以为塔没有听指令。
- 可观察的试玩问题：同一布局只换优先级，玩家能否预测哪类敌人更容易漏掉？

---

## 提前叫下一波 · `defense-early-wave-call`

> 主动缩短休息时间，用更危险的重叠进攻换取奖励。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/defense-early-wave-call/
- 标签：risk, timing, economy

**规则**

当前波尚未完全结束时，玩家可以提前启动下一波。提前行动带来奖励或节奏收益，但旧敌人、技能冷却和未完成的建设仍然存在；剩余时间与敌人数量让风险可以估计。

**核心循环**

1. 判断当前防线余量
2. 查看下一波与剩余时间
3. 提前开波或继续等待
4. 处理重叠敌人并结算收益

**设计取舍**

- 只剩一个慢怪时提前开波很划算，但它也可能正在占住关键火力。
- 提前得到的钱能否立刻买到一项补强，抵消多出来的压力？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 奖励随时间变化 | 越早奖励越高，会不断追问玩家“还能不能再快一点”；固定奖励更易理解。 |
| 波次重叠上限 | 允许连续召唤会放大高手表达空间，也更需要清楚提示总威胁。 |

**代表案例**

- **王国保卫战**（Kingdom Rush）：提前点击下一波提示可以获得额外金币；玩家需要在收益、残余敌人和防御技能准备情况之间取舍。
  - 观察要点：系统参考图：道路、防御塔、敌人和波次计数同屏显示。
  - 来源：[Community wiki — transcription of in-game tips](https://kingdomrushtd.fandom.com/wiki/Encyclopedia)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/246420/)（原图：`https://images.loopyhop.com/gameplayatlas/c80dc938665d6155184df467.jpg`）
- **宝石争霸：追逐暗影**（GemCraft - Chasing Shadows）：玩家通过波次石提前召唤敌人，以更紧凑的战斗节奏争取奖励；召唤前需要看清当前宝石塔是否还有余力。
  - 观察要点：系统参考图：宝石塔、敌人路线、波次栏和资源栏同屏显示。
  - 来源：[Community wiki — GemCraft Chasing Shadows talisman properties](https://gemcraft.fandom.com/wiki/Talisman_%28GC2%29)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/296490/)（原图：`https://images.loopyhop.com/gameplayatlas/04f15bd8959e787bca3f6e94.jpg`）

**对比**

王国保卫战的额外金币可直接补塔；宝石争霸把波次操作放进更密集的宝石升级与挑战节奏中。

**组合建议**

组合提案：提前开波给一笔短期贷款，玩家必须用这一波的收入还清，形成主动选择的偿债压力。

**相关机制**：讨价还价（`commerce-haggling`，商业与贸易）；白天投资，夜晚验收（`defense-day-night-investment`，防守）；竞拍与止损报价（`commerce-auction-bidding`，商业与贸易）；债务与现金流压力（`commerce-debt-pressure`，商业与贸易）

**上手演练**

- 情境：下一波还有20秒，场上只剩两只慢怪。
- 行动：提前开波拿到奖金，立刻补一座便宜塔。
- 结果：新旧敌人叠在一起；补塔成功就赚到时间，失败则可能漏怪。
- 下一步：下次根据实际余量选择更早或更晚召唤。

**小原型**

- 范围：small；交互：solo
- 第一步：实现两波敌人、一个倒计时和一次性提前奖励；先固定来敌组合。
- 常见坑：不要把奖励做成永远值得点的按钮；重叠压力必须真实存在。
- 可观察的试玩问题：测试者是否有时提前、有时等待，并能解释原因？

---

## 白天投资，夜晚验收 · `defense-day-night-investment`

> 每次安全期都在决定：今天多赚钱，还是今晚更安全。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/defense-day-night-investment/
- 标签：economy, planning, risk

**规则**

玩法把建设与防守分成可辨认的阶段。玩家在安全时段花钱扩张收入或增强防线，危险时段则承受此前投资的结果；存活的经济设施带来下一轮资金，损失会压缩之后的选择。

**核心循环**

1. 结算上轮收入与损失
2. 分配经济与防御投入
3. 抵御夜间进攻
4. 用结果安排下一天

**设计取舍**

- 今晚已经能勉强守住，要不要冒险把钱留给明天的收入？
- 扩张后防线变长，新收入是否足够支付新增的守卫？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 经济回本轮数 | 回本越慢，提前投资越需要信心；回本很快则容易形成滚雪球。 |
| 进攻信息透明度 | 提前知道敌人方向与类型有利于规划；信息少会鼓励保守留钱。 |

**代表案例**

- **王权陨落**（Thronefall）：白天建设，夜晚亲自与军队防守；房屋、矿场等经济建筑只有存活到早晨，才会继续带来金币。
  - 观察要点：系统参考图：夜间战场可见城墙、阶梯、部队与玩家位置。
  - 来源：[Official store / developer documentation](https://store.steampowered.com/app/2239150/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/2239150/)（原图：`https://images.loopyhop.com/gameplayatlas/4442e8714fca13972304f642.jpg`）
- **王国：两位君主**（Kingdom Two Crowns）：君主花金币招募居民、购买工具和建设城墙；夜间的贪婪生物进攻让白天的扩张与招募承担生存后果。
  - 观察要点：系统参考图：分屏展示横向王国场景中的角色与防御设施。
  - 来源：[Official store / developer documentation](https://store.steampowered.com/app/701160/)
  - 图片出处：[游戏商店/官方页面](https://kingdomthegame.com/kingdom-two-crowns/)（原图：`https://images.loopyhop.com/gameplayatlas/6968ccfc6cb54ceffbc67b1c.webp`）

**对比**

王权陨落把每一夜变成较集中的战斗考验；王国还要求君主在横向地图上奔走，把招募和扩张路程纳入白天安排。

**组合建议**

组合提案：农作物在白天收入结算时成熟，但收割需要工人；玩家要决定让工人抢收还是提前修墙。

**相关机制**：给炮塔持续送弹药（`defense-ammunition-supply`，防守）；提前叫下一波（`defense-early-wave-call`，防守）；亲自赶到缺口补防（`defense-mobile-defender`，防守）；为不同敌人准备克制手段（`defense-resistance-counters`，防守）

**上手演练**

- 情境：手里有8枚金币：修墙要4枚，新农田要6枚。
- 行动：判断今晚敌人不多，先买农田，只修最危险的一段。
- 结果：农田若保住，明天收入增加；墙若被攻破，经济投入也可能一起损失。
- 下一步：根据夜战损伤重新分配下一天的钱。

**小原型**

- 范围：small；交互：solo
- 第一步：用一张固定地图、一个产钱建筑、一段城墙和三次夜袭验证投资取舍。
- 常见坑：先不做大地图扩张；必须让玩家看懂每笔收入来自哪座存活建筑。
- 可观察的试玩问题：玩家是否会因下一夜的威胁改变经济投入，而非每轮照同一个顺序买？

---

## 亲自赶到缺口补防 · `defense-mobile-defender`

> 固定防线顾不过来时，玩家本人就是可以移动的最后一道补丁。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/defense-mobile-defender/
- 标签：dexterity, planning, risk

**规则**

自动防御持续工作，玩家同时控制一个能移动、攻击或拦截的角色。不同入口出现危险时，玩家要决定赶往哪边，承担移动时间与离开另一条线的代价；敌人突破、设施受损和角色状态给出反馈。

**核心循环**

1. 观察哪条线先失守
2. 赶往缺口并介入
3. 暂时稳住局面
4. 转移或退回安全位置

**设计取舍**

- 救一座快倒的塔，还是拦住已经越过塔的敌人？
- 亲自补防节省建设费用，却把安全建立在持续操作上。

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 移动速度 | 速度越慢，换线越像承诺；速度快则更强调连续救火。 |
| 角色与塔的伤害占比 | 角色太强会削弱布局意义；太弱则补防缺乏可感知的作用。 |

**代表案例**

- **王权陨落**（Thronefall）：玩家作为国王在夜战中亲自攻击并指挥部队，能在固定塔和城墙之外补充机动防御。
  - 观察要点：系统参考图：夜间战场可见城墙、阶梯、部队与玩家位置。
  - 来源：[Official store / developer documentation](https://store.steampowered.com/app/2239150/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/2239150/)（原图：`https://images.loopyhop.com/gameplayatlas/4442e8714fca13972304f642.jpg`）
- **幽闭圣地2**（Sanctum 2）：防御塔自动攻击时，玩家以第一人称使用武器作战；塔阵的弱处可以由玩家枪火临时补足。
  - 观察要点：系统参考图：俯视画面展示围墙、炮塔与弯曲的通路。
  - 来源：[Official store / developer documentation](https://store.steampowered.com/app/210770/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/210770/)（原图：`https://images.loopyhop.com/gameplayatlas/eb21c7908bc94f50c219a781.jpg`）

**对比**

王权陨落更接近俯视角的换线与近身补位；幽闭圣地2还需要瞄准与射击，个人操作的内容更重。

**组合建议**

组合提案：补防角色使用攻防共用耐力，冲刺赶路会削减到达后能挡下的攻击，让路线选择更有代价。

**相关机制**：白天投资，夜晚验收（`defense-day-night-investment`，防守）；为不同敌人准备克制手段（`defense-resistance-counters`，防守）；掩体与侧翼包抄（`combat-cover-flanking`，战斗）；炸开掩体重画战场（`combat-destructible-cover`，战斗）

**上手演练**

- 情境：左右两条路都有敌人，右边只剩一座残血塔。
- 行动：从左边撤出，冲到右边拦住最前面的敌人。
- 结果：右边暂时稳住，但左边的推进速度开始增加。
- 下一步：先补左边的建筑，还是继续靠自己来回跑？

**小原型**

- 范围：medium；交互：solo
- 第一步：做两条短路线、自动箭塔和一个可移动攻击的圆形角色。
- 常见坑：先不加入复杂技能树；让缺口警告可读，避免玩家只能盯着两个角落。
- 可观察的试玩问题：玩家是否能主动判断该去哪边，而不是随机奔跑碰巧救场？

---

## 把陷阱串成连续处理 · `defense-trap-sequence`

> 先减速、再集中、再造成伤害，让几个普通陷阱一起发挥作用。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/defense-trap-sequence/
- 标签：spatial, planning, timing

**规则**

玩家利用道路和陷阱位置安排敌人受到效果的先后顺序。减速让敌人多留一会，推动改变位置，伤害陷阱完成击杀；预算、装填间隔和触发范围限制摆法，实际触发顺序揭示组合是否成立。

**核心循环**

1. 找出敌人必经的狭窄位置
2. 安排控制与伤害的顺序
3. 观察陷阱触发与恢复
4. 调整间距或补足缺环

**设计取舍**

- 把两个陷阱靠近方便接力，却可能同时进入冷却，放过后面的敌人。
- 先推动还是先减速？同样两个效果，顺序变化可能让敌人离开伤害区。

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 触发间隔 | 间隔长时必须管理敌人队列；短间隔更依赖整体输出与资源预算。 |
| 位移强度 | 推得远能利用环境，但也可能把目标推出下一道陷阱。 |

**代表案例**

- **兽人必须死3**（Orcs Must Die! 3）：玩家布置不同陷阱并亲自作战，利用减速、位移和伤害效果组合清理兽人；组合取决于实际接触的效果。
  - 观察要点：系统参考图：第三人称视角展示陷阱走廊、敌人和操作栏。
  - 来源：[Official store / developer documentation](https://store.steampowered.com/app/1522820/)
  - 图片出处：[游戏商店/官方页面](https://robotentertainment.com/omd3)（原图：`https://images.loopyhop.com/gameplayatlas/106261f2c6ce8eadc9a4671d.webp`）
- **地牢战争**（Dungeon Warfare）：玩家在地牢放置伤害与物理陷阱，利用推力、地形和敌人路线组合防御，而非只在道路旁堆伤害塔。
  - 观察要点：系统参考图：俯视战场展示连续布置的陷阱与经过通道的敌人。
  - 来源：[Official store / developer documentation](https://store.steampowered.com/app/355980/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/355980/)（原图：`https://images.loopyhop.com/gameplayatlas/d928ca50fec6359c0e79198d.jpg`）

**对比**

兽人必须死3还允许玩家即时补刀或引导；地牢战争更强调俯视地图上的陷阱布局与物理后果。

**组合建议**

组合提案：让传感器只在敌人聚到一定数量后启动推动机关，避免高价值陷阱浪费在单个目标上。

**相关机制**：造迷宫延长敌人路线（`defense-maze-routing`，防守）；无人运输网络（`automation-aerial-logistics`，自动化）；传送带路径规划（`automation-belt-routing`，自动化）；分流与产能配比（`automation-flow-splitting`，自动化）

**上手演练**

- 情境：敌人分散走过火焰陷阱，后半批趁冷却直接通过。
- 行动：在前面加入减速区，让一批敌人更集中地进入火焰范围。
- 结果：同一次喷火命中更多目标，但减速区后面开始堵队。
- 下一步：检查下一次喷火能否赶上队列，必要时拉开两处间距。

**小原型**

- 范围：medium；交互：solo
- 第一步：用一条路线和减速、推力、范围伤害三种陷阱做可重复的短波次。
- 常见坑：先用简单二维碰撞；大量刚体和联机同步会显著增加调试成本。
- 可观察的试玩问题：测试者能否通过调换顺序或间距，稳定改变同一波的结果？

---

## 为不同敌人准备克制手段 · `defense-resistance-counters`

> 火力很高也可能打不动，先判断敌人需要哪一种处理方式。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/defense-resistance-counters/
- 标签：information, planning, risk

**规则**

敌人带有护甲、伤害抗性、隐蔽或飞行等属性，使部分攻击无效或收益降低。玩家读懂来敌信息后，配置可以发现、命中并有效伤害它们的防御；受击反馈和漏怪提示暴露防线的缺项。

**核心循环**

1. 识别敌人的防御属性
2. 检查现有防线缺什么
3. 补充克制单位或升级
4. 用实际命中结果复核

**设计取舍**

- 为少量特殊敌人专门买一座塔，还是升级已有塔扩大适用范围？
- 单一伤害类型效率高，但下一波换敌人后是否会整条线失效？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 抗性程度 | 完全免疫会形成明确门槛；部分减伤允许玩家用高投入硬撑，但克制感较弱。 |
| 预告提前量 | 提前预告给玩家准备空间；突然出现则需要保留应急资源。 |

**代表案例**

- **气球塔防6**（Bloons TD 6）：铅气球、迷彩气球等对防线提出不同要求：某些普通攻击不能击破铅层，无法侦测迷彩的塔也不能正常选中迷彩目标。
  - 观察要点：系统参考图：塔防战场和升级信息可见，但没有显示完整的目标选择过程。
  - 来源：[Community wiki — Bloons Wiki](https://bloons.fandom.com/wiki/Camo_Detection)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/960090/)（原图：`https://images.loopyhop.com/gameplayatlas/87f0a25aca9e438495d20ade.jpg`）
- **王国保卫战**（Kingdom Rush）：物理护甲削弱箭矢等物理攻击，魔法抗性削弱法术攻击；玩家需要组合弓箭、法师等塔型，处理不同抗性的混合波次。
  - 观察要点：系统参考图：道路、防御塔、敌人和波次计数同屏显示。
  - 来源：[Community wiki — Kingdom Rush Wiki](https://kingdomrushtd.fandom.com/wiki/Armor_and_Magic_resistance)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/246420/)（原图：`https://images.loopyhop.com/gameplayatlas/c80dc938665d6155184df467.jpg`）

**对比**

气球塔防常通过是否能侦测或击破某层形成明确条件；王国保卫战还用减伤差异鼓励不同塔型分担敌人。

**组合建议**

组合提案：把未知道具鉴定用在敌人抗性上，玩家先派低成本攻击探测，再决定投入哪类防御。

**相关机制**：白天投资，夜晚验收（`defense-day-night-investment`，防守）；亲自赶到缺口补防（`defense-mobile-defender`，防守）；设置自动攻击优先级（`defense-target-priority`，防守）；给炮塔持续送弹药（`defense-ammunition-supply`，防守）

**上手演练**

- 情境：下一波提示有金属外壳敌人，而现有两座塔都只射普通飞镖。
- 行动：把有限资金用来增加一种能破壳的攻击。
- 结果：破壳塔负责打开防护，其余塔继续清理普通目标。
- 下一步：下一波若换成隐蔽敌人，就要重新检查侦测而非继续堆破壳伤害。

**小原型**

- 范围：small；交互：solo
- 第一步：先做两种敌人和两种攻击，用明确图标显示一种减伤关系。
- 常见坑：先不要叠加十几种颜色、护甲和状态；优先验证玩家能否理解一次无效攻击。
- 可观察的试玩问题：遇到打不动的敌人时，玩家能否找到缺少的手段，而非误以为伤害系统出错？

---

## 有限塔位的集中升级 · `defense-tower-upgrade-budget`

> 同样的钱，是把一个好位置变强，还是在另一处增加覆盖？

- 原站：https://gameplayatlas.loopyhop.com/mechanic/defense-tower-upgrade-budget/
- 标签：economy, spatial, optimization

**规则**

塔位、道路覆盖和资金都有限，玩家需要在新建与升级之间分配资源。升级保留已有位置并提高能力，新建增加覆盖或分工；敌人的种类与行进路线决定哪一种投入更有用，防线表现随波次被检验。

**核心循环**

1. 找出当前防线的瓶颈
2. 比较升级和新建收益
3. 把钱投入一个选择
4. 观察覆盖或输出是否改善

**设计取舍**

- 好位置上的高等级塔能充分开火，但钱集中在一处会照顾不到新路线。
- 为当前波次买便宜塔更稳，攒钱升级则可能在后续更有效。

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 升级性价比曲线 | 后级越划算，越鼓励集中投资；边际收益下降则鼓励铺开布局。 |
| 有效塔位数量 | 优质位置稀少时升级更关键；位置丰富时新建的空间选择更重要。 |

**代表案例**

- **王国保卫战**（Kingdom Rush）：塔建在指定位置，玩家可以升级并在高阶选择专精；同一个位置投入不同塔型或升级，承担的防守任务会改变。
  - 观察要点：系统参考图：道路、防御塔、敌人和波次计数同屏显示。
  - 来源：[Official press kit — Ironhide Game Studio](https://www.kingdomrush.com/kingdom-rush-presskit)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/246420/)（原图：`https://images.loopyhop.com/gameplayatlas/c80dc938665d6155184df467.jpg`）
- **防御阵型：觉醒**（Defense Grid: The Awakening）：玩家既能新建塔，也能升级已有塔；地图的可建造区域和敌人路径让每笔投入同时涉及火力与位置。
  - 观察要点：系统参考图：防御塔沿通道排列并向敌人开火。
  - 来源：[Official store / developer documentation](https://store.steampowered.com/app/18500/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/18500/)（原图：`https://images.loopyhop.com/gameplayatlas/ee19193de49dc9ec93ea37f4.jpg`）

**对比**

王国保卫战在固定塔位上加入专精选择；防御阵型还把新塔的位置与地面敌人的通路组织连在一起。

**组合建议**

组合提案：允许借钱提前升级炮塔，但每波结算要先还一笔债。玩家要判断这次升级能否守住更多奖励，以及下一波是否还留得出补塔的钱。

**相关机制**：给炮塔持续送弹药（`defense-ammunition-supply`，防守）；造迷宫延长敌人路线（`defense-maze-routing`，防守）；供需驱动价格（`commerce-dynamic-market`，商业与贸易）；陈列与销售位置（`commerce-shop-display`，商业与贸易）

**上手演练**

- 情境：一座塔始终有敌人可打，另一条支路却偶尔漏掉快怪。
- 行动：放弃把主塔升一级，先在支路补一座便宜塔。
- 结果：总伤害增幅不大，但原本无覆盖的路段得到了拦截。
- 下一步：支路稳定后，再把后续收入投入主塔升级。

**小原型**

- 范围：small；交互：solo
- 第一步：做三个固定塔位和两级升级，让一波敌人走主路、一波走支路。
- 常见坑：不用先做几十种塔；重点是两种花钱方式都在某种情况下值得选。
- 可观察的试玩问题：能否找到至少两种来敌安排，使“升级”和“新建”分别成为合理答案？

---

## 给炮塔持续送弹药 · `defense-ammunition-supply`

> 塔建好了还不算完成，子弹断供时，再强的防线也会停火。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/defense-ammunition-supply/
- 标签：planning, economy, optimization

**规则**

需要弹药的炮塔把库存转成攻击，玩家负责制造、运输和补充消耗品。敌人密集时消耗突然增加，供给路线和缓冲库存决定防线能坚持多久；弹药量、运输拥堵和停火直接反馈瓶颈。

**核心循环**

1. 估计敌袭的弹药需求
2. 制造并送到炮塔
3. 战斗中观察消耗与补给
4. 补库存或修运输瓶颈

**设计取舍**

- 先多造一座塔，还是先保证现有塔不缺弹？更多枪口也会更快吃光库存。
- 前线存很多弹药能扛突袭，但会占用本可扩产或升级的材料。

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 每次攻击耗弹量 | 耗弹高会把持续防守变成物流问题；耗弹低时供应容易退化为开局步骤。 |
| 炮塔缓冲容量 | 容量大能容忍短时断供；容量小则要求运输更加稳定。 |

**代表案例**

- **异星工厂**（Factorio）：机枪炮塔需要弹匣，玩家可手动补充或通过传送带、机械臂持续送入；炮塔耗尽弹药后不能继续射击。
  - 观察要点：系统参考图：传送带、分流器和机械臂展示补给运输的基础设施；画面没有显示炮塔装弹。
  - 来源：[Official store / developer documentation](https://wiki.factorio.com/Gun_turret)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/427520/)（原图：`https://images.loopyhop.com/gameplayatlas/78f7eb08a4cf5dbe3d6dbe73.jpg`）
- **像素工厂**（Mindustry）：部分炮塔使用铜、石墨等物料作为弹药，传送带把生产端连到前线；不同可用弹药还会影响攻击表现。
  - 观察要点：系统参考图：工厂与防线之间可见连续运输线路。
  - 来源：[Official store / developer documentation](https://store.steampowered.com/app/1127400/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1127400/)（原图：`https://images.loopyhop.com/gameplayatlas/4de552f16f7c3ce38f16d59d.jpg`）

**对比**

异星工厂常先把材料加工成弹匣再补给；像素工厂的部分炮塔直接消耗生产材料，让弹药选择也参与资源分配。

**组合建议**

组合提案：把副产物回流接到防线，低价值加工副产物可做应急弹药，但伤害较低，让工厂堵塞与防守缺口互相影响。

**相关机制**：白天投资，夜晚验收（`defense-day-night-investment`，防守）；造迷宫延长敌人路线（`defense-maze-routing`，防守）；设置自动攻击优先级（`defense-target-priority`，防守）；有限塔位的集中升级（`defense-tower-upgrade-budget`，防守）

**上手演练**

- 情境：两座炮塔每秒共用4份弹药，生产线每秒只能送来3份。
- 行动：先准备一箱储备，熬过短波次，同时增加一段输送能力。
- 结果：储备暂时补上缺口；如果敌袭更长，库存仍会见底。
- 下一步：下一轮在扩建炮塔前，先测算总供应能否跟上。

**小原型**

- 范围：medium；交互：solo
- 第一步：先做一条抽象供给线、一个库存计数器和一座耗弹炮塔，不必先实现完整工厂。
- 常见坑：先把断供原因显示清楚，再添加多种弹药；否则玩家会分不清缺料与射程问题。
- 可观察的试玩问题：玩家是否能从库存变化发现持续亏空，并在停火前补救？

---
