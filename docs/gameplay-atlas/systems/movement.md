# 移动（movement）

> 移动技巧、滑行、摆荡与落点。

共 15 条机制。数据来自 [Gameplay Atlas](https://gameplayatlas.loopyhop.com/)，中文内容取自原站 `catalog.json`。

---

## 蹬墙跳与竖直穿越 · `exploration-wall-jump`

> 把墙从边界变成可连续借力的移动节点。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/exploration-wall-jump/
- 标签：dexterity, spatial, timing

**规则**

贴近墙面后跳离，借助另一面墙或空中调整继续上升。玩家要在墙距、危险物和落点之间规划节奏；失败通常来自方向或时机，而非缺少一把钥匙。

**核心循环**

1. 判断墙距与出口
2. 贴墙建立起跳点
3. 蹬离并调整方向
4. 接住下一面墙或平台

**设计取舍**

- 贴墙多停一会儿更容易看清路线，却可能滑向危险。
- 连续高速蹬墙更快，停在安全平台则能重新校准。

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 横向推力 | 推力大强调两墙交替，推力小允许沿同一墙反复攀升。 |
| 空中转向能力 | 转向宽松降低失误代价，惯性强则需要提前规划。 |

**代表案例**

- **超级肉肉哥**（Super Meat Boy）：角色可以在墙上滑动并蹬墙跳；高速移动与密集锯片让同一基础动作需要精确路线。
  - 观察要点：系统参考图：观察锯片与竖直墙面之间的安全缝隙；此图不展示完整跳跃轨迹。
  - 来源：[Official Steam store](https://store.steampowered.com/app/40800/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/40800/)（原图：`https://images.loopyhop.com/gameplayatlas/d006a06c36e7c9bea6eb4689.jpg`）
- **空洞骑士**（Hollow Knight）：螳螂爪获得后，贴住完全竖直的表面即可下滑并再次跳起，可连续重复。
  - 观察要点：系统参考图：观察右侧竖直墙面、平台与尖刺的关系；单帧不证明已执行蹬墙跳。
  - 来源：[Community wiki](https://hollowknight.wiki/w/Mantis_Claw)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/367520/)（原图：`https://images.loopyhop.com/gameplayatlas/2fcd99ee7267d5065d8767cb.jpg`）

**对比**

《超级肉肉哥》把蹬墙当作开局就要精通的技能；《空洞骑士》还把它作为扩展世界可达性的阶段奖励。

**组合建议**

设计提案：只允许在被玩家墨水染色的墙面蹬跳，路线选择与有限涂料分配一起决定上升路径。

**相关机制**：钩索摆荡与放手时机（`exploration-grapple-swing`，移动）；压低身体，滑过狭窄通道（`movement-low-slide`，移动）；无敌帧闪避（`combat-invulnerable-dodge`，战斗）；空中位移与补充节点（`exploration-air-action-refill`，移动）

**上手演练**

- 情境：两面墙之间有落脚台，上方的刺迫使你改变蹬墙节奏。
- 行动：你从左墙跳向右墙，在刺下方再次反向蹬出。
- 结果：高度增加，但每次转向都改变了到落脚台的距离。
- 下一步：落上平台重新观察下一段，或继续蹬墙追求更快通过。

**小原型**

- 范围：medium；交互：solo
- 第一步：先做一条双墙竖井、固定跳跃曲线和一个安全平台。
- 常见坑：贴墙判定、转向和按键宽容需要统一；先别用狭小关卡掩盖操作问题。
- 可观察的试玩问题：观察新玩家是否能连续蹬墙上升，并把失败归因到可理解的时机或方向。

---

## 空中位移与补充节点 · `exploration-air-action-refill`

> 让一次跳跃通过有限位移资源，串成一整条空中路线。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/exploration-air-action-refill/
- 标签：dexterity, planning, spatial

**规则**

空中位移只有有限次数或依赖消耗物，玩家必须在耗尽前接触补充点或安全落地。资源状态清楚反馈还剩几次修正机会，关卡通过补充点的位置塑造路线。

**核心循环**

1. 辨认落点与补充点
2. 消耗空中位移
3. 接触补充节点
4. 重新规划下一段

**设计取舍**

- 现在用掉位移纠正失误，还是留下来跨越最后的缺口？
- 直线更短，但绕到补充点可能开辟更长的连续路线。

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 可储存次数 | 多次储存允许补救，单次储存会突出节点顺序。 |
| 补充点位置 | 放在危险边缘会鼓励冒险，放在安全处则适合学习。 |

**代表案例**

- **蔚蓝**（Celeste）：基础冲刺可向八个方向发动，通常落地或接触补充水晶后恢复，头发颜色提示当前可用状态。
  - 观察要点：系统参考图：观察平台、尖刺与空中空隙；补充时机需用规则说明。
  - 来源：[Community wiki](https://en.wikipedia.org/wiki/Celeste_%28video_game%29)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/504230/)（原图：`https://images.loopyhop.com/gameplayatlas/ff80b42d646113a26b79d0d7.jpg`）
- **霓虹白客**（Neon White）：丢弃 Soul Card 可发动对应移动能力，例如 Elevate 追加跳跃、Godspeed 冲刺；路径上的卡片决定可用位移。
  - 观察要点：系统参考图：观察第一人称路线与手中卡片；截图不声称所有卡片都会恢复冲刺。
  - 来源：[Community reference](https://steamcommunity.com/sharedfiles/filedetails/?id=2847858129)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1533420/)（原图：`https://images.loopyhop.com/gameplayatlas/d3b9d796cab916a0d17e1208.jpg`）

**对比**

《蔚蓝》主要补充同一种基础能力；《霓虹白客》补给的是不同功能的卡片，还要权衡射击与丢弃。

**组合建议**

设计提案：空中快递用包裹作为一次性位移燃料；消耗越多越容易到达，但交付收入随之减少。

**相关机制**：攀爬体力与休息路线（`exploration-climbing-rest-route`，移动）；滑翔与落点选择（`exploration-gliding-descent`，移动）；钩索摆荡与放手时机（`exploration-grapple-swing`，移动）；蹬墙跳与竖直穿越（`exploration-wall-jump`，移动）

**上手演练**

- 情境：你只有一次空中冲刺，前面有两个缺口和一个补充点。
- 行动：你先斜向冲刺碰到补充点，再使用恢复的冲刺跨第二个缺口。
- 结果：补充反馈亮起，整条原本不够距离的路线变得可行。
- 下一步：在下个落脚点判断剩余次数，规划下一段空中路线。

**小原型**

- 范围：medium；交互：solo
- 第一步：做一次冲刺、一种空中补充物和一个需要连续使用两次冲刺的房间。
- 常见坑：补充必须可见可感知；玩家不知道是否恢复时，路线规划会变成猜测。
- 可观察的试玩问题：观察玩家失败后是否调整先碰哪个补充点，而不是只改变按键速度。

---

## 攀爬体力与休息路线 · `exploration-climbing-rest-route`

> 把看似连续的墙面，拆成一段段可承受的攀登。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/exploration-climbing-rest-route/
- 标签：planning, risk, spatial

**规则**

攀爬消耗体力，玩家需要选择抓点、休息处和返回路线。到达平台恢复能力后继续上升；过长的路线会导致跌落或被保险绳接住，失败惩罚依作品而定。

**核心循环**

1. 观察下一处休息点
2. 估算体力与路线
3. 连续攀爬
4. 休息或回撤调整

**设计取舍**

- 垂直直上更短，却可能找不到中途歇脚点。
- 绕路先拿体力升级，可以把难路线变成可行路线。

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 静止是否耗体力 | 停住不耗体力允许观察，持续消耗会增加即时压力。 |
| 跌落保护 | 保险绳降低重复爬升负担，可把挑战集中在路线判断。 |

**代表案例**

- **退潮**（Jusant）：玩家管理攀爬体力并使用攀登工具；双手交替抓握与保险点使路线执行成为核心内容。
  - 观察要点：观察角色的抓握位置、保险绳与右侧体力指示；恢复速度仍需参见规则。
  - 来源：[Official Steam store](https://store.steampowered.com/app/1977170/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1977170/)（原图：`https://images.loopyhop.com/gameplayatlas/47be09e81d17b512c39af10b.jpg`）
- **沙贝**（Sable）：可以攀爬大量场景表面，但受体力限制；收集 Chum Eggs 兑换体力提升，扩展可达高度。
  - 观察要点：系统参考图：观察塔楼高差与平台落点；可攀爬表面和续航须结合规则判断。
  - 来源：[Game guide / analysis](https://www.gamepur.com/guides/how-to-increase-your-stamina-in-sable)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/757310/)（原图：`https://images.loopyhop.com/gameplayatlas/dbc2c625fae985dd0f244a05.jpg`）

**对比**

《退潮》聚焦每一步的攀登操作与保护；《沙贝》把体力当作开放世界探索半径的限制。

**组合建议**

设计提案：登山采样时，样本重量降低攀爬续航；玩家要决定先卸货还是继续挑战高处稀有样本。

**相关机制**：空中位移与补充节点（`exploration-air-action-refill`，移动）；滑翔与落点选择（`exploration-gliding-descent`，移动）；让角色和手中物件一起通过障碍（`movement-carry-object`，移动）；主动下砸，改变落地结果（`movement-downward-slam`，移动）

**上手演练**

- 情境：你有一条有限体力槽，直上很短，右侧绕路却有休息台。
- 行动：你先横移到休息台，恢复后再爬最后一段。
- 结果：总路程更长，但每一段都没有耗尽体力。
- 下一步：从新的休息点判断下一处抓点和退路。

**小原型**

- 范围：medium；交互：solo
- 第一步：用二维墙面、固定体力消耗和三个休息台验证路线选择。
- 常见坑：自由攀爬动画、任意表面识别和保险绳物理会迅速扩大范围。
- 可观察的试玩问题：让玩家在两条路线间选择，检查他们是否真的把休息点纳入计划。

---

## 钩索摆荡与放手时机 · `exploration-grapple-swing`

> 选锚点、积累速度、适时放手，把空间变成运动路线。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/exploration-grapple-swing/
- 标签：dexterity, spatial, timing

**规则**

向可连接表面发射钩索，利用绳长和重力摆荡，再在合适时机脱离。目标不是只到达锚点，而是借由锚点获得位置和速度；落点与下个连接点共同决定最佳放手时机。

**核心循环**

1. 选取锚点
2. 连接并形成摆弧
3. 调整方向与速度
4. 放手衔接下一动作

**设计取舍**

- 近处锚点可靠，远处锚点可能带来更高速度。
- 晚放手能获得高度，早放手可能保留更好的前进方向。

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 可挂接范围 | 任意表面更自由，指定挂点更容易控制关卡节奏。 |
| 动量保留 | 保留更多速度鼓励高手连续摆荡，强制减速则方便落点控制。 |

**代表案例**

- **泰坦陨落2**（Titanfall 2）：多人模式的 Grapple 战术能力可连接地形并影响摆荡方向，熟练玩家可用 slingshot 技巧加速穿越。
  - 观察要点：系统参考图：观察高低差与可连接建筑；截图可能来自战役，钩索案例特指多人模式。
  - 来源：[Community wiki](https://titanfall.wiki.gg/wiki/Grapple)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1237970/)（原图：`https://images.loopyhop.com/gameplayatlas/4ca4dafa02f15a442e13b945.jpg`）
- **消逝的光芒2：人与仁之战**（Dying Light 2 Stay Human）：钩索用于连接建筑表面后摆荡，接入跳跃、屋顶跑酷和其他移动工具，而非单纯直线拉到目的地。
  - 观察要点：系统参考图：观察楼间距离和上方挂接空间；具体挂接点与动作过程未由单帧证明。
  - 来源：[Community wiki](https://dyinglight.wiki.gg/wiki/Nightrunner_Tools)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/534380/)（原图：`https://images.loopyhop.com/gameplayatlas/78c714971168cabaa73d336b.jpg`）

**对比**

《泰坦陨落2》把钩索放进高速竞技移动；《消逝的光芒2》将其连接到开放城市中的持续跑酷路线。

**组合建议**

设计提案：玩家先搭建少量永久锚点，再进行限时运输；前期选址直接决定后期摆荡路线。

**相关机制**：蹬墙跳与竖直穿越（`exploration-wall-jump`，移动）；压低身体，滑过狭窄通道（`movement-low-slide`，移动）；无敌帧闪避（`combat-invulnerable-dodge`，战斗）；空中位移与补充节点（`exploration-air-action-refill`，移动）

**上手演练**

- 情境：峡谷对面有平台，中间上方有一个可连接的锚点。
- 行动：你挂上锚点摆向前方，在速度方向指向平台时松开。
- 结果：角色带着速度飞出；松手过早或过晚都会改变落点。
- 下一步：落稳后寻找下一个锚点，再决定需要的高度和速度。

**小原型**

- 范围：large；交互：solo
- 第一步：先做二维单绳、固定锚点和一个落点目标，屏幕显示预测轨迹辅助调试。
- 常见坑：绳长、碰撞、镜头与速度互相影响；动态锚点和绳索绕障会额外增加难度。
- 可观察的试玩问题：观察玩家能否通过调整松手时机稳定落地，并能判断失误方向。

---

## 滑翔与落点选择 · `exploration-gliding-descent`

> 把高度兑换成水平距离，并在途中寻找续航机会。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/exploration-gliding-descent/
- 标签：spatial, planning, discovery

**规则**

从高处展开滑翔或缓降能力，控制方向并预测落点。高度通常会逐渐损失，有些作品加入体力与上升气流；玩家需要在路线长度、目标高度和补给点之间取舍。

**核心循环**

1. 选择起跳高点
2. 展开滑翔
3. 修正方向或借上升气流
4. 安全落地继续探索

**设计取舍**

- 直接飞向目标，还是绕到能延长航程的气流？
- 更高起点能延长距离，但爬上去本身也有成本。

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 下降速度 | 下降慢更适合观景与探索，下降快更重视起跳判断。 |
| 空中恢复来源 | 固定气流能组织路线，随机气流则增加临场调整。 |

**代表案例**

- **沙贝**（Sable）：滑翔气泡让角色从高处缓降，降低探索高地后的下落压力；它与地面悬浮摩托是不同移动方式。
  - 观察要点：系统参考图：观察高塔与下方落点；画面未展示滑翔气泡。
  - 来源：[Game guide / analysis](https://www.thesixthaxis.com/2021/09/22/sable-review-xbox-pc/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/757310/)（原图：`https://images.loopyhop.com/gameplayatlas/dbc2c625fae985dd0f244a05.jpg`）
- **消逝的光芒2：人与仁之战**（Dying Light 2 Stay Human）：滑翔伞受体力约束，风口能提供升力并补充体力，使城市中存在可串联的空中路线。
  - 观察要点：系统参考图：俯瞰屋顶高差与开放落点；画面展示空中跑酷场景，不作为滑翔伞操作证明。
  - 来源：[Community wiki](https://dyinglight.wiki.gg/wiki/Nightrunner_Tools)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/534380/)（原图：`https://images.loopyhop.com/gameplayatlas/78c714971168cabaa73d336b.jpg`）

**对比**

《沙贝》侧重安全缓降与自由观察；《消逝的光芒2》通过体力与风口把滑翔做成续航规划。

**组合建议**

设计提案：高空采集物只能在滑翔时拾取，收集后增加下降速度，让贪多直接改变返航落点。

**相关机制**：空中位移与补充节点（`exploration-air-action-refill`，移动）；攀爬体力与休息路线（`exploration-climbing-rest-route`，移动）；让角色和手中物件一起通过障碍（`movement-carry-object`，移动）；等平台到位，再接续下一跳（`movement-moving-platform`，移动）

**上手演练**

- 情境：从塔顶能看到目的地，但中间一座低山可能挡住下降路线。
- 行动：你选择先绕向上升气流，获得高度后再飞向目标。
- 结果：飞行时间增加，却保留了跨过山脊所需的高度。
- 下一步：看当前高度选择继续前进，或提前在安全地点降落。

**小原型**

- 范围：medium；交互：solo
- 第一步：做固定下沉速度、方向控制、一处上升气流和三个不同高度的落点。
- 常见坑：先让高度损失容易估计；过强惯性和复杂风场会让新玩家无法判断距离。
- 可观察的试玩问题：起飞前请玩家指出预计落点，观察实际结果与其预期是否接近。

---

## 按住多久，决定跳多高 · `movement-variable-jump`

> 同一个跳跃键，轻点过矮坎，长按够高台。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/movement-variable-jump/
- 标签：timing, precision, dexterity

**规则**

起跳后的一小段时间内，继续按住跳跃键会延长上升，提前松手则更早下落。玩家要根据头顶障碍和目标高度决定松手时机；每次落地都重新获得调整下一跳的机会。

**核心循环**

1. 观察顶棚与落点
2. 按下跳跃
3. 选择松手时机
4. 落地后调整下一跳

**设计取舍**

- 头顶很低，是提前松手小跳，还是等走出顶棚再高跳？
- 高处奖励需要更长滞空，要不要放弃奖励，早点落回安全地面？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 长按生效窗口 | 窗口越长，高低跳区别越大，但按键时长也更难预测。 |
| 松手后的减速 | 减速越明显，低跳越干脆；过于突然会让动作显得生硬。 |

**代表案例**

- **蔚蓝**（Celeste）：跳跃按键的持续状态参与上升速度控制；玩家可以用短跳避开顶棚，或长按取得更高的弧线。这里只拆解跳高控制，不包含冲刺补充。
  - 观察要点：系统参考图：平台和尖刺给出落点背景；单帧不能证明按键时长与跳高的关系。
  - 来源：[Developer-released player source](https://github.com/NoelFB/Celeste/blob/master/Source/Player/Player.cs)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/504230/)（原图：`https://images.loopyhop.com/gameplayatlas/ff80b42d646113a26b79d0d7.jpg`）
- **Canabalt**（Canabalt）：原版作者说明，按住跳跃更久会跳得更高，且可持续按住的有效时间随跑速调整。Steam 图仅作该游戏的场景参考。
  - 观察要点：系统参考图：角色在屋顶上奔跑，前方可见障碍物与间隙。
  - 来源：[Developer postmortem — Adam Saltsman](https://www.gamedeveloper.com/design/tuning-canabalt)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/358960/)（原图：`https://images.loopyhop.com/gameplayatlas/0c251d2c7276d5ecbffb1caa.jpg`）

**对比**

《蔚蓝》让玩家在可停留的平台间调整跳高；《Canabalt》的角色持续前进，还要让按键时长适应不断变化的跑速。

**组合建议**

设计提案：在两面墙间放低矮横梁，玩家蹬墙后用短按避梁，用长按抵达下一块落脚处。

**相关机制**：自动前进中选择动作时机（`movement-auto-forward`，移动）；钩索摆荡与放手时机（`exploration-grapple-swing`，移动）；蹬墙跳与竖直穿越（`exploration-wall-jump`，移动）；压低身体，滑过狭窄通道（`movement-low-slide`，移动）

**上手演练**

- 情境：教学示例：左边矮坎高 1 格，右边高台高 3 格，矮坎上方有顶棚。
- 行动：你先轻点跳跃过矮坎，离开顶棚后再长按跳跃。
- 结果：第一跳没有撞头，第二跳升到高台边缘。
- 下一步：下一个平台更窄，你需要重新选择松手时机，而非一直长按。

**小原型**

- 范围：small；交互：solo
- 第一步：做一间房，放一处低顶棚和两种高度的平台；仅实现轻点与长按两种可明显区分的跳高。
- 常见坑：如果最高点几乎相同，玩家会把差别误认成随机误差；先把两种弧线拉开。
- 可观察的试玩问题：让 5 位新玩家各过两次房间，检查第二次是否主动短按过低顶棚、长按上高台。

---

## 切换快慢，控制跨越与落点 · `movement-run-walk-control`

> 跑得快能跨远处，走得慢才容易对准窄路。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/movement-run-walk-control/
- 标签：precision, timing, risk

**规则**

玩家能在较快和较慢的移动状态之间切换。快移动扩大横向跨越距离，却缩短接近危险时的反应时间；慢移动让边缘和窄落点更容易对准，玩家要在同一段路上反复改变速度。

**核心循环**

1. 判断路面宽度与间隙
2. 选择跑或走
3. 通过宽缝或窄路
4. 为下个障碍调整速度

**设计取舍**

- 宽坑前要不要提速，还是先慢走到更靠近边缘的位置？
- 落点附近有陷阱，继续跑能赶时间，但是否先切慢速确认安全？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 快慢速度差 | 差距越大，切换的价值越清楚，但窄路上误用快跑的代价也更大。 |
| 速度切换的过渡时间 | 立即变化便于精确调整，缓慢变化则要求更早判断下一处障碍。 |

**代表案例**

- **超级肉肉哥**（Super Meat Boy）：独立的奔跑输入与跳跃配合，帮助角色跨越更大的空隙；玩家可以根据落点决定是否持续按住奔跑。
  - 观察要点：系统参考图：平台与锯片提供移动环境；静态图不能区分快跑与慢走。
  - 来源：[Community controls reference](https://strategywiki.org/wiki/Super_Meat_Boy/Controls)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/40800/)（原图：`https://images.loopyhop.com/gameplayatlas/d006a06c36e7c9bea6eb4689.jpg`）
- **洞穴探险2**（Spelunky 2）：玩家可以切换跑与走，也能更改默认移动方式。窄平台和陷阱使得临近边缘时改变速度成为具体操作选择。
  - 观察要点：系统参考图：多层平台与陷阱是选择移动速度的环境；截图不显示切换过程。
  - 来源：[Community walkthrough — controls](https://gamefaqs.gamespot.com/ps4/226260-spelunky-2/faqs/78666/how-to-play)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/418530/)（原图：`https://images.loopyhop.com/gameplayatlas/e8efbcf900521efadc279a78.jpg`）

**对比**

《超级食肉男孩》的快跑主要服务连续跨越挑战；《洞穴探险2》还要求玩家结合陷阱、可拾物和未知地形判断何时放慢。

**组合建议**

设计提案：随机拼接宽坑与带陷阱的窄路，入口先展示一小段前路，让玩家边观察边切换快慢，而非全程按住奔跑。

**相关机制**：自动前进中选择动作时机（`movement-auto-forward`，移动）；主动下砸，改变落地结果（`movement-downward-slam`，移动）；抓住边沿，决定上去还是松手（`movement-ledge-catch`，移动）；失败后立刻重试同一小段（`movement-short-retry`，移动）

**上手演练**

- 情境：教学示例：前半段是 4 格宽坑，落点后紧接一条 1 格宽的安全路。
- 行动：你先跑跳过坑，接近落点时切换慢速。
- 结果：横向距离足够，落地后也没有继续冲向路边的危险。
- 下一步：下一处间隙更短，可以继续慢速通过，或为更远的支路重新加速。

**小原型**

- 范围：small；交互：solo
- 第一步：制作一条 20 格长的测试路：宽坑、窄落点、贴边陷阱各一处，只提供跑走切换和跳跃。
- 常见坑：如果快跑能无代价解决所有障碍，慢走按钮就没有选择价值。
- 可观察的试玩问题：记录每段采用的速度；确认同一位玩家会主动在宽坑前提速、窄路前降速。

---

## 把可踩目标当作下一次起跳点 · `movement-target-bounce`

> 危险目标也能变成踏脚石，但必须从正确方向命中。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/movement-target-bounce/
- 标签：timing, precision, spatial

**规则**

角色从上方向下命中允许借力的目标，就会获得新的向上运动。玩家要对准接触位置，并在弹起后马上规划下一落点；碰到目标的侧面或落空，通常无法获得同样的借力。

**核心循环**

1. 寻找可借力目标
2. 从上方对准接触
3. 借弹起改变高度
4. 接续落点或下一目标

**设计取舍**

- 绕到安全地面，还是冒险借移动敌人跳上更高的平台？
- 弹起后直达出口，还是再踩一次拿到旁边的奖励？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 有效接触范围 | 范围越宽越容易读懂借力，越窄越强调对准和时机。 |
| 弹起高度 | 高度决定能连接哪些落点，也决定失败后是否仍有修正空间。 |

**代表案例**

- **空洞骑士**（Hollow Knight）：角色在空中向下挥动骨钉，命中敌人、尖刺或部分可交互物体后能向上反弹；玩家主动选择下劈时机。
  - 观察要点：系统参考图：障碍与空中空间提供借力路线背景；此图不证明一次下劈反弹。
  - 来源：[Community wiki — Nail](https://hollowknight.wiki/w/Nail)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/367520/)（原图：`https://images.loopyhop.com/gameplayatlas/2fcd99ee7267d5065d8767cb.jpg`）
- **洞穴探险2**（Spelunky 2）：从上方踩中部分敌人会弹起；玩家可借蝙蝠或蜘蛛等目标抵达原本够不到的台沿，同时必须避开危险接触方向。
  - 观察要点：系统参考图：平台与敌人属于借力场景背景；单帧不展示踩中后的轨迹。
  - 来源：[Community guide — Enemy Bounce](https://steamcommunity.com/sharedfiles/filedetails/?id=2257439795)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/418530/)（原图：`https://images.loopyhop.com/gameplayatlas/e8efbcf900521efadc279a78.jpg`）

**对比**

《空洞骑士》要求按下攻击并让骨钉命中目标；《洞穴探险2》主要让脚底从上方接触敌人。相同的上升反馈来自不同的操作门槛。

**组合建议**

设计提案：敌人先显示下一拍将移动的位置，玩家判断它会不会进入可踩范围，再决定用它跳过深坑。

**相关机制**：钩索摆荡与放手时机（`exploration-grapple-swing`，移动）；蹬墙跳与竖直穿越（`exploration-wall-jump`，移动）；自动前进中选择动作时机（`movement-auto-forward`，移动）；让角色和手中物件一起通过障碍（`movement-carry-object`，移动）

**上手演练**

- 情境：教学示例：出口高出普通跳跃 1 格，一只慢速飞行目标从坑上经过。
- 行动：你等目标接近出口一侧，再跳到它上方并向下命中。
- 结果：角色弹起，获得足够高度到达出口台沿。
- 下一步：另一个目标正向奖励移动，你可以继续借力，也可以先落地。

**小原型**

- 范围：small；交互：solo
- 第一步：用一个匀速移动圆形目标、一个深坑和一个高台，只实现顶部接触反弹；先不加复杂战斗。
- 常见坑：如果侧面和顶部接触反馈不一致却没有清楚提示，玩家会觉得借力随机。
- 可观察的试玩问题：观察玩家是否能在第二次尝试前指出应该等目标移动到哪里，以及应该从哪侧接近。

---

## 等平台到位，再接续下一跳 · `movement-moving-platform`

> 落脚处会移动，什么时候上去和离开都要判断。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/movement-moving-platform/
- 标签：timing, spatial, planning

**规则**

平台按可观察的路线移动，或在玩家登上后启动。玩家需要先选上台时机，再利用平台接近目的地；跳出时平台与目标的相对位置决定能否落稳，等待也可能暴露于危险。

**核心循环**

1. 观察平台路线
2. 抓住上台时机
3. 随平台接近落点
4. 跳出并衔接下一段

**设计取舍**

- 现在勉强够得到平台，还是等它靠近再上去？
- 在平台到顶前提早跳走，还是等距离最短但危险更近的时候？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 移动周期与停留 | 停留时间越长越容易上台；不停移动更强调提前判断。 |
| 平台与目标的间距 | 最近距离决定基本可达性，沿途间距变化决定提前跳走是否值得。 |

**代表案例**

- **蔚蓝**（Celeste）：拉索平台在被踩上或抓住后快速向另一端移动，再慢慢返回。玩家既选择何时启动，也选择途中何时离开。
  - 观察要点：系统参考图：平台与空隙提供穿越背景；此图不能确认平台的移动方向或周期。
  - 来源：[Community wiki — Traffic Light Blocks](https://celestegame.fandom.com/wiki/Objects)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/504230/)（原图：`https://images.loopyhop.com/gameplayatlas/ff80b42d646113a26b79d0d7.jpg`）
- **传送门2**（Portal 2）：移动支架可以在轨道上运送玩家跨越危险区域；玩家需要结合开关、平台位置和目标平台安排上落。
  - 观察要点：系统参考图：测试室展示平台与装置环境；截图不用于证明移动支架的完整运行。
  - 来源：[Community wiki — Unstationary Scaffold](https://theportalwiki.com/wiki/Unstationary_Scaffold)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/620/)（原图：`https://images.loopyhop.com/gameplayatlas/90208b507794e4ad17e2a940.jpg`）

**对比**

《蔚蓝》的拉索平台由登台动作直接触发，强调快速接续；《传送门2》的移动支架更常与测试室机关和通路安排一起使用。

**组合建议**

设计提案：用光束供能的平台只在光路接通时前进；玩家先调好光路，再决定在哪一站离开平台切换线路。

**相关机制**：空中位移与补充节点（`exploration-air-action-refill`，移动）；攀爬体力与休息路线（`exploration-climbing-rest-route`，移动）；滑翔与落点选择（`exploration-gliding-descent`，移动）；钩索摆荡与放手时机（`exploration-grapple-swing`，移动）

**上手演练**

- 情境：教学示例：平台在两端之间往返，右侧高台只在它靠右时能跳到。
- 行动：你等平台回到左端再登上，接近右端时起跳。
- 结果：角色落上高台，平台继续返回，原来的退路暂时变远。
- 下一步：前面奖励需要另一段移动平台，你得重新观察它的周期。

**小原型**

- 范围：small；交互：solo
- 第一步：只做一块两点往返的平台、两个固定落点和一处危险，显示清楚的行进轨迹。
- 常见坑：角色站在平台上抖动或被错误甩走会掩盖选择本身，先保证承载与离开规则稳定。
- 可观察的试玩问题：检查玩家能否在不试跳的情况下指出下一个上台窗口，以及哪一段最适合离开。

---

## 自动前进中选择动作时机 · `movement-auto-forward`

> 方向已经确定，你只负责在对的时间跳、滑或出手。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/movement-auto-forward/
- 标签：timing, dexterity, precision

**规则**

角色持续向前移动，玩家不能靠停在原地消除压力。前方障碍以可辨认的顺序出现，玩家根据距离和速度选择动作时机；成功通过后马上读取下一组障碍，失误则结束或退回一段。

**核心循环**

1. 读取即将接近的障碍
2. 选择动作和触发时机
3. 通过或碰撞
4. 继续读取下一组

**设计取舍**

- 提前跳更稳，但会不会太早落进后面的空隙？
- 为奖励使用更冒险的动作时机，还是只保证通过主路线？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 前方可见时间 | 可见时间越长越能计划动作序列；太短则容易变成记忆障碍位置。 |
| 动作种类 | 单一跳跃强调时机，多种动作加入识别与切换，但也增加输入负担。 |

**代表案例**

- **Canabalt**（Canabalt）：角色自动向前跑，作者通过逐渐加速、屋顶间隙与可撞到的障碍调整压力；玩家主要控制跳跃时机和按住时长。规则来源讨论原版。
  - 观察要点：系统参考图：角色在屋顶上奔跑，前方可见障碍物与间隙。
  - 来源：[Developer postmortem — Adam Saltsman](https://www.gamedeveloper.com/design/tuning-canabalt)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/358960/)（原图：`https://images.loopyhop.com/gameplayatlas/0c251d2c7276d5ecbffb1caa.jpg`）
- **BIT.TRIP RUNNER**（BIT.TRIP RUNNER）：角色自动向右奔跑，玩家按障碍要求执行跳跃、滑行或踢击；预设关卡让反复尝试逐渐形成动作顺序。
  - 观察要点：系统参考图：侧视场景中可见奔跑角色、障碍物与平台。
  - 来源：[Community wiki — BIT.TRIP RUNNER](https://bittrip.fandom.com/wiki/BIT.TRIP_RUNNER)
  - 图片出处：[游戏商店/官方页面](https://www.gog.com/en/game/bittrip_runner)（原图：`https://images.loopyhop.com/gameplayatlas/58b411a0d455cd755382035f.jpg`）

**对比**

《Canabalt》把主要操作收束为跳跃，在变化的屋顶和跑速中判断时机；《BIT.TRIP RUNNER》用预设障碍序列要求切换跳、滑、踢等动作。

**组合建议**

设计提案：自动前进的角色每经过一扇门就面对一个提前亮起的攻击提示，玩家选择跳过低扫或滑过高射线。

**相关机制**：按住多久，决定跳多高（`movement-variable-jump`，移动）；钩索摆荡与放手时机（`exploration-grapple-swing`，移动）；蹬墙跳与竖直穿越（`exploration-wall-jump`，移动）；压低身体，滑过狭窄通道（`movement-low-slide`，移动）

**上手演练**

- 情境：教学示例：角色每秒前进 3 格，前方依次出现矮箱、低梁和深坑。
- 行动：你先跳箱，落地后滑过低梁，再等接近坑边才起跳。
- 结果：三个动作连续完成，角色没有停下，下一组障碍已经进入视野。
- 下一步：下一组奖励更高，要决定是否改变起跳时机去拿。

**小原型**

- 范围：small；交互：solo
- 第一步：制作 20 秒固定速度路线，只放三种容易辨认的障碍；先用两个按键完成跳与滑。
- 常见坑：不要一开始同时随机速度、间距与障碍类型，否则失败原因难以读懂。
- 可观察的试玩问题：观察连续失败是否集中在看不清下一障碍的位置；玩家应能说出自己按早了、按晚了还是选错动作。

---

## 失败后立刻重试同一小段 · `movement-short-retry`

> 把失败变成一次有用的练习，下一次只改一个动作。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/movement-short-retry/
- 标签：precision, timing, information

**规则**

挑战被切成较短的动作段，失败后迅速回到这一段的起点，已经通过的前段不必重做。玩家利用刚看到的失败位置调整起跳或移动时机；当连续动作终于接上，就进入下一段新挑战。

**核心循环**

1. 尝试短动作段
2. 看到失败位置
3. 迅速回到段落起点
4. 修改一个动作再试
5. 通过后进入新段

**设计取舍**

- 刚才撞上顶棚，这次提前松手，还是改变起跳位置？
- 继续使用接近成功的路线，还是换一条更稳但更慢的走法？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 重试段长度 | 短段方便把失败归因到一个动作，长段更强调动作的连续稳定性。 |
| 失败到可操作的等待 | 等待越短越容易保留刚才的动作记忆；过短而缺乏失败提示也可能让原因不清楚。 |

**代表案例**

- **蔚蓝**（Celeste）：官方说明强调快速复活；房间式挑战让玩家反复修正同一小段跳跃、攀附与冲刺顺序，而不必每次重走整座山。
  - 观察要点：系统参考图：展示一段平台挑战的空间；复活速度和重置范围需要规则来源确认。
  - 来源：[Official developer game page](https://exok.com/games/celeste/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/504230/)（原图：`https://images.loopyhop.com/gameplayatlas/ff80b42d646113a26b79d0d7.jpg`）
- **超级肉肉哥**（Super Meat Boy）：制作成员的访谈将短关卡与即时复活并列说明；玩家在失败后快速重做这一小关，逐步修正避开危险的动作。
  - 观察要点：系统参考图：锯片与平台说明挑战背景；单帧不能展示重试间隔。
  - 来源：[Production-team interview — Jordan Fehr](https://www.gamedeveloper.com/game-platforms/interview-i-super-meat-boy-i-s-silly-take-on-classic-platformers)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/40800/)（原图：`https://images.loopyhop.com/gameplayatlas/d006a06c36e7c9bea6eb4689.jpg`）

**对比**

《蔚蓝》把重试放在连续旅途中的小房间里；《超级食肉男孩》更常把一次重试对应到独立短关卡。两者都让学习留在玩家身上，而非依靠每次失败加属性。

**组合建议**

设计提案：每个短房间只加入一种新障碍规则，失败后保留上一次碰撞位置的短暂标记，帮助玩家提出并验证下一种走法。

**相关机制**：自动前进中选择动作时机（`movement-auto-forward`，移动）；切换快慢，控制跨越与落点（`movement-run-walk-control`，移动）；把可踩目标当作下一次起跳点（`movement-target-bounce`，移动）；按住多久，决定跳多高（`movement-variable-jump`，移动）

**上手演练**

- 情境：教学示例：一段 8 秒路线包含两次跳跃，第二次起跳太晚会撞锯片。
- 行动：第一次失败后，你在段落起点立刻重试，只把第二次起跳提前。
- 结果：这次通过锯片，失败位置成为可用的信息。
- 下一步：下一间房移动了落点，你需要形成新的动作顺序。

**小原型**

- 范围：small；交互：solo
- 第一步：做三间各 5—10 秒可通过的房间，失败后约半秒恢复操作，并保留清晰的碰撞反馈。
- 常见坑：重试太快不等于可读性好；隐藏陷阱或不稳定的重置位置仍会让玩家无法学习。
- 可观察的试玩问题：连续记录五次尝试，检查玩家是否改变失败附近的动作，而不是每次从头盲按。

---

## 抓住边沿，决定上去还是松手 · `movement-ledge-catch`

> 没跳到台面也能抓住边缘，把一次坠落变成新的选择。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/movement-ledge-catch/
- 标签：spatial, precision, risk

**规则**

角色靠近可抓的台沿时进入悬挂状态，暂停直接下坠。玩家可以上翻、跳离或松手到下方；这条玩法关注边缘处的一次停顿与转移，不是沿整面墙持续消耗体力攀爬。

**核心循环**

1. 朝可抓台沿移动
2. 抓住并稳定位置
3. 观察台上与下方
4. 上翻、跳离或松手

**设计取舍**

- 台上有危险，是马上上翻，还是先挂住观察？
- 下方有较低落点，松手绕行是否比继续往上更稳？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 抓边判定宽容度 | 更宽的判定能挽救差一点的跳跃；过宽会让距离判断失去意义。 |
| 悬挂后的可用动作 | 只允许上翻会减少选择；加入松手或跳离可以形成向上与向下的路线。 |

**代表案例**

- **洞穴探险2**（Spelunky 2）：跳向台沿可以进入悬挂，随后跳上台面或按下加跳跃松手；抓住边缘还可中断危险的长距离下坠。
  - 观察要点：系统参考图：层叠平台给出抓边位置的背景；截图不能确认抓边输入或悬挂状态。
  - 来源：[Community walkthrough — ledge controls](https://gamefaqs.gamespot.com/ps4/226260-spelunky-2/faqs/78666/how-to-play)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/418530/)（原图：`https://images.loopyhop.com/gameplayatlas/e8efbcf900521efadc279a78.jpg`）
- **消逝的光芒2：人与仁之战**（Dying Light 2 Stay Human）：建筑台沿构成可抓取的穿越点，抓取后衔接上翻与其他移动。官方跑酷更新包含抓边修复和保持动作动量的调整。
  - 观察要点：系统参考图：建筑高差提供抓边穿越背景；未把画面认定为一次成功抓边。
  - 来源：[Official Techland parkour update](https://outpost.dyinglightgame.com/news/update-1-11)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/534380/)（原图：`https://images.loopyhop.com/gameplayatlas/78c714971168cabaa73d336b.jpg`）

**对比**

《洞穴探险2》用明确的悬挂、上跳与松手输入形成离散选择；《消逝的光芒2》把抓边放进连续的第一人称建筑穿越。

**组合建议**

设计提案：高台上的守卫提前亮出攻击范围，玩家先抓住边沿，再决定等攻击过去上翻，或松手走下层。

**相关机制**：攀爬体力与休息路线（`exploration-climbing-rest-route`，移动）；让角色和手中物件一起通过障碍（`movement-carry-object`，移动）；主动下砸，改变落地结果（`movement-downward-slam`，移动）；切换快慢，控制跨越与落点（`movement-run-walk-control`，移动）

**上手演练**

- 情境：教学示例：你差半格够不到高台顶部，但手能够到边沿；下面另有一小块安全平台。
- 行动：你抓住边沿，看到上方障碍正经过，暂时不往上翻。
- 结果：下坠被中断，你有机会看清两条可选路线。
- 下一步：障碍移开后可以上翻，也可以松手落到下层继续绕行。

**小原型**

- 范围：small；交互：solo
- 第一步：制作三个高度不同的台沿，只做接近抓边、上翻和松手三种状态，给出明确的可抓边缘样式。
- 常见坑：自动抓边如果发生在玩家想下落时，会像输入失灵；需要明确的松手与禁止抓取条件。
- 可观察的试玩问题：让玩家先上台再下到低层，检查是否能主动使用松手，而不是反复跳离边缘碰运气。

---

## 压低身体，滑过狭窄通道 · `movement-low-slide`

> 利用已有速度穿过低处空间，出口还要留好落脚位置。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/movement-low-slide/
- 标签：timing, spatial, dexterity

**规则**

角色在移动中进入更低的姿态，得以从站立时过不去的障碍下方通过。滑行距离受进入速度和阻力影响，玩家要选择开始的位置，并在空间足够时恢复站立；不是只换一个蹲姿动画。

**核心循环**

1. 判断低通道长度
2. 取得合适速度
3. 在入口前压低滑行
4. 穿出后恢复或接动作

**设计取舍**

- 通道很长，先加速再滑，还是改走更高但更安全的路线？
- 出口紧接深坑，应该晚一点开始滑，还是提前减速保留停步距离？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 滑行阻力 | 阻力越小越能保持速度，但出口附近更容易冲过安全区。 |
| 低姿高度与恢复空间 | 尺寸差决定哪些通道可用，恢复空间检查决定是否会卡住或穿过顶棚。 |

**代表案例**

- **泰坦陨落2**（Titanfall 2）：在冲刺中按蹲伏可进入滑行，并获得短暂速度增益；滑行成为连接地面移动与后续动作的一环。
  - 观察要点：系统参考图：建筑与高差提供移动环境；此图没有用于确认滑行姿态或碰撞高度。
  - 来源：[Developer interview — Respawn movement controls](https://www.gamedeveloper.com/design/designer-interview-getting-i-titanfall-i-s-controls-just-right)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1237970/)（原图：`https://images.loopyhop.com/gameplayatlas/4ca4dafa02f15a442e13b945.jpg`）
- **消逝的光芒2：人与仁之战**（Dying Light 2 Stay Human）：滑行用于跑酷中的低姿通过，并可衔接其他动作；官方更新明确修复过滑进桌子与沙发间后卡住的问题。
  - 观察要点：系统参考图：城市障碍提供跑酷背景；截图不是低通道滑行的直接证据。
  - 来源：[Official Techland spring update](https://outpost.dyinglightgame.com/news/update-122-spring-update?lang=fr)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/534380/)（原图：`https://images.loopyhop.com/gameplayatlas/78c714971168cabaa73d336b.jpg`）

**对比**

《泰坦陨落2》尤其利用滑行接续速度与动作；《消逝的光芒2》的环境穿越也暴露出低姿通过后能否安全恢复的空间设计问题。

**组合建议**

设计提案：走廊的高位光束会提前亮起，玩家用低姿滑行通过，再在光束结束前决定是否接一次跳跃。

**相关机制**：钩索摆荡与放手时机（`exploration-grapple-swing`，移动）；蹬墙跳与竖直穿越（`exploration-wall-jump`，移动）；无敌帧闪避（`combat-invulnerable-dodge`，战斗）；空中位移与补充节点（`exploration-air-action-refill`，移动）

**上手演练**

- 情境：教学示例：一条低通道长 4 格，出口后只有 2 格安全地面。
- 行动：你从入口前 1 格开始滑行，并在出口处减速。
- 结果：角色穿过顶棚，停在深坑之前，站立空间恢复。
- 下一步：下一段低通道更长，需要重新估计助跑距离。

**小原型**

- 范围：small；交互：solo
- 第一步：用一个矩形角色做站立与低姿两种碰撞高度，再加三种长度的低通道和可调滑行阻力。
- 常见坑：低顶棚下强制站起容易卡住角色；先定义出口前保持低姿的规则。
- 可观察的试玩问题：检查玩家是否能根据通道长度调整滑行起点，并在出口后可靠恢复站立。

---

## 主动下砸，改变落地结果 · `movement-downward-slam`

> 不等自然下落，主动砸向地面或目标，换取一次强反馈。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/movement-downward-slam/
- 标签：spatial, timing, risk

**规则**

角色在空中触发快速下落动作，将一次普通落地变成攻击或破坏地面的机会。玩家要先对准下方目标再发动，因为下砸期间的修正通常更少；落地后的敌人状态或通路变化决定下一步。

**核心循环**

1. 从空中观察下方
2. 对准可命中目标
3. 主动发动下砸
4. 利用落地结果继续

**设计取舍**

- 下面有敌人也有危险地面，是下砸抢先命中，还是先落到旁边？
- 砸开地板会进入未知下层，要现在开路还是先探索当前平台？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 下砸后的调整余地 | 调整越少越强调出手前对准，调整越多越便于临时应对移动目标。 |
| 可破坏目标的范围 | 明确的材质或标记让玩家判断哪里可以开路，混乱的规则会变成到处乱试。 |

**代表案例**

- **死亡细胞**（Dead Cells）：空中向下发动的俯冲攻击把下降与打击结合；取得牧羊符文后，还能砸穿特定地板，增加纵向通路。
  - 观察要点：系统参考图：横向战斗场景提供落点背景；不能凭此图确认下砸或可破坏地板。
  - 来源：[Community wiki — Ram Rune](https://deadcells.wiki.gg/wiki/Upgrades)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/588650/)（原图：`https://images.loopyhop.com/gameplayatlas/5570ded11394e20d79d7ea31.jpg`）
- **奥日与黑暗森林**（Ori and the Blind Forest）：践踏能力让空中的奥里快速向下冲击，能够攻击下方目标并打破指定脆弱地面，把下落转化为开路动作。
  - 观察要点：系统参考图：平台和落差提供下砸的空间背景；单帧不展示践踏的完整动作。
  - 来源：[Community wiki — Stomp](https://oriandtheblindforest.fandom.com/wiki/Stomp)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/261570/)（原图：`https://images.loopyhop.com/gameplayatlas/130cff176a4ca5684c097386.jpg`）

**对比**

《死亡细胞》让基础俯冲攻击在取得符文后扩展破地能力；《奥日与黑暗森林》把践踏作为同时服务攻击与环境互动的能力。

**组合建议**

设计提案：早期路线展示清晰标记的薄地板，取得下砸后可打通返回旧区域的近路，玩家决定优先砸开哪一层。

**相关机制**：攀爬体力与休息路线（`exploration-climbing-rest-route`，移动）；钩索摆荡与放手时机（`exploration-grapple-swing`，移动）；蹬墙跳与竖直穿越（`exploration-wall-jump`，移动）；抓住边沿，决定上去还是松手（`movement-ledge-catch`，移动）

**上手演练**

- 情境：教学示例：下方左侧是薄地板，右侧是尖刺，中间有一名移动敌人。
- 行动：你先在空中移到薄地板上方，再发动下砸。
- 结果：地板被打破，角色进入下层安全区域，形成新的通路。
- 下一步：下层敌人靠近，要决定再次借高处下砸，还是先保持距离。

**小原型**

- 范围：small；交互：solo
- 第一步：只做一个可跳的平台、两块不同材质地板和一个静止目标，明确区分普通落地与主动下砸的结果。
- 常见坑：不要把所有地板都设为可破坏，否则一次下砸可能让关卡连通关系失控。
- 可观察的试玩问题：让玩家先预测两种地板受击后的结果，再实际尝试，检查材质提示是否足以支持判断。

---

## 让角色和手中物件一起通过障碍 · `movement-carry-object`

> 自己能过去还不够，还要让手里的物件到达目的地。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/movement-carry-object/
- 标签：spatial, planning, precision

**规则**

任务要求把场景中的实体物件送到指定位置，物件仍有自己的位置和碰撞。玩家可以抱着走、暂放或抛到另一侧，再让角色跟上；核心是规划人和物件的两条路线，而非比较背包总重量。

**核心循环**

1. 观察物件目的地
2. 规划人和物件的路线
3. 携带、暂放或投递
4. 重新会合并继续搬运

**设计取舍**

- 抱着物件走较远的安全路，还是先把它送过间隙再自己追上？
- 把物件留在开关上能开门，但下一段是否还需要把它带走？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 持物时可做的动作 | 保留全部动作更流畅，限制部分动作会让暂放与转移变得有意义。 |
| 物件失落后的恢复 | 就近重置能保留解题节奏；长距离找回会把空间规划变成重复搬运。 |

**代表案例**

- **传送门2**（Portal 2）：玩家搬运方块并放到重压按钮等装置上，让物件位置改变测试室通路；需要同时考虑自己是否能通过和方块是否能到位。
  - 观察要点：系统参考图：测试室与机关给出搬运环境；此图不能确认一次方块搬运或压住按钮。
  - 来源：[Community wiki — Cubes](https://theportalwiki.com/wiki/Weighted_Storage_Cube)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/620/)（原图：`https://images.loopyhop.com/gameplayatlas/90208b507794e4ad17e2a940.jpg`）
- **蔚蓝**（Celeste）：镜之寺后段要携带困住 Theo 的水晶前进，玩家能拿起和抛出水晶，安排自己与水晶先后越过障碍。
  - 观察要点：系统参考图：平台场景提供穿越背景；该配图未核实含 Theo 水晶，搬运细节以规则来源为准。
  - 来源：[Community walkthrough — Mirror Temple](https://www.neoseeker.com/celeste/walkthrough/Chapter_5_-_Mirror_Temple)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/504230/)（原图：`https://images.loopyhop.com/gameplayatlas/ff80b42d646113a26b79d0d7.jpg`）

**对比**

《传送门2》主要通过方块停在哪个机关上改变通路；《蔚蓝》的 Theo 水晶更强调带着同一个实体连续通过动作障碍。

**组合建议**

设计提案：把两个传送口分配给角色和货箱使用，部分平台只能站人、部分按钮必须压箱，迫使玩家安排两者先后抵达。

**相关机制**：空中位移与补充节点（`exploration-air-action-refill`，移动）；攀爬体力与休息路线（`exploration-climbing-rest-route`，移动）；滑翔与落点选择（`exploration-gliding-descent`，移动）；抓住边沿，决定上去还是松手（`movement-ledge-catch`，移动）

**上手演练**

- 情境：教学示例：一只方块需要送到出口按钮前，中途有一段角色能跳过、抱箱时无法跳过的间隙。
- 行动：你先把方块抛到对面安全台，再跳过去重新拿起。
- 结果：人和方块在另一侧会合，通往按钮的路线变得可用。
- 下一步：按钮打开后还有一道门，要决定把方块留住门，还是利用别的机关接替。

**小原型**

- 范围：medium；交互：solo
- 第一步：在单屏中做一个可拾放方块、一个低台和一个终点按钮；再加入一次必须先送箱再移动角色的间隙。
- 常见坑：物件卡进地形或掉到取不回的位置会制造无意义重开，需要明确的重置与防卡规则。
- 可观察的试玩问题：检查玩家能否指出下一步先移动人还是物件，并且失败后不必重做已经理解的整段搬运。

---
