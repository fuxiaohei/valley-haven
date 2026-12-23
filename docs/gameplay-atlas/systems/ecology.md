# 生态（ecology）

> 驯养、种群规模、栖息地、繁殖与遗传。

共 8 条机制。数据来自 [Gameplay Atlas](https://gameplayatlas.loopyhop.com/)，中文内容取自原站 `catalog.json`。

---

## 安排邻株培育新品种 · `ecology-plant-crossbreeding`

> 想得到新植物，先决定哪些植物一起生长、哪些必须隔开。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/ecology-plant-crossbreeding/
- 标签：planning, discovery, spatial

**规则**

种植布局会影响交配或授粉的结果。玩家选定亲本或相邻品种，等待一次生长或授粉，再检查结果并保留有用样本；产量地块与实验地块因此可能需要分开。

**核心循环**

1. 选择想获得的品种或性状
2. 安排能相互影响的植株
3. 等待生长或授粉结果
4. 保留结果并调整下一组

**设计取舍**

- 用有限地块稳定收成，还是留一块试验未知组合？
- 保留已经不错的植株，还是继续杂交争取更合适的性状？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 相互影响范围 | 按邻格、半径或蜂箱活动范围判断，会产生不同的隔离布局。 |
| 结果可预测程度 | 能看到亲本和候选结果时，玩法偏规划；隐藏结果则需提供可保存的实验记录。 |

**代表案例**

- **腐蚀**（Rust）：植物的基因影响生长表现，邻株参与杂交；得到满意植株后可克隆以保留其基因组合。
  - 观察要点：系统参考图：官方商店场景只提供生存环境语境；此图不展示种植箱或基因界面。
  - 来源：[Developer documentation](https://rust.facepunch.com/news/farming-update)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/252490/)（原图：`https://images.loopyhop.com/gameplayatlas/0663404d08b82cc3e9f312db.jpg`）
- **APICO**（APICO）：工作中的蜂群访问周围花朵，访问组合参与杂交授粉，玩家可以通过布置花种发现新的花。
  - 观察要点：系统参考图：蜂箱与养蜂设备窗口展示槽位及环境信息；花朵杂交过程没有显示。
  - 来源：[Community wiki](https://apico.wiki.gg/wiki/Cross-Pollination)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1390190/)（原图：`https://images.loopyhop.com/gameplayatlas/b8f26b6b4a13a027304a3f78.jpg`）

**对比**

Rust让玩家优化同类植物的基因组合并克隆；APICO通过蜂群访问花朵的组合发现花种，空间安排就是实验条件。

**组合建议**

设计提案：每次实验都必须留下足够种子维持下一轮生产，育种进度与当季收入共用地块。

**相关机制**：先布置条件再触发繁殖（`ecology-breeding-conditions`，生态）；扩群之前检查栖息地余量（`ecology-habitat-capacity`，生态）；为不同物种安排合住关系（`ecology-species-compatibility`，生态）；土壤与作物匹配（`farming-substrate-match`，种植与畜牧）

**上手演练**

- 情境：演示设定：有三格苗圃，两株红花和一株黄花，目标是发现橙花。
- 行动：把红黄花放进同一蜂箱的访问范围，另一株红花移到外面留种。
- 结果：一轮授粉后得到候选新种，同时保住原种。
- 下一步：记录这组配置，再决定扩种新品种或试另一组。

**小原型**

- 范围：medium；交互：solo
- 第一步：用四种花、三格苗圃和一张固定组合表，不先做真实遗传模拟。
- 常见坑：如果所有相邻植物都随机混合且无法隔离，玩家会失去实验控制感。
- 可观察的试玩问题：给一块生产地和一块实验地，观察玩家能否保留亲本并重复成功组合。

---

## 挑选亲本保留后代性状 · `ecology-parent-trait-selection`

> 繁殖之前看双方特点，繁殖之后检查哪些特点传给了下一代。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/ecology-parent-trait-selection/
- 标签：planning, randomness, progression

**规则**

玩家根据目标选择一对亲本，后代按公开或可研究的遗传规则获得性状。结果通常有不确定性，玩家要决定留下谁继续繁殖，而不是只让数量增加。

**核心循环**

1. 确定需要的后代特点
2. 比较并配对亲本
3. 检查后代的实际结果
4. 留下合适个体进行下一代

**设计取舍**

- 选当前数值最高的两个，还是选特点互补的一对？
- 已有合适后代时停止，还是继续繁殖争取稀有组合？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 遗传信息可见度 | 只显示外观会鼓励试验；显示潜在基因能支持更明确的配对推理。 |
| 育种占用成本 | 后代占用空间和照料资源，才能让“再试一次”成为真实选择。 |

**代表案例**

- **生态位：遗传生存**（Niche - a genetics survival game）：个体有来自双亲的基因，部分遵循显隐性或共显性；玩家选择配偶，将适应环境的特点传给后代。
  - 观察要点：系统参考图：六边形岛屿上分布着不同地形与动物；这张图没有打开基因面板。
  - 来源：[Community wiki](https://niche.fandom.com/wiki/Genes)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/440650/)（原图：`https://images.loopyhop.com/gameplayatlas/29f756eb77937f4863f764e6.jpg`）
- **动物园之星**（Planet Zoo）：同种、可繁殖的雌雄动物产生继承双方基因的后代；玩家可结合遗传信息选择繁殖对象。
  - 观察要点：系统参考图：狮子处于围栏栖息地中；这张图没有显示繁殖配对或遗传面板。
  - 来源：[Community wiki](https://planetzoo.fandom.com/wiki/Breeding_Animals)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/703080/)（原图：`https://images.loopyhop.com/gameplayatlas/2fcd110eb422962122abd832.jpg`）

**对比**

Niche把后代性状直接连接野外生存能力；动物园之星把亲本选择放在动物展示、照料和经营的长期安排中。

**组合建议**

设计提案：先通过观察或检测揭示亲本隐藏性状，再决定把有限繁殖位留给哪一对。

**相关机制**：保留不同血缘与基因（`ecology-genetic-diversity`，生态）；让野生动物逐步接受靠近（`ecology-animal-taming`，生态）；先布置条件再触发繁殖（`ecology-breeding-conditions`，生态）；扩群之前检查栖息地余量（`ecology-habitat-capacity`，生态）

**上手演练**

- 情境：演示设定：下一张地图寒冷，三只候选亲本分别擅长耐寒、速度和采集。
- 行动：选择耐寒亲本与采集亲本配对。
- 结果：后代保留耐寒，但采集能力普通。
- 下一步：保留它作为迁移成员，再决定是否用第二个繁殖位补采集能力。

**小原型**

- 范围：medium；交互：solo
- 第一步：用两项性状、三个亲本和一个可解释的遗传表做三代实验。
- 常见坑：不要先做几十种外观和复杂家谱；先让配对能改变后代选择。
- 可观察的试玩问题：让玩家连续选择两代亲本，看其能否依据后代结果修改下一次配对。

---

## 保留不同血缘与基因 · `ecology-genetic-diversity`

> 只留下最优秀的一家，可能让后续配对越来越困难。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/ecology-genetic-diversity/
- 标签：planning, information, progression

**规则**

种群不仅需要当前强壮个体，还需要可持续配对的差异。玩家检查亲缘或关键基因，保留不同来源的成员，并在短期表现与长期繁殖选择之间取舍。

**核心循环**

1. 查看现有血缘与关键基因
2. 找出过度集中或冲突的组合
3. 保留外来或少见个体
4. 在下一代重新检查配对空间

**设计取舍**

- 引入数值普通但血缘不同的个体，还是继续繁殖现有优秀家族？
- 空间不足时保留少见基因，还是优先留下当前贡献最大的成员？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 重复基因的后果 | 后果应可提前推断，不能到出生后才给出无从避免的惩罚。 |
| 外来个体获得成本 | 外来来源越难获得，保留现有多样性的长期价值越高。 |

**代表案例**

- **生态位：遗传生存**（Niche - a genetics survival game）：免疫基因的两个位点若相同会导致遗传性疾病；比较配偶的免疫基因能减少不利后代组合。
  - 观察要点：系统参考图：家谱、选中动物与遗传信息同屏显示。
  - 来源：[Community wiki](https://niche.fandom.com/wiki/Genes)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/440650/)（原图：`https://images.loopyhop.com/gameplayatlas/4b2cd93e182d9478dc17d3c7.jpg`）
- **动物园之星**（Planet Zoo）：官方家谱功能可追踪动物的家族关系，帮助玩家管理繁殖并避免近亲配对。
  - 观察要点：系统参考图：栖息地、动物与环境状态栏同屏显示；不能据此确认配对兼容性。
  - 来源：[Official developer announcement](https://store.steampowered.com/news/posts/?appids=703080&enddate=1597925653&feed=steam_community_announcements)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/703080/)（原图：`https://images.loopyhop.com/gameplayatlas/23797b4478877cd174670420.jpg`）

**对比**

Niche让玩家直接比较特定免疫基因；动物园之星提供家谱关系供玩家规划配对，信息组织方式不同。

**组合建议**

设计提案：某条血缘在自己的种群里越稀缺，其引入价值越高，即使市场标价并不高。

**相关机制**：先布置条件再触发繁殖（`ecology-breeding-conditions`，生态）；挑选亲本保留后代性状（`ecology-parent-trait-selection`，生态）；让野生动物逐步接受靠近（`ecology-animal-taming`，生态）；扩群之前检查栖息地余量（`ecology-habitat-capacity`，生态）

**上手演练**

- 情境：演示设定：现有四只动物都来自同一家族，空位只剩一个。
- 行动：保留新引入的普通个体，而不留下第五只高分后代。
- 结果：当前平均能力稍降，但下一代多了一种可选配对。
- 下一步：下一轮把它与现有家族配对，再检查后代的基因组合。

**小原型**

- 范围：medium；交互：solo
- 第一步：先用三种可见基因标记和有限栏位，明确提示哪种配对有风险。
- 常见坑：家谱会迅速变成信息负担；先做两代关系和直接配对提示。
- 可观察的试玩问题：给一只数值较弱的外来个体，看玩家是否因未来配对价值主动保留它。

---

## 让野生动物逐步接受靠近 · `ecology-animal-taming`

> 想把野生动物变成长期伙伴，先要提供食物并处理它的戒备。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/ecology-animal-taming/
- 标签：timing, planning

**规则**

驯化需要反复接近、喂食或维持安全环境。动物的野性、警戒和处理者能力会影响进度或成功率；玩家要投入资源，并决定何时靠近、何时退开。

**核心循环**

1. 挑选目标并准备食物与空间
2. 创造可接近的条件
3. 尝试驯化并观察反应
4. 继续投入或换目标

**设计取舍**

- 先驯化容易成功但帮助有限的动物，还是冒险处理更有价值的目标？
- 继续接近争取进度，还是退开让它恢复平静？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 驯化可预测程度 | 积累进度便于规划，概率尝试强调资源预算；失败反馈都必须清楚。 |
| 中断条件 | 饥饿、惊吓或处理者能力分别要求不同的准备动作。 |

**代表案例**

- **环世界**（RimWorld）：殖民者用动物处理技能尝试驯化，动物野性影响所需能力和成功机会，目标选择与人员分工相连。
  - 观察要点：系统参考图：殖民地外部空间与人物安排提供驯化活动的整体语境，不直接展示一次驯化。
  - 来源：[Community wiki](https://rimworldwiki.com/wiki/Training_animals)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/294100/)（原图：`https://images.loopyhop.com/gameplayatlas/9eb458a908ecac8ba192a214.jpg`）
- **英灵神殿**（Valheim）：可驯化动物需要进食并保持不受惊吓；准备围栏和食物后保持合适距离，让驯化逐渐推进。
  - 观察要点：系统参考图：野外草地环境提供寻找动物的语境；此图不证明驯化进度。
  - 来源：[Community wiki](https://valheim.fandom.com/wiki/Taming)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/892970/)（原图：`https://images.loopyhop.com/gameplayatlas/e281d17af586278f61b396e3.jpg`）

**对比**

环世界强调处理者技能与单次尝试机会；英灵神殿强调布置环境后维持动物平静。

**组合建议**

设计提案：围栏留一条可安全投食的通道，让接近路线参与驯化准备。

**相关机制**：先布置条件再触发繁殖（`ecology-breeding-conditions`，生态）；保留不同血缘与基因（`ecology-genetic-diversity`，生态）；扩群之前检查栖息地余量（`ecology-habitat-capacity`，生态）；挑选亲本保留后代性状（`ecology-parent-trait-selection`，生态）

**上手演练**

- 情境：演示设定：野兽已进围栏，但玩家靠近就受惊，地上没有食物。
- 行动：从外侧投放食物，随后离开视线。
- 结果：动物平静后进食，驯化条开始增长。
- 下一步：下一次补食选择它走到远端时，避免再次惊扰。

**小原型**

- 范围：small；交互：solo
- 第一步：做一个动物、平静与受惊两种状态、一种食物和可见进度条。
- 常见坑：不要先做复杂动物AI；先保证玩家能看懂什么行为打断进度。
- 可观察的试玩问题：不弹操作答案，观察玩家能否从动物反应学会退开并等待。

---

## 控制繁殖数量与种群规模 · `ecology-population-limits`

> 出生是好消息，但下一批幼崽也会占用食物、空间和照料时间。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/ecology-population-limits/
- 标签：planning, economy, optimization

**规则**

种群会繁殖增长，而承载资源有限。玩家设置保留数量、暂停部分繁殖或转移多余个体，在持续产出与维持可照料规模之间形成长期循环。

**核心循环**

1. 估计下一轮出生与消耗
2. 设置保留数量或繁殖开关
3. 安置或移出新增个体
4. 根据剩余容量再调整

**设计取舍**

- 现在保留更多幼体准备扩张，还是先把种群控制在当前食物能支持的范围？
- 暂停哪一对的繁殖，才不会丢掉之后需要的亲本组合？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 繁殖速度 | 出生快于玩家能调整的速度会变成清理负担；预告应留出处理窗口。 |
| 数量控制粒度 | 按物种、年龄或性别管理能减少重复操作，但应保留关键个体的例外。 |

**代表案例**

- **环世界**（RimWorld）：动物数量增加会提高饲料压力；自动屠宰规则可按物种和数量管理存栏，把重复清理转为政策设置。
  - 观察要点：系统参考图：殖民地及周边地块展示畜群与供给需要争用的空间，不直接展示数量设置。
  - 来源：[Community wiki](https://rimworldwiki.com/wiki/Pen)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/294100/)（原图：`https://images.loopyhop.com/gameplayatlas/9eb458a908ecac8ba192a214.jpg`）
- **动物园之星**（Planet Zoo）：动物管理提供避孕开关，可暂停指定动物繁殖，让玩家在扩群之前安排空间和成员构成。
  - 观察要点：系统参考图：长颈鹿与斑马共享栖息地；这张图没有显示数量上限。
  - 来源：[Developer documentation](https://www.planetzoogame.com/pt-BR/update-notes/console/1-2-1)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/703080/)（原图：`https://images.loopyhop.com/gameplayatlas/fe1cefc5f61b97e4ae5fa2c0.jpg`）

**对比**

环世界侧重出生后的存栏政策和资源回收；动物园之星允许在出生前暂停繁殖，管理动作发生在不同阶段。

**组合建议**

设计提案：当饲料只够三轮时自动提醒暂停繁殖，但由玩家决定保留哪些亲本例外。

**相关机制**：扩群之前检查栖息地余量（`ecology-habitat-capacity`，生态）；为不同物种安排合住关系（`ecology-species-compatibility`，生态）；无人运输网络（`automation-aerial-logistics`，自动化）；传送带路径规划（`automation-belt-routing`，自动化）

**上手演练**

- 情境：演示设定：栏位容量六只，已有四只成体，两只幼体即将出生。
- 行动：暂停另一对繁殖，保留当前孕育中的一对。
- 结果：下一轮刚好达到六只，没有新增的空间缺口。
- 下一步：扩建完成后再恢复被暂停的配对。

**小原型**

- 范围：small；交互：solo
- 第一步：用一个物种、六个栏位、每轮出生和一个繁殖开关验证循环。
- 常见坑：不要先加完整经济和自动化策略编辑器；先显示未来两轮的数量预告。
- 可观察的试玩问题：连续推进五轮，观察玩家能否提前控制规模而非出生后反复清理。

---

## 扩群之前检查栖息地余量 · `ecology-habitat-capacity`

> 一只住得下，不代表再放五只仍然合适。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/ecology-habitat-capacity/
- 标签：planning, economy, spatial

**规则**

玩家要同时满足物种的环境要求和整个群体的容量需求。新增或长大的动物会改变空间、设备或照料压力，因此每次扩群都要重新检查，而不是一次选对地形就永远完成。

**核心循环**

1. 查看现有环境与剩余容量
2. 预估新增个体带来的需求
3. 扩建设备或分开安置
4. 观察状态并保留余量

**设计取舍**

- 增加一只高价值动物，还是把余量留给已出生的幼体长大？
- 升级原栖息地共用设施，还是新建一个独立区域？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 需求增长方式 | 每只固定增加与随体型增长，会分别强调数量控制和成长预期。 |
| 容量预警余量 | 只在超载后报警会迫使救火；提前显示余量能支持计划。 |

**代表案例**

- **动物园之星**（Planet Zoo）：动物需要合适的地形、水域和栖息地安排；管理群体时也需检查空间与社会需求，不能只按外观布景。
  - 观察要点：系统参考图：栖息地全景旁显示动物福利与环境状态栏。
  - 来源：[Developer documentation](https://www.planetzoogame.com/help-centre/player-guides/building-your-zoo)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/703080/)（原图：`https://images.loopyhop.com/gameplayatlas/23797b4478877cd174670420.jpg`）
- **巨型水族馆**（Megaquarium）：水族箱中的动物有各自的照料与水质要求，配置水族箱、过滤等设备及人员时必须把整缸需求一起考虑。
  - 观察要点：系统参考图：选中的水族箱与容量、环境需求面板同屏显示。
  - 来源：[Developer documentation](https://www.twicecircled.com/megaquarium/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/600480/)（原图：`https://images.loopyhop.com/gameplayatlas/6f7121ed1f87bd104328a7ff.jpg`）

**对比**

动物园之星把环境、活动空间与群体安排结合；Megaquarium把饲养选择连接到水族箱和配套设备，扩群会改变基础设施需求。

**组合建议**

设计提案：为不同环境的栖息地分区共用设备，同时留出一格扩容位置，避免每次出生都拆除重建。

**相关机制**：安排邻株培育新品种（`ecology-plant-crossbreeding`，生态）；控制繁殖数量与种群规模（`ecology-population-limits`，生态）；为不同物种安排合住关系（`ecology-species-compatibility`，生态）；道路与入口连通（`building-access-network`，建造）

**上手演练**

- 情境：演示设定：水池容量十点，三只幼鱼当前共用六点，长大后需要九点。
- 行动：拒绝加入一只需要三点的新鱼，先升级水池。
- 结果：当前收益没有增加，但成长后的群体仍有安全余量。
- 下一步：升级完成后重新比较新增鱼的价值与维护成本。

**小原型**

- 范围：small；交互：solo
- 第一步：用一个水池、两种动物、当前与成年需求两列和一次升级操作。
- 常见坑：不要先模拟完整水化学；一条容量与一项环境条件足以验证扩群取舍。
- 可观察的试玩问题：显示幼体成年预告，看玩家是否会在当前容量尚充足时主动留位。

---

## 为不同物种安排合住关系 · `ecology-species-compatibility`

> 能适应同一环境，不代表彼此适合住在一起。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/ecology-species-compatibility/
- 标签：planning, spatial, optimization

**规则**

玩家将不同物种分配到有限的栖息地，同时检查相互威胁、群居偏好或同住收益。一个新住户可能改变其他住户的安全与收益，因此要评估组合，而不是逐只独立评分。

**核心循环**

1. 列出候选住户与相处规则
2. 安排共享或分开的栖息地
3. 检查组合收益与冲突
4. 随成长或新增物种重新分配

**设计取舍**

- 共享设施节省空间，是否值得承担体型变化带来的捕食风险？
- 为了获得同住收益增加一个物种，还是维持照料更简单的单一群体？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 关系规则可见度 | 放入之前就显示明确冲突，能让损失来自玩家取舍而不是知识陷阱。 |
| 关系随成长变化 | 幼体时兼容、成年后有冲突，会要求玩家提前准备分居空间。 |

**代表案例**

- **巨型水族馆**（Megaquarium）：掠食动物能吞食的对象与体型限制相关，成长会改变可被捕食的范围；混养必须考虑未来体型。
  - 观察要点：系统参考图：鱼类信息窗口列出环境和兼容性图标，背景可见水族箱。
  - 来源：[Community wiki](https://megaquarium.fandom.com/wiki/Lemon_Shark)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/600480/)（原图：`https://images.loopyhop.com/gameplayatlas/31c93580c12bc091f312cbe6.jpg`）
- **动物园之星**（Planet Zoo）：部分物种组合可以获得跨物种丰富化收益，玩家要同时查看相处信息和环境需求；没有额外收益不等于绝对不能共处。
  - 观察要点：系统参考图：栖息地、动物与环境状态栏同屏显示；不能据此确认配对兼容性。
  - 来源：[Community guide](https://steamcommunity.com/sharedfiles/filedetails/?id=1910776223&l=french)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/703080/)（原图：`https://images.loopyhop.com/gameplayatlas/23797b4478877cd174670420.jpg`）

**对比**

Megaquarium把混养选择与捕食尺寸风险相连；动物园之星还提供特定同住组合的正面收益，不能只用“会不会攻击”判断。

**组合建议**

设计提案：把栖息地格子当作有限配置位，某个相处良好的物种组合可以减少独立设施数量。

**相关机制**：扩群之前检查栖息地余量（`ecology-habitat-capacity`，生态）；安排邻株培育新品种（`ecology-plant-crossbreeding`，生态）；控制繁殖数量与种群规模（`ecology-population-limits`，生态）；物品邻接增益（`inventory-adjacency`，物品与背包）

**上手演练**

- 情境：演示设定：有两个水池，三种鱼，其中大鱼成年后会吃最小的鱼。
- 行动：把大小鱼分开，让中型鱼与大鱼同住。
- 结果：当前少用一个独立水池，也避开已知的成长冲突。
- 下一步：出现新物种时，先检查它与整缸住户的关系再决定加入。

**小原型**

- 范围：small；交互：solo
- 第一步：用四个物种、两个栖息地和一张可见关系表，先只做一种冲突与一种奖励。
- 常见坑：关系数量随物种平方增长；不要靠堆物种数量制造深度。
- 可观察的试玩问题：加入一个会改变原有组合的新物种，看玩家是否重排现有住户。

---

## 先布置条件再触发繁殖 · `ecology-breeding-conditions`

> 选对一对亲本还不够，时间、环境和育幼条件也要到位。

- 原站：https://gameplayatlas.loopyhop.com/mechanic/ecology-breeding-conditions/
- 标签：information, discovery, planning

**规则**

繁殖结果需要亲本之外的特定条件。玩家读线索、调整环境并尝试，看到结果后判断缺了什么；成功后还要给新生个体准备合适的照料。

**核心循环**

1. 读取目标的繁殖线索
2. 布置亲本与环境条件
3. 尝试并观察是否触发
4. 照料新生个体并记录条件

**设计取舍**

- 改变环境让这一对成功，还是选择更适合现有环境的另一对？
- 等天气或时段自然满足，还是投入资源主动创造条件？

**可调参数**

| 参数 | 影响 |
| --- | --- |
| 条件数量与提示 | 条件越多越需要逐项反馈；只告诉玩家“失败”无法支持合理试验。 |
| 育幼负担 | 成功后的额外照料能形成下一步，但不能在毫无预告时惩罚成功。 |

**代表案例**

- **APICO**（APICO）：某些蜜蜂杂交除了亲本组合，还受时间、天气或周围条件影响；玩家通过调整这些条件发现新蜂种。
  - 观察要点：系统参考图：蜂箱与养蜂设备窗口展示槽位及环境信息。
  - 来源：[Community wiki](https://apico.wiki.gg/wiki/Cross-Breeding)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/1390190/)（原图：`https://images.loopyhop.com/gameplayatlas/b8f26b6b4a13a027304a3f78.jpg`）
- **巨型水族馆**（Megaquarium）：Freshwater Frenzy扩展加入繁育，每种可繁育动物有自己的要求；产出幼体后仍需持续照料。这不是对基础版全部动物的承诺。
  - 观察要点：系统参考图：鱼类信息窗口列出环境和兼容性图标；这张图没有展示繁殖完成。
  - 来源：[Developer documentation](https://www.twicecircled.com/megaquarium/)
  - 图片出处：[游戏商店/官方页面](https://store.steampowered.com/app/600480/)（原图：`https://images.loopyhop.com/gameplayatlas/31c93580c12bc091f312cbe6.jpg`）

**对比**

APICO把环境条件作为发现新蜂种的实验线索；Megaquarium扩展把繁殖条件与养育幼体连接成后续管理任务。

**组合建议**

设计提案：用植物生长改变蜂箱附近条件，让种植安排参与新品种的繁殖实验。

**相关机制**：保留不同血缘与基因（`ecology-genetic-diversity`，生态）；安排邻株培育新品种（`ecology-plant-crossbreeding`，生态）；让野生动物逐步接受靠近（`ecology-animal-taming`，生态）；扩群之前检查栖息地余量（`ecology-habitat-capacity`，生态）

**上手演练**

- 情境：演示设定：记录提示一组亲本需要夜间和遮蔽，当前只有夜间条件满足。
- 行动：把蜂箱移到屋檐下，保持亲本组合不变。
- 结果：下一次尝试出现新品种，记录页标记条件已满足。
- 下一步：为新蜂种准备另一个箱子，决定下一次只改变天气还是花种。

**小原型**

- 范围：medium；交互：solo
- 第一步：用两组亲本、昼夜和有无遮挡两项条件，以及逐项通过提示。
- 常见坑：避免第一版同时加入真实天气模拟和大量隐藏配方；先检验玩家能否隔离变量。
- 可观察的试玩问题：给一次缺少单项条件的失败，看玩家能否只改相关条件并重复成功。

---
