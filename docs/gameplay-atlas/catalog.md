# Gameplay Atlas 机制总目录

共 280 条机制，按 28 个系统分组。完整规则、案例、参数与原型建议见 `systems/<system>.md`，原始数据见 `data/catalog.json`。

| 系统 | 机制 | 摘要 | 代表游戏 |
| --- | --- | --- | --- |
| 自动化（automation） | [传送带路径规划](systems/automation.md) `automation-belt-routing` | 让物料绕过障碍、穿过交叉点，持续抵达机器入口。 | 异星工厂、幸福工厂 |
| 自动化（automation） | [分流与产能配比](systems/automation.md) `automation-flow-splitting` | 把有限输入分给多台机器，避免一边吃撑、一边断粮。 | 异星工厂、幸福工厂 |
| 自动化（automation） | [按物料筛选运输](systems/automation.md) `automation-item-filtering` | 为混合物流设定规则，让不同物品自动走向正确出口。 | 异星工厂、幸福工厂 |
| 自动化（automation） | [多级生产链](systems/automation.md) `automation-production-chain` | 把上一道工序的产出变成下一道的输入，逐级制造复杂物品。 | 异星工厂、幸福工厂 |
| 自动化（automation） | [管道与液体输送](systems/automation.md) `automation-fluid-routing` | 通过管线、泵与分支把液体送到正确设备。 | 异星工厂、幸福工厂 |
| 自动化（automation） | [电力供需平衡](systems/automation.md) `automation-power-budget` | 让发电、储能与负载保持匹配，避免扩产拖垮整座工厂。 | 异星工厂、幸福工厂 |
| 自动化（automation） | [传感器条件控制](systems/automation.md) `automation-conditional-control` | 让机器根据温度、库存或其他信号自动启停。 | 异星工厂、缺氧 |
| 自动化（automation） | [无人运输网络](systems/automation.md) `automation-aerial-logistics` | 把重复搬运交给飞行单位，再围绕覆盖、能源和吞吐重新规划。 | 异星工厂、幸福工厂 |
| 自动化（automation） | [生产模块蓝图复用](systems/automation.md) `automation-blueprint-reuse` | 把验证过的生产单元保存下来，快速复制并适配新场地。 | 异星工厂、幸福工厂 |
| 自动化（automation） | [副产物消纳与回流](systems/automation.md) `automation-byproduct-loop` | 给不想要的产出找到去处，避免它把主产品生产一起堵停。 | 异星工厂、幸福工厂 |
| 建造（building） | [结构支撑与坍塌](systems/building.md) `building-structural-support` | 建得高、伸得远之前，先找到能够承受结构的支点。 | 英灵神殿、环世界 |
| 建造（building） | [房间资格判定](systems/building.md) `building-room-requirements` | 用围合空间和指定设施，把普通地块变成有功能的房间。 | 泰拉瑞亚、环世界 |
| 建造（building） | [地形塑造](systems/building.md) `building-terrain-shaping` | 直接改动高低与地面形状，为建筑和水流创造条件。 | 英灵神殿、海狸浮生记 |
| 建造（building） | [设施覆盖选址](systems/building.md) `building-service-coverage` | 让关键设施覆盖更多需求，同时减少无效重叠。 | 英灵神殿、城市：天际线 |
| 建造（building） | [道路与入口连通](systems/building.md) `building-access-network` | 建筑摆下去不等于能工作，还要让人和货到达入口。 | 海狸浮生记、城市：天际线 |
| 建造（building） | [垂直空间叠建](systems/building.md) `building-vertical-stacking` | 平面放不下时，把功能层叠起来，再解决上下连接。 | 海狸浮生记、幸福工厂 |
| 建造（building） | [模块吸附拼装](systems/building.md) `building-modular-snapping` | 把墙、地板等部件对齐接口，快速拼出可编辑结构。 | 英灵神殿、幸福工厂 |
| 建造（building） | [施工顺序与优先级](systems/building.md) `building-construction-sequencing` | 先画计划，再让工人按资源、通路和紧急程度落地。 | 环世界、缺氧 |
| 建造（building） | [蓄水结构与水位管理](systems/building.md) `building-water-engineering` | 通过阻挡与放流改变水位，把水变成可管理的地形资源。 | 海狸浮生记、缺氧 |
| 建造（building） | [隔热分区与温控](systems/building.md) `building-thermal-zoning` | 把热源、冷库和生活区分开，让布局参与温度管理。 | 环世界、缺氧 |
| 战斗（combat） | [攻防共用耐力](systems/combat.md) `combat-stamina-budget` | 每多打一刀，都在花掉下一次闪避的余量。 | 黑暗之魂3、艾尔登法环 |
| 战斗（combat） | [瞬间招架](systems/combat.md) `combat-timed-parry` | 把防御从持续按住，变成一次有风险的时机判断。 | 只狼：影逝二度、死亡细胞 |
| 战斗（combat） | [无敌帧闪避](systems/combat.md) `combat-invulnerable-dodge` | 不只离开危险区，也能在正确瞬间穿过攻击。 | 哈迪斯、死亡细胞 |
| 战斗（combat） | [失衡积累与处决窗口](systems/combat.md) `combat-posture-break` | 先持续施压制造破绽，再把破绽兑换成高价值攻击。 | 只狼：影逝二度、艾尔登法环 |
| 战斗（combat） | [部位弱点瞄准](systems/combat.md) `combat-weakpoint-aim` | 同一个敌人，不同命中位置会改变攻击价值。 | 地平线：零之曙光、怪物猎人：世界 |
| 战斗（combat） | [部位破坏改写战局](systems/combat.md) `combat-part-destruction` | 攻击局部目标，永久削减敌人的能力或取得专属掉落。 | 地平线：零之曙光、怪物猎人：世界 |
| 战斗（combat） | [掩体与侧翼包抄](systems/combat.md) `combat-cover-flanking` | 安全不是一个地点，而是相对于敌人射线的关系。 | 幽浮2、战争机器：战术小队 |
| 战斗（combat） | [地表元素连锁](systems/combat.md) `combat-surface-reactions` | 技能不仅打人，还能改写脚下的战场。 | 神界：原罪2、博德之门3 |
| 战斗（combat） | [连招变化奖励](systems/combat.md) `combat-combo-variation` | 不仅要求打赢，还用即时评价推动玩家尝试不同招式。 | 鬼泣5、猎天使魔女 |
| 战斗（combat） | [战斗牌库循环](systems/combat.md) `combat-combat-deck-cycle` | 每次出牌既解决眼前问题，也改变下一轮抽牌结构。 | 杀戮尖塔、怪物火车 |
| 战斗（combat） | [敌人下一步提前公开](systems/combat.md) `combat-intent-preview` | 先知道威胁，再用有限行动改变将要发生的事。 | 陷阵之志、杀戮尖塔 |
| 战斗（combat） | [推拉敌人改变站位](systems/combat.md) `combat-forced-movement` | 把敌人送到不该站的位置，有时比直接扣血更有效。 | 陷阵之志、博德之门3 |
| 战斗（combat） | [移动攻击共用行动点](systems/combat.md) `combat-action-points` | 每回合预算有限，走近一点就可能少打一次。 | 幽浮2、战争机器：战术小队 |
| 战斗（combat） | [留守警戒与反应射击](systems/combat.md) `combat-overwatch` | 把当前机会留到敌人行动时，用一片危险区域限制它。 | 幽浮2、战争机器：战术小队 |
| 战斗（combat） | [双方先排指令再同时执行](systems/combat.md) `combat-simultaneous-orders` | 先排好几秒动作，再观看双方计划撞在一起。 | 冰封触点、幻影旅团 |
| 战斗（combat） | [暂停战斗再分配指令](systems/combat.md) `combat-pause-orders` | 事情同时发生太多时，暂停一下，把队伍安排明白。 | 超越光速、龙腾世纪：起源 |
| 战斗（combat） | [范围攻击也会伤到队友](systems/combat.md) `combat-friendly-fire` | 威力大的范围技能，需要先替自己人留出安全位置。 | 博德之门3、龙腾世纪：起源 |
| 战斗（combat） | [炸开掩体重画战场](systems/combat.md) `combat-destructible-cover` | 拆掉挡路或挡枪的东西，让原本安全的位置变危险。 | 幽浮2、冰封触点 |
| 探索（exploration） | [能力解锁旧路径](systems/exploration.md) `exploration-ability-gates` | 先看到去不了的地方，再用新能力重新理解旧地图。 | 空洞骑士、奥日与黑暗森林 |
| 探索（exploration） | [探索换取地图信息](systems/exploration.md) `exploration-earned-map` | 地图不是开局全知，而是需要主动获取的探索成果。 | 空洞骑士、艾尔登法环 |
| 探索（exploration） | [逐步解锁的快速旅行](systems/exploration.md) `exploration-fast-travel-network` | 第一次路程保留探索，重复路程逐渐转化为网络选择。 | 艾尔登法环、空洞骑士 |
| 探索（exploration） | [随机地形下的路线判断](systems/exploration.md) `exploration-procedural-route-reading` | 每局都要重新判断怎么走，而不是背熟同一条最优路。 | 洞穴探险2、女巫 |
| 移动（movement） | [蹬墙跳与竖直穿越](systems/movement.md) `exploration-wall-jump` | 把墙从边界变成可连续借力的移动节点。 | 超级肉肉哥、空洞骑士 |
| 移动（movement） | [空中位移与补充节点](systems/movement.md) `exploration-air-action-refill` | 让一次跳跃通过有限位移资源，串成一整条空中路线。 | 蔚蓝、霓虹白客 |
| 移动（movement） | [攀爬体力与休息路线](systems/movement.md) `exploration-climbing-rest-route` | 把看似连续的墙面，拆成一段段可承受的攀登。 | 退潮、沙贝 |
| 移动（movement） | [钩索摆荡与放手时机](systems/movement.md) `exploration-grapple-swing` | 选锚点、积累速度、适时放手，把空间变成运动路线。 | 泰坦陨落2、消逝的光芒2：人与仁之战 |
| 移动（movement） | [滑翔与落点选择](systems/movement.md) `exploration-gliding-descent` | 把高度兑换成水平距离，并在途中寻找续航机会。 | 沙贝、消逝的光芒2：人与仁之战 |
| 移动（movement） | [按住多久，决定跳多高](systems/movement.md) `movement-variable-jump` | 同一个跳跃键，轻点过矮坎，长按够高台。 | 蔚蓝、Canabalt |
| 移动（movement） | [切换快慢，控制跨越与落点](systems/movement.md) `movement-run-walk-control` | 跑得快能跨远处，走得慢才容易对准窄路。 | 超级肉肉哥、洞穴探险2 |
| 移动（movement） | [把可踩目标当作下一次起跳点](systems/movement.md) `movement-target-bounce` | 危险目标也能变成踏脚石，但必须从正确方向命中。 | 空洞骑士、洞穴探险2 |
| 移动（movement） | [等平台到位，再接续下一跳](systems/movement.md) `movement-moving-platform` | 落脚处会移动，什么时候上去和离开都要判断。 | 蔚蓝、传送门2 |
| 移动（movement） | [自动前进中选择动作时机](systems/movement.md) `movement-auto-forward` | 方向已经确定，你只负责在对的时间跳、滑或出手。 | Canabalt、BIT.TRIP RUNNER |
| 移动（movement） | [失败后立刻重试同一小段](systems/movement.md) `movement-short-retry` | 把失败变成一次有用的练习，下一次只改一个动作。 | 蔚蓝、超级肉肉哥 |
| 移动（movement） | [抓住边沿，决定上去还是松手](systems/movement.md) `movement-ledge-catch` | 没跳到台面也能抓住边缘，把一次坠落变成新的选择。 | 洞穴探险2、消逝的光芒2：人与仁之战 |
| 移动（movement） | [压低身体，滑过狭窄通道](systems/movement.md) `movement-low-slide` | 利用已有速度穿过低处空间，出口还要留好落脚位置。 | 泰坦陨落2、消逝的光芒2：人与仁之战 |
| 移动（movement） | [主动下砸，改变落地结果](systems/movement.md) `movement-downward-slam` | 不等自然下落，主动砸向地面或目标，换取一次强反馈。 | 死亡细胞、奥日与黑暗森林 |
| 移动（movement） | [让角色和手中物件一起通过障碍](systems/movement.md) `movement-carry-object` | 自己能过去还不够，还要让手里的物件到达目的地。 | 传送门2、蔚蓝 |
| 潜行（stealth） | [分级警觉与潜行绕路](systems/stealth.md) `exploration-stealth-awareness` | 被看见并非立刻失败，警觉阶段为玩家留下处理窗口。 | 耻辱、杀手：暗杀世界 |
| 潜行（stealth） | [伪装与身份权限](systems/stealth.md) `stealth-disguise-access` | 换一身衣服，就换了一张能去不同地方的通行证。 | 杀手：暗杀世界、影子战术：将军之刃 |
| 潜行（stealth） | [声源诱导](systems/stealth.md) `stealth-sound-lures` | 让守卫走向你制造的声响，空出真正想走的路。 | 杀手：暗杀世界、赏金奇兵3 |
| 潜行（stealth） | [搬运与藏匿身体](systems/stealth.md) `stealth-body-concealment` | 放倒守卫只是前半步，还得决定把留下的证据放哪儿。 | 杀手：暗杀世界、赏金奇兵3 |
| 潜行（stealth） | [预排同步行动](systems/stealth.md) `stealth-synchronized-actions` | 先给几名队员安排动作，再一口气处理互相照应的守卫。 | 赏金奇兵3、影子战术：将军之刃 |
| 潜行（stealth） | [沿着阴影移动](systems/stealth.md) `stealth-light-shadow` | 地面上的明暗，决定哪里适合停留、哪里必须快速通过。 | 神偷、忍者印记 |
| 潜行（stealth） | [探头与隔门侦察](systems/stealth.md) `stealth-peeking` | 先花一点时间看清另一侧，再决定要不要走进去。 | 神偷、隐形公司 |
| 潜行（stealth） | [监控设施与控制权](systems/stealth.md) `stealth-security-network` | 摄像头既能发现你，也能成为你看见敌人的眼睛。 | 杀手：暗杀世界、隐形公司 |
| 潜行（stealth） | [进入藏身点再择机出来](systems/stealth.md) `stealth-hiding-spots` | 柜子提供暂时安全，却把自由行动换成了等待出口时机。 | 杀手：暗杀世界、神偷 |
| 潜行（stealth） | [昏迷倒计时与看守](systems/stealth.md) `stealth-knockout-window` | 没杀死的守卫会醒来，你要花人手看住他，还是赶快离开？ | 隐形公司、赏金奇兵3 |
| 潜行（stealth） | [安排环境事故](systems/stealth.md) `stealth-staged-accidents` | 先读懂物件与巡逻的关系，再让环境完成最后一步。 | 杀手：暗杀世界、赏金奇兵3 |
| 烹饪（cooking） | [食谱知识解锁](systems/cooking.md) `cooking-recipe-learning` | 先获得做法，再把现有材料变成新的行动选项。 | 星露谷物语、漫漫长夜 |
| 烹饪（cooking） | [同类食材替换](systems/cooking.md) `cooking-ingredient-substitution` | 满足配方条件即可换料，把稀缺材料留给更重要的用途。 | 饥荒联机版、星露谷物语 |
| 烹饪（cooking） | [出锅时机窗口](systems/cooking.md) `cooking-heat-window` | 熟了不等于完成：必须在过火之前取走。 | 英灵神殿、胡闹厨房 2 |
| 烹饪（cooking） | [分阶段备料组装](systems/cooking.md) `cooking-preparation-chain` | 把一道菜拆成有先后关系、可并行准备的工序。 | 胡闹厨房 2、PlateUp! |
| 烹饪（cooking） | [限时订单排序](systems/cooking.md) `cooking-order-triage` | 不只做得快，还要判断哪张单值得先做。 | 胡闹厨房 2、PlateUp! |
| 烹饪（cooking） | [厨房岗位交接](systems/cooking.md) `cooking-station-handoff` | 把半成品交到对的人手里，比每个人各做一道菜更有效。 | 胡闹厨房 2、PlateUp! |
| 烹饪（cooking） | [餐前增益搭配](systems/cooking.md) `cooking-meal-loadout` | 根据下一段活动配餐，而不是永远吃数值最高的一道。 | 英灵神殿、星露谷物语 |
| 烹饪（cooking） | [加工保鲜](systems/cooking.md) `cooking-food-preservation` | 花时间和设施容量，把即将过期的食物变成远征储备。 | 饥荒联机版、漫漫长夜 |
| 烹饪（cooking） | [定量配料](systems/cooking.md) `cooking-measurement-precision` | 把配方中的数字变成手上需要控制的分量。 | 料理模拟器、酿酒大师 |
| 烹饪（cooking） | [目标风味评分](systems/cooking.md) `cooking-judged-flavor` | 同样能吃的食物，也要按评判标准决定做成什么样。 | 战斗厨师旅团、料理模拟器 |
| 采集（gathering） | [采集工具门槛](systems/gathering.md) `gathering-tool-hardness` | 看得到的资源，不一定能用现在的工具带走。 | 泰拉瑞亚、英灵神殿 |
| 采集（gathering） | [资源探测高亮](systems/gathering.md) `gathering-resource-detection` | 花费道具或基础设施，把寻找资源从盲搜变成定位。 | 泰拉瑞亚、深海迷航 |
| 采集（gathering） | [体积式挖掘](systems/gathering.md) `gathering-volumetric-excavation` | 资源不是一个按钮，而是埋在可改变地形里的体积。 | 无人深空、异星探险家 |
| 采集（gathering） | [氧气采集预算](systems/gathering.md) `gathering-oxygen-gathering` | 每多拿一件东西，都在压缩安全返程时间。 | 深海迷航、潜水员戴夫 |
| 采集（gathering） | [采集配额与收手判断](systems/gathering.md) `gathering-gathering-quota` | 数量目标已经达成，接下来这一镐还值不值得？ | 深岩银河、星露谷物语 |
| 采集（gathering） | [采集反哺续航](systems/gathering.md) `gathering-supply-mining` | 途中补充继续采集所需的弹药、能源或生命。 | 深岩银河、无人深空 |
| 采集（gathering） | [埋藏资源线索](systems/gathering.md) `gathering-hidden-deposit-clues` | 读懂地表痕迹，再挖出藏在下面的收获。 | 深岩银河、星露谷物语 |
| 采集（gathering） | [拆解环境回收](systems/gathering.md) `gathering-salvage-dismantling` | 把已经有用途的物件拆成材料，获得资源也失去设施。 | 漫漫长夜、饥荒联机版 |
| 采集（gathering） | [野外资源复访](systems/gathering.md) `gathering-renewable-forage-route` | 记住资源何时回来，把地图变成有节奏的采集路线。 | 饥荒联机版、星露谷物语 |
| 采集（gathering） | [按矿层选择深度](systems/gathering.md) `gathering-depth-targeting` | 去更深不一定更好，先确定你缺哪一种矿。 | 星露谷物语、泰拉瑞亚 |
| 卡组构筑（deckbuilding） | [奖励选牌与跳过](systems/deckbuilding.md) `deckbuilding-reward-choice` | 赢了以后选一张牌，也可以为了稳定抽牌什么都不拿。 | 杀戮尖塔、怪物火车 |
| 卡组构筑（deckbuilding） | [把资源投给已有卡牌](systems/deckbuilding.md) `deckbuilding-card-upgrade` | 不扩大牌库，而是挑一张值得反复使用的牌进行强化。 | 杀戮尖塔、怪物火车 |
| 卡组构筑（deckbuilding） | [这一战只用一次的强牌](systems/deckbuilding.md) `deckbuilding-exhaust-for-burst` | 先打出强力效果，代价是这场战斗后面再也抽不到它。 | 杀戮尖塔、怪物火车 |
| 卡组构筑（deckbuilding） | [指定开局必到的牌](systems/deckbuilding.md) `deckbuilding-opening-hand-control` | 把最关键的准备步骤放进首回合，换取开局的稳定性。 | 杀戮尖塔、雪居之地 |
| 卡组构筑（deckbuilding） | [挑出不要的牌换一手](systems/deckbuilding.md) `deckbuilding-discard-redraw` | 保留快要成形的组合，用有限换牌次数修补缺口。 | 小丑牌、杀戮尖塔 |
| 卡组构筑（deckbuilding） | [复制已经养好的牌](systems/deckbuilding.md) `deckbuilding-duplicate-investment` | 复制不只是多一张牌，也能把此前的强化一起复制出去。 | 杀戮尖塔、怪物火车 |
| 卡组构筑（deckbuilding） | [战斗中临时生出新牌](systems/deckbuilding.md) `deckbuilding-temporary-generation` | 用一张牌或一个单位，在这一战里制造额外的行动材料。 | 杀戮尖塔、怪物火车 |
| 卡组构筑（deckbuilding） | [同样的效果，换顺序结果不同](systems/deckbuilding.md) `deckbuilding-trigger-order` | 先加再乘，或先挂弱点再攻击，把顺序本身变成决策。 | 小丑牌、杀戮尖塔 |
| 卡组构筑（deckbuilding） | [同一张牌，两种用途](systems/deckbuilding.md) `deckbuilding-dual-use-cards` | 把攻击和移动放在同一张牌上，选一个用途就放弃另一个。 | 霓虹白客、幽港迷城 |
| 卡组构筑（deckbuilding） | [把掷出的结果分配给行动](systems/deckbuilding.md) `deckbuilding-dice-allocation` | 骰子先告诉你这回合有什么，再由你决定把它们用在哪里。 | 骰子地下城、Astrea: Six-Sided Oracles |
| 卡组构筑（deckbuilding） | [凑牌型来支付行动](systems/deckbuilding.md) `deckbuilding-poker-hand-requirements` | 同一手扑克可以凑成不同组合，用哪一组决定你能做什么。 | 小丑牌、扑克任务 |
| 卡组构筑（deckbuilding） | [拿到改规则的被动后重组玩法](systems/deckbuilding.md) `deckbuilding-rule-changing-passives` | 新被动不只加数值，还改变哪些组合成立、哪些牌值得留下。 | 小丑牌、杀戮尖塔 |
| 合作（cooperation） | [信息分开，靠描述拼起来](systems/cooperation.md) `cooperation-split-information` | 一人看现场，一人拿线索，只有讲清楚才能一起解决问题。 | 保持通话，没人爆炸、我们曾到此 |
| 合作（cooperation） | [隐藏身份与行为伪装](systems/cooperation.md) `cooperation-hidden-role` | 目标不同的人混在一起，行动既要获利，也要经得起别人观察。 | Among Us、鹅鸭杀 |
| 合作（cooperation） | [讨论、举证与集体投票](systems/cooperation.md) `cooperation-discussion-vote` | 把每个人只看到的一小段事实，变成一次全体承担后果的决定。 | Among Us、鹅鸭杀 |
| 合作（cooperation） | [倒地救援与掩护](systems/cooperation.md) `cooperation-downed-revival` | 伙伴失去行动力后，队伍要拿眼前的安全换回一名战力。 | 深岩银河、盗贼之海 |
| 合作（cooperation） | [共同操控一辆载具](systems/cooperation.md) `cooperation-shared-vehicle` | 同一艘船的转向、防守与维修都要人做，队员必须不断商量谁先忙什么。 | 危险时空的恋人、盗贼之海 |
| 合作（cooperation） | [身体连接与互相借力](systems/cooperation.md) `cooperation-physical-tether` | 绳子把两人的移动连在一起，伙伴既能拉你上去，也会被你拖下去。 | 面包和年糕、Chained Together |
| 合作（cooperation） | [分头就位，同步触发](systems/cooperation.md) `cooperation-synchronized-triggers` | 两处开关必须同时满足，走到位置之后还得对上行动时机。 | 传送门2、Among Us |
| 合作（cooperation） | [角色能力互补](systems/cooperation.md) `cooperation-complementary-abilities` | 每个人擅长不同事情，搭配顺序比谁单独最强更重要。 | 深岩银河、三位一体2 |
| 合作（cooperation） | [暂时合作与背叛时机](systems/cooperation.md) `cooperation-temporary-alliance` | 眼前需要彼此，最后却只想自己赢：每次合作都要重新判断是否可信。 | 阿门罗、冒险公社 |
| 防守（defense） | [造迷宫延长敌人路线](systems/defense.md) `defense-maze-routing` | 花有限的建筑资源，让敌人多走几步、多挨几轮攻击。 | 防御阵型：觉醒、幽闭圣地2 |
| 防守（defense） | [设置自动攻击优先级](systems/defense.md) `defense-target-priority` | 塔会自己开火，玩家决定它先解决哪一种威胁。 | 气球塔防6、宝石争霸：追逐暗影 |
| 防守（defense） | [提前叫下一波](systems/defense.md) `defense-early-wave-call` | 主动缩短休息时间，用更危险的重叠进攻换取奖励。 | 王国保卫战、宝石争霸：追逐暗影 |
| 防守（defense） | [白天投资，夜晚验收](systems/defense.md) `defense-day-night-investment` | 每次安全期都在决定：今天多赚钱，还是今晚更安全。 | 王权陨落、王国：两位君主 |
| 防守（defense） | [亲自赶到缺口补防](systems/defense.md) `defense-mobile-defender` | 固定防线顾不过来时，玩家本人就是可以移动的最后一道补丁。 | 王权陨落、幽闭圣地2 |
| 防守（defense） | [把陷阱串成连续处理](systems/defense.md) `defense-trap-sequence` | 先减速、再集中、再造成伤害，让几个普通陷阱一起发挥作用。 | 兽人必须死3、地牢战争 |
| 防守（defense） | [为不同敌人准备克制手段](systems/defense.md) `defense-resistance-counters` | 火力很高也可能打不动，先判断敌人需要哪一种处理方式。 | 气球塔防6、王国保卫战 |
| 防守（defense） | [有限塔位的集中升级](systems/defense.md) `defense-tower-upgrade-budget` | 同样的钱，是把一个好位置变强，还是在另一处增加覆盖？ | 王国保卫战、防御阵型：觉醒 |
| 防守（defense） | [给炮塔持续送弹药](systems/defense.md) `defense-ammunition-supply` | 塔建好了还不算完成，子弹断供时，再强的防线也会停火。 | 异星工厂、像素工厂 |
| 成长与进度（progression） | [成长方向二选一](systems/progression.md) `progression-specialization-branches` | 成长到关键节点，只能选一条更擅长的路线。 | 星露谷物语、恐怖黎明 |
| 成长与进度（progression） | [做什么，就练强什么](systems/progression.md) `progression-practice-based-growth` | 成长跟随实际行为，常做的事情自然变成特长。 | 星露谷物语、上古卷轴5：天际 特别版 |
| 成长与进度（progression） | [退点后重新分配](systems/progression.md) `progression-respec-investment` | 保留已有成长，付出代价后换一种能力组合。 | 博德之门3、恐怖黎明 |
| 成长与进度（progression） | [失败也能带回成长资源](systems/progression.md) `progression-permanent-run-currency` | 这一趟没通关，也能为下一趟留下可用的提升。 | 哈迪斯、盗贼遗产2 |
| 成长与进度（progression） | [失败后挑选下一位继承者](systems/progression.md) `progression-successor-selection` | 每次重新出发先换个人，适应新角色的长处与毛病。 | 盗贼遗产、盗贼遗产2 |
| 成长与进度（progression） | [主动重置换永久加速](systems/progression.md) `progression-prestige-reset` | 主动放弃这一轮积累，换下一轮更快起步。 | 饼干点点乐、点击英雄 |
| 成长与进度（progression） | [通关后追加难度条件](systems/progression.md) `progression-challenge-tiers` | 熟悉规则后，给同一套挑战再加一道限制。 | 杀戮尖塔、哈迪斯 |
| 成长与进度（progression） | [升级时从随机选项中挑一个](systems/progression.md) `progression-random-level-choices` | 每次升级给几项候选，玩家边打边决定成长方向。 | 吸血鬼幸存者、土豆兄弟 |
| 成长与进度（progression） | [凑齐条件升级成新武器](systems/progression.md) `progression-evolution-recipes` | 一路保留配套零件，等条件满足后把武器变成新形态。 | 吸血鬼幸存者、HoloCure - Save the Fans! |
| 成长与进度（progression） | [先研究前置，再解锁新技术](systems/progression.md) `progression-research-prerequisites` | 研究不是单独等进度条，而是安排一条解锁路线。 | 异星工厂、环世界 |
| 成长与进度（progression） | [死亡会损失练出的能力](systems/progression.md) `progression-death-loses-training` | 失败不只丢物品，还会损失一部分练习成果。 | 英灵神殿、僵尸毁灭工程 |
| 成长与进度（progression） | [懂了规则，就能跨过障碍](systems/progression.md) `progression-knowledge-gates` | 角色没有变强，是玩家知道了一种原本就能用的做法。 | 星际拓荒、TUNIC |
| 生存（survival） | [多种生存需求抢时间](systems/survival.md) `survival-competing-needs` | 解决饥饿时，口渴和疲劳还在继续累积。 | 漫漫长夜、饥荒 |
| 生存（survival） | [取水与净水准备](systems/survival.md) `survival-safe-water` | 有水可喝，不代表现在喝最划算。 | 漫漫长夜、绿色地狱 |
| 生存（survival） | [疲劳积累与睡眠安排](systems/survival.md) `survival-fatigue-rest` | 把睡觉放进日程，而不是等角色撑不住再补救。 | 漫漫长夜、僵尸毁灭工程 |
| 生存（survival） | [持续失血与紧急包扎](systems/survival.md) `survival-bleeding-triage` | 先阻止伤势继续扩大，再考虑把生命补满。 | 僵尸毁灭工程、环世界 |
| 生存（survival） | [伤口清洁与感染预防](systems/survival.md) `survival-wound-cleanliness` | 今天省下的护理，可能变成明天的新麻烦。 | 僵尸毁灭工程、绿色地狱 |
| 生存（survival） | [检查身体定位问题](systems/survival.md) `survival-body-inspection` | 先找出哪里出问题，才能用对处理方法。 | 绿色地狱、僵尸毁灭工程 |
| 生存（survival） | [食物搭配与长期营养](systems/survival.md) `survival-balanced-nutrition` | 吃饱之后，还要考虑食物补充了什么，以及长期只吃一种东西的代价。 | 绿色地狱、僵尸毁灭工程 |
| 生存（survival） | [压力积累与失控风险](systems/survival.md) `survival-stress-crisis` | 坏事不断发生时，角色可能暂时不再听指挥，休息和安抚因此有了价值。 | 环世界、暗黑地牢 |
| 生存（survival） | [淋湿、受冻与取暖](systems/survival.md) `survival-weather-exposure` | 天气改变身体状态，玩家要为赶路、避雨和烘干安排顺序。 | 漫漫长夜、英灵神殿 |
| 生存（survival） | [受伤部位改变行动能力](systems/survival.md) `survival-limb-impairment` | 腿伤影响撤离，手伤影响作战，同样的掉血会产生不同的处理顺序。 | 剑士、环世界 |
| 生存（survival） | [暂时压住症状再撤离](systems/survival.md) `survival-temporary-relief` | 处理症状可以争取行动窗口，但并不等于伤势已经恢复。 | 僵尸毁灭工程、漫漫长夜 |
| 生存（survival） | [切断疾病传播路线](systems/survival.md) `survival-contagion-control` | 处理病人之外，还要找出问题通过接触、食物或空气怎样传过去。 | 缺氧、生态位：遗传生存 |
| 生态（ecology） | [安排邻株培育新品种](systems/ecology.md) `ecology-plant-crossbreeding` | 想得到新植物，先决定哪些植物一起生长、哪些必须隔开。 | 腐蚀、APICO |
| 生态（ecology） | [挑选亲本保留后代性状](systems/ecology.md) `ecology-parent-trait-selection` | 繁殖之前看双方特点，繁殖之后检查哪些特点传给了下一代。 | 生态位：遗传生存、动物园之星 |
| 生态（ecology） | [保留不同血缘与基因](systems/ecology.md) `ecology-genetic-diversity` | 只留下最优秀的一家，可能让后续配对越来越困难。 | 生态位：遗传生存、动物园之星 |
| 生态（ecology） | [让野生动物逐步接受靠近](systems/ecology.md) `ecology-animal-taming` | 想把野生动物变成长期伙伴，先要提供食物并处理它的戒备。 | 环世界、英灵神殿 |
| 生态（ecology） | [控制繁殖数量与种群规模](systems/ecology.md) `ecology-population-limits` | 出生是好消息，但下一批幼崽也会占用食物、空间和照料时间。 | 环世界、动物园之星 |
| 生态（ecology） | [扩群之前检查栖息地余量](systems/ecology.md) `ecology-habitat-capacity` | 一只住得下，不代表再放五只仍然合适。 | 动物园之星、巨型水族馆 |
| 生态（ecology） | [为不同物种安排合住关系](systems/ecology.md) `ecology-species-compatibility` | 能适应同一环境，不代表彼此适合住在一起。 | 巨型水族馆、动物园之星 |
| 生态（ecology） | [先布置条件再触发繁殖](systems/ecology.md) `ecology-breeding-conditions` | 选对一对亲本还不够，时间、环境和育幼条件也要到位。 | APICO、巨型水族馆 |
| 分配与博弈（allocation） | [按顺序从公共池选走一个](systems/allocation.md) `allocation-public-pick` | 自己拿走的东西，也会从别人的选择里消失。 | 璀璨玻璃、云顶之弈 |
| 分配与博弈（allocation） | [派人占住一次行动位置](systems/allocation.md) `allocation-worker-placement` | 先去的位置能做事，也会暂时挡住别人。 | 沙丘：帝国、深水城领主 |
| 分配与博弈（allocation） | [用人数争夺区域控制](systems/allocation.md) `allocation-area-majority` | 多放一个单位，可能就改变一整片区域的归属。 | 茂林源记、卡卡颂 |
| 分配与博弈（allocation） | [抢占路段改变对手通路](systems/allocation.md) `allocation-route-denial` | 一段路既能帮自己连接，也能让别人被迫绕远。 | 铁路环游：经典版、卡坦岛宇宙 |
| 分配与博弈（allocation） | [抢先拿到公共目标奖励](systems/allocation.md) `allocation-public-goal-race` | 进度够了还要赶得上，奖励可能先被别人拿走。 | 殖民火星、沙丘：帝国 |
| 分配与博弈（allocation） | [从共享库存购买单位](systems/allocation.md) `allocation-shared-stock` | 别人买走的同类单位，会减少你继续补齐的机会。 | 云顶之弈、刀塔霸业 |
| 分配与博弈（allocation） | [第二轮倒着选补偿后手](systems/allocation.md) `allocation-snake-order` | 前面先挑，后面则有机会连着挑两次。 | 璀璨玻璃、卡坦岛宇宙 |
| 分配与博弈（allocation） | [我选行动，其他人也能跟着做](systems/allocation.md) `allocation-follow-phase` | 自己开启的机会，也可能帮对手推进计划。 | 银河竞逐、银河骰子 |
| 放置与增量（incremental） | [留住资金换下一轮利息](systems/incremental.md) `allocation-savings-interest` | 少买一次强化，可能让以后每轮都多一笔收入。 | 云顶之弈、刀塔霸业 |
| 放置与增量（incremental） | [先亲手赚，再买自动收益](systems/incremental.md) `incremental-manual-to-passive` | 把第一笔劳动换成持续收入，重新决定时间该花在哪里。 | 饼干点点乐、点击英雄 |
| 放置与增量（incremental） | [离开前安排收益，回来后结算](systems/incremental.md) `incremental-offline-window` | 离线收益取决于离开时的安排，也可能受到时间上限约束。 | 梅尔沃放置、饼干点点乐 |
| 放置与增量（incremental） | [把有限产能分给持续项目](systems/incremental.md) `incremental-allocate-progress-capacity` | 投入不会立刻消失，但被一个项目占用，就不能同时加速另一个。 | NGU IDLE、放置成神 |
| 放置与增量（incremental） | [花掉资源，也会失去持有加成](systems/incremental.md) `incremental-spend-held-bonus` | 同一份资源既是购买力，也是当前收益的一部分。 | 点击英雄、冒险资本家 |
| 放置与增量（incremental） | [凑到数量门槛，产出突然跃升](systems/incremental.md) `incremental-quantity-milestones` | 临近门槛的最后几次投入，可能比平时更有价值。 | 点击英雄、冒险资本家 |
| 放置与增量（incremental） | [同一种买得越多，下一份越贵](systems/incremental.md) `incremental-escalating-copy-price` | 旧选择的价格会改变，逼着玩家反复比较下一笔投资。 | 饼干点点乐、冒险资本家 |
| 放置与增量（incremental） | [让短时加成在同一窗口重叠](systems/incremental.md) `incremental-overlap-income-bursts` | 两个加成一起生效的短时间，可能比各自开满更值钱。 | 饼干点点乐、王国放置 |
| 放置与增量（incremental） | [消耗道具，把未来收益提前结算](systems/incremental.md) `incremental-spend-time-advance` | 同一张时间券，配置更好时使用会得到不同结果。 | 冒险资本家、点击英雄 |
| 放置与增量（incremental） | [派出有限队伍，等待任务回报](systems/incremental.md) `incremental-limited-team-dispatch` | 长任务占住名额，更高奖励要和错过其他任务一起计算。 | 点击英雄、无人深空 |
| 放置与增量（incremental） | [稳定刷取，还是继续推进](systems/incremental.md) `incremental-farm-or-push` | 下一关更诱人，但当前目标可能更适合积累下一次突破的资源。 | 点击英雄、梅尔沃放置 |
| 商业与贸易（commerce） | [留住商品等下一轮再买](systems/commerce.md) `allocation-shop-reservation` | 暂时买不起，也可以先保住这次机会。 | 背包乱斗、超级自动宠物 |
| 商业与贸易（commerce） | [价格试探](systems/commerce.md) `commerce-price-discovery` | 根据顾客反应逐步找到可接受的售价，而不是直接查看标准答案。 | 夜勤人、露塞提娅：道具屋经营妙方 |
| 商业与贸易（commerce） | [讨价还价](systems/commerce.md) `commerce-haggling` | 在成交前主动改变报价，用反应、时机或让步换取更好条件。 | 药剂工艺：炼金模拟器、当铺人生2 |
| 商业与贸易（commerce） | [供需驱动价格](systems/commerce.md) `commerce-dynamic-market` | 让买卖行为改变下一次报价，市场成为会被玩家影响的系统。 | 外星贸易公司、大航海家4 |
| 商业与贸易（commerce） | [地区价差运输](systems/commerce.md) `commerce-regional-arbitrage` | 在地点之间搬运商品，赚取扣除路途成本后的差价。 | 无光之海、大航海家4 |
| 商业与贸易（commerce） | [陈列与销售位置](systems/commerce.md) `commerce-shop-display` | 让有限展示位成为销售策略，而不是把库存一股脑倒进商店。 | 夜勤人、露塞提娅：道具屋经营妙方 |
| 商业与贸易（commerce） | [识别顾客需求](systems/commerce.md) `commerce-interpret-orders` | 从自然表达中识别需求，再用产品属性满足它。 | 药剂工艺：炼金模拟器、VA-11 HALL-A：赛博朋克酒保行动 |
| 商业与贸易（commerce） | [限时委托交付](systems/commerce.md) `commerce-timed-contracts` | 在接单之前判断能力，把生产计划与交付承诺绑定。 | 波西亚时光、星露谷物语 |
| 商业与贸易（commerce） | [债务与现金流压力](systems/commerce.md) `commerce-debt-pressure` | 用持续偿债目标区分“赚到钱”和“真正能支配的钱”。 | 露塞提娅：道具屋经营妙方、迷走深空：碎舰师 |
| 商业与贸易（commerce） | [竞拍与止损报价](systems/commerce.md) `commerce-auction-bidding` | 在对手不断抬价时，守住自己对标的的真实估值。 | 外星贸易公司、当铺人生2 |
| 商业与贸易（commerce） | [自动贸易路线](systems/commerce.md) `commerce-trade-route-programming` | 把反复跑商变成可调的路线与装卸规则，管理例外而非每次下令。 | 纪元1800、大航海家4 |
| 驾驶（driving） | [漂移蓄力后释放加速](systems/driving.md) `driving-drift-boost` | 弯道里多维持一会儿漂移，换取出弯时更长的加速。 | 马力欧卡丁车8 豪华版、索尼克与全明星赛车：变形 |
| 驾驶（driving） | [跟在前车后借势超越](systems/driving.md) `driving-slipstream` | 先保持追随位置取得速度优势，再找机会侧移超车。 | 马力欧卡丁车8 豪华版、跑车浪漫旅7 |
| 驾驶（driving） | [倒计时中踩准起步蓄力](systems/driving.md) `driving-start-charge` | 比赛开始前的一次或几次油门输入，决定起步能否抢得速度。 | 马力欧卡丁车8 豪华版、索尼克与全明星赛车：变形 |
| 驾驶（driving） | [腾空做动作换取加速](systems/driving.md) `driving-air-stunt` | 把跳台提供的短暂腾空时间，变成额外动作和速度奖励。 | 马力欧卡丁车8 豪华版、索尼克与全明星赛车：变形 |
| 驾驶（driving） | [空中调整车身，准备落地](systems/driving.md) `driving-air-balance` | 腾空后仍能改变姿态，让车轮以合适角度接触下一段地面。 | 特技摩托：崛起、登山赛车2 |
| 消除与匹配（matching） | [交换相邻物件凑成一排](systems/matching.md) `matching-swap-to-align` | 只换两个位置，却要同时考虑眼前消除和换完后的棋盘。 | 糖果传奇、宝石迷阵3 |
| 消除与匹配（matching） | [沿同类物件画出一条链](systems/matching.md) `matching-trace-color-chain` | 一次拖动选择整条路线，长度和终点都影响收益。 | 两点之间、磨刀石 |
| 消除与匹配（matching） | [点掉一整团相邻同色块](systems/matching.md) `matching-tap-connected-group` | 先改变周围排列，把小团接成大团，再选择何时收掉。 | 卡通爆破、宠物大营救 |
| 消除与匹配（matching） | [填满整行来释放空间](systems/matching.md) `matching-complete-lines` | 落下或放入的形状占地方，凑满一行才能把空间拿回来。 | 俄罗斯方块效应：连接、方块数独 |
| 消除与匹配（matching） | [把同级物件合成更高一级](systems/matching.md) `matching-merge-three-upgrade` | 合并既带来升级，也把多个占位缩成一个。 | 三重镇、合成龙 |
| 消除与匹配（matching） | [推动整盘，让数字相遇合并](systems/matching.md) `matching-slide-board-merge` | 一次方向输入会影响多排物件，不能只盯着眼前的一对。 | 2048、小3传奇 |
| 消除与匹配（matching） | [预留掉落位置触发连续消除](systems/matching.md) `matching-gravity-cascade` | 先消掉支撑物，让上面的物件落下来完成下一组。 | 宝石迷阵3、糖果传奇 |
| 消除与匹配（matching） | [凑出特定形状制造特殊块](systems/matching.md) `matching-pattern-creates-power` | 同样是消除，凑成哪种形状决定留下什么工具。 | 糖果传奇、宝石迷阵3 |
| 消除与匹配（matching） | [把两个特殊块合成一次大效果](systems/matching.md) `matching-combine-power-pieces` | 两个道具各自使用很方便，留到相遇时可能改变整盘。 | 糖果传奇、卡通爆破 |
| 消除与匹配（matching） | [消掉下方支撑，把目标送到出口](systems/matching.md) `matching-clear-under-cargo` | 目标不能直接消除，要改变它下面的地形让它继续往下走。 | 糖果传奇、梦幻家园 |
| 叙事（narrative） | [在回答窗口关闭前表态](systems/narrative.md) `narrative-timed-response` | 还没想好也会继续，犹豫本身消耗说话机会。 | 行尸走肉：第二季、狼奔豕突 |
| 叙事（narrative） | [选择不回答，让对方继续](systems/narrative.md) `narrative-deliberate-silence` | 不提供信息也是一种回应，但未必能避免后果。 | 行尸走肉：第二季、狼奔豕突 |
| 叙事（narrative） | [拿证据反驳某一句话](systems/narrative.md) `narrative-evidence-rebuttal` | 不是猜凶手，而是指出这句话与哪条事实冲突。 | 逆转裁判123 成步堂精选集、弹丸论破：希望的学园与绝望的高中生 |
| 叙事（narrative） | [把早先的选择留到后来结算](systems/narrative.md) `narrative-delayed-choice-consequences` | 眼前没有立即奖惩，后面的场景却记得你做过什么。 | 行尸走肉：第二季、隐迹渐现 |
| 叙事（narrative） | [把有限时段分给不同线索](systems/narrative.md) `narrative-investigation-time-slots` | 查这一条线索，就暂时放下另一条。 | 隐迹渐现、极乐迪斯科 |
| 叙事（narrative） | [用身份和经历打开额外话题](systems/narrative.md) `narrative-background-dialogue-access` | 同一个问题，不同经历的人能提出不同回答。 | 隐迹渐现、博德之门3 |
| 叙事（narrative） | [用做出的东西回应对方](systems/narrative.md) `narrative-service-as-response` | 选择递出什么，也是在决定对话往哪走。 | VA-11 HALL-A：赛博朋克酒保行动、咖啡心语 |
| 叙事（narrative） | [换一个角色承接前面的后果](systems/narrative.md) `narrative-perspective-handoff` | 换了视角，也要接住上一个角色留下的局面。 | 428：被封锁的涩谷、底特律：化身为人 |
| 叙事（narrative） | [重过同一段时间，换一种事件顺序](systems/narrative.md) `narrative-loop-event-schedule` | 世界回到起点，玩家用上一轮的发现改变下一轮安排。 | 十二分钟、星际拓荒 |
| 叙事（narrative） | [在对方说完前介入](systems/narrative.md) `narrative-conversation-intervention` | 何时开口或行动，也能改变正在发生的对话。 | 质量效应2（2010版）、狼奔豕突 |
| 投射与弹幕（projectiles） | [朝一个方向走，朝另一个方向打](systems/projectiles.md) `projectiles-independent-aim` | 移动决定自己在哪，瞄准决定攻击去哪，两件事同时做。 | 挺进地牢、女巫 |
| 投射与弹幕（projectiles） | [短暂停火，让弹着重新收拢](systems/projectiles.md) `projectiles-spread-recovery` | 连射换来更多子弹，也可能让后续射击偏得更远。 | 深岩银河、合成人：军团崛起 |
| 投射与弹幕（projectiles） | [在装填窗口里再按一次](systems/projectiles.md) `projectiles-active-reload` | 把等待装填的时间，变成一次可以争取额外收益的小判断。 | 挺进地牢、合成人：军团崛起 |
| 投射与弹幕（projectiles） | [蓄力后选择放手时机](systems/projectiles.md) `projectiles-charged-release` | 多等一会儿能换强力一击，也可能把安全出手机会等没了。 | 哈迪斯、深岩银河 |
| 投射与弹幕（projectiles） | [抬高准星，修正抛物线落点](systems/projectiles.md) `projectiles-ballistic-arc` | 瞄准的是未来落点，发射方向不一定正对目标。 | 盗贼之海、英灵神殿 |
| 投射与弹幕（projectiles） | [借墙反弹，把攻击送到拐角](systems/projectiles.md) `projectiles-wall-ricochet` | 墙面成为弹道的一部分，打不到的目标也可能有间接路线。 | 挺进地牢、女巫 |
| 投射与弹幕（projectiles） | [让多个目标排进同一条弹道](systems/projectiles.md) `projectiles-piercing-line` | 一发不在第一个目标处停下，站位就能换来额外命中。 | 泰拉瑞亚、深岩银河 |
| 投射与弹幕（projectiles） | [把目标留在锁定区再开火](systems/projectiles.md) `projectiles-maintain-lock` | 先付出持续追踪的时间，再换取发射时的命中帮助。 | 深岩银河、泰坦陨落2 |
| 投射与弹幕（projectiles） | [在过热之前停火冷却](systems/projectiles.md) `projectiles-heat-pacing` | 现在多打一会儿，可能换来之后更长的一段无法射击。 | 深岩银河、泰坦陨落2 |
| 投射与弹幕（projectiles） | [擦着危险边缘移动来换资源](systems/projectiles.md) `projectiles-graze-reward` | 安全躲开不再是唯一目标，靠近但不碰到也有收益。 | 擦弹反击 GM、东方月神夜 |
| 节奏（rhythm） | [踩着拍点移动或出手](systems/rhythm.md) `rhythm-onbeat-actions` | 同一招什么时候出手，也会决定它能否奏效。 | 节奏地牢、重金属：地狱歌手 |
| 节奏（rhythm） | [按住跨过整段长音](systems/rhythm.md) `rhythm-sustain-notes` | 按准开头只是开始，还要把输入保持到指定终点。 | Spin Rhythm XD、喵斯快跑 |
| 节奏（rhythm） | [听完提示，在指定拍回应](systems/rhythm.md) `rhythm-cue-response` | 不是听到声音就按，而是认出提示后等到该你回应的那一拍。 | 节奏医生、节奏天国：精选合集 |
| 节奏（rhythm） | [提示消失后仍然接准拍子](systems/rhythm.md) `rhythm-hidden-beats` | 先让玩家听懂节奏，再拿掉一部分提示，检验能否自己把拍子续下去。 | 节奏医生、节奏天国：精选合集 |
| 节奏（rhythm） | [连续合拍，保住收益倍率](systems/rhythm.md) `rhythm-streak-multiplier` | 一连串稳定表现会让后面的行动更值钱，也让下一次失误更可惜。 | 重金属：地狱歌手、节奏地牢 |
| 指挥与管理（command） | [调整速度安排出手先后](systems/command.md) `command-initiative-order` | 让先手留给铺垫者，再让收割者接上。 | 暗黑地牢、神界：原罪2 |
| 指挥与管理（command） | [趁准备阶段打断行动](systems/command.md) `command-interrupt-action` | 放弃眼前伤害，换掉敌人即将完成的大动作。 | 龙腾世纪：起源、暴君 |
| 指挥与管理（command） | [把敌人的注意力拉到自己身上](systems/command.md) `command-threat-redirection` | 让能承伤的人接管危险，给脆弱队友腾出空间。 | 龙腾世纪：起源、恐怖黎明 |
| 指挥与管理（command） | [把耐打单位放到前面](systems/command.md) `command-frontline-shielding` | 用队列顺序决定谁先挨打。 | 怪物火车、雪居之地 |
| 指挥与管理（command） | [开打之前布阵，开打之后观察](systems/command.md) `command-prebattle-formation` | 把操作重点放在开战前的一次布置。 | 云顶之弈、刀塔霸业 |
| 指挥与管理（command） | [凑够不同成员触发团队加成](systems/command.md) `command-trait-thresholds` | 让一个较弱成员也可能成为阵容缺少的最后一块。 | 云顶之弈、刀塔霸业 |
| 指挥与管理（command） | [派人侦察，换取眼前信息](systems/command.md) `command-scout-current-vision` | 地图上去过，不等于现在知道敌人在哪。 | 北境之地、幽浮2 |
| 指挥与管理（command） | [把队伍拆开处理不同目标](systems/command.md) `command-split-objectives` | 同一批人无法同时守住每个地方。 | 全面战争：三国、环世界 |
| 指挥与管理（command） | [集中火力先减掉一个威胁](systems/command.md) `command-focus-fire` | 打伤所有敌人，与让一个敌人停止攻击，是两种收益。 | 帝国时代 II：决定版、幽浮2 |
| 指挥与管理（command） | [在人口中分配生产与作战](systems/command.md) `command-workers-or-soldiers` | 多一个作战单位，可能就少一个持续创造资源的人。 | 帝国时代 II：决定版、北境之地 |
| 种植与畜牧（farming） | [播种与生长照料](systems/farming.md) `farming-growth-care` | 把一次播种变成一串有节奏的投入，成熟后回收产物。 | 星露谷物语、护核纪元 |
| 种植与畜牧（farming） | [季节种植窗口](systems/farming.md) `farming-season-window` | 让收成的截止日期，比种子价格更值得考虑。 | 星露谷物语、澳洲梦想镇 |
| 种植与畜牧（farming） | [灌溉覆盖布局](systems/farming.md) `farming-irrigation-layout` | 用占地与建造成本，交换重复浇水的时间。 | 星露谷物语、澳洲梦想镇 |
| 种植与畜牧（farming） | [肥料投入取舍](systems/farming.md) `farming-fertilizer-tradeoff` | 先投入稀缺材料，换取更快或更优的收成。 | 星露谷物语、澳洲梦想镇 |
| 种植与畜牧（farming） | [留种与再投资](systems/farming.md) `farming-seed-reinvestment` | 把一部分收成留给下一轮，而不是全部变现。 | 星露谷物语、护核纪元 |
| 种植与畜牧（farming） | [多次采收作物](systems/farming.md) `farming-regrowth-crops` | 一次建立植株，之后反复回收较小的收益。 | 星露谷物语、澳洲梦想镇 |
| 种植与畜牧（farming） | [土壤与作物匹配](systems/farming.md) `farming-substrate-match` | 种子能否生长，取决于脚下是什么地面。 | 护核纪元、泰拉瑞亚 |
| 种植与畜牧（farming） | [农田防护](systems/farming.md) `farming-crop-protection` | 产量不仅靠种出来，也要靠布防保下来。 | 星露谷物语、澳洲梦想镇 |
| 种植与畜牧（farming） | [果园长期投资](systems/farming.md) `farming-orchard-investment` | 以漫长成熟期和固定占地，换取重复采摘。 | 星露谷物语、澳洲梦想镇 |
| 种植与畜牧（farming） | [家畜日常照料](systems/farming.md) `farming-livestock-care` | 喂养与照顾把动物变成持续产出、持续占用时间的伙伴。 | 星露谷物语、澳洲梦想镇 |
| 钓鱼（fishing） | [咬钩时机判断](systems/fishing.md) `fishing-bite-window` | 从试探动作中识别真咬钩，在短窗口内提竿。 | 星露谷物语、澳洲梦想镇 |
| 钓鱼（fishing） | [收线与张力控制](systems/fishing.md) `fishing-line-tension` | 在鱼挣扎时松手，在停顿时回收距离。 | 澳洲梦想镇、护核纪元 |
| 钓鱼（fishing） | [追踪鱼标](systems/fishing.md) `fishing-target-tracking` | 持续把控制区覆盖在鱼标上，累积捕获进度。 | 星露谷物语、守墓人 |
| 钓鱼（fishing） | [鱼种栖息地搜索](systems/fishing.md) `fishing-habitat-search` | 把“去哪钓”做成有证据可推断的探索问题。 | 星露谷物语、守墓人 |
| 钓鱼（fishing） | [鱼饵选择](systems/fishing.md) `fishing-bait-loadout` | 钓鱼前的消耗品选择，改变等待、命中与目标分布。 | 星露谷物语、守墓人 |
| 钓鱼（fishing） | [抛竿落点选择](systems/fishing.md) `fishing-cast-placement` | 一次出手前，把距离、角度和鱼的位置考虑进去。 | 星露谷物语、澳洲梦想镇 |
| 钓鱼（fishing） | [布置捕捞陷阱](systems/fishing.md) `fishing-passive-traps` | 把即时操作换成选点、等待与回收路线。 | 星露谷物语、渔帆暗涌 |
| 钓鱼（fishing） | [鱼塘繁育](systems/fishing.md) `fishing-pond-production` | 把一次成功捕获，转化为持续繁育的生产起点。 | 星露谷物语、澳洲梦想镇 |
| 钓鱼（fishing） | [限时钓鱼赛事](systems/fishing.md) `fishing-timed-contest` | 用短暂计分窗口，让熟悉的钓鱼变成路线与效率挑战。 | 星露谷物语、澳洲梦想镇 |
| 钓鱼（fishing） | [钓具捕获资格](systems/fishing.md) `fishing-equipment-access` | 新装备解锁新的可捕获范围，而不只是让旧任务变快。 | 渔帆暗涌、守墓人 |
| 物品与背包（inventory） | [异形背包拼装](systems/inventory.md) `inventory-shape-packing` | 让物品的轮廓决定能带走什么。 | 背包英雄、安全屋：整理谜题 |
| 物品与背包（inventory） | [物品邻接增益](systems/inventory.md) `inventory-adjacency` | 同一件道具，换个邻居就能改变价值。 | 背包英雄、背包乱斗 |
| 物品与背包（inventory） | [负重与搬运预算](systems/inventory.md) `inventory-weight-budget` | 容量不是能否装下，而是还能否带着它行动。 | 上古卷轴5：天际 特别版、英灵神殿 |
| 物品与背包（inventory） | [格数与堆叠上限](systems/inventory.md) `inventory-stack-limits` | 同类可以合并，物品种类却仍然占用空间。 | 星露谷物语、泰拉瑞亚 |
| 物品与背包（inventory） | [工具耐久与维护](systems/inventory.md) `inventory-durability` | 工具会耗尽，出发前必须估算它能撑多久。 | 英灵神殿、饥荒 |
| 物品与背包（inventory） | [可耗尽的照明储备](systems/inventory.md) `inventory-light-reserve` | 光既提供安全，也占用有限补给。 | 暗黑地牢、饥荒 |
| 物品与背包（inventory） | [未知道具鉴定](systems/inventory.md) `inventory-identification` | 先承担试用风险，还是花资源换取确定性？ | 破碎的像素地牢、Caves of Qud |
| 物品与背包（inventory） | [删除卡牌与抽取密度](systems/inventory.md) `inventory-deck-thinning` | 删掉弱卡，让想要的组合更常出现。 | 杀戮尖塔、怪物火车 |
| 物品与背包（inventory） | [有限槽位的能力配装](systems/inventory.md) `inventory-equipment-budget` | 拥有所有能力，也不等于能同时装备。 | 空洞骑士、晶体管 |
| 物品与背包（inventory） | [死亡后的资源回收](systems/inventory.md) `inventory-death-retrieval` | 一次失败会生成一个必须重新规划的取回任务。 | 英灵神殿、空洞骑士 |
| 解谜（puzzles） | [推箱与不可逆走位](systems/puzzles.md) `puzzles-box-pushing` | 移动物体之前，先想好自己还能站在哪里。 | 帕特里克的箱子、Baba Is You |
| 解谜（puzzles） | [重力方向切换](systems/puzzles.md) `puzzles-gravity` | 重新定义下方，把障碍变成落脚点。 | VVVVVV、桥 |
| 解谜（puzzles） | [成对传送门连接](systems/puzzles.md) `puzzles-linked-portals` | 把两个表面变成相邻位置，重新组织路线。 | 传送门、传送门2 |
| 解谜（puzzles） | [时间回拨与因果调整](systems/puzzles.md) `puzzles-time-scrubbing` | 回到关键时刻，理解哪些状态会随时间倒退。 | 时空幻境 周年纪念版、花园之间 |
| 解谜（puzzles） | [光束路径与接收器](systems/puzzles.md) `puzzles-beam-routing` | 移动少量中继物，让整条能量路径成立。 | 塔罗斯的法则、传送门2 |
| 解谜（puzzles） | [从例题归纳视觉规则](systems/puzzles.md) `puzzles-visual-rule-learning` | 不用说明书，让玩家从反馈中自己学会语法。 | 见证者、太极 |
| 解谜（puzzles） | [把视觉关系变成实体](systems/puzzles.md) `puzzles-perspective-reality` | 改变观看方式，就能改变可行走的空间。 | 超阈限空间、取景器 |
| 解谜（puzzles） | [折叠地形连通](systems/puzzles.md) `puzzles-paper-folding` | 把远处的两块地形折到一起，再让角色通过。 | 纸间谜迹、纸境 |
| 解谜（puzzles） | [语境推断陌生语言](systems/puzzles.md) `puzzles-language-decoding` | 从行为、图像和重复词形推测一句话的含义。 | 巴别塔圣歌、天堂之穹 |
| 解谜（puzzles） | [多线索还原事件](systems/puzzles.md) `puzzles-scene-deduction` | 把零散可见事实连成一个可以检验的解释。 | 奥伯拉丁的回归、黄金偶像案 |
| 关系（relationships） | [送礼偏好与分配](systems/relationships.md) `relationships-gift-allocation` | 把有限礼物送给合适的人，换取关系或实用回馈。 | 星露谷物语、哈迪斯 |
| 关系（relationships） | [日常交流节奏](systems/relationships.md) `relationships-daily-contact` | 用每日有限的交流收益，让“顺路看看朋友”成为路线选择。 | 星露谷物语、波西亚时光 |
| 关系（relationships） | [关系阶段解锁事件](systems/relationships.md) `relationships-bond-scenes` | 通过持续互动解锁人物片段，让数值进度变成可感知的关系变化。 | 星露谷物语、女神异闻录4 黄金版 |
| 关系（relationships） | [同伴立场反馈](systems/relationships.md) `relationships-companion-approval` | 让队友对玩家的选择表达不同判断，形成队伍内部的取舍。 | 博德之门3、龙腾世纪：起源 |
| 关系（relationships） | [对话说服检定](systems/relationships.md) `relationships-persuasion-checks` | 把说服变成可准备、会失败、能改变后续路径的行动。 | 博德之门3、极乐迪斯科 |
| 关系（relationships） | [共同活动安排](systems/relationships.md) `relationships-date-itinerary` | 把约会或聚会设计成有限时间内的一组活动选择。 | 波西亚时光、星露谷物语 |
| 关系（relationships） | [阵营声望记账](systems/relationships.md) `relationships-faction-reputation` | 把各方对玩家的评价分开记录，让同一行动产生不同后果。 | 辐射：新维加斯、暴君 |
| 关系（relationships） | [秘密与要挟筹码](systems/relationships.md) `relationships-secrets-leverage` | 把搜集来的秘密变成公开、交换或保留的社会资源。 | 十字军之王3、旁观者 |
| 关系（relationships） | [联姻与家族连接](systems/relationships.md) `relationships-dynastic-marriage` | 用人物关系连接政治资源，把短期盟友和长期继承放在一起权衡。 | 十字军之王3、全面战争：三国 |
| 关系（relationships） | [关系身份转换](systems/relationships.md) `relationships-relationship-commitment` | 让表白、交往与分手成为明确动作，而不只是好感数字增长。 | 星露谷物语、波西亚时光 |
