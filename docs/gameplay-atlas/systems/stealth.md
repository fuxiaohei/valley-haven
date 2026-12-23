# 潜行（stealth）

> 潜行、视线与隐蔽。

共 11 条机制。数据来自 [Gameplay Atlas](https://gameplayatlas.loopyhop.com/)，中文内容取自原站 `catalog.json`。

---

## 分级警觉与潜行绕路 · `exploration-stealth-awareness`

> 被看见并非立刻失败，警觉阶段为玩家留下处理窗口。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/exploration-stealth-awareness/
- 标签：information, timing, spatial

**规则**

在敌人的视线、听觉和巡逻路线间移动。可疑行为先累积警觉，再触发搜索或战斗；玩家可停下、遮挡视线、制造诱饵或换路，警觉反馈帮助理解哪里出了问题。

**核心循环**

1. 观察巡逻与视线
2. 选择遮挡与时机
3. 通过或制造诱饵
4. 处理警觉后继续

**设计取舍**

- 等待巡逻离开最稳，制造声音更快，却会改变后续巡逻状态。
- 发现尸体或违法动作会带来连锁后果，路线必须考虑离开时的状态。

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 警觉累积速度 | 缓慢累积允许补救，快速累积强调提前侦察。 |
| 搜索持续时间 | 长时间搜索让失误改变整段关卡，短时间搜索更便于试错。 |

**代表案例**

- **耻辱**（Dishonored）：守卫通过视线、声音等发现主角，警觉提示逐步变化；遮挡与高处路线支持避战通过。
  - 观察要点：系统参考图：观察主角从高处俯瞰巡逻区域的视角；单帧无法证明敌人的警觉等级。
  - 来源：[Official manual](https://shared.akamai.steamstatic.com/store_item_assets/steam/apps/205100/manuals/dishonored-gfw-manual-v15.pdf?t=1750785977)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/205100/)（原图：`https://images.loopyhop.com/gameplayatlas/e93f42d84a29bfe386dc1192.jpg`）
- **杀手：暗杀世界**（HITMAN World of Assassination）：伪装允许在部分区域正常行动，但能识破伪装的 NPC 或目击犯罪者仍会成为威胁；脱离视线可避免继续升级。
  - 观察要点：系统参考图：观察主角身前的人群与公共通道；画面未给出识破伪装者的完整分布。
  - 来源：[Official manual](https://www.feralinteractive.com/en/manuals/hitman/latest/linux/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1659040/)（原图：`https://images.loopyhop.com/gameplayatlas/73c3220f91557c5260741335.jpg`）

**对比**

《耻辱》突出物理遮挡与垂直路线；《杀手》还加入身份权限，站在人群中也可能是安全选择。

**组合建议**

设计提案：博物馆修复师可以合法进入展厅，但携带错误工具会引起注意；玩家通过借还工具改变可走路线。

**相关机制**：沿着阴影移动（`stealth-light-shadow`，潜行）；声源诱导（`stealth-sound-lures`，潜行）；进入藏身点再择机出来（`stealth-hiding-spots`，潜行）；预排同步行动（`stealth-synchronized-actions`，潜行）

**上手演练**

- 情境：守卫转身看向走廊，你的位置刚进入他的视线边缘。
- 行动：警觉开始上升，你立刻退到箱子后面。
- 结果：守卫失去直接视线，开始调查刚才的位置，而没有立即开战。
- 下一步：趁调查改变路线，等待新的通过窗口。

**小原型**

- 范围：medium；交互：solo
- 第一步：做一条巡逻路线、视野范围，以及平静、怀疑、追踪三个明确状态。
- 常见坑：不要一开始叠加听觉、伪装和群体警报；先保证每次状态变化有原因。
- 可观察的试玩问题：被怀疑后，玩家能否看懂警觉进度并成功采取一次补救行动。

---

## 伪装与身份权限 · `stealth-disguise-access`

> 换一身衣服，就换了一张能去不同地方的通行证。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/stealth-disguise-access/
- 标签：information, planning, risk

**规则**

区域按身份决定谁能进入、能携带什么。玩家先取得合适服装，再利用权限接近目标；特定识破者或越界行为仍会暴露身份，界面应及时解释原因。

**核心循环**

1. 辨认区域要求的身份
2. 取得合适服装
3. 避开会识破的人
4. 利用权限完成目标

**设计取舍**

- 先绕路拿权限更大的服装，还是利用现有身份走一条更窄的路线？
- 一个身份能过门却不能带武器时，要放下工具还是另找入口？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 身份覆盖范围 | 一种服装能进的区域越多，换装决策越少；权限交错会增加路线规划。 |
| 识破者密度 | 少量固定识破者能让玩家读懂规则，过密会使伪装几乎失去作用。 |

**代表案例**

- **杀手：暗杀世界**（HITMAN World of Assassination）：服装决定区域和携带物权限，特定人物仍能识破；这些规则延续自三部曲首作。
  - 观察要点：系统参考图：近距离对话中的不同服装与身份可作场景参考；本图不显示伪装权限判定。
  - 来源：[Official HITMAN (2016) manual; shared trilogy mechanics](https://www.feralinteractive.com/en/manuals/hitman/latest/linux/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1659040/)（原图：`https://images.loopyhop.com/gameplayatlas/f019d97180de1c8197340f9a.jpg`）
- **影子战术：将军之刃**（Shadow Tactics: Blades of the Shogun）：爱子可换成艺伎装扮，用伪装与交谈分散敌人注意；能力属于特定队员。
  - 观察要点：系统参考图：雪地街道上的绿色视野范围与多名守卫可见；没有显示伪装菜单或同步行动队列。
  - 来源：[Official developer store description](https://store.steampowered.com/app/418240/Shadow_Tactics_Blades_of_the_Shogun/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/418240/)（原图：`https://images.loopyhop.com/gameplayatlas/024ff7d3cf76ae02fdaec53b.jpg`）

**对比**

《杀手》让同一角色收集多种权限；《影子战术》把伪装作为团队里一个人的专长。

**组合建议**

设计提案：制服也占装备槽，带两套制服就少带一件工具，让进入路线与工具选择一起决定。

**相关机制**：探头与隔门侦察（`stealth-peeking`，潜行）；搬运与藏匿身体（`stealth-body-concealment`，潜行）；进入藏身点再择机出来（`stealth-hiding-spots`，潜行）；昏迷倒计时与看守（`stealth-knockout-window`，潜行）

**上手演练**

- 情境：仓库只准搬运工进入，办公室只准文员进入。
- 行动：你换上搬运服，从仓库拿到办公室钥匙，再回更衣室换装。
- 结果：你拿到了钥匙，但搬运服仍不能让你安全穿过办公室。
- 下一步：下一步判断换文员服是否值得多走一趟。

**小原型**

- 范围：small；交互：solo
- 第一步：做两间房、两套服装、一个门卫；用颜色说明当前身份能去哪里。
- 常见坑：先别做复杂人物记忆；必须先让玩家分清“钥匙开门”和“身份获准进入”。
- 可观察的试玩问题：让玩家解释为什么同一扇门换衣前后反应不同，并观察是否会主动规划换装顺序。

---

## 声源诱导 · `stealth-sound-lures`

> 让守卫走向你制造的声响，空出真正想走的路。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/stealth-sound-lures/
- 标签：spatial, timing, information

**规则**

投掷物或技能在某个位置发出声音，听见的守卫会调查声源并暂时改变巡逻。玩家利用这段空当通过、取物或伏击；声音范围、响应对象和调查结束时机需要可读。

**核心循环**

1. 找出挡路的守卫
2. 选择声源落点
3. 趁守卫调查行动
4. 离开或回收诱饵

**设计取舍**

- 把守卫引得很远更安全，但会不会同时惊动第二个人？
- 现在取回可重复使用的诱饵，还是先利用短暂的通路？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 听觉半径 | 范围越大越好命中目标，也越难只引开一个人。 |
| 调查停留时间 | 停留时间决定玩家能完成多长的动作链，过长会抹掉紧迫感。 |

**代表案例**

- **杀手：暗杀世界**（HITMAN World of Assassination）：硬币与遥控发声物能吸引附近人物调查，玩家可把注意力移离通路。
  - 观察要点：系统参考图：47 走入拥挤市场，可观察公共空间与人流；本图没有显示身份权限、藏匿或监控反馈。
  - 来源：[Official HITMAN (2016) manual; shared trilogy mechanics](https://www.feralinteractive.com/en/manuals/hitman/latest/linux/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1659040/)（原图：`https://images.loopyhop.com/gameplayatlas/73c3220f91557c5260741335.jpg`）
- **赏金奇兵3**（Desperados III）：赫克托的口哨能把附近守卫引向自己；站位同时决定诱导方向与自身风险。
  - 观察要点：系统参考图：峡谷、水车和楼梯构成多条接近路线；图中没有显示诱饵、绳索或藏尸操作。
  - 来源：[Community walkthrough — whistle and disguise](https://gamefaqs.gamespot.com/pc/246140-desperados-iii/faqs/78420/the-wages-of-pain)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/610370/)（原图：`https://images.loopyhop.com/gameplayatlas/e3be821fde8a8b184b959354.jpg`）

**对比**

硬币把声源放在远处；口哨把声源绑在角色身上，要求先准备好撤退或接敌位置。

**组合建议**

设计提案：借用落点选择，让石子在金属、泥土和水面上产生不同声响，玩家先读地面再投掷。

**相关机制**：分级警觉与潜行绕路（`exploration-stealth-awareness`，潜行）；沿着阴影移动（`stealth-light-shadow`，潜行）；进入藏身点再择机出来（`stealth-hiding-spots`，潜行）；预排同步行动（`stealth-synchronized-actions`，潜行）

**上手演练**

- 情境：门前有一名守卫，门右侧有一个空房间。
- 行动：你把石子扔进空房，自己留在门左侧。
- 结果：守卫转身调查，门口暂时无人注视。
- 下一步：你穿过门，决定是否还要冒险回收石子。

**小原型**

- 范围：small；交互：solo
- 第一步：做一个巡逻守卫、一个可投掷石子，以及巡逻—调查—返回三个状态。
- 常见坑：别让守卫无提示地随机无视声响；先固定谁响应、响应多久。
- 可观察的试玩问题：玩家能否在投掷前指出哪名守卫会移动，并利用空当完成一次通过？

---

## 搬运与藏匿身体 · `stealth-body-concealment`

> 放倒守卫只是前半步，还得决定把留下的证据放哪儿。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/stealth-body-concealment/
- 标签：planning, spatial, risk

**规则**

倒地人物留在场景里，其他人发现后会改变警戒。玩家可花时间拖走或放入藏匿点，但搬运时更难迅速脱身；先选处置位置，往往比先动手更重要。

**核心循环**

1. 观察其他人的巡逻
2. 选好放倒位置
3. 把身体移到遮蔽处
4. 重新检查通路

**设计取舍**

- 就地绕过身体节省时间，还是搬走以免稍后的巡逻发现？
- 近处藏点方便但会绕远出口，远处藏点是否值得更长搬运？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 搬运速度 | 速度差越大，放倒地点越重要，也越需要规划第二个人的视线。 |
| 藏匿容量 | 有限容量迫使玩家分散行动地点，而非反复堆在同一处。 |

**代表案例**

- **杀手：暗杀世界**（HITMAN World of Assassination）：可拖动失去行动能力的人，并把身体放入合适容器，降低被路人发现的风险。
  - 观察要点：系统参考图：47 走入拥挤市场，可观察公共空间与人流；本图没有显示身份权限、藏匿或监控反馈。
  - 来源：[Official HITMAN (2016) manual; shared trilogy mechanics](https://www.feralinteractive.com/en/manuals/hitman/latest/linux/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1659040/)（原图：`https://images.loopyhop.com/gameplayatlas/73c3220f91557c5260741335.jpg`）
- **赏金奇兵3**（Desperados III）：人物可把倒地守卫搬入灌木等藏匿处；任务路线需要同时安排处理身体的路径。
  - 观察要点：系统参考图：峡谷、水车和楼梯构成多条接近路线；图中没有显示诱饵、绳索或藏尸操作。
  - 来源：[Community walkthrough — mission rules](https://gamefaqs.gamespot.com/pc/246140-desperados-iii/faqs/78420/until-death-do-us-part)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/610370/)（原图：`https://images.loopyhop.com/gameplayatlas/e3be821fde8a8b184b959354.jpg`）

**对比**

《杀手》的容器形成明确收纳点；《赏金奇兵3》把搬运放进俯视视野与多角色调度中。

**组合建议**

设计提案：救援任务中，背着伤员会占满负重；必须先丢弃战利品，才能把同伴安全带走。

**相关机制**：伪装与身份权限（`stealth-disguise-access`，潜行）；昏迷倒计时与看守（`stealth-knockout-window`，潜行）；探头与隔门侦察（`stealth-peeking`，潜行）；预排同步行动（`stealth-synchronized-actions`，潜行）

**上手演练**

- 情境：守卫每隔一圈会经过楼梯，楼梯旁有一处灌木。
- 行动：你在楼梯口放倒另一名守卫，立即把他拖入灌木。
- 结果：巡逻回来时没有看到身体，但你因搬运错过了开门时机。
- 下一步：下一次先把目标引近藏点，再开始行动。

**小原型**

- 范围：small；交互：solo
- 第一步：做两名守卫、一条巡逻线、一个可拖动身体与一个藏匿区。
- 常见坑：避免身体碰撞与动画先耗尽工期；原型用一个可拖动标记验证路线成本即可。
- 可观察的试玩问题：玩家第二次尝试时，会不会先看藏点再决定在哪里放倒守卫？

---

## 预排同步行动 · `stealth-synchronized-actions`

> 先给几名队员安排动作，再一口气处理互相照应的守卫。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/stealth-synchronized-actions/
- 标签：planning, timing, spatial

**规则**

玩家为多个角色预先指定目标与动作，再用一次确认触发。同步解决相互照看的敌人，避免一人倒下时另一人报警；不同动作的行走与出手时间仍需计算。

**核心循环**

1. 找出互相照看的敌人
2. 让队员各就各位
3. 预排目标与动作
4. 同步执行后撤离

**设计取舍**

- 全员立即出手，还是让远处队员先接近再触发？
- 安排第三人解决新巡逻，还是留他处理计划失误？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 执行时间差 | 动作完成时间差越大，玩家越需要提前站位或设置延迟。 |
| 排队时是否暂停 | 暂停降低操作负担；不暂停则保留观察巡逻和快速安排的压力。 |

**代表案例**

- **赏金奇兵3**（Desperados III）：Showdown 可预排多人动作一起执行；默认会暂停，Desperado 难度不暂停。
  - 观察要点：系统参考图：峡谷、水车和楼梯构成多条接近路线；图中没有显示诱饵、绳索或藏尸操作。
  - 来源：[Official developer store description](https://store.steampowered.com/app/610370/Desperados_III/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/610370/)（原图：`https://images.loopyhop.com/gameplayatlas/e3be821fde8a8b184b959354.jpg`）
- **影子战术：将军之刃**（Shadow Tactics: Blades of the Shogun）：可预先规划整支小队的动作并一起执行，用协同解决单人难以处理的局面。
  - 观察要点：系统参考图：雪地街道上的绿色视野范围与多名守卫可见；没有显示伪装菜单或同步行动队列。
  - 来源：[Official publisher fact sheet](https://cdn.uc.assets.prezly.com/d0e80427-0899-4826-9681-0282179acf73/-/inline/no/Shadow-Tactics_-Fact-Sheet.pdf)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/418240/)（原图：`https://images.loopyhop.com/gameplayatlas/024ff7d3cf76ae02fdaec53b.jpg`）

**对比**

两者都把多人动作压缩成一次触发；《赏金奇兵3》还把规划时是否暂停作为难度选项。

**组合建议**

设计提案：潜入厨房时，一人递出餐盘引开视线，另一人同时换走文件；动作成功依赖交接时点。

**相关机制**：分级警觉与潜行绕路（`exploration-stealth-awareness`，潜行）；搬运与藏匿身体（`stealth-body-concealment`，潜行）；沿着阴影移动（`stealth-light-shadow`，潜行）；声源诱导（`stealth-sound-lures`，潜行）

**上手演练**

- 情境：两名守卫相互看着，两个队员已分别躲在他们身后。
- 行动：你分别指定击晕目标，再按下同时执行。
- 结果：两人同时倒下，没有留下看见同伴遇袭的目击者。
- 下一步：接着分配谁藏身体、谁观察下一班巡逻。

**小原型**

- 范围：medium；交互：solo
- 第一步：先做两名队员、两个固定守卫、每人一个可排队动作，再加共同执行按钮。
- 常见坑：不要一开始做长指令链；优先解释“尚未就位”和“已准备执行”的区别。
- 可观察的试玩问题：玩家能否说清失败是站位、动作耗时还是触发时机造成，而非觉得队员不听指挥？

---

## 沿着阴影移动 · `stealth-light-shadow`

> 地面上的明暗，决定哪里适合停留、哪里必须快速通过。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/stealth-light-shadow/
- 标签：spatial, timing, information

**规则**

光照改变角色被看见的难度，玩家在暗区停留、观察，再穿过亮区。可交互灯具还能改变安全路线；画面或指示器必须说明角色目前是否藏在阴影里。

**核心循环**

1. 找出亮区与暗区
2. 在暗处观察巡逻
3. 选择时机穿过亮区
4. 抵达下一处阴影

**设计取舍**

- 走短但明亮的通路，还是沿更长的暗区绕行？
- 关灯能创造安全区，但执行关灯的过程是否更危险？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 光照对发现速度的影响 | 差距过小会让明暗沦为装饰，过大则可能让暗处成为绝对安全区。 |
| 安全区间距 | 间距越大，越需要等待守卫转向，并计划中途退路。 |

**代表案例**

- **神偷**（Thief）：光照宝石反馈是否处于阴影，阴影中较不容易被发现；明暗直接参与接近路线选择。
  - 观察要点：系统参考图：第一人称视角中，室内人物与明暗区域可见。
  - 来源：[Official PC manual](https://support.na.square-enix.com/document/manual/9621/THIEF_PC_MNL_BDY_v6.2.pdf)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/239160/)（原图：`https://images.loopyhop.com/gameplayatlas/45236998e39adbee2f6b9fc9.jpg`）
- **忍者印记**（Mark of the Ninja）：角色在暗处呈黑色轮廓与红色细节，进入光照后外观改变；人物本身承担明暗反馈。
  - 观察要点：观察亮灯下的守卫与下层黑暗中的忍者剪影；光照边界直接显示可以选择的隐蔽路线。
  - 来源：[Lead designer interview — Nels Anderson](https://spellscast.wordpress.com/2012/04/16/interview-nels-anderson-on-mark-of-the-ninja/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/214560/)（原图：`https://images.loopyhop.com/gameplayatlas/e6a940e5d9faff7b0738adc4.jpg`）

**对比**

《神偷》用专门指示器传达隐蔽状态；《忍者印记》把反馈放在玩家一直注视的角色身上。

**组合建议**

设计提案：玩家的灯能发现道路标记，却也暴露位置；在开灯读路与关灯潜行之间切换。

**相关机制**：分级警觉与潜行绕路（`exploration-stealth-awareness`，潜行）；声源诱导（`stealth-sound-lures`，潜行）；进入藏身点再择机出来（`stealth-hiding-spots`，潜行）；预排同步行动（`stealth-synchronized-actions`，潜行）

**上手演练**

- 情境：走廊有两片阴影，中间亮地需要两秒才能穿过。
- 行动：你等守卫转身后，从第一片阴影跑向第二片。
- 结果：你在守卫回头前进入暗处，隐蔽标记重新亮起。
- 下一步：下一段亮地更长，需要先找能改变灯光的开关。

**小原型**

- 范围：small；交互：solo
- 第一步：用二维地图放两片暗区、一片亮区和一名转头守卫；先用区域标签计算可见性。
- 常见坑：先别追求真实光线渲染；视觉上很暗但规则判定很亮，会使玩家觉得不公平。
- 可观察的试玩问题：隐藏指示器暂时遮住后，玩家能否仅凭画面预测哪里更安全？

---

## 探头与隔门侦察 · `stealth-peeking`

> 先花一点时间看清另一侧，再决定要不要走进去。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/stealth-peeking/
- 标签：information, risk, planning

**规则**

门、拐角和墙遮住信息，玩家可停下探看，获得有限视野而不用直接进入危险区域。观察可能花行动点或时间，且未必看见全部敌人；重点是“先确认，再承诺移动”。

**核心循环**

1. 来到遮挡边缘
2. 探看另一侧
3. 判断安全路线
4. 移动或换入口

**设计取舍**

- 花一次观察确认安全，还是保留行动点直接冲过？
- 看到一名守卫就足够了吗，还是要换角度确认盲区？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 观察成本 | 成本低便于教学；成本过低且信息完全可靠时，可能变成每个门口的例行点击。 |
| 视野覆盖 | 只显示部分房间，会保留换角度与进一步侦察的价值。 |

**代表案例**

- **神偷**（Thief）：玩家可以从钥匙孔与窥视孔观察另一侧，先获取房间信息再开门进入。
  - 观察要点：系统参考图：第一人称视角中，室内人物与明暗区域可见。
  - 来源：[Official PC manual](https://support.na.square-enix.com/document/manual/9621/THIEF_PC_MNL_BDY_v6.2.pdf)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/239160/)（原图：`https://images.loopyhop.com/gameplayatlas/45236998e39adbee2f6b9fc9.jpg`）
- **隐形公司**（Invisible, Inc.）：探看是需要行动点的操作，可在移动进危险地格前扩展已知信息。
  - 观察要点：系统参考图：俯视办公室内可见倒地人物与红色警戒区域；静态图不显示探头花费、黑客过程或昏迷倒计时。
  - 来源：[Community wiki — movement and peeking](https://invisibleinc.fandom.com/wiki/Movement)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/243970/)（原图：`https://images.loopyhop.com/gameplayatlas/1d4508cee4bcfd5d3e87dfac.jpg`）

**对比**

《神偷》用第一人称孔洞限制视角；《隐形公司》把情报获取变成行动点预算的一部分。

**组合建议**

设计提案：只有亲眼探看过的门后布局才画进地图；地图保留最后观测时间，提醒巡逻可能已变化。

**相关机制**：伪装与身份权限（`stealth-disguise-access`，潜行）；搬运与藏匿身体（`stealth-body-concealment`，潜行）；进入藏身点再择机出来（`stealth-hiding-spots`，潜行）；昏迷倒计时与看守（`stealth-knockout-window`，潜行）

**上手演练**

- 情境：你站在关闭的门旁，还剩三点行动。
- 行动：花一点探看，发现守卫正朝另一边走。
- 结果：你知道现在可进入，但只剩两点，无法当场摸到远处柜子。
- 下一步：选择先进入门后掩体，下一回合再取物。

**小原型**

- 范围：small；交互：solo
- 第一步：做一个门后隐藏的房间和探看按钮；按钮揭示有限区域并扣一点行动。
- 常见坑：不要把探看做成无脑必按按钮；至少提供绕行、等待或直接进入的有效替代。
- 可观察的试玩问题：玩家会不会根据剩余行动点改变侦察选择，而不是每扇门都机械地点一次？

---

## 监控设施与控制权 · `stealth-security-network`

> 摄像头既能发现你，也能成为你看见敌人的眼睛。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/stealth-security-network/
- 标签：information, planning, economy

**规则**

设施监视一片区域，并可能记录证据或触发警戒。玩家选择绕开、破坏或接管，付出工具、资源或绕路成本；接管后的信息收益与清除记录后的补救收益应分开呈现。

**核心循环**

1. 确认监控覆盖
2. 寻找设备或控制点
3. 绕开、关闭或接管
4. 利用新的安全与情报

**设计取舍**

- 为短暂通过直接破坏摄像头，还是投入更多资源让它持续侦察？
- 已经被录下时，完成目标就走，还是绕去清除记录？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 共享控制范围 | 一个终端控制越多设备，争夺终端越有价值，也越容易成为唯一解。 |
| 接管成本 | 成本越高，玩家越要比较情报能否服务于后续路线，而非只看当前房间。 |

**代表案例**

- **杀手：暗杀世界**（HITMAN World of Assassination）：被摄像头记录后可到监控设备处清除证据；记录状态影响潜入评价。
  - 观察要点：系统参考图：47 走入拥挤市场，可观察公共空间与人流；本图没有显示身份权限、藏匿或监控反馈。
  - 来源：[Official HITMAN (2016) manual; shared trilogy mechanics](https://www.feralinteractive.com/en/manuals/hitman/latest/linux/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1659040/)（原图：`https://images.loopyhop.com/gameplayatlas/73c3220f91557c5260741335.jpg`）
- **隐形公司**（Invisible, Inc.）：摄像头属于可入侵的主机设备；取得控制后，其监视范围可提供玩家情报。
  - 观察要点：系统参考图：俯视办公室内可见倒地人物与红色警戒区域；静态图不显示探头花费、黑客过程或昏迷倒计时。
  - 来源：[Community wiki — security cameras](https://iiwiki.werp.site/mainframe_devices:security_camera)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/243970/)（原图：`https://images.loopyhop.com/gameplayatlas/1d4508cee4bcfd5d3e87dfac.jpg`）

**对比**

《杀手》强调事后清除证据；《隐形公司》强调把敌方监视能力转为己方视野。

**组合建议**

设计提案：把接管的摄像头接到条件开关，“有人经过就关灯”，让潜入者设计一小段自动掩护。

**相关机制**：伪装与身份权限（`stealth-disguise-access`，潜行）；探头与隔门侦察（`stealth-peeking`，潜行）；按物料筛选运输（`automation-item-filtering`，自动化）；分级警觉与潜行绕路（`exploration-stealth-awareness`，潜行）

**上手演练**

- 情境：摄像头盯着保险柜，远处终端能花两格电量接管它。
- 行动：你先去终端接管，再用摄像头观察门外守卫。
- 结果：保险柜附近不再被敌方监控，你也知道守卫何时离开。
- 下一步：保留剩余电量给下一房间，而不是继续接管无关设备。

**小原型**

- 范围：medium；交互：solo
- 第一步：做一台摄像头、一个开关终端与敌方/玩家两种控制状态；同一视野数据切换所有者。
- 常见坑：先别做完整黑客小游戏；让控制权变化确实改变玩家能看到什么。
- 可观察的试玩问题：玩家能否说清接管摄像头带来的新信息，并据此改变下一步路线？

---

## 进入藏身点再择机出来 · `stealth-hiding-spots`

> 柜子提供暂时安全，却把自由行动换成了等待出口时机。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/stealth-hiding-spots/
- 标签：timing, risk, information

**规则**

玩家进入柜子、箱体等专用藏身点，暂时离开普通视野判定；随后观察外界再出来。进入过程被看见是否失效、藏点是否已占用、出口能看到多少都应明确，不能让藏点成为无条件消除追踪的按钮。

**核心循环**

1. 发现可用藏身点
2. 趁无人看到时进入
3. 判断外部巡逻
4. 择机出来继续移动

**设计取舍**

- 现在躲进去等待，还是趁巡逻空当继续前进？
- 出口视野不完整时，是多等一轮还是冒险出来侦察？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 进出耗时 | 耗时越长，藏点越像预先安排的落脚处，而不是即时逃生按钮。 |
| 内部可见范围 | 视野越窄，离开时越不确定；应给声音或缝隙视线作为判断线索。 |

**代表案例**

- **杀手：暗杀世界**（HITMAN World of Assassination）：部分容器既能容纳身体，也允许 47 藏入；已有占用会限制可用空间。
  - 观察要点：系统参考图：47 走入拥挤市场，可观察公共空间与人流；本图没有显示身份权限、藏匿或监控反馈。
  - 来源：[Community wiki — trilogy rules](https://hitman.fandom.com/wiki/World_of_Assassination)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1659040/)（原图：`https://images.loopyhop.com/gameplayatlas/73c3220f91557c5260741335.jpg`）
- **神偷**（Thief）：有进入、退出以及快速冲出藏身点的独立操作，玩家选择何时离开遮蔽。
  - 观察要点：系统参考图：第一人称视角中，室内人物与明暗区域可见。
  - 来源：[Official PC manual](https://support.na.square-enix.com/document/manual/9621/THIEF_PC_MNL_BDY_v6.2.pdf)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/239160/)（原图：`https://images.loopyhop.com/gameplayatlas/45236998e39adbee2f6b9fc9.jpg`）

**对比**

《杀手》把藏身空间与身体收纳联系起来；《神偷》提供不同的离开方式。

**组合建议**

设计提案：藏身柜只有两个位置，救出的同伴会占一个；安全停靠点也成为需要分配的容量。

**相关机制**：分级警觉与潜行绕路（`exploration-stealth-awareness`，潜行）；伪装与身份权限（`stealth-disguise-access`，潜行）；沿着阴影移动（`stealth-light-shadow`，潜行）；探头与隔门侦察（`stealth-peeking`，潜行）

**上手演练**

- 情境：巡逻即将转过来，身旁有一个空柜子。
- 行动：你趁没人看到钻进去，从门缝等守卫经过。
- 结果：你暂时安全，但守卫折返前只有短暂的出口窗口。
- 下一步：等脚步远离后出来，赶到下一处遮挡。

**小原型**

- 范围：small；交互：solo
- 第一步：做一个柜子和一个往返守卫，进入后限制移动并保留一个小观察窗口。
- 常见坑：必须规定被看见钻入时会怎样；否则玩家无法理解为何这次藏住、下次却失败。
- 可观察的试玩问题：玩家会不会在出来前主动检查巡逻，而不是把柜子当作无限暂停键？

---

## 昏迷倒计时与看守 · `stealth-knockout-window`

> 没杀死的守卫会醒来，你要花人手看住他，还是赶快离开？

- 原站：https://gameplayatlas.loopyhop.com/mechanic/stealth-knockout-window/
- 标签：time, planning, risk

**规则**

非致命制服只买到有限时间，倒地目标可能恢复行动。玩家可以看守、束缚或在醒来前撤离；控制一个守卫的收益，要与占用队员、时间及工具的成本比较。

**核心循环**

1. 短暂制服目标
2. 确认剩余昏迷时间
3. 分配看守或束缚
4. 完成目标后撤离

**设计取舍**

- 留一名队员看守可以延长安全，但少一人是否拖慢开门和搬运？
- 用有限工具长期控制，还是接受几回合后守卫醒来的风险？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 恢复时长 | 越短越强调迅速推进；越长越接近永久清场，弱化看守决策。 |
| 维持控制的成本 | 需要占住队员还是消耗物品，会产生不同的队伍与物资取舍。 |

**代表案例**

- **隐形公司**（Invisible, Inc.）：拖动身体或结束回合时压制倒地守卫，可阻止其昏迷计时下降，因此会占用特工的位置。
  - 观察要点：系统参考图：俯视办公室内可见倒地人物与红色警戒区域；静态图不显示探头花费、黑客过程或昏迷倒计时。
  - 来源：[Community guide — revised for released game](https://steamcommunity.com/sharedfiles/filedetails/?id=305961756)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/243970/)（原图：`https://images.loopyhop.com/gameplayatlas/1d4508cee4bcfd5d3e87dfac.jpg`）
- **赏金奇兵3**（Desperados III）：凯特能击晕但没有捆绑用绳；需要另一名有绳索的队员处理，避免目标恢复。
  - 观察要点：系统参考图：峡谷、水车和楼梯构成多条接近路线；图中没有显示诱饵、绳索或藏尸操作。
  - 来源：[Community walkthrough — Kate and restraints](https://www.neoseeker.com/desperados-iii/walkthrough/Mission_4%3A_Higgins%E2%80%99_Estate)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/610370/)（原图：`https://images.loopyhop.com/gameplayatlas/e3be821fde8a8b184b959354.jpg`）

**对比**

《隐形公司》让控制持续占用站位；《赏金奇兵3》让后续束缚依赖队员能力搭配。

**组合建议**

设计提案：让开锁者与看守者能交接工作，倒计时迫使玩家安排谁先完成任务、谁接替看守。

**相关机制**：限时订单排序（`cooking-order-triage`，烹饪）；搬运与藏匿身体（`stealth-body-concealment`，潜行）；伪装与身份权限（`stealth-disguise-access`，潜行）；探头与隔门侦察（`stealth-peeking`，潜行）

**上手演练**

- 情境：守卫还会昏迷两回合，保险柜需要三回合才能打开。
- 行动：你让一名队员留在守卫旁压制，另一人开锁。
- 结果：倒计时停住了，但看守者无法去拿走廊里的额外战利品。
- 下一步：保险柜打开后，两人一起撤离，再决定是否冒险取额外物品。

**小原型**

- 范围：small；交互：solo
- 第一步：做两个角色、一个昏迷计数器和一个需要多回合的目标；站在旁边时暂停计数。
- 常见坑：醒来时机必须可预测；不要让计时器在玩家无法理解的动作中突然跳过。
- 可观察的试玩问题：玩家是否主动计算“任务还要多久、守卫多久会醒”，并分配看守？

---

## 安排环境事故 · `stealth-staged-accidents`

> 先读懂物件与巡逻的关系，再让环境完成最后一步。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/stealth-staged-accidents/
- 标签：planning, timing, creativity

**规则**

场景中有可触发的危险物件，目标会在某些时刻进入影响范围。玩家观察路线、准备机关并等待合适窗口；成功取决于位置和因果顺序，而不只是瞄准目标。

**核心循环**

1. 找出环境危险点
2. 确认目标经过的时机
3. 布置或接近触发位置
4. 触发后撤离

**设计取舍**

- 等待目标自然经过最稳妥，还是主动引导以节省时间？
- 危险范围里还有无关人物时，放弃本轮窗口还是换一种方法？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 可触发窗口 | 窗口越窄越像时机挑战；窗口宽时重点转向路线与准备。 |
| 危险范围可读性 | 明确作用区能让失败变成可理解的误算，而不是猜物理结果。 |

**代表案例**

- **杀手：暗杀世界**（HITMAN World of Assassination）：悬崖推落等环境行为可形成事故击杀；需要目标位于可触发位置，不能随处使用。
  - 观察要点：观察海边角色在悬崖边推人的动作；本图直接展示借落差制造事故的时机。
  - 来源：[Community wiki — staged accidents](https://hitman.fandom.com/wiki/Staged_Accident)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1659040/)（原图：`https://images.loopyhop.com/gameplayatlas/33b1a0e8621c3abac13e4ba3.jpg`）
- **赏金奇兵3**（Desperados III）：“Hazards of the Trade”任务提供马匹、火焰等环境事故机会，可结合目标路线处理指定人物。
  - 观察要点：系统参考图：峡谷、水车和楼梯构成多条接近路线；图中没有显示诱饵、绳索或藏尸操作。
  - 来源：[Community walkthrough — environmental accidents](https://gamefaqs.gamespot.com/pc/246140-desperados-iii/faqs/78420/hazards-of-the-trade)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/610370/)（原图：`https://images.loopyhop.com/gameplayatlas/e3be821fde8a8b184b959354.jpg`）

**对比**

《杀手》把事故类型接入潜入评价；《赏金奇兵3》的任务把多处危险点编排成一张路线谜题。

**组合建议**

设计提案：用推箱子改变重物落点，先把障碍推到指定位置，再等待目标经过；机关可只造成非致命阻挡。

**相关机制**：预排同步行动（`stealth-synchronized-actions`，潜行）；分级警觉与潜行绕路（`exploration-stealth-awareness`，潜行）；折叠地形连通（`puzzles-paper-folding`，解谜）；时间回拨与因果调整（`puzzles-time-scrubbing`，解谜）

**上手演练**

- 情境：吊起的货箱下是一条巡逻路，拉杆在墙后。
- 行动：你先移到拉杆旁，等目标独自走进标记区域再拉动。
- 结果：货箱落下封住通道，目标被困住，其他守卫还没赶到。
- 下一步：你趁新通路空出时取走文件并离开。

**小原型**

- 范围：small；交互：solo
- 第一步：做一个固定巡逻目标、一个拉杆和一个明确标出的落物区域；先用确定性结果。
- 常见坑：不要用不可预测的物理碰撞决定成败；先保证相同布置产生相同结果。
- 可观察的试玩问题：玩家看过一次结果后，能否准确预测调整触发时机会影响谁？

---
