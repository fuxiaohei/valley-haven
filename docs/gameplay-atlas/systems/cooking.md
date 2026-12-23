# 烹饪（cooking）

> 食谱、食材替换、保鲜与餐前搭配。

共 10 条机制。数据来自 [Gameplay Atlas](https://gameplayatlas.loopyhop.com/)，中文内容取自原站 `catalog.json`。

---

## 食谱知识解锁 · `cooking-recipe-learning`

> 先获得做法，再把现有材料变成新的行动选项。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/cooking-recipe-learning/
- 标签：discovery, progression, information
- 预览案例：`1`

**规则**

玩家通过节目、关系或探索学到食谱，再准备材料并在合适的设施制作。知道配方和拥有材料是两道独立门槛；新菜谱列表提供明确的成长反馈。

**核心循环**

1. 发现食谱线索
2. 取得配方
3. 备齐食材
4. 首次制作并解锁用途

**设计取舍**

- 先追容易取得的食谱，还是为关键增益专门跑一趟？
- 今天的时间用来找新做法，还是先收齐已学会菜谱的材料，准备明天出发？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 获取频率 | 密集解锁鼓励试菜；稀疏解锁让每张配方成为旅程奖励。 |
| 来源可见度 | 明确提示降低查攻略需求；模糊线索增加寻宝感，也会漏掉内容。 |

**代表案例**

- **星露谷物语**（Stardew Valley）：多数菜谱必须先学会，来源包括料理节目、友好关系和商店；可在农舍厨房或使用野炊工具制作已学会的料理。
  - 观察要点：厨房与电视同处生活空间：配方获取被嵌入日常作息。系统参考图，未显示解锁过程。
  - 来源：[Official game wiki](https://stardewvalleywiki.com/Cooking)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/413150/)（原图：`https://images.loopyhop.com/gameplayatlas/e8ac163566256bf6c265ec74.jpg`）
- **漫漫长夜**（The Long Dark）：《远方传说》的 Frontier Cooking 加入多材料料理；部分独特食谱需要在世界中找到。该案例依赖 DLC。
  - 观察要点：室内炉具与储物空间构成长期求生的生活据点。系统参考图，未显示独特食谱。
  - 来源：[Developer documentation](https://www.thelongdark.com/news/dev-diary-june-2023/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/305620/)（原图：`https://images.loopyhop.com/gameplayatlas/dee91c6bdc19a4f7f055c5b1.jpg`）

**对比**

《星露谷物语》把配方分散到日常日历与人际往来；《漫漫长夜》让特殊配方成为地图探索奖励。

**组合建议**

组合创意：旅馆住客口述缺了一步的家乡菜，玩家到其故乡调查后补全食谱。

**相关机制**：能力解锁旧路径（`exploration-ability-gates`，探索）；目标风味评分（`cooking-judged-flavor`，烹饪）；餐前增益搭配（`cooking-meal-loadout`，烹饪）；定量配料（`cooking-measurement-precision`，烹饪）

**上手演练**

- 情境：你有鱼和蔬菜，却还不会做能恢复更多体力的鱼汤。
- 行动：你去完成厨师的教学任务，取得做法后备齐材料。
- 结果：菜谱里出现可制作的鱼汤，原有材料获得了新用途。
- 下一步：根据下一次出行需要，选择继续学菜还是先做这道。

**小原型**

- 范围：small；交互：solo
- 第一步：做3张食谱卡、两个知识来源和少量材料，分别显示“不会做”和“缺材料”。
- 常见坑：食谱数量一多容易只剩清单收集；先让每道新菜解决一个清楚的行动需求。
- 可观察的试玩问题：玩家缺少目标菜时，能否判断应该先找做法，还是补食材？

---

## 同类食材替换 · `cooking-ingredient-substitution`

> 满足配方条件即可换料，把稀缺材料留给更重要的用途。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/cooking-ingredient-substitution/
- 标签：economy, planning, optimization

**规则**

配方可以要求具体物品，也可以要求食材类别或属性。玩家在满足条件的前提下选择便宜、过剩或快坏的材料；结果取决于规则，而不只是背下一组固定名称。

**核心循环**

1. 查看必须条件
2. 选择可替代材料
3. 检查冲突与成本
4. 制作并保留贵重食材

**设计取舍**

- 用高价鱼做普通菜，还是换成便宜鱼？
- 替换后仍满足所有条件吗，是否触发另一配方？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 替代范围 | 范围越宽越能救活杂乱库存；太宽会抹平食材身份。 |
| 冲突规则透明度 | 提前预览结果鼓励优化；隐藏优先级会把首次尝试变成试错。 |

**代表案例**

- **饥荒联机版**（Don't Starve Together）：烹饪锅按肉、蔬菜等食材值和特定条件判定结果；不同材料组合可能满足同一道菜，也可能因限制或优先级变成另一道菜。
  - 观察要点：营地右侧可见烹饪锅等设施，食材组合在这个固定工位处理。系统参考图，未展示具体配料槽与判定。
  - 来源：[Community game wiki](https://dontstarve.wiki.gg/wiki/Crock_Pot/DST)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/322330/)（原图：`https://images.loopyhop.com/gameplayatlas/63deb8a2580b97e1b7511b04.jpg`）
- **星露谷物语**（Stardew Valley）：生鱼片使用“任意鱼”作为材料，玩家可以用低价值鱼；烹饪界面按配方消耗材料，需要注意不要误用昂贵鱼。
  - 观察要点：厨房与冰箱将材料储备接入烹饪。系统参考图，未显示任意鱼配方。
  - 来源：[Official game wiki](https://stardewvalleywiki.com/Cooking)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/413150/)（原图：`https://images.loopyhop.com/gameplayatlas/e8ac163566256bf6c265ec74.jpg`）

**对比**

饥荒的替换会影响配方判定；星露谷的同类替换主要改变机会成本。

**组合建议**

组合创意：餐厅菜单允许同类替换，但每种替代食材带来不同过敏原与顾客偏好，需要按订单配料。

**相关机制**：自动贸易路线（`commerce-trade-route-programming`，商业与贸易）；加工保鲜（`cooking-food-preservation`，烹饪）；餐前增益搭配（`cooking-meal-loadout`，烹饪）；分阶段备料组装（`cooking-preparation-chain`，烹饪）

**上手演练**

- 情境：这道菜需要一份鱼，你手里有便宜小鱼和高价稀有鱼。
- 行动：你选便宜鱼，并确认它仍满足配方的其他条件。
- 结果：做出合格菜品，同时留下可单独高价出售的稀有鱼。
- 下一步：下次库存变化时重新选料，不必固定用同一物品。

**小原型**

- 范围：small；交互：solo
- 第一步：做“任意鱼＋蔬菜”与一个更严格配方，让玩家看到材料类别和预期结果。
- 常见坑：隐藏配方优先级会使替换结果难解释，先明确哪条规则决定最后出锅的菜。
- 可观察的试玩问题：当某种材料涨价或快过期时，玩家是否能主动替换并保留贵重材料？

---

## 出锅时机窗口 · `cooking-heat-window`

> 熟了不等于完成：必须在过火之前取走。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/cooking-heat-window/
- 标签：timing, risk, time

**规则**

食物放入热源后随时间变化，进入可取出的熟成窗口，继续加热则烧焦或引发事故。玩家需要离开做别的事，同时记住回来的时机；声音、颜色或进度条承担提醒。

**核心循环**

1. 放入生食
2. 等待同时做其他事
3. 辨认完成反馈
4. 及时取出

**设计取舍**

- 守着炉子保证成功，还是利用等待时间处理其他工作？
- 两锅同时完成时先救哪一锅？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 安全窗口 | 窗口更短提高注意切换压力；更长适合轻松的营地节奏。 |
| 烧焦代价 | 损失材料促使谨慎；连锁火灾会把个人失误变成团队危机。 |

**代表案例**

- **英灵神殿**（Valheim）：烹饪架上的生肉熟后可取下；继续留在火上会变成煤，要求玩家留意烹饪状态。
  - 观察要点：营火与简易营地展示野外加热的生活场景。系统参考图，未显示完整熟成计时。
  - 来源：[Community game wiki](https://valheimwiki.net/en/buildings/cooking-station)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/892970/)（原图：`https://images.loopyhop.com/gameplayatlas/e1ecfb67a07b41221ac1f377.jpg`）
- **胡闹厨房 2**（Overcooked! 2）：锅具在食物煮好后需要及时处理，忽视警报会烧焦并可能起火；灭火又会占用厨师时间。
  - 观察要点：热源、工作台与水域把厨房分成不同区域，离开炉具需要移动时间。系统参考图。
  - 来源：[Developer documentation](https://www.team17.com/news/the-a-z-of-overcooked-2)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/728880/)（原图：`https://images.loopyhop.com/gameplayatlas/31072da3a0ba97537f017ae4.jpg`）

**对比**

英灵神殿用单份材料损失提醒照看火候；胡闹厨房把过火升级为会阻塞流程的公共事故。

**组合建议**

组合创意：自动炉能保证不烧焦，但手动掌握窄窗口可获得额外品质，让自动化与手艺各有价值。

**相关机制**：限时订单排序（`cooking-order-triage`，烹饪）；加工保鲜（`cooking-food-preservation`，烹饪）；副产物消纳与回流（`automation-byproduct-loop`，自动化）；电力供需平衡（`automation-power-budget`，自动化）

**上手演练**

- 情境：汤还要等一会儿才熟，旁边有菜需要切。
- 行动：你趁等待切菜，听到熟成提示后立刻回来取锅。
- 结果：在可取窗口内出锅成功；拖太久则过火损失食材。
- 下一步：下一锅开火前，按上次的耗时重新安排并行工作。

**小原型**

- 范围：small；交互：solo
- 第一步：只做一个炉灶、一道有生／熟／焦三态的菜，再配一个耗时短任务。
- 常见坑：过早做复杂物理搬运会掩盖时间取舍；先保证熟成提示可靠且可被发现。
- 可观察的试玩问题：玩家能否离开炉灶去做事，并根据提示及时返回，而不是一直原地等？

---

## 分阶段备料组装 · `cooking-preparation-chain`

> 把一道菜拆成有先后关系、可并行准备的工序。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/cooking-preparation-chain/
- 标签：planning, optimization, cooperation

**规则**

玩家把原料依次变成中间状态，再将满足条件的组件合为成品。部分步骤必须先完成，部分可以并行；交付错误状态或漏配料不能完成订单。

**核心循环**

1. 读配方依赖
2. 并行处理原料
3. 完成加热或加工
4. 组装装盘

**设计取舍**

- 提前批量切菜，还是避免台面被半成品占满？
- 把哪一步交给另一个人才能减少等待？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 依赖层数 | 层数更多强化计划和记忆，但也增加新手犯错概率。 |
| 共享中间料 | 多道菜共用基础料方便批处理，也制造争抢。 |

**代表案例**

- **胡闹厨房 2**（Overcooked! 2）：披萨等料理需要切料、组合并烘烤，再送上餐盘；不同菜式要求不同处理顺序。
  - 观察要点：近景可见厨师、台面和热狗等食材的组装场景。系统参考图，不是披萨步骤演示。
  - 来源：[Developer documentation](https://www.team17.com/news/the-a-z-of-overcooked-2)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/728880/)（原图：`https://images.loopyhop.com/gameplayatlas/99b42b767dcd1921ab77fea2.jpg`）
- **PlateUp!**（PlateUp!）：披萨需要处理面团并加入番茄和奶酪，烹饪后按份取用；一份加工可供应多次服务。
  - 观察要点：多处工作台、烹饪设备与餐桌构成并行工作区域。系统参考图，未展开完整披萨配方。
  - 来源：[Official game wiki](https://wiki.plateupgame.com/recipes/Pizza)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1599600/)（原图：`https://images.loopyhop.com/gameplayatlas/4d32b1bb793d12e94bc90155.jpg`）

**对比**

胡闹厨房强调关卡内搬运与配合；PlateUp 的多份成品让批次大小也进入计划。

**组合建议**

组合创意：面团可分支成面包或披萨，上午先做通用半成品，中午依据实际订单决定最后工序。

**相关机制**：同类食材替换（`cooking-ingredient-substitution`，烹饪）；餐前增益搭配（`cooking-meal-loadout`，烹饪）；厨房岗位交接（`cooking-station-handoff`，烹饪）；无人运输网络（`automation-aerial-logistics`，自动化）

**上手演练**

- 情境：一个汉堡需要切好的菜和煎熟的肉，台面只能放两份半成品。
- 行动：你先把肉放上煎锅，再利用等待时间切菜。
- 结果：两种材料状态都合格后才能装盘，漏掉一步就无法交付。
- 下一步：清出台面，按下一张单决定是否提前备料。

**小原型**

- 范围：small；交互：solo
- 第一步：用可点击的备料格和状态标签做两道菜，先验证依赖顺序与台面容量。
- 常见坑：过多中间材料会变成物品管理负担；先确保每一步确实产生顺序或并行选择。
- 可观察的试玩问题：玩家是否利用加热等待切菜，并在台面满时改变备料顺序？

---

## 限时订单排序 · `cooking-order-triage`

> 不只做得快，还要判断哪张单值得先做。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/cooking-order-triage/
- 标签：time, planning, risk

**规则**

多个订单同时等待，制作耗时不同，耐心或截止时间持续下降。玩家选择处理顺序并交付匹配菜品，及时服务获得收益，延误则失去奖励或结束营业。

**核心循环**

1. 查看等待订单
2. 估算剩余时间与工时
3. 优先制作
4. 交付后重排

**设计取舍**

- 先做快到期的复杂单，还是先清掉两个快单？
- 为了守住连单奖励，是否值得放弃更方便的顺序？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 截止时间差异 | 差异越大越需要动态调度；相同时间容易退化为队列。 |
| 失败容忍度 | 单次失误只扣分允许冒险；一桌离开就结束会鼓励保险计划。 |

**代表案例**

- **胡闹厨房 2**（Overcooked! 2）：上方订单有等待进度，玩家完成指定料理并交付；连续按序服务与及时交付影响表现。
  - 观察要点：厨房工位被空间隔开，订单调度必须考虑往返。系统参考图，不显示耐心变化。
  - 来源：[Developer documentation](https://www.team17.com/news/the-a-z-of-overcooked-2)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/728880/)（原图：`https://images.loopyhop.com/gameplayatlas/31072da3a0ba97537f017ae4.jpg`）
- **PlateUp!**（PlateUp!）：顾客在等位、点餐与等菜等阶段有耐心压力；任一顾客失去耐心会导致营业失败，因此需要照顾整个服务链。
  - 观察要点：大厅里多组顾客同时等候，厨房与服务必须共享处理能力。系统参考图。
  - 来源：[Official game wiki](https://wiki.plateupgame.com/gameplay/Customers)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1599600/)（原图：`https://images.loopyhop.com/gameplayatlas/184b2b8cc47f63c6bdd49eca.jpg`）

**对比**

胡闹厨房主要用分数和订单连贯性施压；PlateUp 把最不耐烦的顾客变成整局的短板。

**组合建议**

组合创意：顾客可接受一次解释性延期，玩家用有限的人情额度交换更合理的出餐顺序。

**相关机制**：加工保鲜（`cooking-food-preservation`，烹饪）；出锅时机窗口（`cooking-heat-window`，烹饪）；地区价差运输（`commerce-regional-arbitrage`，商业与贸易）；限时委托交付（`commerce-timed-contracts`，商业与贸易）

**上手演练**

- 情境：两张单快到期：汤要20秒，沙拉只要5秒。
- 行动：你先交沙拉清掉一张单，再集中处理汤。
- 结果：短单完成释放压力，但汤的剩余耐心也更少。
- 下一步：新单加入后重新评估，不能永远只做最短的一张。

**小原型**

- 范围：small；交互：solo
- 第一步：做三个同时倒计时的订单卡和固定制作时长，先用点击选择制作对象。
- 常见坑：别先增加大量菜谱；不同工时与截止时间已足够验证调度决策。
- 可观察的试玩问题：改变一张订单的剩余耐心，玩家是否会调整顺序，而不是照出现次序完成？

---

## 厨房岗位交接 · `cooking-station-handoff`

> 把半成品交到对的人手里，比每个人各做一道菜更有效。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/cooking-station-handoff/
- 标签：cooperation, spatial, optimization

**规则**

厨师共享空间和工作站，角色可按备料、加热、送餐分工。半成品需要明确交接；阻塞的台面、错放的材料和同时抢设备会制造拥堵。

**核心循环**

1. 分配岗位
2. 准备交接物
3. 传递或放到缓冲位
4. 确认接收并补位

**设计取舍**

- 固定岗位减少沟通，还是随瓶颈临时换班？
- 用最短路线抢道，还是绕路保持其他人的流量？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 通道宽度 | 窄路强化协调，也容易把错误放大为互相阻挡。 |
| 交接距离 | 可投掷能跨越障碍；只能贴身传递更依赖布局。 |

**代表案例**

- **胡闹厨房 2**（Overcooked! 2）：食材投掷允许玩家把未烹饪材料传到远处，配合分隔或变化的厨房完成合作流程。
  - 观察要点：多名厨师围绕同一批台面工作，交接会争用空间。系统参考图，未显示投掷轨迹。
  - 来源：[Developer documentation](https://www.team17.com/news/overcooked-2-faq)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/728880/)（原图：`https://images.loopyhop.com/gameplayatlas/99b42b767dcd1921ab77fea2.jpg`）
- **PlateUp!**（PlateUp!）：玩家可在营业前重新摆放设备、安排厨师和服务岗位；台面位置决定厨房与大厅的交接边界。
  - 观察要点：准备阶段的布局界面显示可以在营业前重组设备与通路。
  - 来源：[Official store](https://store.steampowered.com/app/1599600/PlateUp/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1599600/)（原图：`https://images.loopyhop.com/gameplayatlas/3e5fe76f019bfbde1d971795.jpg`）

**对比**

胡闹厨房让团队适应设计好的障碍；PlateUp 允许团队先改空间，再执行分工。

**组合建议**

组合创意：飞艇厨房在颠簸时改变传送带方向，队友需要切换既定交接协议，而不只是提高移动速度。

**相关机制**：分阶段备料组装（`cooking-preparation-chain`，烹饪）；无人运输网络（`automation-aerial-logistics`，自动化）；传送带路径规划（`automation-belt-routing`，自动化）；分流与产能配比（`automation-flow-splitting`，自动化）

**上手演练**

- 情境：两位厨师共用一个切菜台，煎锅另一侧的人一直等不到原料。
- 行动：你们约定一人切菜、一人烹调，并把中间台作为交接点。
- 结果：原料流动更稳定，但中间台满了就必须停下调整。
- 下一步：新订单改变瓶颈时临时补位，再恢复分工。

**小原型**

- 范围：medium；交互：cooperative
- 第一步：先做同屏双人、两个岗位和一个交接格；只验证传递与堵塞，不加入联网。
- 常见坑：联网同步、自由物理碰撞和大量菜谱会同时扩大范围，应与岗位协作分开验证。
- 可观察的试玩问题：观察两人是否主动约定交接位置，并在某岗位积压时调整分工。

---

## 餐前增益搭配 · `cooking-meal-loadout`

> 根据下一段活动配餐，而不是永远吃数值最高的一道。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/cooking-meal-loadout/
- 标签：planning, progression, optimization

**规则**

不同食物提供不同持续增益，且同时生效数量或覆盖规则有限制。玩家预测接下来的战斗、奔跑或采集需求，选餐并管理持续时间；换餐有材料和机会成本。

**核心循环**

1. 确定下次行动
2. 比较增益与时长
3. 搭配并食用
4. 行动后评估配餐

**设计取舍**

- 需要更高生命保命，还是更多耐力支持操作？
- 现在补充更适合的食物，是否覆盖了尚未用完的增益？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 同时生效上限 | 较少槽位迫使取舍；无限叠加会把选择变成材料囤积。 |
| 效果持续时间 | 短效果鼓励临场选择；长效果让出发前计划更重要。 |

**代表案例**

- **英灵神殿**（Valheim）：同时可吃三种不同食物，食物为最大生命、耐力等提供不同收益；偏生命或耐力的组合服务不同活动。
  - 观察要点：餐桌、座椅与食物陈设建立出发前补给的场景。系统参考图，不展示三种食物的增益界面。
  - 来源：[Community game wiki](https://valheim.fandom.com/wiki/Food)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/892970/)（原图：`https://images.loopyhop.com/gameplayatlas/a5c38caf0ab01f69e5d0dfbd.jpg`）
- **星露谷物语**（Stardew Valley）：食物增益之间通常相互替换，饮料增益可单独叠加；带速度、幸运或技能效果的食物适合不同日程。
  - 观察要点：厨房与居住区并置，支持把配餐放进每日出发前准备。系统参考图，不展示增益数值。
  - 来源：[Official game wiki](https://stardewvalleywiki.com/Cooking)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/413150/)（原图：`https://images.loopyhop.com/gameplayatlas/e8ac163566256bf6c265ec74.jpg`）

**对比**

英灵神殿强调三个食物位置之间的配置；星露谷强调食物与饮料的覆盖规则和当日任务匹配。

**组合建议**

组合创意：远征队共享一锅饭，各职业对同一种食材有不同收益，让配餐成为队伍配置问题。

**相关机制**：同类食材替换（`cooking-ingredient-substitution`，烹饪）；分阶段备料组装（`cooking-preparation-chain`，烹饪）；战斗牌库循环（`combat-combat-deck-cycle`，战斗）；部位破坏改写战局（`combat-part-destruction`，战斗）

**上手演练**

- 情境：你只能同时吃两种食物，接下来要攀爬很久，途中还有敌人。
- 行动：你选一份耐力餐和一份生命餐，放弃纯攻击加成。
- 结果：移动预算增加，也保留受击余量，但战斗结束得未必更快。
- 下一步：到下一处休息点，再按新的路线和剩余时长换餐。

**小原型**

- 范围：small；交互：solo
- 第一步：做3种食物、2个生效槽和两种需求不同的短关卡，效果与持续时间都直接可见。
- 常见坑：不要让一份食物同时在所有指标上更强，否则配餐会退化成按等级替换。
- 可观察的试玩问题：把同一玩家从长跑关切换到危险战斗关，检查他是否主动换配餐。

---

## 加工保鲜 · `cooking-food-preservation`

> 花时间和设施容量，把即将过期的食物变成远征储备。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/cooking-food-preservation/
- 标签：time, economy, planning

**规则**

食物会随时间失去价值，玩家可投入盐、燃料或加工设施延长可用期。加工需要等待和空间，通常不能无限恢复材料；决定哪批先处理比无脑全部加工更关键。

**核心循环**

1. 检查剩余保质期
2. 分配加工资源
3. 等待保鲜完成
4. 按旅程长度分配口粮

**设计取舍**

- 先处理快坏的食物，还是更适合长期保存的高价值肉？
- 现在吃掉，还是承受加工等待换取未来保障？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 加工耗时 | 耗时越长越需要提前计划，也让突发收获更难处理。 |
| 保鲜增益 | 提升太小不值得加工；提升很大则改变玩家的远征半径。 |

**代表案例**

- **饥荒联机版**（Don't Starve Together）：晾肉架把合适的肉加工为肉干，延长储存时间并改变食用收益；晾晒需要时间，不能即时完成。
  - 观察要点：前景多座晾肉架占据营地空间，批量保存依赖设施数量。系统参考图，静态画面不展示晾晒耗时。
  - 来源：[Community game wiki](https://dontstarve.wiki.gg/wiki/Jerky)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/322330/)（原图：`https://images.loopyhop.com/gameplayatlas/1dd5a42e989706f70b4b459c.jpg`）
- **漫漫长夜**（The Long Dark）：后续更新增加盐腌肉和鱼等长期保存选择；不能把已经毁坏的食材当成无限修复资源。
  - 观察要点：室内储物与取暖空间支持长期物资管理。系统参考图，未显示盐腌操作。
  - 来源：[Developer documentation](https://www.thelongdark.com/news/dev-diary-april-2025/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/305620/)（原图：`https://images.loopyhop.com/gameplayatlas/dee91c6bdc19a4f7f055c5b1.jpg`）

**对比**

饥荒以持续占用晾晒设施换保质期；漫漫长夜新增盐等材料，让保存能力同时受物资供应约束。

**组合建议**

组合创意：迁徙商队每晚只有有限烟熏位，玩家必须在明天的口粮与可高价出售的腌肉之间安排批次。

**相关机制**：同类食材替换（`cooking-ingredient-substitution`，烹饪）；限时订单排序（`cooking-order-triage`，烹饪）；出锅时机窗口（`cooking-heat-window`，烹饪）；餐前增益搭配（`cooking-meal-loadout`，烹饪）

**上手演练**

- 情境：你有5份肉，其中2份明天就坏，烘干架一次只能处理2份。
- 行动：你把快坏的肉先上架，把今天要吃的留下。
- 结果：等待后得到能保存更久的口粮，架子才空出来。
- 下一步：按下一趟远行时间安排剩余食物，继续轮换批次。

**小原型**

- 范围：small；交互：solo
- 第一步：用每份食物的剩余天数、2个加工槽和固定加工时间做库存小原型。
- 常见坑：不要把加工设计成无成本无限刷新保质期；投入与等待要影响安排。
- 可观察的试玩问题：当远行日期提前时，玩家是否重新安排先加工哪批，以及今天直接吃什么？

---

## 定量配料 · `cooking-measurement-precision`

> 把配方中的数字变成手上需要控制的分量。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/cooking-measurement-precision/
- 标签：precision, dexterity, information

**规则**

玩家按要求称量、倾倒或分割材料，实际投入量参与结果计算。过量不一定能撤回，计量工具和分步添加能降低误差；反馈让玩家区分操作失误与配方问题。

**核心循环**

1. 读取目标用量
2. 选择容器或切分方式
3. 逐步加料
4. 检查实际剂量

**设计取舍**

- 一次倒完节省时间，还是分次加料保证精度？
- 误差出现后补救整批，还是从头开始？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 允许误差 | 宽容差更适合轻松操作；窄容差提高工具掌握的价值。 |
| 信息精度 | 实时数字方便校准；只看外观会强调经验但降低可预测性。 |

**代表案例**

- **料理模拟器**（Cooking Simulator）：配方要求特定重量与调味量，玩家用可交互的刀具、容器和调料操作，物理动作会影响实际成品。
  - 观察要点：刀具、案板及食材信息显示重量与物理切分的操作环境；观察实际份量如何反馈。
  - 来源：[Official store](https://store.steampowered.com/app/641320/Cooking_Simulator/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/641320/)（原图：`https://images.loopyhop.com/gameplayatlas/0df88127b4cd21d8a0e211d0.jpg`）
- **酿酒大师**（Brewmaster: Beer Brewing Simulator）：酿造过程以不同原料、设备和配方量控制成品，玩家可以按配方酿造或调整自己的配比。
  - 观察要点：容器信息列出投料与当前内容量，计量反馈直接贴在操作对象附近。
  - 来源：[Official store](https://store.steampowered.com/app/1569200/Brewmaster_Beer_Brewing_Simulator/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1569200/)（原图：`https://images.loopyhop.com/gameplayatlas/f0a3aa21982a9e8854a2dbf5.jpg`）

**对比**

料理模拟器的误差直接来自眼前的物理操作；酿酒大师把配比纳入整批产品的实验与复现。

**组合建议**

组合创意：药膳订单允许一个误差区间，昂贵订单更严格，但可购买校准工具把技术难度转为经营选择。

**相关机制**：目标风味评分（`cooking-judged-flavor`，烹饪）；食谱知识解锁（`cooking-recipe-learning`，烹饪）；竞拍与止损报价（`commerce-auction-bidding`，商业与贸易）；识别顾客需求（`commerce-interpret-orders`，商业与贸易）

**上手演练**

- 情境：配方要100毫升液体，你已经倒了85毫升。
- 行动：你从持续倾倒改成轻点添加，每次只加一点。
- 结果：计量读数接近目标；倒过头会改变这一批的结果。
- 下一步：根据误差反馈，下一次更早减速或改用小容器。

**小原型**

- 范围：small；交互：solo
- 第一步：做一个倾倒按钮、液量读数和目标范围，先用确定流速，不模拟完整液体物理。
- 常见坑：工具惯性、抖动与隐藏容差一起加入会难以调试；先让玩家理解误差来源。
- 可观察的试玩问题：重复同一配方时，玩家是否逐渐从大步加料改为接近目标后的细调？

---

## 目标风味评分 · `cooking-judged-flavor`

> 同样能吃的食物，也要按评判标准决定做成什么样。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/cooking-judged-flavor/
- 标签：optimization, information, creativity

**规则**

系统给出目标风味或配方要求，玩家用配料与加工操作影响多个评分维度。端上菜后得到分项评价，下一轮据此调整；关键是理解评分标准，而非只追求总量。

**核心循环**

1. 读取评价目标
2. 选择材料与处理
3. 提交成品
4. 按分项反馈改进

**设计取舍**

- 把时间用于补齐短板，还是继续强化已经占优的风味？
- 为了评委偏好牺牲通用高分组合是否划算？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 目标公开程度 | 公开标准使玩家可规划；隐藏偏好适合试探但要提供可读反馈。 |
| 维度权重 | 单一高权重会导向专精；多项均衡促使材料搭配。 |

**代表案例**

- **战斗厨师旅团**（Battle Chef Brigade Deluxe）：狩猎所得食材进入料理拼盘，玩家通过拼图式烹饪提高菜肴表现，并围绕比赛要求准备餐点。
  - 观察要点：料理台下方的彩色棋盘把食材表现转成可操作的拼图；图中未显示最终评委评分。
  - 来源：[Official store](https://store.steampowered.com/app/452570/Battle_Chef_Brigade_Deluxe/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/452570/)（原图：`https://images.loopyhop.com/gameplayatlas/49eba6d7d708eec94a931af1.jpg`）
- **料理模拟器**（Cooking Simulator）：职业模式按菜谱制作并向顾客供餐，成品评价反馈准备与烹饪表现，鼓励按要求改进下一道。
  - 观察要点：炉具、锅具与配方信息同时出现在第一人称操作视野。系统参考图，未显示顾客评分。
  - 来源：[Official store](https://store.steampowered.com/app/641320/Cooking_Simulator/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/641320/)（原图：`https://images.loopyhop.com/gameplayatlas/f529f8e60e1c3ab8e676adee.jpg`）

**对比**

战斗厨师旅团把料理表现交给拼图操作；料理模拟器强调遵循配方并控制物理过程。

**组合建议**

组合创意：美食评委只公布两个偏好，玩家从历次评语推断第三项隐藏标准，再决定是否为其定制菜单。

**相关机制**：同类食材替换（`cooking-ingredient-substitution`，烹饪）；餐前增益搭配（`cooking-meal-loadout`，烹饪）；定量配料（`cooking-measurement-precision`，烹饪）；分阶段备料组装（`cooking-preparation-chain`，烹饪）

**上手演练**

- 情境：评审要偏酸的菜，你的试作品咸味够了，酸味明显不足。
- 行动：你用最后一份配料增加酸味，不再继续堆已经够高的咸味。
- 结果：分项评分指出哪一项接近目标，哪一项仍偏离。
- 下一步：下一轮按差距调整比例，再提交检验。

**小原型**

- 范围：small；交互：solo
- 第一步：做酸、甜、咸三维目标和4种配料，用条形反馈展示提交后的差距。
- 常见坑：评分公式若不透明，玩家只会试遍组合；先让分项反馈能指导下一次改变。
- 可观察的试玩问题：看一次评分后，玩家能否明确指出该增加或减少哪种配料？

---
