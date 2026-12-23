# 生存（survival）

> 生存需求、伤病、压力、天气与疾病管理。

共 12 条机制。数据来自 [Gameplay Atlas](https://gameplayatlas.loopyhop.com/)，中文内容取自原站 `catalog.json`。

---

## 多种生存需求抢时间 · `survival-competing-needs`

> 解决饥饿时，口渴和疲劳还在继续累积。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/survival-competing-needs/
- 标签：planning, risk

**规则**

玩家查看多个持续变化的需求，挑选当前最值得处理的一项。采集、吃饭、休息都要花时间；补上一条状态时，其他状态可能恶化，因此目标是维持可行动的余量。

**核心循环**

1. 查看最紧迫的需求
2. 选择补给或休息
3. 付出时间并恢复一项
4. 重看其他需求再安排

**设计取舍**

- 先补最少的一条，还是先处理下降最快的一条？剩余量和恶化速度都要看。
- 绕路拿更多食物，还是趁精力足够先回营地？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 下降速度差 | 不同速度使优先级不断变化；完全同速容易变成固定轮流补满。 |
| 临界惩罚 | 先降低行动效率、再扣生命，能给玩家一次调整计划的机会。 |

**代表案例**

- **漫漫长夜**（The Long Dark）：寒冷、疲劳、口渴和饥饿分别消耗；需求耗尽会影响生存，补齐需求也与恢复状态相关。
  - 观察要点：系统参考图：室内避难点提供安排补给和休息的场景；此图不展示需求变化。
  - 来源：[Community wiki](https://thelongdark.fandom.com/wiki/Needs)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/305620/)（原图：`https://images.loopyhop.com/gameplayatlas/dee91c6bdc19a4f7f055c5b1.jpg`）
- **饥荒**（Don't Starve）：饥饿、生命和理智分开显示；寻找食物同时还要应对黑暗与理智变化。它没有把口渴设为同一套基础需求。
  - 观察要点：系统参考图：营地和角色状态提供生存循环语境，不表示所有需求同时下降。
  - 来源：[Community wiki](https://dontstarve.wiki.gg/wiki/Hunger)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/219740/)（原图：`https://images.loopyhop.com/gameplayatlas/5d68da08e2d5e608bcb3ae48.jpg`）

**对比**

漫漫长夜围绕身体补给安排日程；饥荒额外让理智参与决策，同样的食物路线会遇到不同压力。

**组合建议**

设计提案：资源复访路线按饥饿、疲劳和日落时间重新排序，让今天的最优路线不同于昨天。

**相关机制**：持续失血与紧急包扎（`survival-bleeding-triage`，生存）；疲劳积累与睡眠安排（`survival-fatigue-rest`，生存）；受伤部位改变行动能力（`survival-limb-impairment`，生存）；取水与净水准备（`survival-safe-water`，生存）

**上手演练**

- 情境：演示设定：饥饿还够两轮，疲劳只够一轮。
- 行动：先在营地休息一轮，放弃立即采果。
- 结果：精力恢复，但食物只够下一轮。
- 下一步：下一轮必须找食物，不能继续休息。

**小原型**

- 范围：small；交互：solo
- 第一步：先做两个需求条、采集和休息两个按钮，每次操作推进一轮。
- 常见坑：需求过多会把判断变成检查仪表；先让两项形成清楚冲突。
- 可观察的试玩问题：交换两个需求的下降速度，看玩家是否主动改变行动顺序。

---

## 取水与净水准备 · `survival-safe-water`

> 有水可喝，不代表现在喝最划算。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/survival-safe-water/
- 标签：planning, risk

**规则**

玩家找到水源后，选择直接饮用或先花燃料、容器和时间处理。安全水能补充行程，但携带量有限；水质标签和口渴状态让准备程度可见。

**核心循环**

1. 找到水源并判断水质
2. 准备容器与处理材料
3. 处理并装入随身储备
4. 按行程消耗并补充

**设计取舍**

- 现在很渴时，冒水质风险还是再等一次处理？
- 多带水更安全，却挤掉战利品或燃料容量。

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 处理耗时 | 长耗时让净水成为出发前计划；短耗时适合沿途快速补给。 |
| 水质信息 | 明确标注让风险可计算；模糊信息需要额外线索支持判断。 |

**代表案例**

- **漫漫长夜**（The Long Dark）：可以用火把雪融成不安全的水，再煮成饮用水；净水片提供另一种处理方式。
  - 观察要点：系统参考图：雪地小屋与户外行程说明储水需求，画面不展示煮水流程。
  - 来源：[Community wiki](https://thelongdark.fandom.com/wiki/Water_(Potable))
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/305620/)（原图：`https://images.loopyhop.com/gameplayatlas/63980c348d26fa5cde7b0d8e.jpg`）
- **绿色地狱**（Green Hell）：不安全水可能带来寄生虫；使用盛水容器在火上煮水，可获得安全饮水。
  - 观察要点：系统参考图：河流与丛林地形可见；这张图没有展示净水操作。
  - 来源：[Community wiki](https://greenhell.fandom.com/wiki/Hydration)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/815370/)（原图：`https://images.loopyhop.com/gameplayatlas/8a7aa2191ba2c7d7377bb2db.jpg`）

**对比**

漫漫长夜把融雪与煮水分成阶段；绿色地狱更突出已有水源的安全性和容器准备。

**组合建议**

设计提案：把净水设备与饮水放进同一负重预算，形成“背水赶路”和“带设备途中处理”两种准备方式。

**相关机制**：持续失血与紧急包扎（`survival-bleeding-triage`，生存）；多种生存需求抢时间（`survival-competing-needs`，生存）；疲劳积累与睡眠安排（`survival-fatigue-rest`，生存）；受伤部位改变行动能力（`survival-limb-impairment`，生存）

**上手演练**

- 情境：演示设定：只有一份燃料和两瓶脏水，下一段路要一瓶水。
- 行动：先处理一瓶，把另一瓶留在营地。
- 结果：获得安全饮水，但没有剩余燃料。
- 下一步：返程时要先搜集燃料，才能再次净水。

**小原型**

- 范围：small；交互：solo
- 第一步：用三种物品、一个净水按钮和两种水质做一段往返路线。
- 常见坑：别一开始模拟完整液体系统；先验证准备成本是否改变路线。
- 可观察的试玩问题：给玩家轻量长路与重载短路两种方案，观察是否按供水条件选路。

---

## 疲劳积累与睡眠安排 · `survival-fatigue-rest`

> 把睡觉放进日程，而不是等角色撑不住再补救。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/survival-fatigue-rest/
- 标签：planning, risk

**规则**

行动和清醒时间累积疲劳，削弱后续效率。玩家选择何时休息、休息多久以及在哪里睡；睡醒后的精力、时间和环境变化共同决定下一段活动。

**核心循环**

1. 估计剩余精力
2. 安排返程或临时休息
3. 睡眠推进世界时间
4. 按醒来状态重排行程

**设计取舍**

- 再做一件事能带回收益，但可能错过安全返程时间。
- 短睡保住白天，长睡减少下一次中断。

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 疲劳对行动的影响 | 先影响搬运或战斗会迫使提前安排；只在归零惩罚容易拖到最后一刻。 |
| 睡眠恢复曲线 | 前半段恢复快，鼓励小睡；越睡越有效则鼓励完整休整。 |

**代表案例**

- **漫漫长夜**（The Long Dark）：清醒和活动消耗疲劳条，疲劳会降低可携带负重，睡眠恢复精力。
  - 观察要点：系统参考图：室内休整点可用于规划返程，静态图不能显示恢复速度。
  - 来源：[Community wiki](https://thelongdark.fandom.com/wiki/Fatigue)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/305620/)（原图：`https://images.loopyhop.com/gameplayatlas/dee91c6bdc19a4f7f055c5b1.jpg`）
- **僵尸毁灭工程**（Project Zomboid）：单人模式中，疲劳增加睡眠需求并影响战斗；玩家寻找床等地点睡眠。多人是否需要睡眠由服务器设置决定。
  - 观察要点：系统参考图：积雪覆盖住宅区；这张图没有打开疲劳或营养面板。
  - 来源：[Community wiki](https://pzwiki.net/wiki/Sleep)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/108600/)（原图：`https://images.loopyhop.com/gameplayatlas/82b8278985f458c08af81dca.jpg`）

**对比**

漫漫长夜让疲劳直接改变搬运预算；僵尸毁灭工程还要考虑睡眠地点与周围威胁。

**组合建议**

设计提案：限时委托允许分段交货，玩家要在赶工和睡眠恢复之间安排两次出行。

**相关机制**：持续失血与紧急包扎（`survival-bleeding-triage`，生存）；多种生存需求抢时间（`survival-competing-needs`，生存）；受伤部位改变行动能力（`survival-limb-impairment`，生存）；取水与净水准备（`survival-safe-water`，生存）

**上手演练**

- 情境：演示设定：天黑前剩三轮，送货需两轮，精力只够一轮。
- 行动：先睡一轮恢复精力。
- 结果：能完成送货，但已没有绕路余量。
- 下一步：下次接单先比较距离与休息需求。

**小原型**

- 范围：small；交互：solo
- 第一步：只做白天倒计时、精力条和三个地点，睡眠按轮恢复。
- 常见坑：把睡觉做成长时间无法操作的等待会打断体验；允许加速。
- 可观察的试玩问题：观察玩家是否在精力耗尽前主动返程。

---

## 持续失血与紧急包扎 · `survival-bleeding-triage`

> 先阻止伤势继续扩大，再考虑把生命补满。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/survival-bleeding-triage/
- 标签：planning, risk

**规则**

受伤后除了立即损失生命，还可能持续失血。玩家在移动、战斗和包扎之间选择时机；处理伤口可以止住持续损失，却不会立即恢复全部伤势。

**核心循环**

1. 发现出血与剩余时间
2. 找短暂安全窗口
3. 消耗材料处理伤口
4. 脱险后恢复其他伤势

**设计取舍**

- 原地包扎有被打断风险，先跑又会继续失血。
- 材料有限时，应先处理流血最快的伤口。

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 失血速度 | 快失血强调即时避险；慢失血允许艰难返程。 |
| 治疗打断规则 | 允许保留部分进度会鼓励分段治疗；重置进度更需要完整安全窗口。 |

**代表案例**

- **僵尸毁灭工程**（Project Zomboid）：开放伤口可能出血，布条或绷带可包扎；颈部伤口尤其危险，止血不等于治愈感染或骨折。
  - 观察要点：系统参考图：街道上的火焰与僵尸群展示危险场景；没有显示治疗操作。
  - 来源：[Community wiki](https://pzwiki.net/wiki/Health)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/108600/)（原图：`https://images.loopyhop.com/gameplayatlas/492563c9215ef9e6b8549cc7.jpg`）
- **环世界**（RimWorld）：不同伤口的出血程度不同，医生照料伤口能阻止出血；生命安全和恢复行动能力是两个阶段。
  - 观察要点：系统参考图：殖民地布局提供救治场景，画面不能证明某个角色正在出血。
  - 来源：[Community wiki](https://rimworldwiki.com/wiki/Injuries)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/294100/)（原图：`https://images.loopyhop.com/gameplayatlas/dc230064ab79ceb0dcf9530d.jpg`）

**对比**

僵尸毁灭工程要求玩家亲自给身体部位包扎；环世界把救治交给可调度的医生与病床。

**组合建议**

设计提案：绷带也占背包重量，出发时要在多带急救物资和多带战利品之间取舍；撤退时减轻负重可以缩短带伤暴露的时间。

**相关机制**：多种生存需求抢时间（`survival-competing-needs`，生存）；疲劳积累与睡眠安排（`survival-fatigue-rest`，生存）；受伤部位改变行动能力（`survival-limb-impairment`，生存）；取水与净水准备（`survival-safe-water`，生存）

**上手演练**

- 情境：演示设定：生命剩六格，每轮流血一格，出口还有四轮。
- 行动：花一轮躲进房间包扎。
- 结果：生命降到五格，但之后不再持续下降。
- 下一步：带着伤势撤离，之后再恢复生命。

**小原型**

- 范围：small；交互：solo
- 第一步：一个出血状态、一个可中断包扎动作和一条撤退路线就能验证。
- 常见坑：大量伤口类型会分散核心判断；先只做轻重两级出血。
- 可观察的试玩问题：记录玩家能否解释为什么先包扎或先移动。

---

## 伤口清洁与感染预防 · `survival-wound-cleanliness`

> 今天省下的护理，可能变成明天的新麻烦。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/survival-wound-cleanliness/
- 标签：planning, risk

**规则**

伤口在恢复期间仍有状态变化。玩家清洁伤口、选择敷料并检查是否需要更换；即时目标是控制风险，反馈则是伤口状态和后来是否出现感染。

**核心循环**

1. 检查伤口和敷料状态
2. 选择清洁或更换
3. 消耗用品并继续活动
4. 过一段时间复查

**设计取舍**

- 把最后一份清洁用品用于旧伤，还是留给下一次意外？
- 立即停下工作复查伤口，还是等这轮任务结束再处理？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 感染提示延迟 | 延迟反馈让预防重要，也需要日志说明原因，避免像随机惩罚。 |
| 敷料消耗速度 | 过快会变成重复家务；适中速度能形成出发前检查。 |

**代表案例**

- **僵尸毁灭工程**（Project Zomboid）：干净和消毒敷料降低普通伤口感染风险，脏敷料需要更换。普通伤口感染与致命的僵尸病毒感染是两回事。
  - 观察要点：系统参考图：积雪中的湖边住宅可见；这张图没有显示伤口清洁过程。
  - 来源：[Community wiki](https://pzwiki.net/wiki/Health)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/108600/)（原图：`https://images.loopyhop.com/gameplayatlas/1f0b6d4db3c1b1bfe043b12d.jpg`）
- **绿色地狱**（Green Hell）：感染伤口需要不同于普通包扎的处理；通过身体检查查看局部变化，再使用相应用品处理。
  - 观察要点：系统参考图：生存手册展示伤口与治疗材料示意；这张图没有展示实际治疗结果。
  - 来源：[Community wiki](https://greenhell.fandom.com/wiki/Infection)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/815370/)（原图：`https://images.loopyhop.com/gameplayatlas/0d2e57a273fe478562691225.jpg`）

**对比**

僵尸毁灭工程强调敷料在持续恢复中的状态；绿色地狱更强调辨认伤口并匹配处理方式。

**组合建议**

设计提案：护理箱格数有限，玩家在多带干净敷料与携带其他物资之间做准备。

**相关机制**：持续失血与紧急包扎（`survival-bleeding-triage`，生存）；多种生存需求抢时间（`survival-competing-needs`，生存）；疲劳积累与睡眠安排（`survival-fatigue-rest`，生存）；受伤部位改变行动能力（`survival-limb-impairment`，生存）

**上手演练**

- 情境：演示设定：一处旧伤的敷料变脏，背包只有一份干净敷料。
- 行动：先换敷料，再缩短本次外出路线。
- 结果：旧伤风险降低，但新受伤时没有备用。
- 下一步：回来补充用品后再进行长途探索。

**小原型**

- 范围：small；交互：solo
- 第一步：做清洁、脏污、感染三种可见状态；只需一类伤口和两种物资。
- 常见坑：不要把现实医疗知识作为玩家必备条件；道具提示应说明游戏内用途。
- 可观察的试玩问题：让玩家不查攻略处理两次伤口，检查是否理解状态变化。

---

## 检查身体定位问题 · `survival-body-inspection`

> 先找出哪里出问题，才能用对处理方法。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/survival-body-inspection/
- 标签：information, discovery

**规则**

系统先给出疼痛或异常提示，玩家打开身体视图逐部位检查，再选择相应工具处理。信息不是一次全部弹出；发现的位置和外观决定下一步操作。

**核心循环**

1. 察觉异常提示
2. 查看具体身体部位
3. 辨认问题并选择工具
4. 处理后重新检查

**设计取舍**

- 先快速检查最可能的部位，还是全面排查？
- 看到表面伤口后还要不要查找其他问题？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 线索精确度 | 提示越模糊越强调观察，但必须有可辨认的外观或部位线索。 |
| 检查成本 | 检查占用时间会带来时机取舍；免费检查更适合慢节奏诊断。 |

**代表案例**

- **绿色地狱**（Green Hell）：玩家旋转查看四肢，发现水蛭或伤口，并把处理物品拖到对应位置。
  - 观察要点：系统参考图：角色伸出带伤的手臂供检查；这张图没有展示完整治疗过程。
  - 来源：[Community wiki](https://greenhell.fandom.com/wiki/Body_Inspection)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/815370/)（原图：`https://images.loopyhop.com/gameplayatlas/bb8aad543806e57e7cd7a855.jpg`）
- **僵尸毁灭工程**（Project Zomboid）：健康面板把身体分为多个部位，显示各部位伤势并提供处理操作；相比三维观察更偏列表诊断。
  - 观察要点：系统参考图：角色、僵尸与屏幕边缘的状态图标可见；身体健康面板没有打开。
  - 来源：[Community wiki](https://pzwiki.net/wiki/Health)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/108600/)（原图：`https://images.loopyhop.com/gameplayatlas/10e5ae26ef536b2c8bf2e00f.jpg`）

**对比**

绿色地狱让玩家亲眼寻找局部异常；僵尸毁灭工程把定位信息集中到部位列表，读信息的成本更低。

**组合建议**

设计提案：用伤口位置和环境线索推断刚才触发了什么危险，并为下一次路线选择提供依据。

**相关机制**：语境推断陌生语言（`puzzles-language-decoding`，解谜）；多线索还原事件（`puzzles-scene-deduction`，解谜）；从例题归纳视觉规则（`puzzles-visual-rule-learning`，解谜）；切断疾病传播路线（`survival-contagion-control`，生存）

**上手演练**

- 情境：演示设定：行走后出现异常提示，但没有说明原因。
- 行动：检查左腿，发现附着的小虫。
- 结果：移除后警告消失，状态停止恶化。
- 下一步：记住这片水域，下次穿越后主动检查。

**小原型**

- 范围：small；交互：solo
- 第一步：先用一张二维身体图、四个检查区域和两种异常实现完整循环。
- 常见坑：第一版无需可旋转三维人体；关键是线索、位置和处理动作对应清楚。
- 可观察的试玩问题：不给答案提示，看玩家能否通过检查找到并处理异常。

---

## 食物搭配与长期营养 · `survival-balanced-nutrition`

> 吃饱之后，还要考虑食物补充了什么，以及长期只吃一种东西的代价。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/survival-balanced-nutrition/
- 标签：planning, economy

**规则**

不同食物补充不同营养或热量，角色状态会根据一段时间的摄入变化。玩家需要调整食物组合，而不是只找回复最多的食物；具体后果必须在界面里解释清楚。

**核心循环**

1. 查看缺少的营养或能量
2. 寻找互补食材
3. 分配并吃下食物
4. 根据状态变化调整下一餐

**设计取舍**

- 背包只剩一个位置，要补短缺营养还是囤常见食物？
- 现在吃下高热量食物，还是留给下一次长途行动？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 缺项后果 | 缺项影响体力、状态上限或长期体重，会产生不同节奏；不要把所有后果都叠上。 |
| 食物互补程度 | 每种食物都能补全部需求时，搭配选择会消失。 |

**代表案例**

- **绿色地狱**（Green Hell）：手表分别显示蛋白质、脂肪、碳水和水分；缺项会降低生命上限，因此吃一种食物不能解决全部需求。
  - 观察要点：系统参考图：角色查看腕表，周围是丛林；这张图没有展示进食前后的数值变化。
  - 来源：[Community wiki](https://greenhell.fandom.com/wiki/Macro_Elements)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/815370/)（原图：`https://images.loopyhop.com/gameplayatlas/5ad43dc7d0d24dc3235630ac.jpg`）
- **僵尸毁灭工程**（Project Zomboid）：游戏区分饥饿感与热量收支；长期摄入会影响体重，体重又影响行动能力。
  - 观察要点：系统参考图：积雪覆盖住宅区；这张图没有打开疲劳或营养面板。
  - 来源：[Community wiki](https://pzwiki.net/wiki/Nutrition)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/108600/)（原图：`https://images.loopyhop.com/gameplayatlas/82b8278985f458c08af81dca.jpg`）

**对比**

绿色地狱把短缺直接呈现在多项读数上；僵尸毁灭工程更强调持续饮食对体重的累积影响。

**组合建议**

设计提案：让出发前配餐同时覆盖两种短缺，玩家在轻便、保质和营养之间取舍。

**相关机制**：加工保鲜（`cooking-food-preservation`，烹饪）；同类食材替换（`cooking-ingredient-substitution`，烹饪）；持续失血与紧急包扎（`survival-bleeding-triage`，生存）；多种生存需求抢时间（`survival-competing-needs`，生存）

**上手演练**

- 情境：演示设定：角色不饿，但蛋白质条已低，背包里有果子和鱼。
- 行动：把果子留作路上食物，先烹调鱼。
- 结果：短缺得到补充，可用状态上限恢复。
- 下一步：下一次采集优先寻找脂肪来源，避免再次只收果子。

**小原型**

- 范围：small；交互：solo
- 第一步：用三类营养、六种食物和一个清楚显示缺项的面板开始。
- 常见坑：不要先模拟真实人体；只保留玩家能读懂并据此换食物的因果。
- 可观察的试玩问题：给两组库存，观察玩家能否说明为什么要换一道食物。

---

## 压力积累与失控风险 · `survival-stress-crisis`

> 坏事不断发生时，角色可能暂时不再听指挥，休息和安抚因此有了价值。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/survival-stress-crisis/
- 标签：risk, planning

**规则**

事件和环境改变压力或心情。越接近危险区，继续工作或冒险的收益就越需要与失控后果比较；缓解压力会占用时间、资源或队伍位置。

**核心循环**

1. 观察压力及其来源
2. 选择继续任务或缓解
3. 承担波动或失控结果
4. 调整队伍与工作安排

**设计取舍**

- 让压力高的人再做一轮，还是现在换人？
- 用稀缺资源快速安抚，还是接受休息造成的停工？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 风险提示 | 明确显示危险区和主要原因，玩家才会把危机当作可管理的结果。 |
| 失控持续与影响 | 短暂拒绝行动与伤害队友需要完全不同的预警和恢复空间。 |

**代表案例**

- **环世界**（RimWorld）：低心情可能触发精神崩溃，使殖民者暂时脱离正常工作；需求、环境和个人特质都会影响风险。
  - 观察要点：系统参考图：殖民地的房间和工作设施展示心情管理所处的生活环境。
  - 来源：[Community wiki](https://rimworldwiki.com/wiki/Mental_break)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/294100/)（原图：`https://images.loopyhop.com/gameplayatlas/dc230064ab79ceb0dcf9530d.jpg`）
- **暗黑地牢**（Darkest Dungeon）：远征积累压力，达到门槛时角色会进行判定，可能产生负面折磨，也可能出现英勇状态。
  - 观察要点：系统参考图：战斗中的角色反馈有助于理解队伍压力，但具体门槛以规则来源为准。
  - 来源：[Community wiki](https://darkestdungeon.wiki.gg/wiki/Stress)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/262060/)（原图：`https://images.loopyhop.com/gameplayatlas/5d39e671a5addb309fec830f.jpg`）

**对比**

环世界的压力来自持续生活并打断工作安排；暗黑地牢把压力集中到一次远征和关键判定上。

**组合建议**

设计提案：让熟悉彼此的同伴承担安抚任务，但占用本可用于探索的位置。

**相关机制**：持续失血与紧急包扎（`survival-bleeding-triage`，生存）；多种生存需求抢时间（`survival-competing-needs`，生存）；疲劳积累与睡眠安排（`survival-fatigue-rest`，生存）；受伤部位改变行动能力（`survival-limb-impairment`，生存）

**上手演练**

- 情境：演示设定：矿工压力接近红区，还有一批矿石未搬。
- 行动：停下采矿，安排一轮休息，让另一人搬运。
- 结果：本轮产量下降，但矿工回到可控状态。
- 下一步：以后在连续夜班前预留替班人。

**小原型**

- 范围：small；交互：solo
- 第一步：先做一个角色、三种压力来源和两种缓解动作，危机只用一种短暂拒绝行动。
- 常见坑：不要用大量不可预测的惩罚遮住原因；先让玩家理解压力从哪里来。
- 可观察的试玩问题：发生一次危机后，观察玩家下一轮是否主动改变安排。

---

## 淋湿、受冻与取暖 · `survival-weather-exposure`

> 天气改变身体状态，玩家要为赶路、避雨和烘干安排顺序。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/survival-weather-exposure/
- 标签：planning, spatial

**规则**

暴露在雨雪或低温中会积累不利状态；衣物、遮蔽和火源改变暴露或恢复速度。路线不只是距离问题，也取决于途中能否停靠和恢复。

**核心循环**

1. 判断天气和自身状态
2. 选择防护及停靠点
3. 在暴露中移动
4. 避雨取暖后重新出发

**设计取舍**

- 走短但无遮蔽的路，还是绕经安全火源？
- 等衣服干透再走，还是趁天亮继续赶路？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 暴露累积速度 | 越快越强调临时避难；越慢越强调出发前规划。 |
| 遮蔽恢复效率 | 停靠点恢复越快，地图上的避难设施越能影响路线。 |

**代表案例**

- **漫漫长夜**（The Long Dark）：衣物提供保暖和防风，受湿、冻结和损坏会影响防护；玩家需要管理衣物与取暖条件。
  - 观察要点：系统参考图：雪地道路和木屋形成暴露路段与潜在避难点的对照。
  - 来源：[Community wiki](https://thelongdark.fandom.com/wiki/Clothing)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/305620/)（原图：`https://images.loopyhop.com/gameplayatlas/63980c348d26fa5cde7b0d8e.jpg`）
- **英灵神殿**（Valheim）：湿冷状态影响恢复表现，靠近火源可以加快去除湿透并抵消寒冷，形成出行与取暖循环。
  - 观察要点：系统参考图：林地中的营火展示可停下恢复的环境节点。
  - 来源：[Community wiki](https://valheim.fandom.com/wiki/Fire_(effect))
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/892970/)（原图：`https://images.loopyhop.com/gameplayatlas/e1ecfb67a07b41221ac1f377.jpg`）

**对比**

漫漫长夜重点是衣物防护和长时间暴露；英灵神殿用状态效果与火源形成更直接的恢复节奏。

**组合建议**

设计提案：亲自抵达营地并修好炉子后，才解锁这个快速旅行节点；火灭后节点暂时停用，返程前要决定是否留下燃料。

**相关机制**：食物搭配与长期营养（`survival-balanced-nutrition`，生存）；持续失血与紧急包扎（`survival-bleeding-triage`，生存）；多种生存需求抢时间（`survival-competing-needs`，生存）；切断疾病传播路线（`survival-contagion-control`，生存）

**上手演练**

- 情境：演示设定：直穿湖岸需两轮，沿林中火屋走需三轮。
- 行动：湿衣状态下选择火屋路线。
- 结果：多花一轮，但抵达时保留足够体力。
- 下一步：在火屋补充燃料，使返程也有停靠点。

**小原型**

- 范围：small；交互：solo
- 第一步：先做湿透和寒冷两种状态、三个路线节点与一处可点燃火源。
- 常见坑：无需一开始做动态气候和布料模拟；状态变化必须在移动前可估计。
- 可观察的试玩问题：用一次降雨改变条件，看玩家是否重新选择路线。

---

## 受伤部位改变行动能力 · `survival-limb-impairment`

> 腿伤影响撤离，手伤影响作战，同样的掉血会产生不同的处理顺序。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/survival-limb-impairment/
- 标签：planning, risk

**规则**

伤害落在具体部位，并削弱该部位关联的行动。玩家除了保住生命，还要判断哪项能力最急需恢复，并通过换人、保护或改变路线渡过恢复期。

**核心循环**

1. 读取受伤位置和功能影响
2. 调整动作或队伍分工
3. 治疗并保护受伤者
4. 恢复后重新分配任务

**设计取舍**

- 先治疗跑不动的侦察员，还是拿不稳武器的护卫？
- 带伤坚持原计划，还是改走允许慢速撤离的路线？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 部位数量 | 少量明确部位比很多差异不明显的部位更容易形成可读决策。 |
| 功能损失强度 | 完全失能会迫使替换，部分衰减则允许玩家评估是否硬撑。 |

**代表案例**

- **剑士**（Kenshi）：伤害按身体部位记录，腿部受伤会降低移动速度；严重伤害会迫使队伍处理撤离和救援。
  - 观察要点：系统参考图：角色面板中分列身体部位的状态条，旁边是队伍与场景。
  - 来源：[Community wiki](https://kenshi.fandom.com/wiki/Damage)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/233860/)（原图：`https://images.loopyhop.com/gameplayatlas/0b817fa42d973c655e325e3d.jpg`）
- **环世界**（RimWorld）：损伤降低对应身体部位效率，进而影响移动、操作等能力；受伤者的工作安排因此需要调整。
  - 观察要点：系统参考图：殖民者面板和基地环境提供查看人物状态与安排任务的语境。
  - 来源：[Community wiki](https://rimworldwiki.com/wiki/Injuries)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/294100/)（原图：`https://images.loopyhop.com/gameplayatlas/3c244c3c6e003889e534751f.jpg`）

**对比**

剑士让移动受损直接影响野外队伍撤离；环世界把身体能力连接到整个殖民地的工作分配。

**组合建议**

设计提案：腿伤角色可以留在掩体后支援，由移动正常的队友执行侧翼任务。

**相关机制**：持续失血与紧急包扎（`survival-bleeding-triage`，生存）；多种生存需求抢时间（`survival-competing-needs`，生存）；疲劳积累与睡眠安排（`survival-fatigue-rest`，生存）；取水与净水准备（`survival-safe-water`，生存）

**上手演练**

- 情境：演示设定：弓手右臂受伤，搬运工左腿受伤。
- 行动：让弓手轻装带路，给搬运工治疗并减负。
- 结果：队伍暂时放弃远程交战，但能够一起撤回。
- 下一步：回营后再恢复弓手的作战能力。

**小原型**

- 范围：medium；交互：solo
- 第一步：用腿和手两类部位分别关联移动与攻击，只做一种治疗和一个替换角色。
- 常见坑：部位系统会牵动动画、装备与AI；原型先用图标和数值反馈。
- 可观察的试玩问题：交换两人的受伤部位，看玩家是否改变分工，而不只是重复点治疗。

---

## 暂时压住症状再撤离 · `survival-temporary-relief`

> 处理症状可以争取行动窗口，但并不等于伤势已经恢复。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/survival-temporary-relief/
- 标签：timing, risk

**规则**

症状和根本伤势分开记录。临时处理减轻某项惩罚，效果结束后问题可能仍在；玩家需要利用窗口返回安全点或完成真正的恢复。

**核心循环**

1. 确认症状限制了什么
2. 决定是否使用临时缓解
3. 在有效期内行动
4. 结束前安排后续处理

**设计取舍**

- 现在缓解症状赶回营地，还是留给更危险的路段？
- 趁暂时能行动继续探索，还是优先解决伤势？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 有效窗口 | 窗口要足以完成一个明确行动，过短会沦为反复补药。 |
| 症状与伤势提示 | 界面应同时保留伤势和缓解倒计时，避免让玩家误以为已经治愈。 |

**代表案例**

- **僵尸毁灭工程**（Project Zomboid）：止痛药降低疼痛，却不会替代伤口治疗；作用消退后仍需根据真实伤势安排休息和处理。
  - 观察要点：系统参考图：街道上的火焰与僵尸群展示危险场景；没有显示治疗操作。
  - 来源：[Community wiki](https://pzwiki.net/wiki/Painkillers)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/108600/)（原图：`https://images.loopyhop.com/gameplayatlas/492563c9215ef9e6b8549cc7.jpg`）
- **漫漫长夜**（The Long Dark）：扭伤带来的疼痛与扭伤本身分别处理；缓解疼痛不意味着相关伤势已经恢复。
  - 观察要点：系统参考图：室内据点展示可以停下处理伤势的环境，不直接展示治疗菜单。
  - 来源：[Community wiki](https://thelongdark.fandom.com/wiki/Pain)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/305620/)（原图：`https://images.loopyhop.com/gameplayatlas/dee91c6bdc19a4f7f055c5b1.jpg`）

**对比**

僵尸毁灭工程把疼痛作为影响行动的独立症状；漫漫长夜明确区分扭伤处理和疼痛缓解。

**组合建议**

设计提案：急救包只装得下临时缓解品和一种治疗材料，出发前要决定自己能应对什么。

**相关机制**：持续失血与紧急包扎（`survival-bleeding-triage`，生存）；多种生存需求抢时间（`survival-competing-needs`，生存）；疲劳积累与睡眠安排（`survival-fatigue-rest`，生存）；受伤部位改变行动能力（`survival-limb-impairment`，生存）

**上手演练**

- 情境：演示设定：腿伤让每次移动多花一轮，营地还有三步。
- 行动：使用持续三步的临时缓解物品。
- 结果：按正常速度回营，但腿伤图标仍保留。
- 下一步：在效果结束前开始休息治疗。

**小原型**

- 范围：small；交互：solo
- 第一步：用一个伤势、一个独立症状和一枚可见倒计时做出撤离场景。
- 常见坑：缓解与治愈若使用同一种反馈会误导玩家；让症状图标变化，伤势图标保留。
- 可观察的试玩问题：观察玩家是否能说清“现在能行动”与“伤已经好了”的区别。

---

## 切断疾病传播路线 · `survival-contagion-control`

> 处理病人之外，还要找出问题通过接触、食物或空气怎样传过去。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/survival-contagion-control/
- 标签：information, planning

**规则**

疾病按明确路径传播，隔离或清洁只对对应路径有效。玩家先定位传播链，再改变接触、物流或设施安排，并等待后续病例验证措施是否有效。

**核心循环**

1. 发现病例并追踪共同接触
2. 判断实际传播路径
3. 隔离接触或清洁污染链
4. 监测新病例并调整

**设计取舍**

- 先暂停生产找源头，还是维持供给并保护关键人员？
- 有限空间用来隔离个体，还是改造共用设施？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 传播路径数量 | 一条可解释路径就能成立；增加路径必须提供可追踪证据。 |
| 症状延迟 | 延迟让追踪更有挑战，但过长且无日志会使玩家无法建立因果。 |

**代表案例**

- **缺氧**（Oxygen Not Included）：病菌可附着于物质并通过特定路径造成疾病，例如食物中毒需要病菌经进食进入；卫生设施和物流可切断污染链。
  - 观察要点：系统参考图：殖民地设施和管线展示卫生安排的空间语境，不代表图中已发生疾病。
  - 来源：[Community wiki](https://oxygennotincluded.wiki.gg/wiki/Germs)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/457140/)（原图：`https://images.loopyhop.com/gameplayatlas/f3a7ee8a10af5551a879803f.jpg`）
- **生态位：遗传生存**（Niche - a genetics survival game）：生病个体可能把疾病传给邻近成员，分开站位能减少接触传播，同时会影响群体行动安排。
  - 观察要点：系统参考图：动物分布在不同高度的栖息地格子上；免疫基因详情没有打开。
  - 来源：[Community wiki](https://niche.fandom.com/wiki/Status_Affliction)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/440650/)（原图：`https://images.loopyhop.com/gameplayatlas/da507bf8260e650e5f388da3.jpg`）

**对比**

缺氧要求追踪环境和物资中的病菌；Niche把问题压缩到成员之间的空间接触。

**组合建议**

设计提案：为清洁区和隔离区安排不同入口，让设施布局直接影响传播机会。

**相关机制**：房间资格判定（`building-room-requirements`，建造）；食物搭配与长期营养（`survival-balanced-nutrition`，生存）；持续失血与紧急包扎（`survival-bleeding-triage`，生存）；检查身体定位问题（`survival-body-inspection`，生存）

**上手演练**

- 情境：演示设定：三个角色用同一张餐桌，已经有一个出现症状。
- 行动：查看日志发现问题来自同一批食物，停用该批库存。
- 结果：后续进食不再产生新病例，现有病人仍需要恢复。
- 下一步：为食物加工处增加清洁步骤，再恢复供餐。

**小原型**

- 范围：medium；交互：solo
- 第一步：先做五个角色、一条经食物传播的路径和可查看的接触日志。
- 常见坑：不要同时模拟空气、接触、潜伏与变异；先证明玩家能找出一条传播链。
- 可观察的试玩问题：给一次污染事件，观察玩家能否找对源头，并用后续无新病例验证措施。

---
