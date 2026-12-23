# 消除与匹配（matching）

> 三消、合并与匹配升级。

共 10 条机制。数据来自 [Gameplay Atlas](https://gameplayatlas.loopyhop.com/)，中文内容取自原站 `catalog.json`。

---

## 交换相邻物件凑成一排 · `matching-swap-to-align`

> 只换两个位置，却要同时考虑眼前消除和换完后的棋盘。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/matching-swap-to-align/
- 标签：planning, spatial, optimization

**规则**

玩家交换两个相邻物件，让同类物件在横向或纵向连成足够长的一排。匹配的物件消失，上方物件补位；不成组的交换通常退回。玩家在新的排列里继续寻找能推进目标的一步。

**核心循环**

1. 寻找差一个位置的组合
2. 交换相邻两格
3. 消除并补入物件
4. 重新判断下一步

**设计取舍**

- 先消除最容易的一组，还是保留它给更大的组合腾位置？
- 多消几块能得分，但是否真的清到了关卡要求的位置？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 同类数量门槛 | 门槛越高，准备步骤越多，也越需要保证棋盘存在可行解。 |
| 颜色种类 | 颜色少更容易连续消除；颜色多会增加寻找机会的时间。 |

**代表案例**

- **糖果传奇**（Candy Crush Saga）：交换相邻糖果，横向或纵向连起至少三颗同色糖果；消除后补位，并在剩余步数内完成目标。
  - 观察要点：系统参考图：官方商店宣传图可见糖果棋盘和特殊糖果示意；它不是完整操作录屏，也不能证明交换、掉落或组合的先后顺序。
  - 来源：[Official developer help / documentation](https://candycrush.zendesk.com/hc/en-us/articles/360000750278-Controls-how-to-switch-and-match-candies)
  - 图片出处：[游戏商店/官方页面](https://play.google.com/store/apps/details?id=com.king.candycrushsaga)（原图：`https://images.loopyhop.com/gameplayatlas/78312ac2db59fc9217772498.png`）
- **宝石迷阵3**（Bejeweled 3）：通过交换相邻宝石形成三颗以上的同色直线；经典模式围绕得分和继续保留可行交换展开。
  - 观察要点：系统参考图：宝石盘面中可见十字形闪电效果与计分信息。
  - 来源：[Community reference — Wikipedia gameplay section](https://en.wikipedia.org/wiki/Bejeweled_3)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/78000/)（原图：`https://images.loopyhop.com/gameplayatlas/58816aca69006e51b5d39c50.jpg`）

**对比**

糖果传奇用关卡目标和步数决定哪次交换更有价值；宝石迷阵3的经典模式更强调在棋盘持续变化中延续得分。

**组合建议**

组合提案：消除和移动角色共用行动点。玩家要决定先换出治疗资源，还是先让角色躲开危险。

**相关机制**：填满整行来释放空间（`matching-complete-lines`，消除与匹配）；把同级物件合成更高一级（`matching-merge-three-upgrade`，消除与匹配）；凑出特定形状制造特殊块（`matching-pattern-creates-power`，消除与匹配）；点掉一整团相邻同色块（`matching-tap-connected-group`，消除与匹配）

**上手演练**

- 情境：一行是红、红、蓝，蓝块下方有一块红色，剩余四步。
- 行动：把蓝块和下方红块交换。
- 结果：三个红块消失，目标计数减少三，剩余三步。
- 下一步：补入的新块形成另一个缺口，需要重新找交换位置。

**小原型**

- 范围：small；交互：solo
- 第一步：做一个六乘六棋盘、四种颜色，只保留交换、匹配、补位和一个收集目标。
- 常见坑：随机补位可能产生无可行交换的局面，先明确重排或失败规则。
- 可观察的试玩问题：玩家能否解释为什么某个交换比另一个更接近目标？

---

## 沿同类物件画出一条链 · `matching-trace-color-chain`

> 一次拖动选择整条路线，长度和终点都影响收益。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/matching-trace-color-chain/
- 标签：planning, spatial, precision

**规则**

玩家沿允许的相邻方向，连续选中同类物件，松手后整条链一起结算。路线不能随意跨越空格或不匹配物件，因此玩家要在当前可达范围里比较长链、目标位置和结束位置。

**核心循环**

1. 看清可连接的物件
2. 拖出一条可行路径
3. 确认并结算整条链
4. 读取补位后的新路线

**设计取舍**

- 走最长的链，还是选择较短但能到达目标位置的链？
- 现在清掉连接桥，是否会把下一轮的一大片同类物件分开？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 允许的相邻方向 | 只允许横纵相邻容易读图；允许斜线会增加路线数量。 |
| 跨色连接点 | 少量连接点能打通被颜色分隔的区域，但必须显示切换后的合法路径。 |

**代表案例**

- **两点之间**（Two Dots）：连接两个以上同色圆点，路径沿横向或纵向相邻延伸；连成方形还能清除棋盘上的该颜色。
  - 观察要点：系统参考图：官方商店拼图展示多个彩色点阵棋盘；没有展示手指如何连线，操作规则需看文字来源。
  - 来源：[Official developer help / documentation](https://dots.helpshift.com/hc/en/3-two-dots/faq/368-how-do-i-play-two-dots/)
  - 图片出处：[游戏商店/官方页面](https://play.google.com/store/apps/details?id=com.weplaydots.twodotsandroid)（原图：`https://images.loopyhop.com/gameplayatlas/089b72bac9ecbed5f663d892.webp`）
- **磨刀石**（Grindstone）：规划穿过同色敌人的攻击路径；磨刀石可以改变路径颜色，让同一条链延伸到另一组敌人。
  - 观察要点：系统参考图：彩色敌人盘面上可见一条选中的连接路线。
  - 来源：[Official developer help / documentation](https://www.capybaragames.com/games/grindstone/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1818690/)（原图：`https://images.loopyhop.com/gameplayatlas/157416e77e806216007ccd9d.jpg`）

**对比**

Two Dots强调连接形状带来的全色清除；Grindstone把路径变成角色攻击路线，并加入跨色连接点。

**组合建议**

组合提案：每条连接链同时是一段侦察路线，经过的格子揭开地图，但终点必须是安全营地才能带回发现。

**相关机制**：消掉下方支撑，把目标送到出口（`matching-clear-under-cargo`，消除与匹配）；填满整行来释放空间（`matching-complete-lines`，消除与匹配）；预留掉落位置触发连续消除（`matching-gravity-cascade`，消除与匹配）；把同级物件合成更高一级（`matching-merge-three-upgrade`，消除与匹配）

**上手演练**

- 情境：一片蓝点分成两支，左支通向目标，右支长度更长。
- 行动：玩家只连接左支四个点。
- 结果：获得较少的消除数量，但清到了要求的目标格。
- 下一步：空出的格子补入新点，下一轮可重新连接右侧区域。

**小原型**

- 范围：small；交互：solo
- 第一步：做五乘五棋盘和可回退的连线预览，先只允许横纵相邻。
- 常见坑：手指滑过拐角时容易误选；路径预览和退回上一格必须可靠。
- 可观察的试玩问题：玩家会不会主动缩短链来换取更好的终点或目标位置？

---

## 点掉一整团相邻同色块 · `matching-tap-connected-group`

> 先改变周围排列，把小团接成大团，再选择何时收掉。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/matching-tap-connected-group/
- 标签：planning, spatial, optimization

**规则**

玩家点击一团横纵相连的同色块，只要达到数量门槛，整团就会消失。空位让其他块移动，原本分开的同色块可能接到一起；因此点击位置既决定眼前收益，也决定下一团会长在哪里。

**核心循环**

1. 找到相连的同色团
2. 比较当前清除与后续连通
3. 点击整团并结算
4. 利用移动后的新团

**设计取舍**

- 先清一小团把两侧的大团接起来，还是马上消掉已有的大团？
- 大团离目标很远，靠目标的小团是否更值得这一步？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 最低团块大小 | 较低门槛减少卡死；较高门槛更强调先改变周围布局。 |
| 空位移动规则 | 只向下落和整列横向压缩会形成不同的后续连通关系。 |

**代表案例**

- **卡通爆破**（Toon Blast）：点击至少两个同色方块进行消除；较大的组合可生成火箭、炸弹或迪斯科球等特殊物件。
  - 观察要点：系统参考图：官方商店图展示彩色方块、特殊道具与关卡目标。
  - 来源：[Official developer help / documentation](https://peakgames.helpshift.com/hc/en/4-toon-blast/faq/5-how-to-play/)
  - 图片出处：[游戏商店/官方页面](https://apps.apple.com/us/app/toon-blast/id1176027022?uo=4)（原图：`https://images.loopyhop.com/gameplayatlas/495d7629265d7a2918756407.png`）
- **宠物大营救**（Pet Rescue Saga）：通过匹配两个以上同色方块清理障碍并救出宠物；有限步数要求玩家兼顾消除规模和救援目标。
  - 观察要点：系统参考图：官方宣传图中的玩法区域展示宠物与彩色方块；下方包含宣传文字。
  - 来源：[Official store description — King](https://play.google.com/store/apps/details?id=com.king.petrescuesaga)
  - 图片出处：[游戏商店/官方页面](https://play.google.com/store/apps/details?id=com.king.petrescuesaga)（原图：`https://images.loopyhop.com/gameplayatlas/23674d37d988b6f3c8118cb8.jpg`）

**对比**

Toon Blast把大团连接到特殊物件的生成；Pet Rescue Saga把清除价值连接到宠物救援。相同点击动作可以服务不同目标。

**组合建议**

组合提案：扫描器显示哪些色块下藏有矿物。玩家可以为开采目标先清小团，也可以先接大团减少开采次数。

**相关机制**：填满整行来释放空间（`matching-complete-lines`，消除与匹配）；把同级物件合成更高一级（`matching-merge-three-upgrade`，消除与匹配）；凑出特定形状制造特殊块（`matching-pattern-creates-power`，消除与匹配）；交换相邻物件凑成一排（`matching-swap-to-align`，消除与匹配）

**上手演练**

- 情境：上下两团红块被中间的两块蓝色分开，右下角还有一个收集目标。
- 行动：先点掉中间蓝块，让红块在补位后接起来。
- 结果：下一步能整团清除更多红块，并接近收集目标。
- 下一步：玩家要决定立即收掉，还是再接入旁边的小红团。

**小原型**

- 范围：small；交互：solo
- 第一步：做一个五乘六棋盘，点团后只向下补位，显示点击将影响的整团。
- 常见坑：不要只奖励团块数量；给一个位置目标，才能观察玩家是否会规划。
- 可观察的试玩问题：玩家是否愿意先消少量物件，为下一步创造更有用的大团？

---

## 填满整行来释放空间 · `matching-complete-lines`

> 落下或放入的形状占地方，凑满一行才能把空间拿回来。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/matching-complete-lines/
- 标签：planning, spatial, optimization

**规则**

玩家把给定形状放进有限棋盘，填满规定的整行、整列或区域后，这些格子一起清空。每次放置都会占用未来空间，因此要兼顾眼前能清的线、留下的洞以及下一块能否放下。

**核心循环**

1. 查看当前形状和空缺
2. 选择朝向与放置位置
3. 清除填满的线或区域
4. 用腾出的空间接下一块

**设计取舍**

- 先清一行保住空间，还是积攒结构争取一次清多行？
- 贴边放置更整齐，但会不会留下以后难以补上的洞？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 形状预告数量 | 知道更多后续形状，玩家就能规划多步；无预告更重视通用空位。 |
| 清除条件 | 只清整行更集中；同时允许整列或小区域，会出现交叉清除机会。 |

**代表案例**

- **俄罗斯方块效应：连接**（Tetris Effect: Connected）：通过移动、旋转下落方块填满横行；Zone还能暂时停住时间，积累额外的消行。
  - 观察要点：系统参考图：下落方块盘面、计分与计时信息同屏显示。
  - 来源：[Official game website — Enhance](https://www.tetriseffect.game/)
  - 图片出处：[游戏商店/官方页面](https://www.tetriseffect.game/)（原图：`https://images.loopyhop.com/gameplayatlas/459fccf5dd7e2fec1fd988b9.webp`）
- **方块数独**（Blockudoku）：把形状拖入九乘九棋盘，填满横行、纵列或三乘三区域后清空，没有下落时间压力。
  - 观察要点：系统参考图：官方商店图展示九宫格分区的盘面与待放置块形。
  - 来源：[Official developer article — Easybrain](https://easybrain.com/news/easybrain-combines-tile-matching-and-sudoku-into-blockudoku-puzzle-for-ios)
  - 图片出处：[游戏商店/官方页面](https://play.google.com/store/apps/details?id=com.easybrain.block.puzzle.games)（原图：`https://images.loopyhop.com/gameplayatlas/b57e92578862e92f48839ef0.png`）

**对比**

Tetris Effect用持续下落压缩决策时间；Blockudoku允许静态摆放，并增加区域清除条件。

**组合建议**

组合提案：补给箱既是异形物品，也是可消行的拼图。填满一行会消耗该行补给，换来一次团队治疗，玩家要在囤货与腾空间之间取舍。

**相关机制**：把同级物件合成更高一级（`matching-merge-three-upgrade`，消除与匹配）；凑出特定形状制造特殊块（`matching-pattern-creates-power`，消除与匹配）；交换相邻物件凑成一排（`matching-swap-to-align`，消除与匹配）；点掉一整团相邻同色块（`matching-tap-connected-group`，消除与匹配）

**上手演练**

- 情境：最底行还缺两格，手里有一个两格长条，下一块是方形。
- 行动：把长条填进缺口。
- 结果：整行被清空，棋盘重新获得可用空间。
- 下一步：观察新的边界，决定方形放在哪里才不会产生孤立小洞。

**小原型**

- 范围：small；交互：solo
- 第一步：先用六乘六静态棋盘、三种形状和整行清除，不加实时下落。
- 常见坑：形状旋转、预告和随机发牌会显著改变难度，先固定其中两项。
- 可观察的试玩问题：玩家能否在放置前指出这一步会留下哪种难填空缺？

---

## 把同级物件合成更高一级 · `matching-merge-three-upgrade`

> 合并既带来升级，也把多个占位缩成一个。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/matching-merge-three-upgrade/
- 标签：planning, spatial, optimization

**规则**

玩家把足够数量的同级物件聚在一起，消耗它们生成更高一级物件。升级产物继续占据棋盘，并能参与下一层合并；玩家要为当前素材、未来产物和暂时无法合并的零散物件分配空间。

**核心循环**

1. 收集同级素材
2. 为合并安排位置
3. 生成高一级物件
4. 围绕产物准备下一组合

**设计取舍**

- 马上合并腾空间，还是多等几个素材争取更好的批量收益？
- 把产物留在中央方便下一次合并，还是放边缘减少挡路？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 每次消耗数量 | 需要更多素材会增加占位压力，也让腾出空间的瞬间更明显。 |
| 批量合并奖励 | 批量奖励鼓励等待，但过大时会让小规模合并失去价值。 |

**代表案例**

- **三重镇**（Triple Town）：把三个以上同类物件合为更高一级：草变灌木、灌木变树；升级后的物件继续参与城市布局。
  - 观察要点：系统参考图：城镇盘面上分布着草、树木、建筑与熊，旁边显示待用物品。
  - 来源：[Official developer description — Spry Fox](https://spryfox.com/our-games/triple-town/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/209950/)（原图：`https://images.loopyhop.com/gameplayatlas/8d771a89fbbfd4723522ee8a.jpg`）
- **合成龙**（Merge Dragons!）：三个同类物件可合成一个更高一级物件，五个一起合成可得到两个产物，形成等批量与腾空间的取舍。
  - 观察要点：系统参考图：岛屿格子、物品、迷雾区域与资源栏同屏显示。
  - 来源：[Official developer help / documentation](https://gramgames.helpshift.com/hc/en/9-merge-dragons-1497457953/faq/54-tip-merging-5-at-once-is-better-than-3/)
  - 图片出处：[游戏商店/官方页面](https://play.google.com/store/apps/details?id=com.gramgames.mergedragons)（原图：`https://images.loopyhop.com/gameplayatlas/2e789514e9068ddb97ca1fed.png`）

**对比**

Triple Town把合并位置和不断填满的城镇绑在一起；Merge Dragons明确用五合二奖励较大的批量。

**组合建议**

组合提案：三株成熟作物可合成一株多年生作物，但等待成熟期间都占田地。玩家要比较短期收割收入与长期节省的种植空间。

**相关机制**：填满整行来释放空间（`matching-complete-lines`，消除与匹配）；凑出特定形状制造特殊块（`matching-pattern-creates-power`，消除与匹配）；交换相邻物件凑成一排（`matching-swap-to-align`，消除与匹配）；点掉一整团相邻同色块（`matching-tap-connected-group`，消除与匹配）

**上手演练**

- 情境：棋盘只剩两个空格，已有四株同级幼苗。
- 行动：玩家先把其中三株合成一株树苗。
- 结果：损失等待五合二的机会，但立刻多出两个空格。
- 下一步：腾出的空间能接收新素材，再决定是否保存到下一批。

**小原型**

- 范围：small；交互：solo
- 第一步：做四乘四棋盘、三个物件等级和固定的三合一规则。
- 常见坑：不要一开始就加入几十条升级链；先验证空间压力是否足以形成选择。
- 可观察的试玩问题：玩家是否能说出自己这次合并主要为了升级，还是为了腾位置？

---

## 推动整盘，让数字相遇合并 · `matching-slide-board-merge`

> 一次方向输入会影响多排物件，不能只盯着眼前的一对。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/matching-slide-board-merge/
- 标签：planning, spatial, risk

**规则**

玩家选择一个方向，让棋盘上的可移动物件一起滑动；满足配对条件的物件相遇后合并。有效移动还会加入新物件，因此每次腾出的空间也在被重新消耗，玩家必须维持整盘的可操作性。

**核心循环**

1. 预测整盘滑动结果
2. 选择一个方向
3. 结算合并与新物件
4. 检查下一步仍能移动吗

**设计取舍**

- 合并眼前的大数字，是否会把小数字夹在角落无法配对？
- 要先腾出一格，还是维持整齐的数字顺序等待下一块？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 单次滑动距离 | 滑到尽头变化大；只走一格更容易做细微调整，但新物件会更快挤占空间。 |
| 新物件预告 | 预告让玩家能安排入口；完全未知时需要保留更多通用空位。 |

**代表案例**

- **2048**（2048）：方向键推动整盘，同数字相遇后合为更大数字；每次有效移动后出现新的低值方块。
  - 观察要点：系统参考图：数字方块分布在方形盘面中，旁边可见分数与操作按钮。
  - 来源：[Original game — Gabriele Cirulli](https://gabrielecirulli.github.io/2048/)
  - 图片出处：[游戏商店/官方页面](https://play.google.com/store/apps/details?id=com.gabrielecirulli.app2048)（原图：`https://images.loopyhop.com/gameplayatlas/2ed2b16e3f7862c9b363df88.png`）
- **小3传奇**（Threes!）：每次输入最多移动一格；1与2先合为3，此后相同的较大数字相合，并提供下一块的提示。
  - 观察要点：系统参考图：官方说明图把数字方块与一加二得到三的规则并列展示。
  - 来源：[Official Xbox game manual — indexed text](https://dlassets-ssl.xboxlive.com/public/content/3201c2f3-2726-4c73-91b3-a405ef9753d5/GameManual/016b7eb4-0333-422e-8647-d5e4625a4649/en-CA/index.html)
  - 图片出处：[游戏商店/官方页面](https://asherv.com/threes/presskit/)（原图：`https://images.loopyhop.com/gameplayatlas/e4545d84fa94a2e2278355aa.png`）

**对比**

2048的整段滑动让一次操作大幅重排棋盘；Threes的一格移动和1、2配对规则，让入口与小数字管理更重要。

**组合建议**

组合提案：把棋盘当搬运箱，相同零件合并后共用包装、减轻总重量。新货同时增加占位和重量，玩家要在更高等级与可搬走的负重之间取舍。

**相关机制**：消掉下方支撑，把目标送到出口（`matching-clear-under-cargo`，消除与匹配）；把两个特殊块合成一次大效果（`matching-combine-power-pieces`，消除与匹配）；填满整行来释放空间（`matching-complete-lines`，消除与匹配）；预留掉落位置触发连续消除（`matching-gravity-cascade`，消除与匹配）

**上手演练**

- 情境：一行从左到右是2、空、2、4，其余行也有数字。
- 行动：玩家向左推动整盘。
- 结果：这一行的两个2合成4，其他行也移动，随后加入新块。
- 下一步：玩家必须看整个棋盘，而不只是刚合成的4，选择下一次方向。

**小原型**

- 范围：small；交互：solo
- 第一步：做四乘四数字棋盘，使用固定的新块序列，先比较四个方向的可读性。
- 常见坑：同一回合新合成的物件能否再次合并必须明确，否则预测和结算会不一致。
- 可观察的试玩问题：玩家能否在输入前预测至少两排会如何变化？

---

## 预留掉落位置触发连续消除 · `matching-gravity-cascade`

> 先消掉支撑物，让上面的物件落下来完成下一组。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/matching-gravity-cascade/
- 标签：planning, spatial, randomness

**规则**

一次消除后，物件落进空位；如果新的位置又满足消除条件，就自动继续结算。玩家可以利用已经看得见的排列准备连锁，也要区分可预测的掉落与随机补入带来的意外结果。

**核心循环**

1. 看上层物件会落到哪里
2. 选择先消除的支撑组
3. 按顺序结算掉落连锁
4. 观察连锁后的剩余结构

**设计取舍**

- 直接清目标附近的块，还是先清下方一组让上层自动落到目标？
- 确定能触发的两段连锁，是否比依赖随机新块的大连锁更值得选？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 补入信息 | 固定或可见补入让连锁可规划；隐藏随机补入增加惊喜和不可控性。 |
| 连锁奖励增长 | 奖励增长越快，越鼓励先做准备；过高会使普通消除显得无价值。 |

**代表案例**

- **宝石迷阵3**（Bejeweled 3）：宝石消除后向下补位，新形成的匹配可继续消除，形成一次操作引发的级联。
  - 观察要点：系统参考图：宝石盘面中可见十字形闪电效果与计分信息。
  - 来源：[Community reference — Wikipedia gameplay section](https://en.wikipedia.org/wiki/Bejeweled_3)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/78000/)（原图：`https://images.loopyhop.com/gameplayatlas/58816aca69006e51b5d39c50.jpg`）
- **糖果传奇**（Candy Crush Saga）：糖果消除后补入空位，连锁结果还会影响当前关卡的收集与清除目标。
  - 观察要点：系统参考图：官方商店宣传图可见糖果棋盘和特殊糖果示意；它不是完整操作录屏，也不能证明交换、掉落或组合的先后顺序。
  - 来源：[Official store description and King controls guide](https://play.google.com/store/apps/details?id=com.king.candycrushsaga)
  - 图片出处：[游戏商店/官方页面](https://play.google.com/store/apps/details?id=com.king.candycrushsaga)（原图：`https://images.loopyhop.com/gameplayatlas/78312ac2db59fc9217772498.png`）

**对比**

宝石迷阵3可把级联直接用于持续得分；糖果传奇还要求看连锁是否落在关卡目标需要的位置。

**组合建议**

组合提案：每次消除产生一块可回流的副产物，玩家选择把它送回哪一列。回流既可能补齐下一段连锁，也可能堵住原有布局。

**相关机制**：消掉下方支撑，把目标送到出口（`matching-clear-under-cargo`，消除与匹配）；填满整行来释放空间（`matching-complete-lines`，消除与匹配）；把同级物件合成更高一级（`matching-merge-three-upgrade`，消除与匹配）；凑出特定形状制造特殊块（`matching-pattern-creates-power`，消除与匹配）

**上手演练**

- 情境：上方两块蓝色相隔一格，下方红色支撑组挡住第三块蓝色的落点。
- 行动：先消除红色支撑组。
- 结果：蓝块落下后自动连成一组，再次消除。
- 下一步：连锁停下后留下新的高度差，玩家重新判断下一次掉落。

**小原型**

- 范围：small；交互：solo
- 第一步：用一个固定棋盘设计三种可预测的两段连锁，逐段慢放结算。
- 常见坑：动画可以增强反馈，但不能掩盖是哪一步造成了下一次匹配。
- 可观察的试玩问题：玩家能否在点击前指出第二次消除发生在哪里？

---

## 凑出特定形状制造特殊块 · `matching-pattern-creates-power`

> 同样是消除，凑成哪种形状决定留下什么工具。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/matching-pattern-creates-power/
- 标签：planning, spatial, optimization

**规则**

普通匹配只清除物件，较长直线或拐角形状还会留下特殊块。玩家先通过移动准备形状，再决定何时触发特殊块；生成位置和作用范围必须看得清，才能规划它将来帮助哪一片区域。

**核心循环**

1. 寻找能扩成特殊形状的匹配
2. 调整位置完成形状
3. 留下对应的特殊块
4. 选择位置与时机使用

**设计取舍**

- 现在做普通三连完成一点目标，还是多花一步凑出能清整列的工具？
- 特殊块更强，但生成位置离目标太远，是否值得准备？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 形状到效果的对应 | 少量固定对应易于记忆；形状过多会让玩家转而依赖提示。 |
| 特殊块生成位置 | 位置可预测时能提前布局；随机位置会削弱空间规划。 |

**代表案例**

- **糖果传奇**（Candy Crush Saga）：四颗成直线可生成条纹糖，五颗组成T形或L形可生成包装糖，五颗直线可生成彩色炸弹。
  - 观察要点：系统参考图：官方商店宣传图可见糖果棋盘和特殊糖果示意；它不是完整操作录屏，也不能证明交换、掉落或组合的先后顺序。
  - 来源：[Official developer help / documentation](https://candycrush.zendesk.com/hc/en-us/articles/211939685-Creating-and-combining-Special-Candies)
  - 图片出处：[游戏商店/官方页面](https://play.google.com/store/apps/details?id=com.king.candycrushsaga)（原图：`https://images.loopyhop.com/gameplayatlas/78312ac2db59fc9217772498.png`）
- **宝石迷阵3**（Bejeweled 3）：四颗直线形成火焰宝石，T形或L形匹配形成星形宝石，五颗直线形成超能方块，分别提供不同清除范围。
  - 观察要点：系统参考图：宝石盘面中可见十字形闪电效果与计分信息。
  - 来源：[Community reference — Wikipedia gameplay section](https://en.wikipedia.org/wiki/Bejeweled_3)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/78000/)（原图：`https://images.loopyhop.com/gameplayatlas/58816aca69006e51b5d39c50.jpg`）

**对比**

相似的形状在两作中不一定对应相同作用范围：糖果传奇四连产生行列清除工具，宝石迷阵3四连产生邻域爆炸工具。

**组合建议**

组合提案：横线、拐角和长直线分别生成压制、破甲和处决资源。玩家先读敌人的失衡需求，再选择准备哪种形状。

**相关机制**：填满整行来释放空间（`matching-complete-lines`，消除与匹配）；把同级物件合成更高一级（`matching-merge-three-upgrade`，消除与匹配）；交换相邻物件凑成一排（`matching-swap-to-align`，消除与匹配）；点掉一整团相邻同色块（`matching-tap-connected-group`，消除与匹配）

**上手演练**

- 情境：目标藏在最右列，棋盘左侧可以立刻三连，也可以准备四连。
- 行动：玩家先调整一块，再做四连生成纵向清除块。
- 结果：清除块留在预期位置，成为下一步可用的工具。
- 下一步：接下来要把工具移动到目标列，或寻找能直接触发它的机会。

**小原型**

- 范围：small；交互：solo
- 第一步：只做普通三连和一种四连特殊块，让生成位置固定且可预览。
- 常见坑：同时解释多种形状和多种爆炸范围会压过核心选择，先验证一种。
- 可观察的试玩问题：玩家会不会为了未来作用范围，主动放弃眼前的普通匹配？

---

## 把两个特殊块合成一次大效果 · `matching-combine-power-pieces`

> 两个道具各自使用很方便，留到相遇时可能改变整盘。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/matching-combine-power-pieces/
- 标签：planning, risk, optimization

**规则**

玩家先获得带特殊效果的物件，再让两个物件相邻并组合触发。组合结果可以扩大范围或把一种效果传播到另一批目标，而不是简单播放两次原有效果；准备组合期间必须承担占位和等待成本。

**核心循环**

1. 获得两个可组合工具
2. 保护并让它们靠近
3. 预览并触发组合效果
4. 处理被重新打开的棋盘

**设计取舍**

- 现在用一个工具解决紧急目标，还是把它留给更强的组合？
- 为了把两块移到一起花掉数步，最终收益是否仍比单独使用高？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 组合效果差异 | 组合只是数值变大时易懂；产生新作用方式时更有发现感，也更需要预览。 |
| 准备成本 | 移动受限或位置相隔较远会提高等待风险，不能让所有组合都无脑优于单用。 |

**代表案例**

- **糖果传奇**（Candy Crush Saga）：条纹糖与包装糖组合会扩大行列清除；两个彩色炸弹组合可以清理整个棋盘。
  - 观察要点：系统参考图：官方商店宣传图可见糖果棋盘和特殊糖果示意；它不是完整操作录屏，也不能证明交换、掉落或组合的先后顺序。
  - 来源：[Official developer help / documentation](https://candycrush.zendesk.com/hc/en-us/articles/211939685-Creating-and-combining-Special-Candies)
  - 图片出处：[游戏商店/官方页面](https://play.google.com/store/apps/details?id=com.king.candycrushsaga)（原图：`https://images.loopyhop.com/gameplayatlas/78312ac2db59fc9217772498.png`）
- **卡通爆破**（Toon Blast）：火箭、炸弹和迪斯科球不只可单独使用，也能相互组合，产生更大的清除效果。
  - 观察要点：系统参考图：官方商店图展示彩色方块、特殊道具与关卡目标。
  - 来源：[Official developer help / documentation](https://peakgames.helpshift.com/hc/en/4-toon-blast/faq/5-how-to-play/)
  - 图片出处：[游戏商店/官方页面](https://apps.apple.com/us/app/toon-blast/id1176027022?uo=4)（原图：`https://images.loopyhop.com/gameplayatlas/495d7629265d7a2918756407.png`）

**对比**

糖果传奇通过交换相邻特殊糖果形成组合；Toon Blast把点团生成的特殊物件再接入组合链。工具的获得方式改变准备过程。

**组合建议**

组合提案：把特殊块组合拆成可排序的两段效果，例如先染色再清色，或先清色再染色。相同工具因顺序不同而服务不同目标。

**相关机制**：填满整行来释放空间（`matching-complete-lines`，消除与匹配）；把同级物件合成更高一级（`matching-merge-three-upgrade`，消除与匹配）；凑出特定形状制造特殊块（`matching-pattern-creates-power`，消除与匹配）；推动整盘，让数字相遇合并（`matching-slide-board-merge`，消除与匹配）

**上手演练**

- 情境：棋盘有一颗炸弹和一枚火箭，二者之间隔着一列普通块。
- 行动：玩家先清掉阻隔，让两个工具在补位后相邻。
- 结果：组合预览显示更宽的清除范围，可以同时覆盖两个目标。
- 下一步：玩家决定立即使用，还是等一个新目标进入范围。

**小原型**

- 范围：small；交互：solo
- 第一步：做两种工具和三种组合结果，在确认前高亮受影响格子。
- 常见坑：不要依赖玩家背组合表；效果预览应能解释为什么组合值得等。
- 可观察的试玩问题：玩家能否比较“分开用”和“组合用”的具体收益？

---

## 消掉下方支撑，把目标送到出口 · `matching-clear-under-cargo`

> 目标不能直接消除，要改变它下面的地形让它继续往下走。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/matching-clear-under-cargo/
- 标签：planning, spatial, time

**规则**

目标物件受重力影响，只有到达指定出口才算收集。玩家消除它下方或侧下方的物件来打开通路；无关位置的大面积消除可能得分很高，却没有推进运输目标。

**核心循环**

1. 找到目标与出口之间的阻挡
2. 选择能打开通路的消除
3. 观察目标掉落与停靠
4. 继续处理下一个支撑点

**设计取舍**

- 清目标正下方的小组，还是制造特殊块一次打穿多层？
- 出口不在正下方时，要先横向调整目标，还是先清另一条路线？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 出口数量与位置 | 多个出口更宽容；偏置或狭窄出口让路径准备更重要。 |
| 途中固定障碍 | 障碍增加分阶段规划，但必须让玩家清楚哪些格子可以通过。 |

**代表案例**

- **糖果传奇**（Candy Crush Saga）：Gummi Dragons需要从棋盘高处到达下方出口，玩家清除糖果和阻挡来释放它们。
  - 观察要点：系统参考图：官方商店宣传图可见糖果棋盘和特殊糖果示意；它不是完整操作录屏，也不能证明交换、掉落或组合的先后顺序。
  - 来源：[Official developer help / documentation](https://candycrush.zendesk.com/hc/en-us/articles/360001374849-Game-Modes-Release-the-Sprinks-Gummi-Dragons)
  - 图片出处：[游戏商店/官方页面](https://play.google.com/store/apps/details?id=com.king.candycrushsaga)（原图：`https://images.loopyhop.com/gameplayatlas/78312ac2db59fc9217772498.png`）
- **梦幻家园**（Homescapes）：甜甜圈必须掉到带向下箭头的底部出口才会收集；收走现有甜甜圈后，后续甜甜圈可继续从上方进入。
  - 观察要点：系统参考图：官方商店图展示彩色三消盘面；这张图没有展示目标物掉到底部的过程。
  - 来源：[Official developer help / documentation](https://playrix.helpshift.com/hc/en/14-homescapes/faq/1085-donuts/)
  - 图片出处：[游戏商店/官方页面](https://play.google.com/store/apps/details?id=com.playrix.homescapes)（原图：`https://images.loopyhop.com/gameplayatlas/74492d292b1b622e0fcce418.png`）

**对比**

两者都让消除服务于运输；Homescapes的官方说明还明确了后续目标分批进入，使清开的通路可以重复利用。

**组合建议**

组合提案：把下落目标变成限时订单货物。不同出口对应不同客户，玩家既要在步数内送达，也要避免把货物送进错误出口。

**相关机制**：填满整行来释放空间（`matching-complete-lines`，消除与匹配）；预留掉落位置触发连续消除（`matching-gravity-cascade`，消除与匹配）；把同级物件合成更高一级（`matching-merge-three-upgrade`，消除与匹配）；凑出特定形状制造特殊块（`matching-pattern-creates-power`，消除与匹配）

**上手演练**

- 情境：一个包裹下方还有两层色块，底部只有右侧出口，剩余五步。
- 行动：玩家先清右下方一组，打开落向出口的通路。
- 结果：包裹落下一层，但仍停在最后一块支撑上。
- 下一步：下一步必须处理这个支撑，而不是去追逐远处的大消除。

**小原型**

- 范围：small；交互：solo
- 第一步：做一个固定棋盘、一个目标和一个出口，只保留消除与重力。
- 常见坑：斜向掉落和传送规则容易让路径难预测；先用直落和清楚的出口标记。
- 可观察的试玩问题：玩家会不会选择较小的消除，因为它能让目标真正前进一步？

---
