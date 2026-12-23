# 种植与畜牧（farming）

> 作物生长、季节窗口、灌溉、畜牧与农业投资。

共 10 条机制。数据来自 [Gameplay Atlas](https://gameplayatlas.loopyhop.com/)，中文内容取自原站 `catalog.json`。

---

## 播种与生长照料 · `farming-growth-care`

> 把一次播种变成一串有节奏的投入，成熟后回收产物。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/farming-growth-care/
- 标签：planning, time

**规则**

玩家整理土地、播种并供水，使作物达到可收获状态。成长由时间与照料条件共同推进，缺少照料会推迟收益；芽、成熟外观和收获物让进度可见。

**核心循环**

1. 准备土地与种子
2. 播种并满足供水条件
3. 安排等待期间的活动
4. 收获并决定下一轮

**设计取舍**

- 地种得越多，日常照料越重：扩张必须匹配行动预算。
- 把成熟时间错开，可以平滑收入；集中成熟则适合一次性加工。

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 照料频率 | 频率越高，越强调日程；降低频率会释放探索时间。 |
| 成长时长 | 长周期放大前期选择的重要性，短周期鼓励试错。 |

**代表案例**

- **星露谷物语**（Stardew Valley）：通常按游戏日推进生长，需要日常浇水；未浇水一般暂停当天成长，而非立即死亡。
  - 观察要点：观察同一块田中不同生长阶段的植株与水井位置；这是种植系统参考图，不展示跨日成长。
  - 来源：[Stardew Valley Wiki](https://stardewvalleywiki.com/Crops)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/413150/)（原图：`https://images.loopyhop.com/gameplayatlas/d1a09db680adc158a543a9ef.jpg`）
- **护核纪元**（Core Keeper）：种子种在兼容地块并浇水后，按分钟推进成熟；不需要每天重复浇水。
  - 观察要点：观察地下基地内成片的蓝色作物与不同种植区域；画面不展示浇水后的完整计时。
  - 来源：[Core Keeper community wiki](https://corekeeper.atma.gg/en/Gardening)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1621690/)（原图：`https://images.loopyhop.com/gameplayatlas/c61a09d71f5c2957951abfd6.jpg`）

**对比**

前者把照料嵌入每日行程；后者适合探索途中往返基地收获。

**组合建议**

设计提案：远征前种下食材，回城时收获；探索路线长度决定下次补给是否准备好。

**相关机制**：果园长期投资（`farming-orchard-investment`，种植与畜牧）；多次采收作物（`farming-regrowth-crops`，种植与畜牧）；季节种植窗口（`farming-season-window`，种植与畜牧）；农田防护（`farming-crop-protection`，种植与畜牧）

**上手演练**

- 情境：你有4块田、4粒种子，每天只能照料3块田。
- 行动：先种3块并浇水，把剩余行动留给找材料。
- 结果：浇过水的作物推进一天，成熟后变成可收获状态。
- 下一步：收获后看每日是否还有余力，再决定要不要种满。

**小原型**

- 范围：small；交互：solo
- 第一步：先做4块田、1种作物和“播种／浇水／过一天”三个按钮，用颜色表示成长阶段。
- 常见坑：先验证照料是否有取舍；过早加入几十种作物只会增加配表与检查量。
- 可观察的试玩问题：让试玩者自己决定种几块田，观察他会不会为了留出别的行动而主动少种。

---

## 季节种植窗口 · `farming-season-window`

> 让收成的截止日期，比种子价格更值得考虑。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/farming-season-window/
- 标签：planning, time, economy

**规则**

玩家根据当前季节和剩余天数选择作物。作物需要在适宜季节完成成长；跨季后无法继续的作物会失去后续收益，因此播种前必须倒排收获日期。

**核心循环**

1. 查看季节与剩余天数
2. 计算能完成的收获次数
3. 买种并播种
4. 季末收获或换种

**设计取舍**

- 高价长周期作物未必适合季末；短周期作物能填补空档。
- 多季作物减少换季损失，但可能占用下一季更有利的土地。

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 季节长度 | 短季节要求精确规划，长季节允许更松弛的经营。 |
| 跨季惩罚 | 枯萎制造明确截止线；仅减产则鼓励承担风险。 |

**代表案例**

- **星露谷物语**（Stardew Valley）：大部分作物在不适宜季节到来时枯萎；玉米等多季作物可跨越指定季节继续生长。
  - 观察要点：秋色环境中的多块田展示季节化农场；具体作物的剩余生长天数需查文字规则。
  - 来源：[Stardew Valley Wiki](https://stardewvalleywiki.com/Crops)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/413150/)（原图：`https://images.loopyhop.com/gameplayatlas/e41b5c5743ac273115891b2e.jpg`）
- **澳洲梦想镇**（Dinkum）：种子有适宜季节，玩家要结合成长天数安排播种；部分作物适合多个季节。
  - 观察要点：观察农田与小镇建筑的空间安排；截图用于农场系统参考，不证明季节切换结果。
  - 来源：[Dinkum community wiki](https://dinkum.fandom.com/wiki/Crops)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1062520/)（原图：`https://images.loopyhop.com/gameplayatlas/8933c78b2946da7eaade622d.jpg`）

**对比**

两者都用日历限制投资回收，但作物季节表不同；应借鉴时间窗口，而非照搬利润表。

**组合建议**

设计提案：订单在换季前到期，玩家可提前囤货，也可接受昂贵的温室生产。

**相关机制**：果园长期投资（`farming-orchard-investment`，种植与畜牧）；多次采收作物（`farming-regrowth-crops`，种植与畜牧）；限时委托交付（`commerce-timed-contracts`，商业与贸易）；播种与生长照料（`farming-growth-care`，种植与畜牧）

**上手演练**

- 情境：本季还剩5天；萝卜4天成熟，南瓜7天成熟。
- 行动：你买萝卜种子，并把预计收获日标在日历上。
- 结果：萝卜在换季前成熟；此时再播同一作物已经来不及。
- 下一步：卖出收成，把土地与资金留给下一季。

**小原型**

- 范围：small；交互：solo
- 第一步：做一张10天日历和两种成长时长不同的作物，让玩家预览收获日期。
- 常见坑：不要一开始叠加天气、病害和多季节例外，否则很难判断玩家算错在哪里。
- 可观察的试玩问题：改变剩余天数，检查玩家是否会换作物，并能说出“这批赶不上收获”。

---

## 灌溉覆盖布局 · `farming-irrigation-layout`

> 用占地与建造成本，交换重复浇水的时间。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/farming-irrigation-layout/
- 标签：spatial, optimization, planning

**规则**

玩家把灌溉装置放入田地，让覆盖范围内的作物自动得到水。装置本身占位，覆盖形状与供水条件形成布局约束；漏水地块会暴露设计中的空隙。

**核心循环**

1. 标出种植范围
2. 放置灌溉与供水设施
3. 检查边角覆盖
4. 扩田并重排装置

**设计取舍**

- 最大种植密度不一定便于收获，必须留出通路。
- 先覆盖已有地块还是为扩张预留管线，决定短期与长期成本。

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 覆盖形状 | 十字、方形与圆形会产生不同的留白和拼接问题。 |
| 供水依赖 | 加入水源或水箱后，单点摆放升级为网络规划。 |

**代表案例**

- **星露谷物语**（Stardew Valley）：不同等级洒水器每天早晨浇灌固定范围，不需要连接水箱。
  - 观察要点：观察作物分块、通路和设施占位，思考哪些边角需要额外覆盖；画面不是灌溉范围图。
  - 来源：[Stardew Valley Wiki](https://stardewvalleywiki.com/Sprinkler)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/413150/)（原图：`https://images.loopyhop.com/gameplayatlas/e41b5c5743ac273115891b2e.jpg`）
- **澳洲梦想镇**（Dinkum）：洒水器还需要处于水箱支持范围，田地覆盖与供水覆盖要同时满足。
  - 观察要点：密集田地被围栏与通路包围，可用于考虑灌溉覆盖和可达性；图中未标示水箱覆盖范围。
  - 来源：[Dinkum community wiki](https://dinkum.fandom.com/wiki/Sprinkler)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1062520/)（原图：`https://images.loopyhop.com/gameplayatlas/96fb89ae24a09a6e97751066.jpg`）

**对比**

星露谷主要考验局部覆盖；Dinkum额外增加供水设施的空间关系。

**组合建议**

设计提案：灌溉沿地势流动，玩家同时设计梯田与蓄水池，让建造改变种田效率。

**相关机制**：无人运输网络（`automation-aerial-logistics`，自动化）；传送带路径规划（`automation-belt-routing`，自动化）；分流与产能配比（`automation-flow-splitting`，自动化）；道路与入口连通（`building-access-network`，建造）

**上手演练**

- 情境：一块5×5田地里有20株作物，喷头只浇相邻四格。
- 行动：你把两个喷头移到内部，让覆盖尽量少重叠。
- 结果：预览显示哪些作物每天自动得水，边角仍需手浇。
- 下一步：用节省的浇水行动扩田，再重新检查边缘。

**小原型**

- 范围：small；交互：solo
- 第一步：做固定网格、一种十字覆盖喷头和干湿两种地块状态，实时显示遗漏数。
- 常见坑：水压、地下管线与可旋转喷头会增加另一套规则，可在布局本身好玩后再加。
- 可观察的试玩问题：给相同数量的喷头，观察玩家能否改位置减少手浇，而不是只能继续买设备。

---

## 肥料投入取舍 · `farming-fertilizer-tradeoff`

> 先投入稀缺材料，换取更快或更优的收成。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/farming-fertilizer-tradeoff/
- 标签：economy, optimization

**规则**

玩家在播种前后按规则给地块施肥，用材料成本换取成长或品质收益。不同肥效不一定可叠加，土地闲置和换季也可能影响保留，反馈来自实际收获时间与产物。

**核心循环**

1. 选择收成目标
2. 制作或购买肥料
3. 施肥并种植
4. 核对增益是否抵过成本

**设计取舍**

- 追求高品质售价，还是提前收获再种一轮，取决于剩余时间。
- 贵作物更容易覆盖肥料成本，但也把更多价值押在一块田上。

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 增益方向 | 提速改变日程，提质改变出售或加工选择。 |
| 保留规则 | 长期保留鼓励固定田块，易失效则要求持续投入。 |

**代表案例**

- **星露谷物语**（Stardew Valley）：肥料分品质、生长速度和保水等方向；同一地块不能同时使用所有类型。
  - 观察要点：观察同一农场内不同大小的作物批次；施肥类型与实际增益不能仅凭外观判断。
  - 来源：[Stardew Valley Wiki](https://stardewvalleywiki.com/Fertilizer)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/413150/)（原图：`https://images.loopyhop.com/gameplayatlas/d1a09db680adc158a543a9ef.jpg`）
- **澳洲梦想镇**（Dinkum）：普通肥料提高初次成熟速度，但不会加速番茄、西瓜等作物的后续再生周期。
  - 观察要点：观察高密度种植所占的土地与周边设施；肥料对首次成熟的作用以文字来源为准。
  - 来源：[Dinkum community wiki](https://dinkum.fandom.com/wiki/Fertilizer)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1062520/)（原图：`https://images.loopyhop.com/gameplayatlas/96fb89ae24a09a6e97751066.jpg`）

**对比**

前者提供多种目标的横向选择；后者让投入价值随首次成熟与再生阶段而变化。

**组合建议**

设计提案：肥料来自不同区域的采集物，每种改变作物一个属性，形成供应链选择。

**相关机制**：供需驱动价格（`commerce-dynamic-market`，商业与贸易）；自动贸易路线（`commerce-trade-route-programming`，商业与贸易）；灌溉覆盖布局（`farming-irrigation-layout`，种植与畜牧）；家畜日常照料（`farming-livestock-care`，种植与畜牧）

**上手演练**

- 情境：你只够买一种肥料：提早2天成熟，或提高收获品质。
- 行动：季末将近，你选提速肥料，争取再收一轮。
- 结果：单次售价没提高，但多出的收获可能补回肥料钱。
- 下一步：换到季初后重新算账，未必仍选同一种肥料。

**小原型**

- 范围：small；交互：solo
- 第一步：先做一种作物、两种互斥肥料，结算时列出投入、收获次数和净收益。
- 常见坑：避免把所有肥效都做成可叠加的增产百分比，否则只剩有钱就买的选择。
- 可观察的试玩问题：用季初和季末两个场景，检查玩家选择是否改变，并能解释原因。

---

## 留种与再投资 · `farming-seed-reinvestment`

> 把一部分收成留给下一轮，而不是全部变现。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/farming-seed-reinvestment/
- 标签：economy, progression, planning

**规则**

玩家从收成或收获过程获得下一轮种子，建立种植循环。种子回收可能需要加工、牺牲产物或依赖概率；保留不足会迫使玩家重新购买或探索寻找种源。

**核心循环**

1. 收获产物
2. 分配出售与留种份额
3. 回收或加工种子
4. 补齐缺口并再播种

**设计取舍**

- 现在卖掉还是扩大下轮产能，是现金与未来产出的交换。
- 随机回收要求安全库存，不能只按平均收益安排。

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 种子回收率 | 低于持续补种需求时，必须接入商店或探索补给。 |
| 产物机会成本 | 加工越多可售产物，扩张越会挤压当前收入。 |

**代表案例**

- **星露谷物语**（Stardew Valley）：种子生产器消耗符合条件的作物生成种子，玩家主动决定哪部分收成用于繁殖。
  - 观察要点：观察农田与温室建筑构成的持续生产空间；画面未展示种子生产器的转换过程。
  - 来源：[Stardew Valley Wiki](https://stardewvalleywiki.com/Seed_Maker)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/413150/)（原图：`https://images.loopyhop.com/gameplayatlas/73f195762227c0b84729786b.jpg`）
- **护核纪元**（Core Keeper）：普通收获本身可能回收种子；园艺天赋提高返种机会，降低补种缺口。
  - 观察要点：基地中的种植行与生产设施相邻，可观察种植循环如何接入基地布局；返种概率无法由截图判断。
  - 来源：[Core Keeper community wiki](https://corekeeper.atma.gg/en/Gardening)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1621690/)（原图：`https://images.loopyhop.com/gameplayatlas/f5742ebc2219bcc9a1060846.jpg`）

**对比**

星露谷通过机器与牺牲产物扩张；护核纪元通过返种概率和技能维持循环。

**组合建议**

设计提案：种子会逐代适应当地环境，玩家可出售优良种源，或保留它扩大自己的产线。

**相关机制**：家畜日常照料（`farming-livestock-care`，种植与畜牧）；果园长期投资（`farming-orchard-investment`，种植与畜牧）；多次采收作物（`farming-regrowth-crops`，种植与畜牧）；季节种植窗口（`farming-season-window`，种植与畜牧）

**上手演练**

- 情境：本轮收获6份作物；每留1份做种，就少卖1份。
- 行动：你卖4份支付费用，留下2份作为下一轮种源。
- 结果：现金增加了，但下一轮规模受留下的种子限制。
- 下一步：下轮收获后，再按现金缺口决定扩大还是维持。

**小原型**

- 范围：small；交互：solo
- 第一步：用“出售／留种”两个分配按钮和三轮固定账单，先不用农场移动或种植动画。
- 常见坑：若留种永远回报更高又没有近期支出，玩家会机械地把一切再投入。
- 可观察的试玩问题：观察玩家是否因下一轮账单改变留种数量，而非每轮使用同一比例。

---

## 多次采收作物 · `farming-regrowth-crops`

> 一次建立植株，之后反复回收较小的收益。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/farming-regrowth-crops/
- 标签：planning, economy, time

**规则**

部分作物首次成熟较慢，但采收后植株继续存在，并在下一段周期再次产出。玩家持续占用土地和照料资源，换取不必每轮重新购买种子的长期收益。

**核心循环**

1. 比较首次成熟与再生时间
2. 提前种下并照料
3. 采收但保留植株
4. 判断保留还是改种

**设计取舍**

- 越早种下越能摊薄初始投入；季末再种可能毫无优势。
- 成熟旧作物稳定赚钱，但可能阻挡更符合当前需求的新作物。

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 首次成熟时间 | 越长越强调提前布局，并提高换种成本。 |
| 再生间隔 | 短间隔产生稳定任务，长间隔更适合并行副业。 |

**代表案例**

- **星露谷物语**（Stardew Valley）：蓝莓等作物首次采收后可再次结果；季节结束仍会限制其持续收益。
  - 观察要点：观察紧凑田块与畜舍并存的农场；哪些植株能再生，需要对照作物规则。
  - 来源：[Stardew Valley Wiki](https://stardewvalleywiki.com/Crops)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/413150/)（原图：`https://images.loopyhop.com/gameplayatlas/4c4b746d325141a0612a040c.jpg`）
- **澳洲梦想镇**（Dinkum）：番茄等可多次收获；西瓜和南瓜的果实还会占用相邻地块，需要为蔓生留空间。
  - 观察要点：高密度成株田地可用于观察长期占地；截图不显示采收前后的再生变化。
  - 来源：[Dinkum community wiki](https://dinkum.fandom.com/wiki/Crops)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1062520/)（原图：`https://images.loopyhop.com/gameplayatlas/96fb89ae24a09a6e97751066.jpg`）

**对比**

共同的长期投资循环，在Dinkum中还与果实占地结合，不能只比较每株产量。

**组合建议**

设计提案：让再生作物按订单需求修剪，暂时牺牲一轮产量来改变后续产出品种。

**相关机制**：果园长期投资（`farming-orchard-investment`，种植与畜牧）；季节种植窗口（`farming-season-window`，种植与畜牧）；限时委托交付（`commerce-timed-contracts`，商业与贸易）；播种与生长照料（`farming-growth-care`，种植与畜牧）

**上手演练**

- 情境：一株莓果已经成熟，每隔2天产一份；另一种作物眼下卖得更贵。
- 行动：你先保留莓果，比较剩余天数内的累计收成。
- 结果：采完果实后植株还在，只重置下一次采收倒计时。
- 下一步：当订单变化或季节临近结束，再决定拔掉改种。

**小原型**

- 范围：small；交互：solo
- 第一步：做一株可重复采收的植物和一株一次收获植物，明确区分首次成熟与再生计时。
- 常见坑：长期收益若只靠隐藏公式，玩家容易误判；先把未来几次收获显示出来。
- 可观察的试玩问题：检查玩家是否理解“收获没有清空地块”，并会把已成熟植株的价值算进换种决策。

---

## 土壤与作物匹配 · `farming-substrate-match`

> 种子能否生长，取决于脚下是什么地面。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/farming-substrate-match/
- 标签：spatial, discovery, planning

**规则**

玩家识别种子的地面要求，寻找或搬运兼容基质，再种植目标作物。不合适的地块无法形成有效种植点；正确的环境配置把探索所得转成稳定生产。

**核心循环**

1. 发现新种子
2. 确认基质要求
3. 寻找或铺设地面
4. 种植并扩建专用田

**设计取舍**

- 就地建立分基地，还是把稀有土壤搬回家，取决于运输成本。
- 专用田提升可靠性，但让种植空间更难临时改用途。

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 基质稀缺度 | 稀缺基质让作物成为探索奖励，而非商店里的一种皮肤。 |
| 搬运成本 | 低成本鼓励集中基地，高成本鼓励地区分工。 |

**代表案例**

- **护核纪元**（Core Keeper）：岩萝卜需要石头地块，霉菌作物需要霉菌地块，部分海岸作物需要沙滩地块。
  - 观察要点：观察不同颜色与形状的种植区域，比较基地内的作物分区；具体基质要求由来源说明。
  - 来源：[Core Keeper community wiki](https://corekeeper.atma.gg/en/Gardening)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1621690/)（原图：`https://images.loopyhop.com/gameplayatlas/c61a09d71f5c2957951abfd6.jpg`）
- **泰拉瑞亚**（Terraria）：天然种植条件随药草类型变化；黏土盆和种植箱可提供更容易管理的种植方式。
  - 观察要点：玩家建造的多层花园中，各行植物与基质分开布置；可观察分区方法，但不能把灯光或水槽当成所有药草的必需条件。
  - 来源：[Official Terraria Wiki](https://terraria.wiki.gg/wiki/Herbs)
  - 图片出处：[游戏商店/官方页面](https://steamcommunity.com/sharedfiles/filedetails/?id=740470348)（原图：`https://images.loopyhop.com/gameplayatlas/5e57f5a9b69377c5654815e3.png`）

**对比**

护核纪元强调搬运不同地面；泰拉瑞亚也提供通用容器来降低后期管理负担。

**组合建议**

设计提案：不同矿层的土壤培育不同药材，把矿井废料变成地下温室的关键材料。

**相关机制**：农田防护（`farming-crop-protection`，种植与畜牧）；灌溉覆盖布局（`farming-irrigation-layout`，种植与畜牧）；道路与入口连通（`building-access-network`，建造）；房间资格判定（`building-room-requirements`，建造）

**上手演练**

- 情境：新找到的种子只适合沙土，你家目前全是普通土。
- 行动：你带回两块沙土，铺成一小块专用田。
- 结果：相同种子在普通地面不可种，在沙地上出现有效预览。
- 下一步：确认能生长后，再选择扩大专用田或保留原土地。

**小原型**

- 范围：small；交互：solo
- 第一步：用两类地面和两类种子做兼容表，放置预览直接说明不兼容原因。
- 常见坑：若每个种子都有独立土壤，记忆负担会迅速增加；先用少量可归类的需求。
- 可观察的试玩问题：第一次失败后，玩家能否根据提示自行换地面，而无需查看外部说明？

---

## 农田防护 · `farming-crop-protection`

> 产量不仅靠种出来，也要靠布防保下来。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/farming-crop-protection/
- 标签：risk, spatial, planning

**规则**

作物可能被害鸟等外部威胁破坏。玩家建设防护物，检查保护范围并在扩田时补齐空隙；损失体现为缺失植株，形成预防成本与预期损失的比较。

**核心循环**

1. 识别损失来源
2. 配置防护范围
3. 检查未覆盖地块
4. 扩田时同步补防

**设计取舍**

- 小田可以暂时容忍损失，昂贵作物则值得优先保护。
- 防护物占用的田地也有成本，最密集布局未必最稳。

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 威胁可见性 | 可见敌害鼓励主动干预，离线结算则更依赖规划。 |
| 损失规模 | 偶发单株损失较温和，成片破坏会推动强制布防。 |

**代表案例**

- **星露谷物语**（Stardew Valley）：稻草人在范围内防止乌鸦吃掉作物；扩建农田时要重新检查覆盖。
  - 观察要点：田地中可见稻草人与作物分区；观察其位置，再对照规则检查保护范围。
  - 来源：[Stardew Valley Wiki](https://stardewvalleywiki.com/Scarecrow)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/413150/)（原图：`https://images.loopyhop.com/gameplayatlas/d1a09db680adc158a543a9ef.jpg`）
- **澳洲梦想镇**（Dinkum）：鸟类会威胁农作物，稻草人提供防护；野外动物的存在使田地与环境相连。
  - 观察要点：观察农场围栏、田块与周边野外环境的关系；这张图不展示鸟类破坏或防护判定。
  - 来源：[Dinkum community wiki](https://dinkum.fandom.com/wiki/Farming)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1062520/)（原图：`https://images.loopyhop.com/gameplayatlas/8933c78b2946da7eaade622d.jpg`）

**对比**

相同的预防投资，可通过固定范围检查或可见野生动物，产生不同的风险感知。

**组合建议**

设计提案：害兽会学习固定巡逻路线，玩家可以改良围栏，也可以安排非致命驱赶装置。

**相关机制**：结构支撑与坍塌（`building-structural-support`，建造）；蓄水结构与水位管理（`building-water-engineering`，建造）；掩体与侧翼包抄（`combat-cover-flanking`，战斗）；炸开掩体重画战场（`combat-destructible-cover`，战斗）

**上手演练**

- 情境：12株作物中有4株落在稻草人的保护范围之外。
- 行动：你先把稻草人移向昂贵作物，再决定是否添一个。
- 结果：受保护格不会遭到这类袭击，未覆盖格仍有损失风险。
- 下一步：扩田后再次查看范围，避免新种的边角漏防。

**小原型**

- 范围：small；交互：solo
- 第一步：做一种定期出现的威胁、一个覆盖范围和失去作物的可见记录。
- 常见坑：别让随机损失完全没有预警或记录，否则玩家无法区分漏防与程序错误。
- 可观察的试玩问题：玩家见到一次损失后，能否指出漏防格并通过重新布局降低风险？

---

## 果园长期投资 · `farming-orchard-investment`

> 以漫长成熟期和固定占地，换取重复采摘。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/farming-orchard-investment/
- 标签：planning, economy, time

**规则**

玩家种下树苗或果实，等待树木长成后定期采摘。树木占用空间且回报延迟，成长与产果条件可能不同；砍掉果树能回收土地，却会失去已完成的成长投资。

**核心循环**

1. 规划果园位置
2. 种植并保持成长条件
3. 等待成熟
4. 周期采摘并评估扩种

**设计取舍**

- 早期钱少时，果树会锁住资金；长期经营则降低反复买种的负担。
- 多种几棵会增加未来收益，还是少种一排保留通路，让每次采摘更快？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 成熟期 | 越长越需要提前投资，也越怕重新布局。 |
| 产果季限制 | 季节性产果强调多品种搭配，全年产果强调稳定物流。 |

**代表案例**

- **星露谷物语**（Stardew Valley）：果树成长时需要周围空间清空，成熟后按对应季节产果；温室等位置可改变季节限制。
  - 观察要点：观察树木、田块与道路之间留出的空间；此图用于树木布局参考，不表示所有树都是果树。
  - 来源：[Stardew Valley Wiki](https://stardewvalleywiki.com/Fruit_Trees)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/413150/)（原图：`https://images.loopyhop.com/gameplayatlas/65643f247f7e32380fa20be0.jpg`）
- **澳洲梦想镇**（Dinkum）：玩家可埋下水果培育果树，成熟树木反复产果，让野外采集物转化为自有果园。
  - 观察要点：观察野外树木与地面空间，为采集种源、移入果园提供场景参照；图中未展示埋果操作。
  - 来源：[Dinkum community wiki](https://dinkum.fandom.com/wiki/Fruit_Tree)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1062520/)（原图：`https://images.loopyhop.com/gameplayatlas/97a399cb2563dae6d71769e4.jpg`）

**对比**

星露谷把树苗购买、成长空间和季节组织在一起；Dinkum以埋果再生把采集接入果园扩张。

**组合建议**

设计提案：果树可嫁接另一品种，但停产一段时间；玩家用现金流换取未来订单适应性。

**相关机制**：多次采收作物（`farming-regrowth-crops`，种植与畜牧）；季节种植窗口（`farming-season-window`，种植与畜牧）；限时委托交付（`commerce-timed-contracts`，商业与贸易）；播种与生长照料（`farming-growth-care`，种植与畜牧）

**上手演练**

- 情境：你有一笔启动钱；树苗要等几轮才结果，短期作物下轮就能卖。
- 行动：你只种一棵树，把剩余钱留给短期周转。
- 结果：树占着土地暂时没有收入，成熟后开始反复结果。
- 下一步：现金稳定后再添树，并保留方便采摘的通路。

**小原型**

- 范围：small；交互：solo
- 第一步：做“幼树／成熟／待采”三态和一个定期支出，先验证等待是否产生压力。
- 常见坑：漫长等待若没有其他可做的决策，会成为纯计时器；先给玩家短期资金安排。
- 可观察的试玩问题：观察玩家是否会保留周转金，而非开局把钱全部换成树苗。

---

## 家畜日常照料 · `farming-livestock-care`

> 喂养与照顾把动物变成持续产出、持续占用时间的伙伴。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/farming-livestock-care/
- 标签：planning, progression, economy

**规则**

玩家为家畜准备住处、食物并定期互动，成熟后收集蛋、奶等产物。产出受成长或照料状态影响，扩大家畜数量也扩大饲料与每日工作量。

**核心循环**

1. 建住处并引入家畜
2. 补充饲料与互动
3. 检查状态并收集产物
4. 安排加工或扩群

**设计取舍**

- 扩群前要保证饲料来源，不能只看购买动物的价格。
- 今天逐只互动，还是先花钱减轻喂食工作，把时间留给外出？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 照料与产出关系 | 仅影响品质比较宽容，完全停产会迫使每日打卡。 |
| 自动化解锁时间 | 过晚容易重复疲劳，过早则削弱认识动物的过程。 |

**代表案例**

- **星露谷物语**（Stardew Valley）：家畜需要喂食；抚摸、心情和友好度等状态会影响动物产物，部分设施可自动化日常劳动。
  - 观察要点：鸡舍、畜棚与围栏内家畜清晰可见，可观察照料路线与种植工作的距离。
  - 来源：[Stardew Valley Wiki](https://stardewvalleywiki.com/Animals)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/413150/)（原图：`https://images.loopyhop.com/gameplayatlas/4c4b746d325141a0612a040c.jpg`）
- **澳洲梦想镇**（Dinkum）：饲养家畜需要许可、住处、食槽与饲料；玩家照顾动物并收集蛋或奶等资源。
  - 观察要点：观察畜栏、道路和其他农场设施的邻接关系；喂食与产出的规则需看文字拆解。
  - 来源：[Steam Community guide](https://steamcommunity.com/sharedfiles/filedetails/?id=2836089060)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1062520/)（原图：`https://images.loopyhop.com/gameplayatlas/8933c78b2946da7eaade622d.jpg`）

**对比**

星露谷用友好度与心情深化个体养成；Dinkum把许可与设施准备放在入门流程里。

**组合建议**

设计提案：每只动物偏好不同照料方式，自动设备负责基础需求，个性互动用于特殊产物。

**相关机制**：留种与再投资（`farming-seed-reinvestment`，种植与畜牧）；果园长期投资（`farming-orchard-investment`，种植与畜牧）；多次采收作物（`farming-regrowth-crops`，种植与畜牧）；季节种植窗口（`farming-season-window`，种植与畜牧）

**上手演练**

- 情境：你养了3只动物，只剩2份饲料，今天还要外出。
- 行动：你先补足饲料，再决定把互动时间留给状态较差的那只。
- 结果：动物状态得到改善，产物或生产进度显示照料效果。
- 下一步：收集产物后估算明天饲料，不急着再买新动物。

**小原型**

- 范围：small；交互：solo
- 第一步：只做3个动物卡片、饲料库存和每日一次照料，用状态提示代替复杂行为AI。
- 常见坑：繁殖、疾病、自由寻路和品种差异都能扩大范围，先检查每日照料是否有取舍。
- 可观察的试玩问题：当饲料与时间受限时，玩家是否会推迟扩群并调整照料顺序？

---
