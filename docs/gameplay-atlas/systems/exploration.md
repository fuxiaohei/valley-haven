# 探索（exploration）

> 探索、能力门槛、路线判断与回溯。

共 4 条机制。数据来自 [Gameplay Atlas](https://gameplayatlas.loopyhop.com/)，中文内容取自原站 `catalog.json`。

---

## 能力解锁旧路径 · `exploration-ability-gates`

> 先看到去不了的地方，再用新能力重新理解旧地图。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/exploration-ability-gates/
- 标签：discovery, progression, information

**规则**

地图用跳跃距离、墙面、特殊障碍等限制通行。获得能力后，玩家回忆旧障碍并重访；真正的奖励不仅是新房间，还包括原有空间连接方式的改变。

**核心循环**

1. 发现当前无法通过的路
2. 记住位置与障碍特征
3. 获取对应能力
4. 返回并打开新连接

**设计取舍**

- 继续寻找主路，还是为可疑支路做标记？玩家在未知收益间分配注意力。
- 新能力到手后，先推进还是回收旧区域，形成节奏选择。

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 障碍可辨识度 | 视觉语言越清楚，玩家越容易记住需要哪种能力。 |
| 回访距离 | 距离太长会变成跑腿；捷径可让回访保留发现感。 |

**代表案例**

- **空洞骑士**（Hollow Knight）：螳螂爪允许攀墙与蹬墙跳，原先无法攀上的竖直通道因此成为新路线。
  - 观察要点：系统参考图：观察尖刺、竖直墙面和悬空平台构成的移动限制；画面没有证明角色拥有哪些能力。
  - 来源：[Community wiki](https://hollowknight.wiki/w/Mantis_Claw)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/367520/)（原图：`https://images.loopyhop.com/gameplayatlas/2fcd99ee7267d5065d8767cb.jpg`）
- **奥日与黑暗森林**（Ori and the Blind Forest）：Bash 能借助敌人、弹丸或指定物体改变移动方向，将原本的危险物变成穿越空间的支点。
  - 观察要点：系统参考图：观察平台、空隙和空中物体；是否可借力需看具体物体规则。
  - 来源：[Community wiki](https://oriandtheblindforest.fandom.com/wiki/Bash_%28Blind_Forest%29)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/261570/)（原图：`https://images.loopyhop.com/gameplayatlas/130cff176a4ca5684c097386.jpg`）

**对比**

《空洞骑士》常用固定地形承接能力门槛；《奥日》的借力还把动态敌人与弹丸纳入路线。

**组合建议**

设计提案：新制作工具同时改变穿越方式，例如可展开的织布机既生产布料，也能搭出短时攀爬面。

**相关机制**：探索换取地图信息（`exploration-earned-map`，探索）；逐步解锁的快速旅行（`exploration-fast-travel-network`，探索）；随机地形下的路线判断（`exploration-procedural-route-reading`，探索）；未知道具鉴定（`inventory-identification`，物品与背包）

**上手演练**

- 情境：你发现一条高处支路，当前跳跃高度还够不到。
- 行动：先记下位置，探索别处取得二段跳，再回到这里。
- 结果：旧障碍变成入口，你进入新房间并找到另一条连接道路。
- 下一步：用新能力重新检查记得的其他障碍，或继续深入新区域。

**小原型**

- 范围：small；交互：solo
- 第一步：做五个相连房间、一项移动能力和两处明显但暂时无法通过的障碍。
- 常见坑：地图没形成值得回访的连接时，增加能力只会增加找路负担。
- 可观察的试玩问题：取得能力后不给任务标记，观察玩家能否主动想起至少一处旧障碍。

---

## 探索换取地图信息 · `exploration-earned-map`

> 地图不是开局全知，而是需要主动获取的探索成果。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/exploration-earned-map/
- 标签：information, discovery, planning

**规则**

玩家先在不完整信息下移动，再通过寻找地图、测绘或据点更新获得区域信息。地图降低重复迷路成本，却保留未探索支路；信息获取本身成为有价值的目标。

**核心循环**

1. 在未知区域辨认地标
2. 寻找地图或记录条件
3. 更新已知空间
4. 据此选择新路线

**设计取舍**

- 先绕路补地图，还是带着不确定性直接深入？
- 已经知道主路后，还要不要为未标明的支路消耗补给？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 更新时机 | 实时更新方便导航，回到据点才更新会强调记忆与风险。 |
| 信息粒度 | 只给地形保留观察空间，连奖励都标注则偏向任务清单。 |

**代表案例**

- **空洞骑士**（Hollow Knight）：购买区域地图后，羽毛笔会在坐长椅时补绘探索过的房间，而非每一步都立即显示完整地图。
  - 观察要点：观察地图中已绘制的房间连接与区域边界；单帧展示信息结构，不展示长椅更新过程。
  - 来源：[Community wiki](https://hollowknight.wiki/w/Map_and_Quill_%28Hollow_Knight%29)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/367520/)（原图：`https://images.loopyhop.com/gameplayatlas/36630f6d4c495bb69ffd6feb.jpg`）
- **艾尔登法环**（Elden Ring）：寻找地图碎片揭示区域地图细节；道路附近的碎片位置可在接近区域后获得线索。
  - 观察要点：系统参考图：观察巨树与城墙等远处地标；此处未展示地图碎片界面。
  - 来源：[Official developer guide](https://en.bandainamcoent.eu/elden-ring/news/elden-ring-early-game-tips)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1245620/)（原图：`https://images.loopyhop.com/gameplayatlas/a36496ede706be315339f1ab.jpg`）

**对比**

《空洞骑士》把地图更新绑定安全休息点；《艾尔登法环》用碎片一次提供更大区域的地形信息。

**组合建议**

设计提案：不同 NPC 提供带主观遗漏的地图，玩家实地核对后合并为自己的路线册。

**相关机制**：能力解锁旧路径（`exploration-ability-gates`，探索）；逐步解锁的快速旅行（`exploration-fast-travel-network`，探索）；随机地形下的路线判断（`exploration-procedural-route-reading`，探索）；按矿层选择深度（`gathering-depth-targeting`，采集）

**上手演练**

- 情境：你走进岔路区域，地图只有已经发现的入口。
- 行动：你绕去找到测绘点，补全附近通道的大致连接。
- 结果：你发现两条路会汇合，减少无意义的重复试路。
- 下一步：据此选择未走过的支路，继续获得更细的信息。

**小原型**

- 范围：small；交互：solo
- 第一步：做六个房间的地图、未发现遮罩和一个能揭示区域的节点。
- 常见坑：地图一次揭示全部奖励会削弱现场观察；先区分路线信息与秘密信息。
- 可观察的试玩问题：比较获得地图前后的路线，观察玩家是否减少重复迷路又继续探索支路。

---

## 逐步解锁的快速旅行 · `exploration-fast-travel-network`

> 第一次路程保留探索，重复路程逐渐转化为网络选择。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/exploration-fast-travel-network/
- 标签：progression, planning, discovery

**规则**

先实际抵达并激活旅行节点，再从已知网络选择目的地。危险状态或特殊区域可限制使用；新节点的反馈是后续路程变短，而不只是地图上多一个图标。

**核心循环**

1. 探索抵达新节点
2. 解锁网络连接
3. 选择后续目的地
4. 跳过重复路段

**设计取舍**

- 冒险深入解锁节点，可能大幅降低今后的回访成本。
- 现在回基地补给，还是先走到下一个节点，避免下次重复这段路？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 可用条件 | 战斗中禁用可避免把传送变成无代价逃生按钮。 |
| 节点密度 | 密度高适合内容回收，密度低保留路途的重量。 |

**代表案例**

- **艾尔登法环**（Elden Ring）：通过地图传送到已发现的赐福；战斗和部分特殊情境会限制快速旅行。
  - 观察要点：系统参考图：观察可远望的地标；这张场景图不展示传送菜单。
  - 来源：[Community wiki](https://eldenring.wiki.gg/wiki/Map)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1245620/)（原图：`https://images.loopyhop.com/gameplayatlas/69c3db5456b357c14e5d707f.jpg`）
- **空洞骑士**（Hollow Knight）：鹿角站形成固定交通网络，玩家在车站之间乘坐末鹿，探索时逐渐开放站点。
  - 观察要点：系统参考图：观察德特茅斯枢纽中的建筑与休息空间；这张画面未展示乘坐鹿角虫的过程。
  - 来源：[Community wiki](https://hollowknight.wiki/w/Fast_Travel_(Hollow_Knight))
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/367520/)（原图：`https://images.loopyhop.com/gameplayatlas/51cc18be8bf0848f57336741.jpg`）

**对比**

《艾尔登法环》通常可从野外地图发起传送；《空洞骑士》要求到车站，返程本身仍是一段路线。

**组合建议**

设计提案：商队先修复驿站再获得快速运输，但货物仍按沿途危险计算损耗，让交通便利与经营风险并存。

**相关机制**：能力解锁旧路径（`exploration-ability-gates`，探索）；探索换取地图信息（`exploration-earned-map`，探索）；随机地形下的路线判断（`exploration-procedural-route-reading`，探索）；留住商品等下一轮再买（`allocation-shop-reservation`，商业与贸易）

**上手演练**

- 情境：山路尽头有未激活的传送站，走过去需要穿过危险区。
- 行动：你先徒步抵达并激活它，再从已解锁节点返回基地。
- 结果：以后去这片区域可以直接抵达节点，不必反复走完整山路。
- 下一步：选择从新节点继续开图，或先去别处准备物资。

**小原型**

- 范围：small；交互：solo
- 第一步：做三个区域、三个可激活节点和一张只显示已解锁目的地的旅行菜单。
- 常见坑：节点过密会消除区域之间的体验；先验证首次抵达是否仍值得玩家记住。
- 可观察的试玩问题：观察玩家是否愿意为一个未来有用的节点绕路，而非只把它当免费图标。

---

## 随机地形下的路线判断 · `exploration-procedural-route-reading`

> 每局都要重新判断怎么走，而不是背熟同一条最优路。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/exploration-procedural-route-reading/
- 标签：randomness, discovery, risk

**规则**

关卡用随机组合改变通道、危险与奖励位置。玩家观察当前局部信息，判断绕路收益与生存风险；学习保留的是规则和危险识别，而非每个房间的固定答案。

**核心循环**

1. 观察新布局
2. 评估出口与支路
3. 选择路径并应对变化
4. 带着规则经验进入下一层

**设计取舍**

- 已知出口近在眼前，是否为看得到的奖励多冒一次险？
- 地形可改造时，绕路与直接开路的成本需要重新比较。

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 安全路径保证 | 保证出口连通能把难度集中在选择；不保证则容易产生无解感。 |
| 信息可见范围 | 短视野强调探路，长视野更像整体路线优化。 |

**代表案例**

- **洞穴探险2**（Spelunky 2）：每轮探索的洞穴布局会变化，陷阱、敌人和可破坏地形要求玩家重新判断下行路线。
  - 观察要点：系统参考图：观察平台层次与陷阱位置；一张截图不能证明随机生成。
  - 来源：[Official Steam store](https://store.steampowered.com/app/418530/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/418530/)（原图：`https://images.loopyhop.com/gameplayatlas/e8efbcf900521efadc279a78.jpg`）
- **女巫**（Noita）：程序生成洞穴结合逐像素物理，火、水和可破坏材料会继续改变通路，安全路线可能在行动后失效。
  - 观察要点：系统参考图：观察洞穴材料与液体区域；截图不声称显示了完整物理演化。
  - 来源：[Official Steam store](https://store.steampowered.com/app/881100/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/881100/)（原图：`https://images.loopyhop.com/gameplayatlas/c8a5e0fd4b0b4582dfd2531b.jpg`）

**对比**

《洞穴探险2》强调读懂随机组合的陷阱与平台；《女巫》还允许材料反应持续改写原本的地形。

**组合建议**

设计提案：随机矿洞保留玩家上次留下的支撑柱，地形变化与持久建设共同决定下一次的安全通道。

**相关机制**：能力解锁旧路径（`exploration-ability-gates`，探索）；探索换取地图信息（`exploration-earned-map`，探索）；逐步解锁的快速旅行（`exploration-fast-travel-network`，探索）；按矿层选择深度（`gathering-depth-targeting`，采集）

**上手演练**

- 情境：这次出口在左下方，右侧奖励附近却出现了新的陷阱布局。
- 行动：你先观察陷阱的触发方式，再决定绕过去拿奖励。
- 结果：你没有依靠上局路线，而是用熟悉的规则判断这局风险。
- 下一步：带着消耗后的资源进入下一块区域，重新判断局部路线。

**小原型**

- 范围：medium；交互：solo
- 第一步：先随机组合少量手工房间，并验证入口到出口始终可达。
- 常见坑：无限随机容易产生无解或无趣布局；先保证可读的选择，再增加组合数量。
- 可观察的试玩问题：多次游玩后，观察玩家是否说出通用判断规则，而非只记住固定走法。

---
