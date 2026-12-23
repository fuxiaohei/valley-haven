# Gameplay Atlas 玩法机制参考资料

> 来源：[Gameplay Atlas](https://gameplayatlas.loopyhop.com/)（A field guide to game mechanics），抓取日期：2026-12-23。
> 全量数据：`data/catalog.json`（280 条完整中文/英文条目，SHA-256 前缀 `c7c7ad7618820326`）、`data/index.json`（站点索引）。

Gameplay Atlas 把游戏玩法拆成「一条机制 = 一个行动循环 + 约束 + 反馈」。全站共 **280 条机制、28 个系统**，每条包含规则、核心循环、设计取舍、可调参数、代表游戏案例（含实现方式与出处链接）、对比、组合建议、上手演练和小原型建议。

本目录把英文/中文原始数据整理成方便查阅的中文文档，供 Valleyhaven（模拟建造 / 谷地定居）设计玩法时参考。原站图片来自第三方游戏商店/官方页面，版权归原方所有，这里只保留链接，不镜像图片。

## 文件说明

- `README.md`：本说明与系统索引。
- `catalog.md`：280 条机制的一页总表（系统、机制、摘要、代表游戏）。
- `systems/<system>.md`：按系统拆分的详细条目（规则、循环、取舍、参数、案例、原型建议）。
- `data/catalog.json`：原站 `catalog.json` 完整快照（280 条，中英双语，含 `rules`、`loop`、`decisions`、`parameters`、`cases`、`walkthrough`、`prototype` 等全部字段）。
- `data/index.json`：原站首页 `index.json` 快照。
- `../GAMEPLAY.md`：结合本目录整理的 Valleyhaven 基础玩法过程与系统拆解（章节进度、科技树、人口管理、资源循环）。

## 系统索引

| 系统 | 条数 | 说明 | 文档 |
| --- | ---: | --- | --- |
| 自动化（automation） | 10 | 生产链、物流分流、电力、管道与条件控制。 | [查看](systems/automation.md) |
| 建造（building） | 10 | 建筑摆放、连通、施工、地形与温控等空间建造规则。 | [查看](systems/building.md) |
| 战斗（combat） | 18 | 战斗资源、连招、姿态与闪避。 | [查看](systems/combat.md) |
| 探索（exploration） | 4 | 探索、能力门槛、路线判断与回溯。 | [查看](systems/exploration.md) |
| 移动（movement） | 15 | 移动技巧、滑行、摆荡与落点。 | [查看](systems/movement.md) |
| 潜行（stealth） | 11 | 潜行、视线与隐蔽。 | [查看](systems/stealth.md) |
| 烹饪（cooking） | 10 | 食谱、食材替换、保鲜与餐前搭配。 | [查看](systems/cooking.md) |
| 采集（gathering） | 10 | 资源采集、工具门槛、探测、配额与复访路线。 | [查看](systems/gathering.md) |
| 卡组构筑（deckbuilding） | 12 | 卡组、删牌与一次性爆发。 | [查看](systems/deckbuilding.md) |
| 合作（cooperation） | 9 | 多人协作与角色配合。 | [查看](systems/cooperation.md) |
| 防守（defense） | 9 | 塔防、波次、克制与资源分配。 | [查看](systems/defense.md) |
| 成长与进度（progression） | 12 | 科技树、成长分支、熟练度、继承与重置换。 | [查看](systems/progression.md) |
| 生存（survival） | 12 | 生存需求、伤病、压力、天气与疾病管理。 | [查看](systems/survival.md) |
| 生态（ecology） | 8 | 驯养、种群规模、栖息地、繁殖与遗传。 | [查看](systems/ecology.md) |
| 分配与博弈（allocation） | 8 | 公共资源、行动位、区域控制与先后手分配。 | [查看](systems/allocation.md) |
| 放置与增量（incremental） | 11 | 数值增长、短时加成与永久加速。 | [查看](systems/incremental.md) |
| 商业与贸易（commerce） | 11 | 价格、市场、契约、拍卖与自动贸易路线。 | [查看](systems/commerce.md) |
| 驾驶（driving） | 5 | 驾驶与载具控制。 | [查看](systems/driving.md) |
| 消除与匹配（matching） | 10 | 三消、合并与匹配升级。 | [查看](systems/matching.md) |
| 叙事（narrative） | 10 | 叙事选择与故事推进。 | [查看](systems/narrative.md) |
| 投射与弹幕（projectiles） | 10 | 弹道、散射与投射物控制。 | [查看](systems/projectiles.md) |
| 节奏（rhythm） | 5 | 节奏提示与节拍响应。 | [查看](systems/rhythm.md) |
| 指挥与管理（command） | 10 | 人员分工、阵型、优先级与团队目标拆分。 | [查看](systems/command.md) |
| 种植与畜牧（farming） | 10 | 作物生长、季节窗口、灌溉、畜牧与农业投资。 | [查看](systems/farming.md) |
| 钓鱼（fishing） | 10 | 抛竿、咬钩、张力与鱼种搜索。 | [查看](systems/fishing.md) |
| 物品与背包（inventory） | 10 | 容量、堆叠、耐久、配装与物品管理。 | [查看](systems/inventory.md) |
| 解谜（puzzles） | 10 | 空间推箱、透视与机关谜题。 | [查看](systems/puzzles.md) |
| 关系（relationships） | 10 | 角色关系、礼物、联姻与好感。 | [查看](systems/relationships.md) |

## 与模拟建造最相关的系统

做 Valleyhaven 这类模拟建造 / 定居经营游戏时，优先查阅：

- **建造**（building）：道路与入口连通、设施覆盖选址、房间资格判定、施工顺序与优先级、结构支撑、地形塑造、蓄水与水位、隔热分区。
- **种植与畜牧**（farming）：播种与生长照料、季节种植窗口、灌溉布局、土壤匹配、留种再投资、农田防护、家畜照料、果园长期投资。
- **成长与进度**（progression）：先研究前置再解锁、成长方向二选一、做什么练什么、退点重分配、通关后追加难度。
- **生存**（survival）：多种需求抢时间、取水净水、疲劳睡眠、压力失控、天气受冻、疾病传播控制。
- **商业与贸易**（commerce）：供需动态价格、限时委托、自动贸易路线、债务与现金流。
- **生态**（ecology）：动物驯养、种群上限、栖息地容量、繁殖条件。
- **指挥与管理**（command）：人员分配、把队伍拆开处理不同目标、在人口中分配生产与作战。
- **采集 / 物品**（gathering / inventory）：工具门槛、采集配额、拆解回收、资源复访、负重与工具耐久。

## 数据字段说明（`data/catalog.json`）

每条记录包含：`id`、`system`、`name`（zh/en）、`summary`、`rules`、`loop`、`decisions`、`parameters`、`cases`（`game`、`gameZh`、`implementation`、`source`、`sourceLabel`、`image`、`imageSource`、`observation`、`rights`、`verified`、`originalImage`）、`contrast`、`combinesWith`、`combination`、`combinationIds`、`related`、`tags`、`walkthrough`（`setup/action/result/next`）、`prototype`（`scope`、`interaction`、`firstStep`、`pitfall`、`test`）、`edition`。

