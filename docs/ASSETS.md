# Valleyhaven 素材清单与规格（ASSETS）

状态：0.3.0 起维护；本文件是玩法素材（角色、牲畜、建筑、资源节点、工具/物品、库存堆、图标、气泡、特效）的唯一目录。0.3.0–0.3.6 每版按本文件扩充条目、动画配置、实测面数与预算；实现与验收以本文件为准。

## 1. 通用约定

### 1.1 比例与单位

- 世界单位：1 unit = 1 m。
- 建造模块：沿用现有 1.5 m 模块（茅草屋、围栏、院落与道路对齐）。
- 居民目标身高：约 1.7 m；门高、床铺、工具、背负物与家具按居民比例。
- 既有基准：`FenceLight` 围栏柱距为两档 1.56 m / 0.86 m；普通围栏柱含柱帽高度约 0.70–0.74 m。院落门沿用 `build.YardGate` 净宽/方向规则，不因新素材改变。
- 建筑/道具原点：地面中心（院落类为多边形/占地中心），门朝向与占地以条目备注或现有 `build.Structure` 规则为准。
- 所有素材运行时程序化生成，不引入外部图片/模型；低多边形暖色切面风格与现有建筑、植被、六季/天气/夜间光照一致。

### 1.2 状态定义

| 状态 | 含义 |
| --- | --- |
| 必备 | 0.4.x 对应玩法/时代明确需要，必须完成成品、LOD 与完整动画 |
| 预留 | 已规划但玩法可能后置；仍要制作、接入主题槽位并在预览可见，不阻塞玩法 |
| 可选 | 装饰/组合/差异化增强；仍要制作与预览，资源紧张时可后置到 0.3.6 前补齐 |
| 既有复用 | 复用已有素材（如自然树、现有院落），本版只接入槽位/动画描述，不重复造模型 |

所有 0.3.x 新增建筑与角色/牲畜/节点/库存必须交付动画（见第 2 节）；只有静态模型、缺动画字段的条目不得标为完成。既有复用条目也要在表中写明动画来源与后续补齐版本。

### 1.3 命名规则

- 资产 ID：小写 kebab-case；语义在前、等级/变体在后。
  - 建筑：`bld-<slug>[-lv<N>][-v<K>]`，例如 `bld-main-hall-lv1`、`bld-home-thatch-lv1-v1`、`bld-lumber-camp`。
  - 物品/工具：`item-<slug>[-<tier>]`，例如 `item-axe-crude`、`item-log`；0.3.1 工具档位固定为 `-crude`（简陋）与 `-upgraded`（升级），物品无档位后缀。
  - 资源节点：`resource-<slug>[-<state>]`，例如 `resource-tree-broadleaf`。
  - 库存堆：`stock-<slug>`，例如 `stock-log-pile`。
  - 居民/角色：`resident-<variant>`；0.3.1 固定为 `resident-start-a..d`（开局）、`resident-era-<era>`（六时代）、`resident-job-<job>`（职业）、`resident-elder`/`resident-youth`（年龄体型）；牲畜：`animal-<species>[-<variant>]`。
  - 图标：`icon-<kind>-<slug>`；气泡：`bubble-<slug>`；特效：`fx-<slug>`。
  - 0.3.1 的 `IconKey` 只登记不绘制：工具两档共用一个类图标 `icon-item-<工具类 slug>`（如 `icon-item-axe`），物品用 `icon-item-<物品 slug>`（如 `icon-item-log`）。
- 预览分类键（`Category*` / `previewCategory*`）固定如下，后续版本不得另起键名：
  - `mixed`（既有自然混合）、`cottage`（既有院落）
  - `sample`（0.3.0 角色/样板）
  - `residents`（0.3.1 居民）、`livestock`（0.3.1 牲畜）、`items`（0.3.1 工具与物品）、`nodes`（0.3.1 资源节点/库存堆）
  - `buildings-1`（0.3.2 茅屋与瓦屋）、`buildings-2`（0.3.3 红砖/石造/工坊/市镇）
  - `construction`（0.3.4 施工与资源状态）、`ui-fx`（0.3.5 图标/卡片/气泡/特效）
- 字符串 key：`preview.cat.<category>`、`preview.subtitle.<category>`；动作/状态切换 `preview.action.<clip>`、`preview.building.<mode>`、`preview.state.<state>`；0.3.1 资产名统一 `preview.asset.<asset-id>`，挂载/分组/位移文案 `preview.mount.hand`/`preview.mount.back`、`preview.group.resources`/`preview.group.stockpiles`、`preview.motion.inplace`/`preview.motion.move`。动作名例外：`walk`/`carry-walk` 沿用 0.3.0 的 `preview.action.walk`/`preview.action.carry`（`carry-walk` 不再另起 key）。
- 测试/交互 ID：预览状态/动作按钮统一 `preview-state-<clip-or-state>`（如 `preview-state-auto`、`preview-state-pause`、`preview-state-idle`、`preview-state-walk`、`preview-state-carry`、`preview-state-chop`、`preview-state-build`、`preview-state-done`）；资产/状态步进统一 `preview-asset-prev`/`preview-asset-next`、`preview-state-prev`/`preview-state-next`，分类 tab `preview-cat-<category>`，分组/位移/挂载切换 `preview-group-resources`/`preview-group-stockpiles`、`preview-motion-inplace`/`preview-motion-move`、`preview-mount-hand`/`preview-mount-back`；后续分类沿用同前缀，不重复造按钮 ID。
- 动画 ID：
  - 建筑通用阶段：`blueprint`、`frame`、`partial`、`done`；升级/状态过渡用 `upgrade-*`、`work`、`idle`、`stopped`、`full`。
  - 角色/牲畜动作：小写 kebab（`idle`、`walk`、`carry-walk`、`chop`、`mine`、`farm`…）。
  - 资源节点/库存状态：`appear`、`grow`、`depleted`、`regrow`、`empty`、`half`、`full`、`add`、`remove`。
- 主题槽位：`Buildings["<asset-id>"]`、`Items["<asset-id>"]`、`Characters["<asset-id>"]`、`Nodes["<asset-id>"]`、`Stockpiles["<asset-id>"]`；自然节点用 `Natural.*` 既有槽位，院落/围栏/麦子用 `Structures` 既有槽位。槽位路径写在本表「主题槽位」列；`Nodes`/`Stockpiles` 为 0.3.1 新增，资源节点/猎物点/库存堆都按资产 ID 登记。

### 1.4 LOD 与面数预算口径

- 建筑：LOD0（近景，沿用现有 95 px 阈值内的细节档）、LOD1（远景简化档）；阶段件与可动部件必须随 LOD 保留语义（至少保留阶段轮廓，不丢阶段/工作状态）。预算在 0.3.2/0.3.3 各条目补测，初始目标：
  - 小型建筑/棚/井/摊位：LOD0 ≤ 1,800 tris，LOD1 ≤ 700 tris。
  - 中型建筑（住宅、畜棚、工坊、仓库）：LOD0 ≤ 3,500 tris，LOD1 ≤ 1,400 tris。
  - 大型公共/地标（大屋 Lv3+、教堂、市政厅、大桥等）：LOD0 ≤ 6,000 tris，LOD1 ≤ 2,500 tris，具体条目可单独记录批准值。
- 居民/牲畜：0.3.0 仅预览；居民 LOD0 目标 600–1,000 tris、10–13 部件；0.3.1 的实测预算与部件数见 §4.2/§4.4。
- 0.3.1 冻结预算：居民 LOD0 600–1,000 tris（配件型变体超出的逐条写目标上限，见 §4.2）；牲畜按体型 鸡 ≤450、猪 ≤900、羊 ≤1,000、牛 ≤1,400 tris（§4.4）；工具 ≤160 tris；物品按小件/常规/组合件分档（§4.6）；满态库存堆 ≤1,200 tris（§4.8）；资源节点复用件与新增件分别记（§4.7）。0.3.1 只做 LOD0，LOD1 留给正式玩法阶段。
- 工具/物品/库存堆：单品 LOD0 目标 40–500 tris；库存堆满态目标 ≤ 1,200 tris。
- 预算为「先写目标，实测回填」：0.3.0/0.3.1/0.3.2/0.3.3 完成时把实测三角面/批次数写回对应条目；超预算需在条目备注原因。

### 1.5 材质编码

- 大屋、门廊和伐木棚共用茅屋的 `reedCourses` 分层草束、草尖与厚檐。宽屋面 `matLongReed` 用顶点 alpha = 0.93 + 0.014 × 局部横向米数（当前范围 0.86–1.0）保留纤维尺度，着色器以 0.855 分界。旧茅屋保留 0.75 ± 0.095。建造淡入淡出走实例 alpha。

- 建筑材质继续使用 `internal/buildmesh` 的 `mat*` alpha 编码（如 `matPlaster=0.28`、`matWood=0.20`、`matPane=0.36`、`matVestibule=0.33`）；`propsWGSL` 只在 `in.yard>0.5` 绘制院落灰泥/弱化草丝等差异。
- 新增材质/贴图区分先在 `internal/buildmesh` 或对应材质包登记常量，并在 `propsWGSL` 加分支，同时补到本表；禁止使用临时 alpha 值或按主题 ID 分支。
- 颜色通道：网格顶点色保持 sRGB→linear 约定（`mesh.SRGBLinear`/`HexLinear`）；实例颜色乘数由主题/季节决定，不把主题色硬编码进网格。

### 1.6 美术原型实现规则（0.3.0 验收基线）

- 所有新素材由代码程序化生成并复用 `internal/mesh` 基础图元与现有 `structureBuilder`/材质编码，不引入外部美术资源、不另起画风；宽体量屋面等新形态优先扩展现有 procedural helper（如 `buildmesh.reedSlope` + `matLongReed` alpha 0.86–1.0 区间），不修改既有茅屋的材质区间。
- 先对齐比例基准，再靠材质分层与生活小件增加近景可读性（石基错缝、木框/灰泥、厚茅草檐、锯木端面、长凳/木桶/花箱/原木堆），不靠堆面数；新条目需在本文档回填实测包围盒/三角面。
- 角色/牲畜保持分段刚性部件 + Rest 静止姿势 + 相对 Rest 的循环关键帧；工具/背负只通过 mount 挂点随动，不把持握物烘进角色网格。
- 建筑每个阶段输出独立阶段网格与 `animation.StageTimeline`（可见窗口、局部变换、淡入淡出）；临时施工件按窗口淡出；可动部件用挂点/轴单独登记。
- 预览运行时只采样动画：网格上传一次，每帧更新单实例动态缓冲的矩阵/透明度；阶段淡入淡出走预览专用 alpha 管线；未知 clip/建筑模式回退稳定，暂停冻结时间。
- 美术可接受的验收门槛：标题页「预览素材」对应分类同屏可读、比例统一、动作循环与建造阶段清晰、切换/暂停/切季不残留状态，并有验收截图；只通过单测/日志不算完成。0.3.0 基线截图见 `docs/screenshots/valley-preview-sample.webp`，实现记录见 `docs/plans/0.3.0.md`。

## 2. 动画契约（硬性）

### 2.1 通用要求

- 每项素材必须登记动画描述；动画由 `internal/animation`（0.3.0 新建）或共享采样器驱动，输入为连续秒数或 0..1 进度，输出确定、可重复。
- 必须支持：循环 clip、单次 clip、按时间/进度跳转（seek）、暂停与恢复；同一输入重复采样结果一致；除明确种子参数外不使用随机数。
- 暂停/变速/读档恢复后姿态与阶段一致；LOD 切换/季节/主题切换不得改变动画语义与时长。
- 预览默认播放动画；只展示静帧或只在测试里采样不算交付。

### 2.2 角色/牲畜 clip 条目模板

| 字段 | 说明 |
| --- | --- |
| `clip` | 动作 ID（如 `idle`/`walk`/`carry-walk`/`chop`） |
| `duration_s` | 一个循环/单次时长（秒），写实测值 |
| `loop` | 循环或单次 |
| `key_poses` | 关键时间点与姿态摘要（可为空但须由数据表生成） |
| `root_motion` | 原地或位移；移动类默认原地循环，位移由玩法/预览路径驱动，脚步不滑 |
| `attachments` | 持工具/背负/挂接点与随动规则 |
| `lods` | 适用 LOD（0.3.0 居民只有 LOD0） |

### 2.3 建筑动画条目模板

| 字段 | 说明 |
| --- | --- |
| `construction_stages` | 阶段列表（ID、进度区间、阶段件/组装顺序/脚手架复用、过渡方式）；默认 `blueprint → frame → partial → done`，每座建筑可增加专属阶段说明 |
| `upgrade_stages` | 原地升级/翻新阶段（旧件替换/新层叠加/包覆），无升级的建筑填 `none` 并说明 |
| `moving_parts` | 可动部件（ID、挂点/轴、周期、受 `idle/work/stopped/full` 哪个状态驱动、LOD 衰减策略） |
| `work_anim` | 工作/待机循环说明；纯静态建筑填 `state_only` 并给状态过渡 |
| `preview_playback` | 预览分类内播放模式（建筑循环/升级过渡/完工展示/阶段跳转） |

### 2.4 资源节点/库存堆状态动画模板

| 字段 | 说明 |
| --- | --- |
| `idle_anim` | 待机循环（如浮漂起伏、蜂群、树叶风摆）或 `static_with_state` |
| `states` | 状态列表及过渡（出现/生长/采空/再生；空/半满/满/增减），说明各状态可见部件与过渡时长 |
| `transitions` | 状态切换动画（非瞬间替换）与驱动方式（时间进度/数量比例） |

## 3. 0.3.0 样板条目

### 3.1 主题槽位与资产表

| 资产 ID | 名称 | 类别 | 主题槽位 | LOD/预算 | 状态 | 预览分类 | 备注 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `resident-base` | 基础居民（分段模型） | 角色 | `Characters["resident-base"]` | 实测 982 tris / 12 部件（目标 600–1,000 tris） | 必备 | `sample` | 服装配色槽位；可换头/发/帽；右手工具挂点 |
| `bld-main-hall-lv1` | 大屋 Lv1（茅草大屋） | 建筑 | `Buildings["bld-main-hall-lv1"]` | 实测 5,480 tris（预算 ≤5,500）；9.03×7.33 m，高 5.51 m，10 阶段件 | 必备 | `sample` | 长屋/主厅、茅草屋顶、木石基座、门廊、窗、工具台棚角；0.3.2 正式化 |
| `bld-home-thatch-lv1` | 茅草屋居住院落（含围栏/院门） | 建筑 | `Structures` 既有院落/围栏/院门 | 既有基线 | 既有复用 | `sample`/`cottage` | 成品复用现有 `buildmesh` 院落；建造阶段在 0.3.2 按正式条目交付 |
| `bld-lumber-camp` | 伐木场（样板草模） | 建筑 | `Buildings["bld-lumber-camp"]` | 实测 2,186 tris（预算 ≤2,600）；约 4.95×3.59 m，高 2.79 m，4 阶段件 | 必备 | `sample` | 木棚/工作架/原木堆/斧架/锯架；2 个可动挂点；0.3.2 正式化并补 LOD1 |
| `bld-stockpile-yard` | 堆放院落（样板草模） | 建筑 | `Buildings["bld-stockpile-yard"]` | 实测 1,740 tris（预算 ≤2,000）；约 4.52×3.52 m，高 1.56 m，4 阶段件 | 必备 | `sample` | 低矮围栏（前侧留口）/原木堆/石块堆/告示牌/木箱；2 个可动挂点；0.3.2 正式化 |
| `item-axe-crude` | 简陋斧 | 工具 | `Items["item-axe-crude"]` | 实测 108 tris（预算 ≤120） | 必备 | `sample` | 原点在握柄中心；+Y 沿柄向上，斧刃朝 +X；右手挂点展示与砍树动作 |
| `item-log` | 原木 | 物品 | `Items["item-log"]` | 实测 116 tris（预算 ≤160） | 必备 | `sample` | 原点在地面中心；沿 X 轴长约 0.9 m，底部落在 Y=0；0.3.1 扩展堆叠/背负 |
| `resource-tree-broadleaf` | 阔叶树资源节点 | 资源节点 | `Natural.Broadleaf[0]` | 既有变体预算 | 既有复用 | `sample` | 树干/树冠复用现有自然树网格；0.3.1 已实现采空/再生与树桩（见 §4.7） |

### 3.2 居民 `resident-base` 动画数据

实现：`internal/character`（`model.go`/`clips.go`/`pose.go`）；实测 **12 部件、982 三角面**（在 600–1,000 目标内），总高约 1.73 m（脚底 Y≈0）；模型正面朝 +Z，原点在脚底中心。

后续居民沿用约四头身（含帽）的轮廓，髋高 0.72 m，肩高 1.19 m，头部枢轴高 1.30 m。衣袖、围巾、腰带、裤腿、靴口按椭圆截面转折。草帽、朱红领巾和蓝绿短褂为本变体的远景识别色，近景保留目光、面颊和腰袋。

部件（12 件）：`pelvis`、`torso`、`head`、`hair`、`upperarm_l`、`lowerarm_l`（含手）、`upperarm_r`、`lowerarm_r`（含手）、`thigh_l`、`shin_l`（含脚）、`thigh_r`、`shin_r`（含脚）。父子链 `root → pelvis → torso → head → hair, upperarm* → lowerarm*`、`pelvis → thigh* → shin*`；所有部件网格代码生成，`Slot` 标记可替换部位。

挂点：`hand_r_tool` 依附 `lowerarm_r`（局部偏移 `(0,-0.25,0.055)`）；`back_carry` 依附 `torso`（局部偏移 `(0,0.20,-0.195)`，背后 -Z）。`Pose(clip, seconds)` 返回全部部件局部变换 `Parts`、合成后的 actor 空间 `Actor` 与 `Mounts`，未知 clip 回退 `idle`。

| clip | 时长 | 循环 | 关键姿态/时间点 | root_motion | 挂点/持握 |
| --- | --- | --- | --- | --- | --- |
| `idle` | 2.4 s | 是 | 0.0/1.2/2.4 呼吸起伏、手臂轻摆、头部微动；首尾一致 | 原地 | `hand_r_tool` 空置或待机垂持 |
| `walk` | 0.9 s | 是 | 0.0 左脚前→0.225 过渡→0.45 右脚前→0.675 过渡→0.9 左脚前；手臂反相摆动 | 原地循环；位移由路径驱动，脚步不滑 | 右手可空置；负重时不使用 |
| `carry-walk` | 1.0 s | 是 | 0.0/0.5/1.0 双臂前抱/肩背前倾、步幅小于 `walk`、重心前移 | 原地循环 | `hand_r_tool` 收起；`back_carry` 允许占位原木/背负物，随躯干起伏 |
| `chop` | 1.2 s | 是 | 0.0 站立持斧→0.35 举斧过头→0.5 下劈→0.65 触底停顿→1.2 收势回 0.0 | 原地 | `hand_r_tool` 挂斧，斧头随右上臂/前臂旋转并保持握持对齐 |

- 挂点：`hand_r_tool`（右手工具）、`back_carry`（0.3.0 占位背负挂点，0.3.1 接原木/物品）；挂点位置必须随 clip 姿态变化且所有矩阵值有限。
- 预览控制：`preview-state-auto`（自动依次循环四个 clip）、`preview-state-idle`、`preview-state-walk`、`preview-state-carry`、`preview-state-chop`；当前动作名显示在预览面板。

### 3.3 建筑样板动画数据

#### `bld-main-hall-lv1` 大屋 Lv1

大屋包围盒包含台阶前的四块踏石，门外通道沿建筑局部 +Z 留空。长凳、水桶、门灯、柴堆随门廊出现，花槽随窗出现，均复用原阶段批次。门灯为静态道具。

阶段按「阶段件窗口」实现：每个部件是一份独立网格，`StageTimeline` 控制 [Start,End] 可见性、淡入淡出与 `From→To` 落位。临时件（`blueprint` 蓝图线、`scaffold` 脚手架）标 `Ephemeral=true`，不并入 `Finished`；其余部件 End=1.0 并合并为完工网格（实测 5,480 tris，包围盒 9.03×7.33×5.51 m）。

| 部件 ID | 阶段 | 进度区间 | 说明 |
| --- | --- | --- | --- |
| `blueprint` | `blueprint` | 0.00–0.16（临时） | 地面放线、主体轮廓、角桩/中桩；0.02 淡入、0.04 淡出 |
| `foundation` | `blueprint` | 0.08–1.00 | 石基座、墙脚石、角石与错缝铺板；从 Y=-0.22 升起落位 |
| `frame` | `frame` | 0.16–1.00 | 立柱、顶梁、底梁、前/后斜撑；从 Y=-0.12 落位 |
| `scaffold` | `frame` | 0.18–0.82（临时） | 外围脚手架、走道板、斜撑、短梯；0.04 淡入、0.08 淡出 |
| `walls` | `partial` | 0.34–1.00 | 灰泥墙板（后/侧/前，门洞留空）+ 山墙三角；从 Y=-0.08 落位 |
| `roof_frame` | `partial` | 0.52–1.00 | 脊梁、山墙木构、椽条、檩条；从 Y=-0.16 落位 |
| `thatch` | `done` | 0.70–1.00 | 两坡茅草屋面（每坡 64 组、三层错缝）、卷角厚檐、草脊、绑绳；从 Y=-0.12 落位 |
| `porch` | `done` | 0.78–1.00 | 正门门板/门框/合页/把手、门廊石台、踏石、柱梁、小草檐、门灯、长凳、水桶与劈柴；从 Y=-0.10 落位 |
| `windows` | `done` | 0.82–1.00 | 前窗（含窗棂、花槽与百叶）与侧窗、窗台/窗框；从 Y=-0.06 落位 |
| `tool_shed` | `done` | 0.86–1.00 | -X 侧工具棚：斜茅草顶、柱、工作台、搁板、木料/工具占位；从 Y=-0.10 落位 |

- `construction_stages`：10 个阶段件覆盖 blueprint/frame/partial/done；`Ephemeral` 部件结束于 0.16/0.82，progress=1 仅保留 8 个持久部件并等于 `Finished` 网格。
- `upgrade_stages`：`none`（0.3.0 不接升级；0.3.2 补大屋升级阶段件）。
- `moving_parts`：0.3.0 无（工具台/烟囱等可动部件在 0.3.2 正式版补）。
- `work_anim`：`state_only`（预览完工/施工状态）；0.3.2 补正式工作/待机表现。

#### `bld-lumber-camp` 伐木场样板

阶段件实测 4 件 / 2,186 tris，包围盒约 4.95×3.59×2.79 m；无临时脚手架件。

| 部件 ID | 阶段 | 进度区间 | 说明 |
| --- | --- | --- | --- |
| `frame` | `frame` | 0.04–1.00 | 木棚立柱/横梁/斜撑 + 锯架立架；从 Y=-0.12 落位 |
| `shelter` | `partial` | 0.30–1.00 | 斜茅草顶、屋顶压条、后墙/侧墙木板、棚下工作台；从 Y=-0.10 落位 |
| `logs` | `partial` | 0.42–1.00 | 右侧原木堆（底层 3 + 2 + 顶层 1）与前左劈柴墩；从 Y=-0.08 落位 |
| `tools` | `done` | 0.72–1.00 | 锯架上的长锯/手柄、劈柴墩上的斧、棚内工具架与木箱、垫木板堆、劈柴与木屑；从 Y=-0.06 落位 |

- 可动挂点（`SampleMount`，供后续 0.3.2/0.3.4 接锯/灯笼动画）：`saw_pivot`（父部件 `tools`，局部位置约 (-0.35, 1.05, 0.92)）、`lantern_pivot`（父部件 `frame`，约 (0, 2.20, -0.15)）。
- 正式 `blueprint` 阶段及真实工作动画在 0.3.2 补齐；本版保证 frame/partial/done 与挂点可播放/可挂接。

#### `bld-stockpile-yard` 堆放院落样板

阶段件实测 4 件 / 1,740 tris，包围盒约 4.52×3.52×1.56 m；前侧围栏中部留出入口缺口，无临时件。

| 部件 ID | 阶段 | 进度区间 | 说明 |
| --- | --- | --- | --- |
| `fence` | `frame` | 0.04–1.00 | 低矮木围栏：立柱 + 双横栏（前侧留口）；从 Y=-0.10 落位 |
| `log_stack` | `partial` | 0.30–1.00 | 左侧原木堆（底层 3 + 中层 2 + 顶层 1）；从 Y=-0.08 落位 |
| `stone_pile` | `partial` | 0.42–1.00 | 右侧 6 块棱面石块堆；从 Y=-0.08 落位 |
| `stock_tools` | `done` | 0.68–1.00 | 入口告示牌、木箱/箱盖、布袋堆；从 Y=-0.06 落位 |

- 可动挂点：`tarp_pivot`（父部件 `log_stack`，约 (-1.05, 0.78, -0.92)）、`sign_pivot`（父部件 `stock_tools`，约 (0.97, 1.36, 1.44)）。
- 库存堆空/半满/满与增减过渡已在 0.3.1 预览实现（见 §4.8），正式库存/施工运行时留给 0.3.4；0.3.0 先以阶段件验证「范围性建筑 + 院内堆料」。

### 3.4 物品/资源节点动画与挂点

| 资产 ID | 动画/状态 | 挂点/挂接 | 说明 |
| --- | --- | --- | --- |
| `item-axe-crude` | 由 `chop` clip 驱动挥动；静态网格无独立动画 | `resident-base.hand_r_tool` | 原点在握柄中心，+Y 沿柄、斧刃朝 +X；握心对齐挂点，局部旋转 `Rz(-π/2) × Rx(π/2)`，柄轴映到手部 +Z，刃向映到手部 −Y，沿下劈切线 |
| `item-log` | 0.3.0 由 `carry-walk` 占位挂点驱动；0.3.1 以 `item-log` 作为库存堆内容物原型（见 §4.8），正式数量过渡运行时留给 0.3.4 | `resident-base.back_carry`（占位） | 原点在地面中心，沿 X 轴约 0.9 m；与居民身高比例协调 |
| `resource-tree-broadleaf` | `idle_anim`：复用既有风场树冠摆动（着色器风场）；`grow/depleted/regrow` 已在 0.3.1 实现（见 §4.7） | — | 0.3.0 只做既有树节点展示 |

### 3.5 预览分类与切换

- `sample`（中文「角色样板」）展示：草地 + 大屋 Lv1（建造动画/完工切换）+ 茅草屋院落 + 伐木场 + 堆放院落 + 阔叶树 + 简陋斧/原木 + 1 名居民；`previewCameras["sample"]` 保证居民与大屋同框。
- 「居民近景」与「全景」切换取景，沿用当前动作、季节与建造进度。
- 状态行仅在 `sample` 显示：动作切换 `preview-state-auto`/`-idle`/`-walk`/`-carry`/`-chop`，建筑动画 `preview-state-build`/`-done`；显示当前动作/建筑动画名（`auto` 时按钮高亮保留但显示实际采样动作）；默认播放（auto + build）。
- 切分类/切季/关闭预览时复位状态；不触碰游戏会话与存档；保留 `mixed`/`cottage` 行为。

## 4. 0.3.1 居民、牲畜、动作、工具与资源素材

状态：**已完成**（2026-12-29，第 1–15 步；资产目录于 2026-12-28 第 1 步冻结）。本版只准备素材与可预览表现，不接入采集/库存/搬运/生产逻辑，不改地图生成、存档格式、正式玩法规则和世界时钟。**0.3.1 所有资产只做 LOD0**；各表已回填实测 tris、部件数、时长、挂点与实际状态时间线。0.3.0 的 `mixed`/`cottage`/`sample`、`resident-base` 四动作、`item-axe-crude`、`item-log`、`Buildings` 接口全部保持可回归；0.3.1 的 20 个居民变体都不挤进 `sample`。马/驴/牧羊犬按契约延后至 0.3.6 前；工具/物品 2D 图标只在 0.3.1 登记 `IconKey`，图标制作延后至 0.3.5。

### 4.1 主题槽位、目录与全局约定

- 主题槽位（逐项同下，表内不再重复全路径）：
  - 居民变体与牲畜：`Characters["<asset-id>"]`。
  - 工具与物品：`Items["<asset-id>"]`。
  - 资源节点与猎物点：`Nodes["<asset-id>"]`（0.3.1 新增槽位）。
  - 库存堆：`Stockpiles["<asset-id>"]`（0.3.1 新增槽位）。
  - `valley` 填满并校验，`proof` 继承同一提供者（只做覆盖）；资产元数据统一放 `kit`，业务/预览代码不按主题 ID 或资产 ID 猜挂点/动作。
- 名称 key：本节所有资产统一 `preview.asset.<asset-id>`；下表列出 ID、中英文名与 key，Step 14 必须补齐中英文文案，冻结后不改 ID/key。
- 挂点（固定 3 个）：`hand_r_tool`（右手/双手主握）、`hand_l_tool`（左手握持/副握，0.3.1 新增；`resident-base` 保留原 2 挂点不变）、`back_carry`（背负原木、麻袋等）。工具与物品只通过挂点随动，不烘进角色网格。居民 20 变体全部带这 3 个挂点；牲畜与猎物 actor 无必填挂点（0 挂点，保留扩展位）。
- 握持约定：工具原点在握柄中心，+Y 沿柄朝工作端，+X 朝刃/工作面；右手握持沿用 0.3.0 斧的局部变换 `Rz(-π/2)×Rx(π/2)`（柄轴→挂点 +Z、刃向→挂点 −Y）。左手/背负的握持变换在 Step 3 写入 `kit.ItemAsset` 的可用挂点列表，同挂点资产共用约定，不散落在 app。第 7 步落地：24 件工具的挂点局部变换统一为原点 `(0,0,0)` + 同一旋转（`toolGripLocal`），左右手不镜像工具网格；左手动作本身已镜像手臂姿态（例如 `hunt-bow` 左臂前举时弓背 +X 朝目标、`milk` 左臂前举时桶身 −Y 自然下垂）。forge-tools 的锤（右手）与钳（左手）分别在各自资产上登记一个挂点。
- 物品原点：除 `item-log` 保持 0.3.0「原点地面中心、沿 X 长约 0.9 m」外，物品默认原点在几何中心（+Y 朝上、正面 +Z）；袋/罐/桶/束类原点在底面中心，便于落地与背负。
- 动画来源：居民/牲畜/猎物动作 clip 与节点/库存堆状态时间线为纯 Go 数据，放 `internal/animation`/`internal/character`/`internal/items`，确定性、可循环/单次/跳转/暂停，不依赖随机数（需要种子时显式传入）；树叶风摆复用既有着色器风场。
- 状态口径：本节 20 个居民变体、24 件工具、29 件物品、8 个资源节点、3 个猎物点、8 个库存堆、4 个必备牲畜均为**必备**；`animal-horse`/`animal-donkey` 为**预留**、`animal-sheepdog` 为**可选**，三者延后至 0.3.6 前补齐，默认不作为 0.3.1 完成门槛，允许不出现在最终 Bundle，不留半成品。2D 图标（`icon-*`）不在本版绘制，只在工具/物品条目登记 `IconKey` 给 0.3.5 使用。
- 预览分类：新增 `residents`、`livestock`、`items`、`nodes`（`nodes` 内含资源节点/库存堆两组）；0.3.0 的 `sample` 四动作编排与 `mixed`/`cottage` 保持原样。默认值、回退与控件见 §4.9。

### 4.2 居民变体（20 个；`resident-base` 保留）

类别均为角色（居民变体），预览分类均为 `residents`，主题槽位见下表。所有变体共用 12 个核心部件 ID/父子链（`pelvis/torso/head/hair/upperarm_l/lowerarm_l/upperarm_r/lowerarm_r/thigh_l/shin_l/thigh_r/shin_r`）与 3 个挂点，只换部件网格、配色与附加配件；附加配件部件 ID 固定为 `hat`（父 `head`）、`beard`（`head`）、`apron`/`belt`/`satchel`/`mantle`/`emblem`（`torso`），可按变体取用，不新增挂点。全部正面朝 +Z、原点脚底中心、脚底 Y≈0。基准身高约 1.73 m（同 `resident-base`）；年长变体按同骨架约 0.96 缩放（约 1.66 m），年轻变体约 0.88 缩放（约 1.52 m）。每个变体默认带 0.3.0 的 4 clip 以便第 4 步逐条校验，第 5/6 步接入完整 28 clip；动作表见 §4.3。

| 资产 ID | 中文名 | English | 名称 key | 主题槽位 | 预览 | 部件 / 实测（预算，LOD0） | 状态 | 可辨差异 / 备注 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `resident-start-a` | 开局居民·甲 | Start Settler A | `preview.asset.resident-start-a` | `Characters["resident-start-a"]` | `residents` | 13 部件 / 实测 868（≤880） | 必备 | 包边草帽与朱红帽带、棕发、蓝绿短褂、铜扣领巾；`resident-base` 轮廓的独立开局变体 |
| `resident-start-b` | 开局居民·乙 | Start Settler B | `preview.asset.resident-start-b` | `Characters["resident-start-b"]` | `residents` | 13 部件 / 实测 878（≤880） | 必备 | 系带红褐发髻、米白衬衣和折边赭色围裙 |
| `resident-start-c` | 开局居民·丙 | Start Settler C | `preview.asset.resident-start-c` | `Characters["resident-start-c"]` | `residents` | 13 部件 / 实测 886（≤900） | 必备 | 深肤色、短卷发、铜扣墨绿斗篷和皮护腕 |
| `resident-start-d` | 开局居民·丁 | Start Settler D | `preview.asset.resident-start-d` | `Characters["resident-start-d"]` | `residents` | 13 部件 / 实测 900（≤900） | 必备 | 金发、毛边兜帽、靛蓝长衫 + 布腰带 |
| `resident-era-thatch` | 茅屋时代居民 | Thatch Era Resident | `preview.asset.resident-era-thatch` | `Characters["resident-era-thatch"]` | `residents` | 13 部件 / 实测 826（≤960） | 必备 | 粗麻短褂、草绳腰带、宽檐草帽（独立版型 1） |
| `resident-era-tile` | 瓦屋时代居民 | Tile Era Resident | `preview.asset.resident-era-tile` | `Characters["resident-era-tile"]` | `residents` | 14 部件 / 实测 860（≤980） | 必备 | 染色布衣、皮护腕、布帽（独立版型 2） |
| `resident-era-brick` | 红砖时代居民 | Brick Era Resident | `preview.asset.resident-era-brick` | `Characters["resident-era-brick"]` | `residents` | 14 部件 / 实测 890（≤1,000） | 必备 | 拼接长衫、纽扣披肩、皮靴（独立版型 3） |
| `resident-era-stone` | 石造时代居民 | Stone Era Resident | `preview.asset.resident-era-stone` | `Characters["resident-era-stone"]` | `residents` | 14 部件 / 实测 904（≤1,040） | 必备 | 共用红砖版型，石灰/灰岩配色 + 石工肩带与护膝；超基线为配件预算 |
| `resident-era-workshop` | 工坊时代居民 | Workshop Era Resident | `preview.asset.resident-era-workshop` | `Characters["resident-era-workshop"]` | `residents` | 15 部件 / 实测 990（≤1,060） | 必备 | 共用红砖版型，深褐 + 铜扣 + 工具腰带与护臂；超基线为配件预算 |
| `resident-era-town` | 市镇时代居民 | Town Era Resident | `preview.asset.resident-era-town` | `Characters["resident-era-town"]` | `residents` | 15 部件 / 实测 892（≤1,080） | 必备 | 共用红砖版型，酒红 + 金边 + 披肩与软帽；超基线为配件预算 |
| `resident-job-farmer` | 农民 | Farmer | `preview.asset.resident-job-farmer` | `Characters["resident-job-farmer"]` | `residents` | 13 部件 / 实测 876（≤900） | 必备 | 草帽、土黄围裙、卷袖 |
| `resident-job-herder` | 牧民 | Herder | `preview.asset.resident-job-herder` | `Characters["resident-job-herder"]` | `residents` | 13 部件 / 实测 888（≤940） | 必备 | 毛边斗篷、肩带、腰挂牧笛（不改挂点表） |
| `resident-job-woodcutter` | 樵夫 | Woodcutter | `preview.asset.resident-job-woodcutter` | `Characters["resident-job-woodcutter"]` | `residents` | 13 部件 / 实测 910（≤920） | 必备 | 皮围裙、斜肩带与背侧斧套（工具不入网格）、护腕 |
| `resident-job-mason` | 石匠 | Mason | `preview.asset.resident-job-mason` | `Characters["resident-job-mason"]` | `residents` | 13 部件 / 实测 900（≤930） | 必备 | 带胸片和工具袋的围裙、护膝、打结头巾 |
| `resident-job-smith` | 铁匠 | Blacksmith | `preview.asset.resident-job-smith` | `Characters["resident-job-smith"]` | `residents` | 14 部件 / 实测 924（≤980） | 必备 | 皮围裙、单侧护臂、短须 |
| `resident-job-merchant` | 商人 | Merchant | `preview.asset.resident-job-merchant` | `Characters["resident-job-merchant"]` | `residents` | 14 部件 / 实测 850（≤960） | 必备 | 金顶软帽、立领、搭扣钱袋 |
| `resident-job-scholar` | 学者 | Scholar | `preview.asset.resident-job-scholar` | `Characters["resident-job-scholar"]` | `residents` | 14 部件 / 实测 882（≤1,000） | 必备 | 镶边长袍、流苏方帽、斜挎书袋 |
| `resident-job-priest` | 祭司 | Priest | `preview.asset.resident-job-priest` | `Characters["resident-job-priest"]` | `residents` | 14 部件 / 实测 992（≤1,020） | 必备 | 镶边长袍、兜帽披肩、嵌色菱形胸徽；超基线为配件预算 |
| `resident-elder` | 年长居民 | Elder Resident | `preview.asset.resident-elder` | `Characters["resident-elder"]` | `residents` | 13 部件 / 实测 836（≤920） | 必备 | 同骨架 0.96 缩放、灰发/胡须、微驼与稳重步态 |
| `resident-youth` | 年轻居民 | Youth Resident | `preview.asset.resident-youth` | `Characters["resident-youth"]` | `residents` | 12 部件 / 实测 788（≤820） | 必备 | 同骨架 0.88 缩放、偏瘦、短衣、无胡须 |

![标题页居民预览：20 个变体与 28 个动作](screenshots/valley-preview-residents.webp)

居民沿用分段骨架：眉眼和腮红贴合脸部切面，肩袖收边，皮靴分出靴口与鞋底；兜帽随头转动，披肩和胸徽随躯干，长袍门襟在腰扣上下分段，围裙两侧折向髋部。标题页 `residents` 预览按上表顺序逐项展示 20 个变体，并在每个变体上播放 28 个动作；工具按当前动作的 tool tag/挂点自动显示。部件 ID、挂点和动作表不变。

> 实施进度（已完成；2026-12-28 第 4–6 步，2026-12-29 第 15 步随预览验收）：20 个变体模型已落地（实测 12–15 部件、788–992 tris，均 ≤ 冻结预算并 ≥600 基线），`valley.Characters` 已注册；每个变体现在带完整 28 clip（基础 4 + 生产/工具 13 + 生活/社交 11，`ResidentClipIDs()` 规范顺序，`ActionInfos()` 提供实测时长/循环/根速度/tool tag/主副挂点），交付状态为**完成**（第 13/14 步接入标题页预览，第 15 步随实机截图验收）。

### 4.3 居民动作（28 clip）与工具/挂点映射

- 规范顺序（同时是 `residents` 预览和自动演示的顺序）：`idle → walk → carry-walk → chop → mine → farm-hoe → farm-sow → farm-harvest → gather → fish → hunt-bow → build-hammer → blacksmith → bake → pasture → shear → milk → pickup → place → eat → sit-rest → sleep → pray → socialize → study → heal → trade → leave`。
- 20 个居民变体共用同一份 28 clip 动作表；变体只换部件/配色/配件。`resident-base` 仍只保留 0.3.0 的 4 clip（`idle/walk/carry-walk/chop`），`sample` 编排不变。
- 单次 clip 冻结为 `hunt-bow`、`pickup`、`place`、`leave`；其余 24 个为循环（其中 `walk`/`carry-walk` 是登记根位移速度的移动循环）。28 个动作全部实测落地：`ActionInfos()`/`ActionInfoFor`/`ToolTagForClip` 提供时长、循环、根速度、tool tag 与主/副手挂点；`eat` 可选 `hand_r_tool` 握持食物/饮具，`carry-walk` 可选 `back_carry` 背负物。`LifeClipIDs()`/`ResidentClipIDs()` 给出生活/社交 11 项与完整 28 clip 规范顺序；所有新居民模型带 28 clip，`DefaultModel`/`resident-base` 仍只有 4 clip、`sample` 的 4 clip 自动序列不变。
- 动作名 key：`preview.action.<clip>`；例外沿用 0.3.0：`walk` → `preview.action.walk`、`carry-walk` → `preview.action.carry`（不另起新 key）。

| clip | 名称 key | 时长（实测） | 循环 | root 速度（m/s） | tool tag | 挂点 / 道具 | 关键姿态 / 说明 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `idle` | `preview.action.idle` | 2.4 s | 循环 | 0 | — | 空手 | 0.3.0 已有，行为不变：呼吸起伏、手臂轻摆、头部微动 |
| `walk` | `preview.action.walk` | 0.9 s | 循环 | 1.35 | — | 空手 | 0.3.0 已有，行为不变；位移由预览/玩法路径驱动，脚步不滑 |
| `carry-walk` | `preview.action.carry` | 1.0 s | 循环 | 0.95 | — | `back_carry` 可挂原木/麻袋等背负物 | 0.3.0 已有，行为不变；双臂前抱/肩背前倾、步幅小于 `walk` |
| `chop` | `preview.action.chop` | 1.2 s | 循环 | 0 | `axe` | `hand_r_tool`（斧） | 0.3.0 已有，行为不变：站立持斧→举斧过头→下劈→触底停顿→收势 |
| `mine` | `preview.action.mine` | 1.4 s | 循环 | 0 | `pickaxe` | `hand_r_tool`（镐，双手主握） | 双手举镐过肩→砸向地面→回摆蓄力 |
| `farm-hoe` | `preview.action.farm-hoe` | 1.5 s | 循环 | 0 | `hoe` | `hand_r_tool`（锄） | 举锄→锄刃入土→向后拉松土→回正 |
| `farm-sow` | `preview.action.farm-sow` | 1.3 s | 循环 | 0 | — | 空手；左手护袋姿态，右手撒种 | 弯腰→右手横向撒种弧线→直身回正 |
| `farm-harvest` | `preview.action.farm-harvest` | 1.3 s | 循环 | 0 | `scythe` | `hand_r_tool`（镰，双手握持姿态） | 双手握镰→低位横扫→收束回摆 |
| `gather` | `preview.action.gather` | 1.0 s | 循环 | 0 | — | 空手 | 弯腰采摘→抬手收拢→回到弯腰 |
| `fish` | `preview.action.fish` | 2.0 s | 循环 | 0 | `fishing-rod` | `hand_r_tool`（钓鱼竿），左手前伸扶线 | 持竿→轻抛/放线→收线提竿 |
| `hunt-bow` | `preview.action.hunt-bow` | 1.6 s | 单次 | 0 | `hunting-bow` | `hand_l_tool`（弓），右手拉弦 | 左手持弓前举→右手拉弦瞄准→放箭→收势夹持末帧 |
| `build-hammer` | `preview.action.build-hammer` | 0.9 s | 循环 | 0 | `hammer` | `hand_r_tool`（锤），左手扶钉 | 左手前伸扶稳→举锤→敲击→回摆 |
| `blacksmith` | `preview.action.blacksmith` | 1.3 s | 循环 | 0 | `forge-tools` | `hand_r_tool`（铁匠锤）+ `hand_l_tool`（钳子） | 左手钳料翻面→右手举锤锻打→回看 |
| `bake` | `preview.action.bake` | 1.6 s | 循环 | 0 | — | 空手 | 双手揉压/整形→前送炉口→收回 |
| `pasture` | `preview.action.pasture` | 2.0 s | 循环 | 0 | `shepherd-staff` | `hand_r_tool`（牧杖），左手挥手 | 持杖点地→左手向侧前方驱赶/指路 |
| `shear` | `preview.action.shear` | 1.4 s | 循环 | 0 | `shears` | `hand_r_tool`（剪），左手前按 | 左手按扶→右手开合剪→顺毛移动 |
| `milk` | `preview.action.milk` | 1.6 s | 循环 | 0 | `milking-bucket` | `hand_l_tool`（桶），右手交替挤奶 | 左手提桶压低→右手上下交替挤奶 |
| `pickup` | `preview.action.pickup` | 1.0 s | 单次 | 0 | — | 空手→手部抓取 | 弯腰/下蹲→右手抓取→起身收势 |
| `place` | `preview.action.place` | 1.0 s | 单次 | 0 | — | 手部握持→松手 | 下蹲→低处放置→松手起身 |
| `eat` | `preview.action.eat` | 2.2 s | 循环 | 0 | — | `hand_r_tool`（食物/饮具，可选） | 抬手到嘴边→咬/饮→咀嚼→放下回正；进食与饮用共用 |
| `sit-rest` | `preview.action.sit-rest` | 2.4 s | 循环 | 0 | — | 空手 | 坐下→松肩→呼吸起伏 |
| `sleep` | `preview.action.sleep` | 3.2 s | 循环 | 0 | — | 空手 | 卧姿→缓慢呼吸起伏 |
| `pray` | `preview.action.pray` | 2.8 s | 循环 | 0 | — | 空手 | 跪姿/合十→俯身→回正抬头 |
| `socialize` | `preview.action.socialize` | 2.2 s | 循环 | 0 | — | 空手 | 转头看对方 + 抬手比划交谈 |
| `study` | `preview.action.study` | 2.6 s | 循环 | 0 | — | 空手（可空手做看书/翻页手势） | 低头阅读→右手翻页→抬头停顿 |
| `heal` | `preview.action.heal` | 2.4 s | 循环 | 0 | — | 空手 | 俯身包扎/递药→起身安抚 |
| `trade` | `preview.action.trade` | 2.4 s | 循环 | 0 | — | 空手 | 伸手示意→递交/接收→点头收手 |
| `leave` | `preview.action.leave` | 1.4 s | 单次 | 0 | — | 空手 | 转身迈步→离场收势；末帧夹持，不循环 |

工具 tag → 工具类 / 资产 / 挂点 / 使用动作（冻结）：

| tool tag | 工具类 | 工具资产（两档） | 主挂点 | 副挂点 | 使用 clip |
| --- | --- | --- | --- | --- | --- |
| `axe` | 斧 | `item-axe-crude` / `item-axe-upgraded` | `hand_r_tool` | — | `chop` |
| `pickaxe` | 镐 | `item-pickaxe-crude` / `item-pickaxe-upgraded` | `hand_r_tool` | — | `mine` |
| `fishing-rod` | 钓鱼竿 | `item-fishing-rod-crude` / `item-fishing-rod-upgraded` | `hand_r_tool` | — | `fish` |
| `hoe` | 锄头 | `item-hoe-crude` / `item-hoe-upgraded` | `hand_r_tool` | — | `farm-hoe` |
| `scythe` | 镰刀 | `item-scythe-crude` / `item-scythe-upgraded` | `hand_r_tool` | — | `farm-harvest` |
| `hammer` | 锤子 | `item-hammer-crude` / `item-hammer-upgraded` | `hand_r_tool` | — | `build-hammer` |
| `forge-tools` | 铁匠工具组（铁匠锤 + 钳子） | `item-blacksmith-hammer-{crude,upgraded}` / `item-tongs-{crude,upgraded}` | `hand_r_tool`（锤） | `hand_l_tool`（钳） | `blacksmith` |
| `shepherd-staff` | 牧杖 | `item-shepherd-staff-crude` / `item-shepherd-staff-upgraded` | `hand_r_tool` | — | `pasture` |
| `hunting-bow` | 狩猎弓 | `item-hunting-bow-crude` / `item-hunting-bow-upgraded` | `hand_l_tool` | — | `hunt-bow` |
| `milking-bucket` | 挤奶桶 | `item-milking-bucket-crude` / `item-milking-bucket-upgraded` | `hand_l_tool` | — | `milk` |
| `shears` | 剪毛剪 | `item-shears-crude` / `item-shears-upgraded` | `hand_r_tool` | — | `shear` |

无工具动作 `idle`、`walk`、`carry-walk`、`farm-sow`、`gather`、`bake`、`pickup`、`place`、`eat`、`sit-rest`、`sleep`、`pray`、`socialize`、`study`、`heal`、`trade`、`leave` 的 tool tag 明确为空；预览不得为它们挂工具（`back_carry` 背负物只由物品/负重元数据选择）。

### 4.4 牲畜（4 个必备物种、6 个模型 + 3 个预留/可选）

居民与牲畜使用一致的低多边形切面、深棕矩形眼、袖口米色高光和短腮红。羊毛局部法线向躯干外侧偏转，减弱毛团之间的阴影。每行左侧为居民比例与风格参照，各预览独立取景，不表示真实大小。

![标题页牲畜预览](screenshots/valley-preview-livestock.webp)

![居民与牲畜造型对照（实机截图逐项裁剪拼接，各模型独立取景）](screenshots/valley-livestock-style.webp)

类别均为牲畜/动物；预览分类均为 `livestock`，主题槽位见下表。四足与禽类统一沿用居民的 `character.Model`/`Pose`/挂点求值路径（同一套分段刚性部件、Rest + 关键帧），不另起渲染骨架，不新增牲畜专用渲染分支。全部正面朝 +Z、原点地面中心、脚底 Y≈0；挂点无必填项。部件数目标：牛 16–20、羊 14–18、猪 12–16、鸡 10–14；马/驴 16–22、牧羊犬 12–16。名称 key 统一 `preview.asset.<asset-id>`。

| 资产 ID | 中文名 | English | 名称 key | 主题槽位 | 预览 | 比例 / 尺寸 | 部件 / 预算（LOD0） | clip 集 | 状态 | 备注 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `animal-cow` | 奶牛 | Dairy Cow | `preview.asset.animal-cow` | `Characters["animal-cow"]` | `livestock` | 肩高约 1.35 m，体长约 2.1 m | 18 部件 / 实测 984（≤1,400 tris） | 牛/羊/猪 5 clip | 必备 | 黑白花斑、窄肩宽胯、浅色袜腿、乳房 |
| `animal-beef` | 肉牛 | Beef Cattle | `preview.asset.animal-beef` | `Characters["animal-beef"]` | `livestock` | 肩高约 1.52 m，体长约 2.1 m | 17 部件 / 实测 1,018（≤1,400 tris） | 牛/羊/猪 5 clip | 必备 | 赤褐毛色、厚颈深胸、宽肩、结实后腿，无乳房部件 |
| `animal-sheep` | 羊 | Sheep | `preview.asset.animal-sheep` | `Characters["animal-sheep"]` | `livestock` | 肩高约 0.75 m，体长约 1.15 m | 16 部件 / 实测 954（≤1,000 tris） | 牛/羊/猪 5 clip | 必备 | 蓬松羊毛体块、卷角、短尾 |
| `animal-pig` | 猪 | Pig | `preview.asset.animal-pig` | `Characters["animal-pig"]` | `livestock` | 肩高约 0.60 m，体长约 1.10 m | 14 部件 / 实测 626（≤900 tris） | 牛/羊/猪 5 clip | 必备 | 圆桶身、大耳、扁鼻、卷尾 |
| `animal-chicken` | 母鸡 | Hen | `preview.asset.animal-chicken` | `Characters["animal-chicken"]` | `livestock` | 高约 0.42 m，体长约 0.48 m | 11 部件 / 实测 438（≤450 tris） | 鸡 5 clip | 必备 | 奶油色圆身、小冠、褐色短扇尾 |
| `animal-rooster` | 公鸡 | Rooster | `preview.asset.animal-rooster` | `Characters["animal-rooster"]` | `livestock` | 高约 0.52 m，体长约 0.61 m | 11 部件 / 实测 450（≤450 tris） | 鸡 5 clip | 必备 | 高红冠、金颈、栗红翼、深青镰羽 |
| `animal-horse` | 马 | Horse | `preview.asset.animal-horse` | `Characters["animal-horse"]` | `livestock` | 肩高约 1.55 m，体长约 2.3 m | 16–22 部件 / ≤1,600 tris | 牛/羊/猪 5 clip | 预留 | 延后至 0.3.6 前；非 0.3.1 完成门槛 |
| `animal-donkey` | 驴 | Donkey | `preview.asset.animal-donkey` | `Characters["animal-donkey"]` | `livestock` | 肩高约 1.10 m，体长约 1.65 m | 16–22 部件 / ≤1,200 tris | 牛/羊/猪 5 clip | 预留 | 长耳、短鬃；延后至 0.3.6 前，非本版完成门槛 |
| `animal-sheepdog` | 牧羊犬 | Sheepdog | `preview.asset.animal-sheepdog` | `Characters["animal-sheepdog"]` | `livestock` | 肩高约 0.55 m，体长约 1.00 m | 12–16 部件 / ≤800 tris | 犬 5 clip（含 `run`） | 可选 | 延后至 0.3.6 前；非本版完成门槛 |

牲畜 clip 表（目标时长/根速度；`startle` 为单次且末帧回稳定姿态，其余为循环）：

| 物种 | idle | walk（root 速度） | 进食/特有 | startle | rest |
| --- | --- | --- | --- | --- | --- |
| 牛 | 2.8 s / 0 | 1.0 s / 0.75 m/s | `graze` 2.4 s，低头吃草、身体轻摆 | 0.8 s / 0 | 3.2 s，卧姿呼吸 |
| 羊 | 2.8 s / 0 | 1.0 s / 0.65 m/s | `graze` 2.4 s，低头 + 摆尾 | 0.8 s / 0 | 3.2 s，卧姿 |
| 猪 | 2.8 s / 0 | 1.0 s / 0.60 m/s | `graze` 2.4 s，拱地嗅食 | 0.8 s / 0 | 3.2 s，侧卧 |
| 鸡 | 2.0 s / 0 | 0.7 s / 0.35 m/s | `peck` 1.6 s，点头啄食 + 抬头警觉 | 0.6 s / 0 | 2.6 s，蹲伏 |

预览动作名 key 统一 `preview.action.<clip>`（`idle`/`walk`/`graze`/`peck`/`startle`/`rest`/`run`）；`walk`（及犬的 `run`）登记根速度，可在 `livestock` 预览切原地/位移。`horse`/`donkey` 沿用牛/羊/猪 5 clip（walk 根速度目标 1.60 / 1.10 m/s）；`animal-sheepdog` 用 `idle`/`walk`/`run`/`startle`/`rest`（walk 1.00 m/s、run 3.20 m/s）。

> 实施进度（已完成；2026-12-28 第 9 步，2026-12-29 第 15 步随预览验收）：`internal/character/livestock.go` 与 `livestock_clips.go` 已落地牛、羊、猪、鸡四个必备物种（`Livestock()`，`NewLivestock` 复用同一 `Model`/`Pose`/挂点路径，无牲畜专用渲染分支）：**奶牛** 18 部件 / 984 tris、**肉牛** 17 部件 / 1,018 tris（各预算 1,400）、最高 1.65 m（肩部体顶分别约 1.39、1.52 m）、去尾体长 2.17 m（含尾 2.44 m）；**羊** 16 部件 / 954 tris（预算 1,000）、最高 1.01 m（含角/羊毛，肩部约 0.79 m）、去尾体长 1.10 m；**猪** 14 部件 / 626 tris（预算 900）、最高 0.72 m（含耳）、去尾体长 1.08 m（含尾 1.21 m）；**母鸡/公鸡** 各 11 部件 / 438、450 tris（各预算 450），高 0.43、0.52 m，体长 0.49、0.61 m。保留原鸡 ID 给母鸡。两者共用啄食节奏，0.32、0.58、0.84 s 伸颈，喙尖离地误差 ≤1.5 cm。全部正面朝 +Z、原点在地面中心、static 姿态脚底最低 Y 在 −0.01..0 m、无挂点。每物种记录 5 clip（`GrazerClipIDs()`/`PoultryClipIDs()` 规范顺序）：牛/羊/猪 `idle` 2.8 s、`walk` 1.0 s（根速度 0.75/0.65/0.60 m/s）、`graze` 2.4 s、`startle` 0.8 s 单次回归稳定、`rest` 3.2 s；鸡 `idle` 2.0 s、`walk` 0.7 s（根速度 0.35 m/s）、`peck` 1.6 s、`startle` 0.6 s 单次回归稳定、`rest` 2.6 s。`startle` 首尾为非循环，末帧与 `idle` 稳定姿态一致；其余循环首尾关键帧一致。马/驴/牧羊犬仍未注册，按本表延后至 0.3.6 前。`valley.Characters` 现为 `resident-base` + 20 居民 + `animal-cow`/`animal-beef`/`animal-sheep`/`animal-pig`/`animal-chicken`/`animal-rooster`，`proof` 继承；定向测试覆盖部件/预算/比例/脚底/朝向、clip 时长/循环/根速度、最终姿态、动作可读性与确定性。

### 4.5 工具（12 类 × 2 档 = 24）

每件工具：原点在握柄/握点（见列），+Y 沿柄朝工作端，+X 朝刃/工作面；预设挂点按 §4.3 工具 tag 映射；`IconKey` 两档共用类图标（登记不绘制）；主题槽位均为 `Items["<asset-id>"]`、预览分类均为 `items`、状态均为**必备**。预算上限统一 ≤160 tris；下表为每件目标上限。握持局部变换在 Step 3 写入 `kit.ItemAsset` 并校验挂点/使用 clip 有效。

| 资产 ID | 中文名 | English | 名称 key | 档位 | tool tag / 使用 clip | 预设挂点 | 原点 / 朝向 | 预算 | IconKey | 两档差异 / 备注 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `item-axe-crude` | 简陋斧 | Crude Axe | `preview.asset.item-axe-crude` | 简陋 | `axe` / `chop` | `hand_r_tool` | 握柄中心；+Y 沿柄，刃 +X | 实测 108 / ≤120 | `icon-item-axe` | 0.3.0 既有，保留 ID/网格 |
| `item-axe-upgraded` | 锻钢斧 | Upgraded Axe | `preview.asset.item-axe-upgraded` | 升级 | `axe` / `chop` | `hand_r_tool` | 同上 | 实测 132 / ≤140 | `icon-item-axe` | 锻钢宽刃、缠皮柄、铜箍 |
| `item-pickaxe-crude` | 简陋镐 | Crude Pickaxe | `preview.asset.item-pickaxe-crude` | 简陋 | `pickaxe` / `mine` | `hand_r_tool` | 握把中点；+Y 沿柄，镐尖 ±X | 实测 108 / ≤140 | `icon-item-pickaxe` | 木柄 + 粗铁尖 |
| `item-pickaxe-upgraded` | 锻钢镐 | Upgraded Pickaxe | `preview.asset.item-pickaxe-upgraded` | 升级 | `pickaxe` / `mine` | `hand_r_tool` | 同上 | 实测 140 / ≤160 | `icon-item-pickaxe` | 双尖钢镐、铁箍包柄 |
| `item-fishing-rod-crude` | 简陋钓鱼竿 | Crude Fishing Rod | `preview.asset.item-fishing-rod-crude` | 简陋 | `fishing-rod` / `fish` | `hand_r_tool` | 握把上方握点；+Y 沿竿向竿尖，导线 +X；长约 1.8 m | 实测 124 / ≤130 | `icon-item-fishing-rod` | 木/竹竿 + 麻线 + 羽漂 |
| `item-fishing-rod-upgraded` | 升级钓鱼竿 | Upgraded Fishing Rod | `preview.asset.item-fishing-rod-upgraded` | 升级 | `fishing-rod` / `fish` | `hand_r_tool` | 同上 | 实测 148 / ≤150 | `icon-item-fishing-rod` | 双节细竿 + 铜轮座 + 彩漂 |
| `item-hoe-crude` | 简陋锄头 | Crude Hoe | `preview.asset.item-hoe-crude` | 简陋 | `hoe` / `farm-hoe` | `hand_r_tool` | 握柄中心；+Y 沿柄，锄刃 +X | 实测 100 / ≤130 | `icon-item-hoe` | 整木柄 + 绑绳石/粗铁刃 |
| `item-hoe-upgraded` | 铁锄 | Upgraded Hoe | `preview.asset.item-hoe-upgraded` | 升级 | `hoe` / `farm-hoe` | `hand_r_tool` | 同上 | 实测 112 / ≤150 | `icon-item-hoe` | 铁锄刃 + 木柄 + 铁箍 |
| `item-scythe-crude` | 简陋镰刀 | Crude Scythe | `preview.asset.item-scythe-crude` | 简陋 | `scythe` / `farm-harvest` | `hand_r_tool` | 握柄中心；+Y 沿长柄，镰刃 +X；柄长约 1.2 m | 实测 132 / ≤140 | `icon-item-scythe` | 弯木柄 + 粗铁弯镰 |
| `item-scythe-upgraded` | 长柄镰 | Upgraded Scythe | `preview.asset.item-scythe-upgraded` | 升级 | `scythe` / `farm-harvest` | `hand_r_tool` | 同上 | 实测 148 / ≤160 | `icon-item-scythe` | 长钢镰 + 双握把 + 铜箍 |
| `item-hammer-crude` | 简陋锤 | Crude Hammer | `preview.asset.item-hammer-crude` | 简陋 | `hammer` / `build-hammer` | `hand_r_tool` | 握柄中心；+Y 沿柄，锤面 +X | 实测 88 / ≤100 | `icon-item-hammer` | 木槌/粗铁锤头 |
| `item-hammer-upgraded` | 铁锤 | Upgraded Hammer | `preview.asset.item-hammer-upgraded` | 升级 | `hammer` / `build-hammer` | `hand_r_tool` | 同上 | 实测 116 / ≤120 | `icon-item-hammer` | 铁头 + 皮缠柄 |
| `item-blacksmith-hammer-crude` | 简陋铁匠锤 | Crude Smith Hammer | `preview.asset.item-blacksmith-hammer-crude` | 简陋 | `forge-tools` / `blacksmith` | `hand_r_tool` | 握柄中心；+Y 沿柄，锤面 +X | 实测 104 / ≤110 | `icon-item-blacksmith-hammer` | 粗铸方头锤 |
| `item-blacksmith-hammer-upgraded` | 精钢铁匠锤 | Upgraded Smith Hammer | `preview.asset.item-blacksmith-hammer-upgraded` | 升级 | `forge-tools` / `blacksmith` | `hand_r_tool` | 同上 | 实测 116 / ≤130 | `icon-item-blacksmith-hammer` | 精钢锤 + 平衡尾 + 铜箍 |
| `item-tongs-crude` | 简陋钳子 | Crude Tongs | `preview.asset.item-tongs-crude` | 简陋 | `forge-tools` / `blacksmith` | `hand_l_tool` | 握点中心；+Y 向钳口，钳口 +X | 实测 80 / ≤90 | `icon-item-tongs` | 木/粗铁钳两片 |
| `item-tongs-upgraded` | 铁钳 | Upgraded Tongs | `preview.asset.item-tongs-upgraded` | 升级 | `forge-tools` / `blacksmith` | `hand_l_tool` | 同上 | 实测 108 / ≤110 | `icon-item-tongs` | 铁钳 + 铆钉转轴 |
| `item-shepherd-staff-crude` | 简陋牧杖 | Crude Shepherd's Staff | `preview.asset.item-shepherd-staff-crude` | 简陋 | `shepherd-staff` / `pasture` | `hand_r_tool` | 握点中心；+Y 向杖头弯钩，弯钩 +X；长约 1.5 m | 实测 88 / ≤90 | `icon-item-shepherd-staff` | 弯木杖 |
| `item-shepherd-staff-upgraded` | 铜箍牧杖 | Upgraded Shepherd's Staff | `preview.asset.item-shepherd-staff-upgraded` | 升级 | `shepherd-staff` / `pasture` | `hand_r_tool` | 同上 | 实测 108 / ≤110 | `icon-item-shepherd-staff` | 铜箍弯杖 + 穗饰 |
| `item-hunting-bow-crude` | 简陋猎弓 | Crude Hunting Bow | `preview.asset.item-hunting-bow-crude` | 简陋 | `hunting-bow` / `hunt-bow` | `hand_l_tool` | 握把中心；+Y 上弓臂，+X 弓背，+Z 弦向 | 实测 108 / ≤120 | `icon-item-hunting-bow` | 短木弓 + 麻弦 |
| `item-hunting-bow-upgraded` | 复合猎弓 | Upgraded Hunting Bow | `preview.asset.item-hunting-bow-upgraded` | 升级 | `hunting-bow` / `hunt-bow` | `hand_l_tool` | 同上 | 实测 136 / ≤140 | `icon-item-hunting-bow` | 复合角弓 + 皮握把 + 彩羽弦结 |
| `item-milking-bucket-crude` | 简陋挤奶桶 | Crude Milking Bucket | `preview.asset.item-milking-bucket-crude` | 简陋 | `milking-bucket` / `milk` | `hand_l_tool` | 提手中心（握点）；−Y 垂桶身，+X 桶嘴 | 实测 90 / ≤90 | `icon-item-milking-bucket` | 木桶 + 绳提手 |
| `item-milking-bucket-upgraded` | 铜箍挤奶桶 | Upgraded Milking Bucket | `preview.asset.item-milking-bucket-upgraded` | 升级 | `milking-bucket` / `milk` | `hand_l_tool` | 同上 | 实测 104 / ≤110 | `icon-item-milking-bucket` | 铜箍木桶 + 木提手 |
| `item-shears-crude` | 简陋剪毛剪 | Crude Shears | `preview.asset.item-shears-crude` | 简陋 | `shears` / `shear` | `hand_r_tool` | 握点中心；+Y 向刀尖，剪切面 +X | 实测 80 / ≤100 | `icon-item-shears` | 单铰粗剪 |
| `item-shears-upgraded` | 弹簧剪毛剪 | Upgraded Shears | `preview.asset.item-shears-upgraded` | 升级 | `shears` / `shear` | `hand_r_tool` | 同上 | 实测 120 / ≤120 | `icon-item-shears` | 弹簧钢剪 + 皮套 |

![标题页工具与物品预览](screenshots/valley-preview-items.webp)

24 件工具按表格顺序可在标题页「工具与物品」分类逐项查看（每类简陋→升级），自动播放各自的使用 clip；`hunt-bow` 的单次动作、钓鱼竿的竿尖和鱼线、奶桶的内沿/桶嘴/可见奶面都可直接观察。`milk` 左臂抵消躯干前倾，`farm-harvest` 调整挥镰最低点，沿用共享握持旋转。镐尖向握柄回弯，镰刃收尖，复合弓弦固定在反曲段根部，升级剪具保留镂空指环。

> 实施进度（已完成；2026-12-28 第 7 步，2026-12-29 第 15 步随预览验收）：24 件工具全部落地（12 类 × 简陋/升级；实测 80–148 tris，均 ≤ 各自目标上限与 160 封顶，列表见上表）。`internal/items` 的 `Tools()`/`LookupTool` 按上表规范顺序提供 ID、Class/Tier、共用 `IconKey`、逐件 Budget 与确定性网格构建器（`tools.go`，0.3.0 `Axe()`/`ItemMeshes` 保留原网格）；`valley.Items` 现为 24 工具 + `item-log`（`Find` 旧入口与 `Asset` 元数据均由同一批网格解析，`proof` 继承），每件工具登记名称 key、唯一挂点与共享握持旋转（原点+`Rz(-π/2)×Rx(π/2)`）、`UseClip`/`ToolTag`、`PreviewGroup=items` 与 `IconKey`；`forge-tools` 拆为右手铁匠锤 + 左手钳两件资产。标题页 `residents` 预览按 (tool tag, 挂点) 只挂第一件（当前为简陋档），`blacksmith` 同时显示锤与钳；`items` 预览分类在第 7/8 步后的人工检查点接入（见 §4.9）。

### 4.6 物品与食材（29 件）

分组冻结：原料/建材 7、采集/农产 9、加工/食物 9、纺织/衣着 4。主题槽位均为 `Items["<asset-id>"]`、预览分类均为 `items`、名称 key 为 `preview.asset.<asset-id>`、状态均为**必备**。每件至少登记一种可动挂载（餐食仅手持，其余支持手持和背负，表中“默认”用于 `items` 预览被选中时）；“使用动作”为 `—` 表示没有专用使用 clip，当前手持和背负预览使用 `idle`，表中的 `carry-walk` 为搬运动作；`eat` 为 `eat` 循环（进食与饮用共用），`heal`/`bake` 为循环。预算分档：小件 ≤100 tris、常规 ≤120 tris、组合件 ≤170 tris。

| 资产 ID | 中文名 | English | 名称 key | 分组 | 挂载（默认 / 可选） | 使用 / 展示 clip | 原点 / 尺度 | 预算 | IconKey | 备注 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `item-stick` | 树枝 | Stick | `preview.asset.item-stick` | 原料/建材 | 手持 / 背负 | —；idle / carry-walk | 中心；长约 0.45 m，沿 X | 实测 48 / ≤50 | `icon-item-stick` | 小捆 2–3 根也可读 |
| `item-log` | 原木 | Log | `preview.asset.item-log` | 原料/建材 | 背负 / 手持 | —；idle / carry-walk | 地面中心；沿 X 长约 0.9 m | 实测 116 / ≤160 | `icon-item-log` | 0.3.0 既有，保留 ID/网格与 `back_carry` 占位 |
| `item-plank` | 木板 | Plank | `preview.asset.item-plank` | 原料/建材 | 手持 / 背负 | —；idle / carry-walk | 中心；约 0.8×0.16×0.05 m | 实测 72 / ≤110 | `icon-item-plank` | 2–3 块错叠 |
| `item-stone` | 石头 | Stone | `preview.asset.item-stone` | 原料/建材 | 手持 / 背负 | —；idle / carry-walk | 中心；约 0.22 m | 实测 42 / ≤60 | `icon-item-stone` | 棱面石块 |
| `item-brick` | 砖 | Brick | `preview.asset.item-brick` | 原料/建材 | 手持 / 背负 | —；idle / carry-walk | 中心；约 0.22×0.10×0.07 m | 实测 60 / ≤70 | `icon-item-brick` | 红褐色切面砖 |
| `item-lime` | 石灰 | Lime | `preview.asset.item-lime` | 原料/建材 | 背负 / 手持 | —；idle / carry-walk | 底面中心；麻袋高约 0.42 m | 实测 110 / ≤120 | `icon-item-lime` | 灰白撒粉口麻袋 |
| `item-charcoal` | 木炭 | Charcoal | `preview.asset.item-charcoal` | 原料/建材 | 背负 / 手持 | —；idle / carry-walk | 底面中心；篮高约 0.30 m | 实测 96 / ≤100 | `icon-item-charcoal` | 编织篮 + 黑色炭块 |
| `item-berries` | 浆果 | Berries | `preview.asset.item-berries` | 采集/农产 | 手持 / 背负 | `eat`；idle / carry-walk | 中心；一把约 0.18 m | 实测 76 / ≤80 | `icon-item-berries` | 红/紫浆果小把 |
| `item-mushroom` | 蘑菇 | Mushroom | `preview.asset.item-mushroom` | 采集/农产 | 手持 / 背负 | `eat`；idle / carry-walk | 中心；约 0.16 m | 实测 68 / ≤70 | `icon-item-mushroom` | 一大一小两朵伞菌，红褐和金黄菌盖 |
| `item-herb` | 草药 | Herb | `preview.asset.item-herb` | 采集/农产 | 手持 / 背负 | `heal`；idle / carry-walk | 中心；束长约 0.30 m | 实测 80 / ≤80 | `icon-item-herb` | 绿叶束 + 细绳 |
| `item-fish` | 鱼 | Fish | `preview.asset.item-fish` | 采集/农产 | 手持 / 背负 | `eat`；idle / carry-walk | 中心；长约 0.42 m | 实测 106 / ≤110 | `icon-item-fish` | 银蓝鱼身 + 尾鳍 |
| `item-game` | 野味 | Wild Game | `preview.asset.item-game` | 采集/农产 | 背负 / 手持 | —；idle / carry-walk | 中心；倒挂长约 0.55 m | 实测 148 / ≤150 | `icon-item-game` | 生肉/倒挂猎物造型；无专用使用 action |
| `item-wheat` | 小麦 | Wheat | `preview.asset.item-wheat` | 采集/农产 | 手持 / 背负 | —；idle / carry-walk | 中心；束长约 0.45 m | 实测 88 / ≤90 | `icon-item-wheat` | 麦穗束 + 绑绳 |
| `item-vegetable` | 蔬菜 | Vegetable | `preview.asset.item-vegetable` | 采集/农产 | 手持 / 背负 | `eat`；idle / carry-walk | 中心；高约 0.31 m | 实测 96 / ≤100 | `icon-item-vegetable` | 根/叶蔬菜（甘蓝/根菜） |
| `item-fruit` | 水果 | Fruit | `preview.asset.item-fruit` | 采集/农产 | 手持 / 背负 | `eat`；idle / carry-walk | 中心；约 0.12 m | 实测 96 / ≤100 | `icon-item-fruit` | 2–3 枚暖色水果 |
| `item-grapes` | 葡萄 | Grapes | `preview.asset.item-grapes` | 采集/农产 | 手持 / 背负 | `eat`；idle / carry-walk | 中心；约 0.22 m | 实测 92 / ≤100 | `icon-item-grapes` | 紫色串 + 叶 |
| `item-flour` | 面粉 | Flour | `preview.asset.item-flour` | 加工/食物 | 手持 / 背负 | `bake`；idle / carry-walk | 底面中心；袋高约 0.38 m | 实测 96 / ≤110 | `icon-item-flour` | 白粉麻袋，可作粮袋原型 |
| `item-bread` | 面包 | Bread | `preview.asset.item-bread` | 加工/食物 | 手持 / 背负 | `eat`；idle / carry-walk | 中心；约 0.32 m | 实测 78 / ≤90 | `icon-item-bread` | 割纹圆面包 |
| `item-meal` | 餐食 | Meal | `preview.asset.item-meal` | 加工/食物 | 手持（默认） | `eat`；idle | 中心；碗盘约 0.28 m | 实测 156 / ≤170 | `icon-item-meal` | 碗/盘组合餐 |
| `item-honey` | 蜂蜜 | Honey | `preview.asset.item-honey` | 加工/食物 | 手持 / 背负 | `eat`；idle / carry-walk | 底面中心；罐高约 0.24 m | 实测 88 / ≤90 | `icon-item-honey` | 陶罐 + 封布/木盖 |
| `item-egg` | 蛋 | Egg | `preview.asset.item-egg` | 加工/食物 | 手持 / 背负 | `eat`；idle / carry-walk | 中心；约 0.10 m | 实测 60 / ≤60 | `icon-item-egg` | 三枚蛋和浅草托 |
| `item-milk` | 奶 | Milk | `preview.asset.item-milk` | 加工/食物 | 手持 / 背负 | `eat`；idle / carry-walk | 底面中心；罐/桶高约 0.28 m | 实测 104 / ≤110 | `icon-item-milk` | 奶罐/提桶 |
| `item-meat` | 肉 | Meat | `preview.asset.item-meat` | 加工/食物 | 手持 / 背负 | `eat`；idle / carry-walk | 中心；约 0.28 m | 实测 96 / ≤110 | `icon-item-meat` | 切块肉/熏肉 |
| `item-ale` | 麦酒 | Ale | `preview.asset.item-ale` | 加工/食物 | 手持 / 背负 | `eat`（饮用）；idle / carry-walk | 底面中心；杯高约 0.22 m | 实测 106 / ≤110 | `icon-item-ale` | 木杯/酒杯 + 泡沫边 |
| `item-wine` | 葡萄酒 | Wine | `preview.asset.item-wine` | 加工/食物 | 手持 / 背负 | `eat`（饮用）；idle / carry-walk | 底面中心；瓶高约 0.34 m | 实测 120 / ≤130 | `icon-item-wine` | 细颈陶瓶 + 封蜡/布塞 |
| `item-wool` | 羊毛 | Wool | `preview.asset.item-wool` | 纺织/衣着 | 手持 / 背负 | —；idle / carry-walk | 中心；约 0.32 m | 实测 84 / ≤90 | `icon-item-wool` | 蓬松羊毛团/捆 |
| `item-leather` | 皮革 | Leather | `preview.asset.item-leather` | 纺织/衣着 | 手持 / 背负 | —；idle / carry-walk | 中心；卷长约 0.36 m | 实测 100 / ≤100 | `icon-item-leather` | 卷皮 + 皮绳 |
| `item-cloth` | 布料 | Cloth | `preview.asset.item-cloth` | 纺织/衣着 | 手持 / 背负 | —；idle / carry-walk | 中心；卷长约 0.42 m | 实测 100 / ≤110 | `icon-item-cloth` | 布卷 + 色边 |
| `item-clothes` | 衣服 | Clothes | `preview.asset.item-clothes` | 纺织/衣着 | 手持 / 背负 | —；idle / carry-walk | 中心；叠衣约 0.34 m | 实测 120 / ≤140 | `icon-item-clothes` | 折叠衣+腰带 |

**携带比例**　上表记录基础网格尺寸。手持和背负使用主题挂点的等比缩放，原木和木板保持原尺寸。29 件物品可在标题页「工具与物品」分类逐项查看，支持手持/背负切换；有使用动作的物品（进食、治疗、烘焙）在手持时播放对应 clip，背负时回退 `idle`。

| 携带倍率 | 物品 |
| --- | --- |
| 1.80 | 蛋 |
| 1.65 | 蘑菇 |
| 1.55 | 水果、浆果 |
| 1.35 | 葡萄、砖、石头 |
| 1.25 | 蜂蜜、草药 |
| 1.16 | 面包、蔬菜、小麦、树枝 |
| 1.10 | 奶、啤酒、鱼、肉 |
| 0.90 | 石灰、面粉、猎物 |
| 1.00 | 其余物品 |

普通物品手持展示沿用手掌位置，采用角色自身的朝上方向，以免碗、罐随前臂翻倒。`eat` 抬手高度给菌盖和果叶留出空间。切换背负时角色侧转展示背部，工具仍按原握点旋转。

> 实施进度（已完成；2026-12-28 第 8 步，2026-12-29 第 15 步随预览验收）：29 件物品全部落地（实测 42–156 tris，均 ≤ 各自预算与分档上限；列表见上表）。`internal/items` 新增 `goods.go` 目录（`Items()`/`LookupItem`/`ItemSpec{ID,Group,IconKey,Budget,Origin,Height,Build}`，按上表四组顺序：原料/建材 7、采集/农产 9、加工/食物 9、纺织/衣着 4，含保留的 `item-log`）与分组构造 `goods_raw.go`/`goods_farm.go`/`goods_food.go`/`goods_textile.go`，共享 `appendGem`/`appendTri`/`appendSack` 等低面数构造器；`item-log` 仍复用原 `Log()` 网格（116 tris）。`valley.Items` 现为 24 工具 + 29 物品，逐件生成 `ItemAsset`：名称 key=`preview.asset.<id>`、`PreviewGroup=items`、共用 `IconKey=icon-<id>`、留空 `ToolTag`、使用 clip（`eat` 14 件 / `heal` 草药 / `bake` 面粉 / 其余空）、手持+背负两挂点（`item-meal` 仅手持；默认背负：`item-log`/`item-lime`/`item-charcoal`/`item-game`，其余默认手持），物品挂点旋转保持零（竖直携带），袋口、瓶身和餐盘分别对齐提握、环握和掌托位置，背负时按厚度贴近躯干；`item-log` 的旧握持变换不变。新物品不进入居民自动工具附件（`ToolTag` 为空）。中英文补齐 29 个物品名。已接入标题页「工具与物品」分类。未新增材质 alpha 编码。

**居民接地**　0.3.1 居民在采样后按体型调整屈膝和鞋底高度。步行和负重步行用 `PoseOnArc` 按每周期转角补偿支撑脚，直行时转角为零。挥锄在 0.62–0.95 秒按右手握点高度和锄刃偏移求俯角，简陋与改良锄共用这一约束。

### 4.7 资源节点（8 个）与猎物点（3 个）

资源节点与猎物点都登记在 `Nodes["<asset-id>"]`、预览分类 `nodes` 的「资源节点」组（`preview.group.resources`），名称 key `preview.asset.<asset-id>`，状态均为**必备**，LOD0。资源节点的状态冻结为 `grow → full → depleted → regrow`：`full`（可采集）与 `depleted`（采空）是稳定锚点，`grow`/`regrow` 是带方向的过渡区间；未知状态回退 `full`。节点循环名固定 `idle`（`preview.action.idle` 或状态行 idle 播放），`static_with_state` 表示无独立循环、仅状态时间线；节点 idle 与状态时间线走共享阶段/循环采样，不依赖渲染层随机。猎物点冻结为 `full / depleted / regrow` 三态（无 `grow`；未知回退 `full`），内嵌 `character.Model` actor，actor clip 与节点状态互不争用时间源。8 个资源节点与 3 个猎物点已分别在第 10/11 步落地并回填实测。

| 资产 ID | 中文名 | English | 名称 key | 主题槽位 | 状态 / 阶段件（实测） | 复用 / 新增预算（实测 tris） | 状态时间线 / 时长 | idle_anim |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `resource-tree-broadleaf` | 阔叶树资源节点 | Broadleaf Tree Node | `preview.asset.resource-tree-broadleaf` | `Nodes["resource-tree-broadleaf"]` | 阶段件 `sapling`/`young`/`adult`/`stump`/`stump-ground`/`young-regrow`/`adult-regrow` | `Natural.Broadleaf[3]` 850、`Natural.BroadleafFar[3]` 152（复用，不复制）；新增树桩 77 + 桩位/年轮 20 = 97（≤120） | grow 4.0 s，depleted 0.4 s，regrow 8.0 s | 风摆（复用着色器风场）；无 idle clip |
| `resource-berry-bush` | 浆果丛 | Berry Bush | `preview.asset.resource-berry-bush` | `Nodes["resource-berry-bush"]` | 阶段件 `bush`/`berries-grow`/`berries-regrow` | `Natural.Bush[0]` 468（复用）+ 果实/叶丛 180（≤180）= 648；合计预算按完整复用修正为 ≤650 | grow 2.0 s，depleted 0.3 s，regrow 4.0 s | 灌木风摆（复用风场）；无 idle clip |
| `resource-mushroom-patch` | 蘑菇点 | Mushroom Patch | `preview.asset.resource-mushroom-patch` | `Nodes["resource-mushroom-patch"]` | 阶段件 `grass`/`caps-grow`/`caps-regrow` | `Natural.Grass` 39（复用）+ 4 朵伞菌 148（≤160）= 187（≤200） | grow 1.6 s，depleted 0.3 s，regrow 3.0 s | `idle` 轻微呼吸（1.6 s 循环；caps 缩放脉动） |
| `resource-herb-patch` | 草药点 | Herb Patch | `preview.asset.resource-herb-patch` | `Nodes["resource-herb-patch"]` | 阶段件 `herbs-grow`/`herbs-regrow` | 全部新增：5 簇草药 200（≤200） | grow 1.8 s，depleted 0.3 s，regrow 3.2 s | `idle` 草药摇曳（1.8 s 循环，沿 X 风轴） |
| `resource-fishing-spot` | 钓鱼点 | Fishing Spot | `preview.asset.resource-fishing-spot` | `Nodes["resource-fishing-spot"]` | 阶段件 `bank`/`line-grow`/`bobber-grow`/`line-regrow`/`bobber-regrow` | 岸边 72 + 鱼线 24 + 浮漂 30 = 126（≤140）；水面复用现有水着色器（预览接入见第 13/14 步） | grow 1.2 s，depleted 0.3 s，regrow 2.4 s | `idle` 浮漂上下/侧倾（2.4 s 循环） |
| `resource-ground-branches` | 地表枯枝 | Ground Branches | `preview.asset.resource-ground-branches` | `Nodes["resource-ground-branches"]` | 阶段件 `branches-grow`/`branches-regrow` | 全部新增：3 根枯枝 80（≤90） | grow 0.8 s，depleted 0.2 s，regrow 1.6 s | `static_with_state`（无 idle clip） |
| `resource-rubble-pile` | 碎石堆 | Rubble Pile | `preview.asset.resource-rubble-pile` | `Nodes["resource-rubble-pile"]` | 阶段件 `residue`/`rock-grow`/`gravel-grow`/`rock-regrow`/`gravel-regrow` | `Natural.Rock[0]` 80（复用）+ 小碎石 56（≤120）= 136（≤260） | grow 1.0 s，depleted 0.3 s，regrow 2.0 s；残粒常显 | `static_with_state`（无 idle clip） |
| `resource-beehive` | 蜂巢 | Beehive | `preview.asset.resource-beehive` | `Nodes["resource-beehive"]` | 阶段件 `hive`/`bees-grow`/`bees-regrow` | 蜂巢主体/挂装 176（≤180）+ 蜂群 40（≤60）= 216（≤240） | grow 2.0 s，depleted 0.3 s，regrow 4.0 s；空巢常显 | `idle` 蜂群绕飞（2.0 s 循环，绕 Y 轴整圈） |

猎物点（也登记在 `Nodes[...]`，在 `nodes` 预览的「资源节点」组内依次为第 9–11 项；内嵌 actor 描述：模型 + 规范 clip 顺序 `idle → startle → run` + 展示挂点（无））：

| 资产 ID | 中文名 | English | 名称 key | 主题槽位 | 状态 | actor / 占位（实测） | 动作 clips / 时长（实测） | 状态时间线 / 说明 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `resource-game-rabbit` | 兔栖息点 | Rabbit Habitat | `preview.asset.resource-game-rabbit` | `Nodes["resource-game-rabbit"]` | `full/depleted/regrow`（无 `grow`；回退 `full`） | 兔 actor 9 部件 / 276 tris（≤280）；肩高约 0.27 m、去尾体长 0.47 m、含耳高 0.46 m；栖息草丛复用 `Natural.Grass` + 新增土穴/草叶 30（≤40） | `idle` 2.2 s 循环 / `startle` 0.6 s 单次 / `run` 0.6 s 循环，root 3.20 m/s（竖向蹦跃；`run` 0.6 s） | 锚点 `full` .42 / `depleted` .58 / `regrow` .86；actor 可见窗 0→.54（fade out .12）与 .64→1（fade in .22），栖息件常显；`Durations` depleted 0.4 s / regrow 1.6 s |
| `resource-game-deer` | 鹿栖息点 | Deer Habitat | `preview.asset.resource-game-deer` | `Nodes["resource-game-deer"]` | `full/depleted/regrow`（无 `grow`；回退 `full`） | 鹿 actor 12 部件 / 688 tris（≤750）；肩高约 1.00 m、含角高约 1.53 m、去尾体长 1.66 m；栖息草地/芦苇 33（≤40） | `idle` 2.4 s 循环 / `startle` 0.7 s 单次 / `run` 0.65 s 循环，root 2.80 m/s | 锚点/可见窗/时长同兔；有角、长腿、短尾、臀部与侧腹奶油斑 |
| `resource-game-boar` | 野猪栖息点 | Boar Habitat | `preview.asset.resource-game-boar` | `Nodes["resource-game-boar"]` | `full/depleted/regrow`（无 `grow`；回退 `full`） | 野猪 actor 12 部件 / 574 tris（≤650）；肩高约 0.78 m、去尾体长 1.31 m；泥浴/芦苇 27（≤40） | `idle` 2.3 s 循环 / `startle` 0.6 s 单次 / `run` 0.6 s 循环，root 2.40 m/s | 锚点/可见窗/时长同兔；矮壮桶身、深色鬃脊、上翘獠牙 |

> 实施进度（已完成；2026-12-29 第 10 步，第 15 步随预览验收）：`internal/items/nodes.go` 新增节点新增件网格（`TreeStump`/`TreeStumpGround`/`BerryClusters`/`Mushrooms`/`Herbs`/`FishingBank`/`FishingLine`/`FishingBobber`/`FallenBranches`/`RubbleGravel`/`Beehive`/`BeeSwarm`），全部经面数预算与确定性测试；`internal/theme/kit/nodes.go` 的 `ValleyNodes(n NaturalSet)` 组装 8 个 `StateAsset`：成树/树苗/灌木/岩石/草丛直接复用 `Natural` 网格指针（不复制），新增阶段件来自 `items`，`valley.Nodes` 注册、`proof` 继承。每个节点 `Anchors` 固定 `grow .20`/`full .42`/`depleted .58`/`regrow .86`，`Timeline` 为 grow 0→0.42、harvest 0.42→0.58、regrow 0.58→1，阶段件以 `Stage` 标出 `grow`/`full`/`depleted`/`regrow` 层；`Durations` 记录上表 grow/depleted/regrow 秒数；`Idle` 为共享 `idle` 循环（蘑菇 1.6 s 呼吸、草药 1.8 s 摇曳、浮漂 2.4 s 起伏、蜂群 2.0 s 绕飞）；树/灌木不建 idle clip，风摆走现有着色器风场。`StateAsset` 增 `Durations []StateDuration`、`Anchor`/`AnchorForState`/`Duration`（未知状态回退 `full`）；`Bundle.Validate` 对 `node` 槽位必填，并检查阶段件↔时间线、idle 引用、`full`/`depleted` 锚点与 grow/depleted/regrow 时长。实测唯一网格 tris：树 1099（850+152+77+20）、浆果丛 648、蘑菇 187、草药 200、钓鱼 126、枯枝 80、碎石 136、蜂巢 216；其中浆果丛原「合计 ≤340」与完整复用 `Natural.Bush`（468 tris）冲突，按完整复用修正为 ≤650 并保留 0.3.0 灌木轮廓。复用 Natural 网格的阶段件带 `StateStageMesh.Surface`（`leaf`/`bush`/`grass`/`rock`），预览按主题季节色与 X/Y/Z 标记着色（第 15 步修复）；`nodes` 预览分类、状态控件与自动过渡运行时已在第 13/14 步接入，第 15 步随实机预览验收；本步只完成纯数据、主题槽位与测试。

> 实施进度（已完成；2026-12-29 第 11 步，第 15 步随预览验收）：`internal/character/prey.go` 新增 `Prey()`（顺序 rabbit/deer/boar）与 `PreyClipIDs()`（`idle → startle → run`），`prey_clips.go` 为共享 `preyClips`（idle 呼吸与耳/尾摆动；startle 单次末帧回中性；run 循环带 `RootSpeed`，兔为 0.6 s 双跳竖向蹦跃，鹿/野猪为单步 canter）；`clips.go` 新增 `ClipRun`。三个 rig 复用居民/牲畜的 `Model`/`Pose`/`animalEyes`/`animalBlob`/`animalLeaf`/`turnedZ`，无挂点；实测 9/12/12 部件、276/688/574 tris，肩高约 0.27/1.00/0.78 m，去尾体长 0.47/1.66/1.31 m，脚底 Y≈0。`internal/items/habitats.go` 新增 `RabbitHabitat`（30）/`DeerHabitat`（33）/`BoarHabitat`（27）小地面件（≤40 tris），与复用的 `Natural.Grass` 组成节点阶段件。`internal/theme/kit/asset.go` 的 `StateAsset` 增 `Actor *StateActor`（`Model`、`ClipOrder`、`Mounts`、`Visible []ActorWindow`，`AlphaAt(progress)` 组合可见窗）；`ValleyNodes` 在 8 个资源节点后追加 3 个 `resource-game-*`（`Nodes` 共 11 项），`PreviewGroup=resources`，`Anchors` 为 full .42 / depleted .58 / regrow .86，`Durations` 为 depleted 0.4 s / regrow 1.6 s，无 `grow` 锚点/时长，无节点级 `Idle`（由嵌入 actor 的 clip 表提供 idle）；`Actor.Visible` 两窗控制 full/regrow 透明度，节点 timeline 与 actor clip 时间源分离；`valley.Nodes`/`proof` 继承。`Bundle.Validate` 对资源节点要求 grow 时长，对 prey 节点要求 `Actor`、`regrow` 锚点与 `idle`/`startle`/`run` clip；`validateStateActor` 校验空/无效模型、未知/重复 clip、未知挂点、空/非法可见窗与 fade。测试：`character`（预算/比例/朝向、clip 时长/循环/根速、seam/startle 归位/run 差异、确定性）、`items`（栖息件预算/确定性）、`kit`（prey 节点合约、actor 可见性、未知状态回退 full、坏 actor 定位）、`proof` 全部通过；`nodes` 预览分类、状态控件与自动过渡已在第 13/14 步接入并在第 15 步验收，本步不改玩法生成/存档/时钟。

### 4.8 库存堆（8 类）

库存堆主题槽位 `Stockpiles["<asset-id>"]`、预览分类 `nodes` 的「库存堆」组（`preview.group.stockpiles`）、名称 key `preview.asset.<asset-id>`、状态**必备**、LOD0。统一登记三个稳定锚点 `empty`（0）/`half`（0.5）/`full`（1）和两个过渡 `add`（空→满方向）/`remove`（满→空方向）；未知状态回退 `full`。过渡按时间进度推进、分层小件依次出现/消失并带堆叠位移，禁止整堆瞬间替换；`add` 到 0.5 停为 `half`、到 1.0 停为 `full`，`remove` 反向。每层过渡目标 0.6 s（`remove` 0.5 s/层），`idle_anim` 统一 `static_with_state`；满态预算 ≤1,200 tris，内容物只复用对应物品构造器/同一简化堆叠件。工具架/酒桶的架子与桶体在 `empty` 保留，只有内容物随层数变化；其余库存堆 `empty` 不留堆料轮廓。8 类已在第 12 步落地，下表回填实测面数与总过渡秒数。

| 资产 ID | 中文名 | English | 名称 key | 主题槽位 | 内容物 / 复用 | 分层与满态（实测 tris） | 过渡 / 时长（实测） |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `stock-log-pile` | 原木堆 | Log Pile | `preview.asset.stock-log-pile` | `Stockpiles["stock-log-pile"]` | `item-log` 简化堆叠件（无枝节，每根 112 tris） | 3 层（底层 3 / 中层 2 / 顶层 1，满态 6 根）；672 tris（≤700） | add 1.8 s / remove 1.5 s（逐层 0.6/0.5 s）；empty 无原木残留 |
| `stock-plank-pile` | 木板堆 | Plank Pile | `preview.asset.stock-plank-pile` | `Stockpiles["stock-plank-pile"]` | `item-plank` 简化叠放件（每块 40 tris） | 4 层（每层 3 块，满态 12 块）；480 tris（≤600） | add 2.4 s / remove 2.0 s（逐层 0.6/0.5 s）；empty 无木板残留 |
| `stock-stone-pile` | 石块堆 | Stone Pile | `preview.asset.stock-stone-pile` | `Stockpiles["stock-stone-pile"]` | `item-stone` 简化件（每块 52 tris） | 3 层（底层 4 / 中层 3 / 顶层 2，满态 9 块）；468 tris（≤560） | add 1.8 s / remove 1.5 s（逐层 0.6/0.5 s）；empty 无石块残留 |
| `stock-grain-sacks` | 粮袋堆 | Grain Sack Pile | `preview.asset.stock-grain-sacks` | `Stockpiles["stock-grain-sacks"]` | 简化麻袋（`item-flour` 原型，每袋 94 tris） | 3 层（底层 3 / 中层 2 / 顶层 2，满态 7 袋）；658 tris（≤700） | add 1.8 s / remove 1.5 s（逐层 0.6/0.5 s）；empty 无袋残留 |
| `stock-fodder-pile` | 草料堆 | Fodder Pile | `preview.asset.stock-fodder-pile` | `Stockpiles["stock-fodder-pile"]` | 束腰草捆，错落切面、外挑草茎与中央绑带（每捆 92 tris）+ 底层散草 42 tris | 3 层（每层 2 捆，满态 6 捆 + 散草）；594 tris（≤600） | add 1.8 s / remove 1.5 s（逐层 0.6/0.5 s）；empty 无草料残留 |
| `stock-wool-cloth` | 羊毛布匹堆 | Wool & Cloth Pile | `preview.asset.stock-wool-cloth` | `Stockpiles["stock-wool-cloth"]` | 简化羊毛包 64 tris / 布卷 72 tris（`item-wool`/`item-cloth` 原型） | 2 层（每层 2 羊毛包 + 3 布卷；满态 4 包 + 6 卷）；688 tris（≤700） | add 1.2 s / remove 1.0 s（逐层 0.6/0.5 s）；empty 无残留 |
| `stock-tool-rack` | 工具架 | Tool Rack | `preview.asset.stock-tool-rack` | `Stockpiles["stock-tool-rack"]` | 结构件货架 224（≤250，empty 保留）；内容复用 5 件简陋工具：`item-axe-crude` 108、`item-hammer-crude` 88、`item-hoe-crude` 100、`item-shears-crude` 80、`item-tongs-crude` 80 | 3 层挂位（剪+钳 / 斧+锤 / 锄）；满态 680 tris（≤1,000） | add 1.8 s / remove 1.5 s（逐层 0.6/0.5 s）；empty 仅保留空货架 |
| `stock-barrel` | 酒桶 | Ale Barrel | `preview.asset.stock-barrel` | `Stockpiles["stock-barrel"]` | 结构件开盖桶/桶箍/平放桶盖/底座 180（≤180，empty 保留；5 边平放桶盖 16 tris，替换第 15 步前 8 tris 的直立窄板）；内容为简化小瓶（引用 `item-ale`/`item-wine` 原型，各 2 件） | 2 层（每层 1 麦酒 + 1 葡萄酒）；满态 408 tris（≤480） | add 1.2 s / remove 1.0 s（逐层 0.6/0.5 s）；empty 仅保留空桶 |

> 实施进度（已完成；2026-12-29 第 12 步，第 15 步随预览验收）：`internal/items/stockpiles.go` 新增 `StockpileSpec{ID,Budget,Structure,Layers,Layer,Contents}`、`Stockpiles()`/`LookupStockpile` 与 8 类分层构造（原木 112 tris/根，木板 40/块，石块 52/块，麻袋 94/袋，草捆 92/捆，羊毛包 64/包、布卷 72/卷，工具架结构 224 + 复用 5 件简陋工具，酒桶结构 180（第 15 步改为平放 5 边桶盖）+ 简化酒瓶）；`internal/theme/kit/stockpiles.go` 的 `ValleyStockpiles()` 组装 8 个 `StateAsset` 并接入 `valley.Stockpiles`，`proof` 继承：`PreviewGroup=stockpiles`、`Anchors` 为 `empty`(0)/`half`(.5)/`full`(1)、`Durations` 为 `add = 层数×0.6 s` / `remove = 层数×0.5 s`，`Idle` 为 nil（`static_with_state`），`Contents` 为表内物品原型引用。结构件用 `structure` 部件常显（0→1）；内容层用 `layer-1..N` 自下而上，第 i 层窗口 `[i/N, 1]`、`FadeIn .08`，从 `Pos.Y +.04 / Scale .96` 收敛到单位变换，因此 empty 无内容、half 显示下半天层（2 层→1、3 层→2、4 层→2），full 显示全部且 alpha=1、变换归位；`add` 为进度正向、`remove` 为反向。`Bundle.Validate` 对 `stockpile` 槽位转为必填，校验 empty/half/full 锚点进度与 add/remove 时长；`validateStateAsset` 继续校验阶段件↔时间线、idle、挂点，`Contents` 必须命中主题 Items。测试：`items`（8 类目录/层数/预算/确定性/拷贝隔离）、`kit`（8 个库存堆合约、锚点采样与层数/透明度、add/remove 单调、未知状态回退 full、空态无内容、结构与内容分离、坏锚点/时长/内容定位、`Buildings` 阶段时间线不受影响）、`theme/proof` 通过。本步不接正式库存/经济逻辑；`nodes` 预览分类、状态控件与自动过渡已在第 13/14 步接入，第 15 步随实机预览验收。

**造型复核**　以下为素材页实机截图裁剪拼接，鹿和野猪共用两者最大外廓计算的机位，方便比较体型，兔子保留近景，其余各项单独取景。鹿角与野猪獠牙适度加粗，眼睛略放大，保留高挑与矮壮的体型差异。兔子用浅色口鼻、眼睛高光和双色耳廓区分头部朝向。库存各层独立成形，空架与空桶保留结构件。含地面 1,152 三角形的预览峰值为 1,840，单项预算不变。

![兔、鹿和野猪](screenshots/valley-prey.webp)

![八类分层库存堆](screenshots/valley-stockpiles.webp)

### 4.9 预览分类、默认值与回退（冻结）

四个新分类都使用中性地面 + 当前资产单件聚焦；相机按当前资产包围盒自动取景并受既有平移/缩放边界约束，切资产/切分类复位自动取景，手动缩放后不被逐帧覆盖。所有新分类默认播放（暂停只冻结时间），暂停/切状态/切资产可复现；切换分类或关闭预览时复位到默认选择，随机 seed/季节不改变当前选择。`sample`/`mixed`/`cottage` 原有内容、相机、按钮、信号和 `sample` 的 4 clip 自动序列（`idle → walk → carry-walk → chop`）不改。

| 分类 key | 中文名 | 同屏内容 | 默认资产（列表首项） | 资产顺序 | 默认动作 / 状态 | 默认播放 | 控件 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `residents` | 居民 | 1 名居民 + 中性地面；工具按当前 clip 的 tool tag/挂点自动挂接 | `resident-start-a` | §4.2 表序（开局 a–d → 六时代 → 八职业 → elder → youth，共 20） | `idle`（空手） | 自动循环 28 clip 规范顺序（§4.3） | 资产上一个/下一个 + 当前名称；动作上一个/下一个 + 自动/暂停 + 当前动作名；`walk`/`carry-walk` 时显示原地/位移 |
| `livestock` | 牲畜 | 1 只牲畜 + 中性地面 | `animal-cow` | 奶牛 → 肉牛 → 羊 → 猪 → 母鸡 → 公鸡 →（如已制作）马 → 驴 → 牧羊犬 | `idle` | 自动循环该物种 clip 集 | 资产上一个/下一个 + 当前名称；动作上一个/下一个 + 自动/暂停；有根速度的移动 clip 显示原地/位移 |
| `items` | 工具与物品 | 1 件工具/物品 + 1 名居民（固定 `resident-start-a`）持握/背负；工具按元数据自动使用对应动作 | `item-axe-crude` | §4.5 24 件工具（按表序，每类简陋→升级）→ §4.6 29 件物品（按表序，共 53） | 工具：其 tool tag 使用 clip（斧=`chop`）；物品：有使用动作播该 clip，否则 `idle` 手持 | 自动/循环播放当前使用或展示 clip | 资产上一个/下一个 + 当前名称；可用挂点多于一个时显示手持/背负切换（默认按“默认挂载”列）；自动/暂停 + 当前动作名（无专用动作时显示持握/背负） |
| `nodes` | 资源节点与库存堆 | 1 个资源节点/猎物点/库存堆 + 中性地面 | 资源节点组：`resource-tree-broadleaf`；库存堆组：`stock-log-pile` | 资源节点组：§4.7 8 个资源节点 → 3 个猎物点；库存堆组：§4.8 表序 8 项 | 普通节点与库存堆默认自动循环，猎物默认 `full` 并自动轮播动作 | 自动：节点 `grow→full→depleted→regrow` 循环并在 `full` 停留播 idle；库存堆 `empty→half→full→empty` 经 `add`/`remove` 逐层过渡；game 点 `full` 时 actor 自动 `idle→startle→run` | 分组切换（资源节点/库存堆）；资产上一个/下一个 + 当前名称；状态上一个/下一个 + 自动/暂停（`grow/full/depleted/regrow` 或 `empty/half/full`，过渡状态可单步查看 `add`/`remove`）；game 点在 `full` 时另显示其 `idle/startle/run` 动作切换 |

> 实施进度（已完成；2026-12-28 第 7/8 步后人工预览检查点，2026-12-29 第 15 步验收）：`items` 分类已提前接入标题页，`CategoryItems`/`AnimatedSceneWithSelection`/`ItemAssetIDs`/`ItemMountFor`/`ItemClipFor`/`ItemHasMountChoice` 与 `itemScene` 读取 `Items` 元数据（`internal/preview/items.go`），顺序为 24 工具 + 29 物品（53 项），默认 `item-axe-crude`，固定 `resident-start-a`。工具播其使用 clip；手持物品播使用 clip，无专用动作或切到背负时播 `idle`；单 clip 自动循环（含 `hunt-bow` 单次 clip 的循环重播）、自动重播、暂停/继续；可手持+背负的物品显示 `preview-mount-hand/back`，工具和 `item-meal` 不显示切换；未知资产/挂载回退首项/默认挂载。控件已用 `preview-cat-items`、`preview-item-controls`、`preview-asset-prev/next`、`preview-current-asset`、`preview-state-auto/pause`、`preview-item-current-action`；另有 `preview-item-group-tools/items` 快捷跳转（`preview.item.group*` 文案），直接选到第一件工具/第一件物品，不改变冻结的 53 项顺序与默认值，中英文包含 `preview.cat.items`、`preview.subtitle.items`、`preview.item.asset/mount/action`、`preview.mount.hand/back`。`render.PreviewAnimState` 增 `Mount` 并纳入 `ensurePreview` 缓存键，挂载切换按该键重建一次预览；`nodes` 分类、自动包围盒取景、位移模式与其他状态控件随后在第 13/14 步接入，`livestock` 在第 9 步后接入（见下）。

> 实施进度（已完成；2026-12-28 第 9 步后人工预览检查点，2026-12-29 第 15 步验收）：`livestock` 分类已提前接入标题页，`CategoryLivestock`/`LivestockAssetIDs`/`livestockScene`（`internal/preview/livestock.go`）读取 `Characters` 的 `PreviewGroup="livestock"`，按 `animal-cow` → `animal-beef` → `animal-sheep` → `animal-pig` → `animal-chicken` → `animal-rooster` 排序，默认 `animal-cow`、`idle`，固定中性地面与地面接触影、无附件；未知资产回退首项。app 新增 `preview-cat-livestock`、`preview-livestock-controls`、`preview-livestock-asset-row`、`preview-livestock-action-row`、`preview-livestock-current-action`（素材/动作步进与 auto/pause 复用 `preview-asset-prev/next`、`preview-state-prev/next/auto/pause`）；`previewAnimState` 对 livestock 传动作/资产/暂停，暂停冻结覆盖该分类。牲畜相机按物种取景（牛 dist 5.4、羊 3.4、猪 3.0、母鸡 1.75、公鸡 1.97；`minDist` 1.2，pan 1.8/1.5），切换物种时重置相机；切换物种时若当前动作不在新物种的 clip 表中则回到 `auto`。中英文补充 `preview.cat.livestock`、`preview.subtitle.livestock`、`preview.action.graze/peck/startle/rest`、`preview.asset.animal-*`、`preview.livestock.asset/action`。新增 preview `TestLivestockSceneHasCanonicalSpeciesAndClips`/`TestAllLivestockPreviewAssetsSelectable`、render `TestLivestockPreviewAutoPlaysAllFiveClips`、app `TestLivestockPreviewControlsSwitchSpeciesActionAndPause`/`TestValleyLivestockNameKeysAreLocalized`，并复用居民/工具物品检查点回归；ASSETS §4.4 已回填实测部件/面数/尺寸。`nodes` 分类、自动包围盒取景、walk 原地/位移切换及完整状态控件随后在第 13/14 步接入。

> 预览运行时与标题页进度（已完成；2026-12-29 第 13–14 步，第 15 步验收）：`internal/preview` 新增 `CategoryNodes`、`NodeGroups`/`NodeAssetIDs`/`NodeGroupDefault`/`NodeAssetGroup`（资源组 8 节点 + 3 猎物、库存堆组 8 项；空/未知分组回退资源组、未知资产回退 `resource-tree-broadleaf`）、`StateSpec` 与 `AnimatedScene.States`（`nodeScene` 每场景只聚焦 1 个 `StateAsset`，猎物 actor 嵌入 `States[].Actor`，`Actors` 仍只用于居民/牲畜/物品）。`preview.StateProgress` 解析显式锚点、`add`/`remove` 步进与 `auto`（库存堆 0→1→0 经 add/remove；资源节点 grow→full hold→harvest→depleted hold→regrow→full hold；猎物无 grow），未知/空状态回退 `full`；`SampleStateParts` 用 `animation.ComposeTransform` 将节点 `idle` 叠加到阶段变换；`StateActorAlpha` 读取 `StateActor.AlphaAt`。`PreviewRootMotion` 只为 `Loop` 且 `RootSpeed>0` 的 clip 在 `move` 模式生成闭合圆环与切线 yaw（半径 = RootSpeed×Duration×2/(2π)，全局 animTime 连续，非移动/未知/速度 0 回退原地，非有限时间安全）。`internal/render` 的 `PreviewAnimState` 增 `State`/`Motion`（保留旧 `Clip`/`BuildingMode` 字段兼容）；建筑与状态件共用 `uploadPreviewStageParts`，`previewStates`（阶段件 + 可选嵌入 actor）/`previewActors` 均只在 `updatePreviewAnimation` 更新动态实例缓冲；`ensurePreview` 缓存键仍为分类+当前资产+mount+seed+season+theme（clip/state/motion/pause 不入键）。GPU 实际绘制与截图验收已在第 15 步完成（见 §4.10）；真实 GPU 生命周期测试验证重建、释放与地图缓存。第 14 步已接入标题页 `nodes` 分类：资源组（8 节点 + 3 猎物）/库存堆组切换、资产步进、状态步进与自动/暂停（库存堆另可单步查看 `add`/`remove`）、猎物 `full` 状态的动作行（`idle`/`startle`/`run` + 自动）、按需显示的原地/位移、暂停冻结，以及全部节点/库存堆资产名、状态名、动作名、分组与位移文案；`nodes` 相机按 `NodeAssetExtent` 静止包围盒自动取景并受既有距离/平移限制，`residents`/`livestock`/`items` 保留其已校准的逐资产 preset。

未知对象回退（不 panic、不换主题/分类）：未知预览分类 → `mixed`；未知资产 → 当前分类/分组顺序的首个有效资产（`items` 先工具后物品）；未知 clip/动作 → `idle`；未知节点/库存堆状态 → `full`；未知分组 → 资源节点；未知挂载方式 → 该资产默认挂载；未知位移模式 → 原地。缺少 clip 的模型/资产仍按 `idle` 稳定兜底；主题缺失/资产未注册由 `kit.Bundle.Validate` 报出主题/槽位/资产 ID。

控件 ID（冻结，沿用 §1.3 前缀）：分类 tab `preview-cat-residents`/`preview-cat-livestock`/`preview-cat-items`/`preview-cat-nodes`；资产步进 `preview-asset-prev`/`preview-asset-next`；动作/状态步进 `preview-state-prev`/`preview-state-next`；自动/暂停 `preview-state-auto`/`preview-state-pause`；逐项动作按钮沿用 `preview-state-<clip>`（如 `preview-state-chop`、`preview-state-farm-hoe`）；分组 `preview-group-resources`/`preview-group-stockpiles`；位移 `preview-motion-inplace`/`preview-motion-move`；挂载 `preview-mount-hand`/`preview-mount-back`。`sample` 既有按钮 ID 不变。

文案 key 冻结：`preview.cat.residents`/`livestock`/`items`/`nodes`，`preview.subtitle.<category>`；24 个新动作名用 `preview.action.<clip>`（见 §4.3/§4.4）；牲畜/猎物动作 `preview.action.idle/walk/graze/peck/startle/rest/run`；状态名 `preview.state.grow/full/depleted/regrow/empty/half/add/remove`；“自动”沿用 `preview.action.auto`（动作行）/`preview.state.auto`（状态行），“暂停”在新分类统一 `preview.pause`；挂载/分组/位移 `preview.mount.hand`/`preview.mount.back`、`preview.group.resources`/`preview.group.stockpiles`、`preview.motion.inplace`/`preview.motion.move`；全部 99 个 0.3.1 资产名 `preview.asset.<asset-id>`（7 牲畜 + 92 居民/工具/物品/节点/库存堆，包括既有的 `item-axe-crude`/`item-log`/`resource-tree-broadleaf`）。中英文均不得缺 key。

预览 UI 交互约束（Step 14 实现）：固定按钮/选择器一次构建，选中态与标签只用 `Selected`/`StyleFunc`/`ContentFunc` 更新；逐帧值只进入叶子文本或 `Canvas.Draw`，不得进入包含交互控件的 `Dynamic`/`Show`；资产/动作/状态列表用带 key 的 `Each`；回归覆盖帧推进后控件 `NodeID` 稳定与跨帧鼠标按下/松开（参照 `internal/app/preview_click_test.go`）。

### 4.10 0.3.1 预览性能、预算与验收记录（2026-12-29，第 15 步）

标题页四个新分类每个场景只聚焦当前选中的 1 个资产 + 1 块中性地面；静态地面/阶段件/角色部件/附件各上传 1 个预览 GPU prop，动作、状态、位移与暂停只改写动态单实例缓冲。下表的「场景 tris 上限」是上传场景的全部网格三角形（含地面、全部阶段件与工具附件；不是单件模型预算），由 `internal/preview.budget_test.go` 枚举全部资产并守住记录上限；「动态件」是每帧写入动态缓冲的部件/附件数（包含按 tool tag 隐藏但仍上传的附件），「上传槽」是同时存在的预览 GPU prop 数。

| 分类 | 资产数 | 场景 tris 上限（资产） | 动态件上限（资产） | 上传槽上限（资产） |
| --- | --- | --- | --- | --- |
| `residents` | 20 | 3,354（`resident-job-priest`） | 27（`resident-era-workshop`） | 28（`resident-era-workshop`） |
| `livestock` | 6 | 2,170（`animal-beef`） | 18（`animal-cow`） | 19（`animal-cow`） |
| `items` | 53 | 2,176（`item-meal`） | 14（`item-axe-crude`） | 15（`item-axe-crude`） |
| `nodes` 资源组 | 11 | 3,405（`resource-tree-broadleaf`） | 14（`resource-game-deer`） | 15（`resource-game-deer`） |
| `nodes` 库存堆组 | 8 | 1,840（`stock-wool-cloth`） | 4（`stock-plank-pile`） | 5（`stock-plank-pile`） |

- 资源组含 8 个资源节点与 3 个猎物栖息点；场景 tris 上限已含树/灌木/草/岩石复用的完整 Natural 网格、树皮/树冠等全部阶段件和猎物 actor；库存堆上限含工具架结构+工具与酒桶瓶组等全部层件。
- 切换行为（`TestPreviewAssetLifecycleKeepsMapCacheAndFreesGPU`，真实 GPU）：只有分类/资产/分组/挂载/seed/季节/主题变化使 `ensurePreview` 重建一次；动作、节点状态、位移、暂停与恢复不重建，`PreviewSlots` 不变；切资产时旧资源先释放再上传，槽数不累加；关闭预览后下一帧回到地图渲染时立刻释放全部预览 GPU prop（`PreviewSlots=0`），重复开关 2 次槽数一致；`MapUploads`/`MapUpdates` 与实时 `Map`/`MapRev` 在预览期间及关闭后均不变。
- 诊断计数：`RenderPerfStats.PreviewBuilds`、`PreviewSlots`、`PreviewDynamicPeak`（单位分别为完整重建次数、当前预览 prop 数、自 `ResetPerfCounters` 以来单帧动态件峰值），只读诊断，不参与渲染决策。
- 超 ASSETS 预算项：**无**。居民 788–992 tris（≤ 各自 820–1,080 预算）、牲畜 984/1,018/954/626/438/450 tris（≤ 1,400/1,400/1,000/900/450/450）、24 件工具 80–148 tris（≤ 各自预算与 160 封顶）、29 件物品 42–156 tris（≤ 各自预算）、资源节点/猎物点/8 类库存堆均 ≤ 表内各自复用/新增与满态预算。
- `nodes` 自动取景：按 `NodeAssetExtent`（asset 静止包围盒）计算，`dist = 2.6 × max(height, radius × 1.45)`（夹在 2–34），`focusY = height × 0.5`，并把相机目标沿屏幕右向量左移 16% 可见宽度，让节点资产位于约 66% 画面宽度处、避开左上方 HUD 卡片；该偏移按 16:9 设计并夹在既有 pan 限位内，切资产/分组/分类重新取景。`residents`/`livestock`/`items` 保留各自已校准的 preset。
- 材质：未新增主题材质档、未改 `propsWGSL`/材质补丁或 alpha 区间；复用既有叶/灌木（`X`）、草（`Y`）、石（`Z`）材质标记与季节色调。为让复用 Natural 网格的节点阶段件获得正确颜色，`kit.StateStageMesh` 增 `Surface`（`leaf`/`bush`/`grass`/`rock`，零值=自着色网格）；`preview.StateSpec.PartTints` 从主题季节预览色解析实例色与标记，`render` 在阶段件上传/每帧写入时携带它们，淡入淡出仍走预览 alpha 管线。`valley` 与 `proof` 均通过 `Bundle.Validate`（`proof` 继承 provider）。
- 验收截图（真实 GPU `TestValleyRenders`，从标题页「预览素材」进入后抓取的整窗画面，非素材拼图）：`docs/screenshots/valley-preview-residents.webp`、`valley-preview-livestock.webp`、`valley-preview-items.webp`、`valley-preview-nodes.webp`；复现命令与全部环境变量见 `DEVELOP.md`。原「居民/牲畜造型对照」拼图保留为 `docs/screenshots/valley-livestock-style.webp`，仅供风格对照，不代替预览截图。
- 延后项（均已在本版边界内交代，不算缺失）：`animal-horse`/`animal-donkey`/`animal-sheepdog` 延后至 0.3.6 前；工具/物品 2D 图标（`icon-*`）只登记 key，制作延后至 0.3.5；马/驴/牧羊犬未出现在 `livestock` 预览与主题注册里。

## 5. 0.3.2 建筑全量目录（建筑 I：茅屋与瓦屋）

- 预览分类：`buildings-1`（中文「建筑 I：茅屋与瓦屋」）；LOD0/LOD1 + 建造/升级/工作动画全部必需；下表预算列在 0.3.2 开工时按 1.4 目标逐项补充实测值。
- 时代：`茅屋`（Lv1）、`瓦屋`（Lv2）或跨两时代（已标注）。
- 所有条目默认包含：阶段件（`blueprint/frame/partial/done`，按建筑类型差异化）、升级阶段（如适用/标注）、工作/待机或状态过渡；详细阶段清单与时长在 0.3.2 实现时补到本表。

### 5.1 大屋与居住

| 资产 ID | 名称 | 时代 | 状态 |
| --- | --- | --- | --- |
| `bld-main-hall-lv1` | 大屋 Lv1 茅草大屋 | 茅屋 | 必备 |
| `bld-main-hall-lv2` | 大屋 Lv2 瓦屋大屋 | 瓦屋 | 必备 |
| `bld-home-thatch-lv1` | 茅草屋院落 Lv1（变体 `-v1..-v3`，含围栏/院门） | 茅屋 | 必备 |
| `bld-home-tile-lv2` | 瓦屋院落 Lv2（变体 `-v1..-v3`，含围栏/院门） | 瓦屋 | 必备 |
| `bld-home-annex` | 附属屋/柴棚/院墙变体 | 茅屋/瓦屋 | 可选 |

### 5.2 仓储与物流

| 资产 ID | 名称 | 时代 | 状态 |
| --- | --- | --- | --- |
| `bld-stockpile-yard` | 堆放院落 | 茅屋 | 必备 |
| `bld-wood-shed` | 木料棚/货棚 | 茅屋 | 必备 |
| `bld-warehouse-lv1` | 仓库 Lv1 木仓 | 茅屋 | 必备 |
| `bld-warehouse-lv2` | 仓库 Lv2 瓦顶仓 | 瓦屋 | 必备 |
| `bld-granary` | 谷仓/粮仓 | 瓦屋 | 必备 |
| `bld-food-cellar` | 食物地窖/储藏窖 | 茅屋 | 必备 |
| `bld-dock-fishery` | 码头/渔埠 | 瓦屋 | 预留 |

### 5.3 农牧与食物

| 资产 ID | 名称 | 时代 | 状态 |
| --- | --- | --- | --- |
| `bld-farmhouse-lv1` | 农场屋 Lv1 | 茅屋 | 必备 |
| `bld-farmhouse-lv2` | 农场屋 Lv2 | 瓦屋 | 必备 |
| `bld-field-boundary` | 田埂/稻草人/作物标牌小件 | 茅屋/瓦屋 | 可选 |
| `bld-vegetable-garden` | 菜园 | 茅屋 | 必备 |
| `bld-orchard` | 果园 | 瓦屋 | 必备 |
| `bld-pasture` | 牧场/牧草地 | 茅屋 | 必备 |
| `bld-cowshed` | 牛棚 | 茅屋 | 必备 |
| `bld-sheepfold` | 羊圈 | 茅屋 | 必备 |
| `bld-pigsty` | 猪圈 | 茅屋 | 必备 |
| `bld-chicken-coop` | 鸡舍 | 茅屋 | 必备 |
| `bld-stable` | 马厩/驮棚 | 瓦屋 | 预留 |
| `bld-apiary` | 蜂房 | 瓦屋 | 预留 |
| `bld-fisher-hut` | 渔棚 | 茅屋 | 必备 |
| `bld-hunter-cabin` | 猎人小屋 | 瓦屋 | 必备 |
| `bld-early-mill` | 早期磨坊 | 茅屋/瓦屋 | 必备 |
| `bld-smokehouse` | 熏鱼/熏肉房 | 瓦屋 | 必备 |
| `bld-public-oven` | 公共烤炉/灶棚 | 茅屋 | 预留 |
| `bld-well` | 水井（含可选带顶井亭变体） | 茅屋 | 必备 |

### 5.4 采集、原料与工坊

| 资产 ID | 名称 | 时代 | 状态 |
| --- | --- | --- | --- |
| `bld-lumber-hut` | 伐木屋/伐木棚 | 茅屋 | 必备 |
| `bld-lumber-camp` | 伐木场 | 瓦屋 | 必备 |
| `bld-quarry` | 采石场 | 瓦屋 | 必备 |
| `bld-charcoal-kiln` | 木炭窑 | 茅屋 | 必备 |
| `bld-tile-kiln` | 瓦窑/小砖窑 | 瓦屋 | 必备 |
| `bld-tool-shed` | 基础工具台/工具棚 | 茅屋 | 必备 |
| `bld-blacksmith-early` | 铁匠铺（早期） | 茅屋/瓦屋 | 必备 |
| `bld-carpenter-shed` | 简易木工棚 | 瓦屋 | 必备 |

### 5.5 村落公共与故事线预留

| 资产 ID | 名称 | 时代 | 状态 |
| --- | --- | --- | --- |
| `bld-roadside-shrine` | 路边神龛/小礼拜堂 | 茅屋 | 预留 |
| `bld-tavern-early` | 早期酒馆/路边旅店 | 瓦屋 | 预留 |
| `bld-notice-board` | 告示牌/村口木牌 | 茅屋 | 预留 |
| `bld-palisade-gate` | 木栅/村门/瞭望塔 | 茅屋/瓦屋 | 预留 |

## 6. 0.3.3 建筑全量目录（建筑 II：红砖、石造、工坊与市镇）

- 预览分类：`buildings-2`（中文「建筑 II：红砖、石造、工坊与市镇」）；LOD0/LOD1 + 建造/升级/工作动画全部必需；预算列在 0.3.3 开工时逐项补充。
- 时代：`红砖`（Lv3）、`石造`（Lv4）、`工坊`（Lv5）、`市镇`（Lv6）或跨时代。

### 6.1 大屋与居住

| 资产 ID | 名称 | 时代 | 状态 |
| --- | --- | --- | --- |
| `bld-main-hall-lv3` | 大屋 Lv3 红砖大屋 | 红砖 | 必备 |
| `bld-main-hall-lv4` | 大屋 Lv4 石造大屋 | 石造 | 必备 |
| `bld-main-hall-lv5` | 大屋 Lv5 工坊时代大屋 | 工坊 | 必备 |
| `bld-main-hall-lv6` | 大屋 Lv6 市镇大屋 | 市镇 | 必备 |
| `bld-home-brick-lv3` | 红砖屋 Lv3（变体 `-v1..-v3`，含围栏/院门） | 红砖 | 必备 |
| `bld-home-stone-lv4` | 石屋 Lv4（变体 `-v1..-v3`，含围栏/院门） | 石造 | 必备 |
| `bld-home-workshop-lv5` | 砖石大院/工坊街 Lv5 | 工坊 | 必备 |
| `bld-home-town-lv6` | 市镇楼房 Lv6 | 市镇 | 必备 |
| `bld-shop-house` | 店铺上层住宅 | 工坊/市镇 | 可选 |
| `bld-backyard-workshop` | 后院工坊 | 工坊 | 预留 |
| `bld-row-house` | 联排屋/街屋 | 市镇 | 预留 |

### 6.2 仓储与物流

| 资产 ID | 名称 | 时代 | 状态 |
| --- | --- | --- | --- |
| `bld-warehouse-lv3` | 仓库 Lv3 红砖仓 | 红砖 | 必备 |
| `bld-warehouse-lv4` | 仓库 Lv4 石造仓 | 石造 | 必备 |
| `bld-warehouse-lv5` | 仓库 Lv5 大型仓库/货栈 | 工坊 | 必备 |
| `bld-warehouse-lv6` | 仓库 Lv6 市镇商行仓库 | 市镇 | 必备 |
| `bld-granary-lv3` | 谷仓升级 红砖谷仓 | 红砖 | 必备 |
| `bld-granary-lv4` | 谷仓升级 石造谷仓 | 石造 | 必备 |
| `bld-granary-lv6` | 谷仓升级 市镇中心粮仓 | 市镇 | 必备 |
| `bld-ice-cellar` | 冷藏地窖/冰窖 | 石造 | 可选 |
| `bld-caravan-depot` | 商队货栈/驿站 | 工坊 | 必备 |
| `bld-port-warehouse` | 码头/港口仓库 | 市镇 | 预留 |

### 6.3 农牧与食物升级

| 资产 ID | 名称 | 时代 | 状态 |
| --- | --- | --- | --- |
| `bld-farmhouse-lv3` | 农场屋 Lv3 红砖农舍 | 红砖 | 必备 |
| `bld-farmhouse-lv4` | 农场屋 Lv4 石造农舍 | 石造 | 必备 |
| `bld-farmhouse-manor` | 市镇农舍/大型庄园农舍 | 市镇 | 必备 |
| `bld-cowshed-stone` | 砖石牛棚 | 红砖/石造 | 必备 |
| `bld-livestock-pen-large` | 大畜栏 | 石造 | 必备 |
| `bld-sheepfold-upgraded` | 羊圈升级 | 红砖/石造 | 必备 |
| `bld-pigsty-upgraded` | 猪圈升级 | 红砖/石造 | 必备 |
| `bld-chicken-coop-upgraded` | 鸡舍升级 | 红砖/石造 | 必备 |
| `bld-stable-upgraded` | 马厩升级 | 石造 | 必备 |
| `bld-vineyard` | 葡萄园 | 石造 | 预留 |
| `bld-winery` | 酒庄/酿酒坊 | 石造/工坊 | 预留 |
| `bld-apiary-stone` | 石基蜂房 | 石造 | 预留 |
| `bld-mill` | 磨坊/面包房 | 工坊 | 必备 |
| `bld-bakery` | 面包房 | 工坊 | 必备 |
| `bld-windmill` | 风车 | 工坊 | 必备 |
| `bld-watermill` | 水磨 | 工坊 | 必备 |
| `bld-curing-house` | 熏制坊/腌制坊 | 工坊 | 必备 |
| `bld-butchery` | 屠宰场/肉铺 | 工坊 | 必备 |
| `bld-brewery` | 酿酒坊/麦酒厂 | 工坊 | 必备 |
| `bld-market-stall` | 市镇集市摊位 | 市镇 | 必备 |

### 6.4 采集、原料与工业

| 资产 ID | 名称 | 时代 | 状态 |
| --- | --- | --- | --- |
| `bld-mine` | 石矿场/矿井 | 石造 | 必备 |
| `bld-lumber-camp-upgraded` | 红砖/石造伐木场 | 红砖/石造 | 必备 |
| `bld-sawmill` | 锯木场/木材加工棚 | 工坊 | 必备 |
| `bld-quarry-large` | 大型采石场 | 石造 | 必备 |
| `bld-brick-kiln` | 砖窑 | 红砖 | 必备 |
| `bld-lime-kiln` | 石灰窑 | 红砖/石造 | 必备 |
| `bld-tile-kiln-upgraded` | 瓦窑升级 | 红砖 | 必备 |
| `bld-charcoal-kiln-upgraded` | 木炭窑升级 | 石造 | 必备 |
| `bld-blacksmith-upgraded` | 铁匠铺升级 | 工坊 | 必备 |
| `bld-tool-workshop` | 工具工坊 | 工坊 | 必备 |
| `bld-smelter` | 冶炉/熔炉 | 工坊 | 必备 |
| `bld-carpenter-workshop` | 木工坊 | 工坊 | 必备 |
| `bld-mason-workshop` | 石工坊 | 石造/工坊 | 必备 |
| `bld-pottery` | 制陶坊 | 工坊 | 必备 |
| `bld-weaver` | 织坊/裁缝铺 | 工坊 | 必备 |
| `bld-tannery` | 制革坊 | 工坊 | 必备 |
| `bld-saltworks` | 盐场/盐井 | 工坊 | 预留 |
| `bld-ropery` | 制绳坊 | 工坊 | 预留 |
| `bld-fine-workshop` | 钟表/细工坊 | 市镇 | 预留 |

### 6.5 商业、公共服务与学术

| 资产 ID | 名称 | 时代 | 状态 |
| --- | --- | --- | --- |
| `bld-market-square` | 集市/集市广场 | 市镇 | 必备 |
| `bld-tax-office` | 税务所 | 市镇 | 必备 |
| `bld-trade-post` | 贸易站/商队驿站 | 工坊/市镇 | 必备 |
| `bld-tavern` | 酒馆 | 红砖/石造 | 必备 |
| `bld-inn` | 客栈/旅店 | 石造/工坊 | 必备 |
| `bld-public-bath` | 公共澡堂 | 石造 | 预留 |
| `bld-clinic` | 诊所/医馆 | 石造/工坊 | 必备 |
| `bld-herb-garden` | 药草园 | 工坊 | 可选 |
| `bld-school` | 学堂 | 红砖/石造 | 必备 |
| `bld-academy` | 学院 | 石造/工坊 | 必备 |
| `bld-university` | 大学 | 市镇 | 必备 |
| `bld-library` | 图书馆 | 工坊/市镇 | 必备 |
| `bld-academic-institute` | 学术机构 | 市镇 | 可选 |
| `bld-town-hall` | 市政厅 | 市镇 | 必备 |
| `bld-guild-hall` | 行会大厅 | 工坊 | 必备 |
| `bld-clerk-office` | 书记/公证处 | 市镇 | 预留 |
| `bld-bell-tower` | 钟楼 | 市镇 | 必备 |

### 6.6 宗教、文化与地标

| 资产 ID | 名称 | 时代 | 状态 |
| --- | --- | --- | --- |
| `bld-shrine-upgraded` | 路边神龛升级 | 石造 | 可选 |
| `bld-chapel` | 小教堂 | 石造 | 必备 |
| `bld-church` | 教堂 | 石造/市镇 | 必备 |
| `bld-monastery` | 修道院 | 市镇 | 预留 |
| `bld-cathedral` | 大教堂 | 市镇 | 必备 |
| `bld-cemetery` | 墓地/礼拜堂墓园 | 市镇 | 可选 |
| `bld-fountain-square` | 喷泉广场 | 市镇 | 必备 |
| `bld-memorial-square` | 纪念广场 | 市镇 | 必备 |
| `bld-monument` | 纪念碑 | 市镇 | 必备 |
| `bld-park` | 园林/公园 | 市镇 | 必备 |
| `bld-memorial-arch` | 纪念拱门 | 市镇 | 预留 |
| `bld-theater` | 剧场/露天剧场 | 市镇 | 预留 |
| `bld-amphitheater` | 露天剧场 | 石造/市镇 | 预留 |
| `bld-observatory` | 天文台 | 市镇 | 预留 |
| `bld-market-stage` | 市集戏台 | 市镇 | 可选 |
| `bld-bridge` | 石桥/大桥 | 石造/市镇 | 必备 |
| `bld-windmill-tower` | 风车塔（景观） | 工坊/市镇 | 可选 |
| `bld-lighthouse` | 港口灯塔 | 市镇 | 预留 |
| `bld-city-wall` | 城墙/石质村门/瞭望塔升级 | 石造/市镇 | 预留 |

- 市镇地标组合预览：由 `bld-cathedral`、`bld-town-hall`、`bld-bell-tower`、`bld-fountain-square`、`bld-bridge`、`bld-park` 等组成独立 diorama，不新增建筑 ID；在 `buildings-2` 分类内可切换查看，检查比例与天际线。

## 7. 后续版本目录占位（0.3.4 / 0.3.5 / 0.3.6）

以下清单在对应版本开工时按第 1 节命名规则展开为完整表格（含 ID、主题槽位、动画条目、预算与实测值），此处先固定分类与键名，避免后续临时另起：

- **0.3.4 construction**：通用施工阶段/脚手架/翻新/工作动画运行时、资源交付与库存状态过渡；不新增资产分类，只汇总并验证 0.3.2/0.3.3 条目动画。
- **0.3.5 ui-fx**：`icon-*`（资源/物品/职业/时代/科技/状态）、建筑卡片（约 70–100 张，含空态/不可用/锁定态及状态过渡）、`bubble-*`（约 18–24 个，含出现/消失/循环/脉冲）、`fx-*`（约 12–16 种粒子）。
- **0.3.6**：总览清单、主题/材质/动画覆盖校验与预算验收；回填所有条目实测三角面、动画开销与缺口。

## 8. 变更记录

- 2026-12-28：创建本文件（0.3.0 第 1 步）；冻结命名/预览分类/动画契约，加入 0.3.0 样板条目、0.3.2/0.3.3 建筑全量目录骨架与 0.3.1/0.3.4/0.3.5 占位分类。
- 2026-12-28（评审修复）：斧头改为通过 `ActorAttachment` 绑定 `hand_r_tool` 随右手挥动（不再静态放地面）；阶段件透明度接入预览专用 alpha 混合管线并保留实例色 alpha 编码；切季复位动作/建筑选项；自动动作名称显示实际采样 clip；围栏基准更正为 1.56/0.86 m 柱距、柱高约 0.70–0.74 m；同步分层依赖说明。
- 2026-12-28：0.3.0 第 2 步完成 `internal/animation`（clip/stage timeline 采样）；第 3 步完成 `internal/mesh/shapes.go` 图元 helper 与 `internal/items`（简陋斧 108 tris、原木 116 tris）；第 4 步完成 `internal/character`（12 部件 / 982 tris，4 个动作 clip 与 actor/mount 姿态合成）；第 5 步完成 `internal/buildmesh/sample_assets.go`（大屋 Lv1 5,480 tris/10 阶段件、伐木场 2,186 tris/4 阶段件、堆放院落 1,740 tris/4 阶段件，含阶段时间线与可动挂点）；第 6 步在 `theme/kit.Bundle` 接入 `Buildings`/`Items`/`Characters` 槽位、valley 提供者与 proof 继承校验；第 7 步完成 `preview.CategorySample` 与 `AnimatedSceneWithTheme`（静态 ground/grass/cottage/tree/log + 1 Actor（右手持斧）+ 3 BuildingSpec，seed 仅抖动布局）；第 8 步完成 `internal/render/preview_anim.go` 动态预览运行时（每部件只上传一次网格、每帧更新单实例缓冲；`PreviewAnimState` 支持 auto/idle/walk/carry/chop、build/done、暂停与未知回退）；第 9 步完成标题页「预览素材」sample 分类 UI（`preview-cat-sample` 标签、sample 相机预设、动作/建筑动画两行状态按钮与当前名称显示、中英文文案、状态复位与预览测试）；第 10 步完成全量测试/检查、实际截图验收（`docs/screenshots/valley-preview-sample.webp`）、实测数据与文档同步，版本升至 `0.3.0`。
- 2026-12-28（美术原型规则）：新增 §1.6，记录 0.3.0 可接受美术效果的技术路径与验收基线（程序化几何/材质区间、比例基准、角色分段与循环 clip、建筑阶段与预览动态绘制、截图人眼验收），后续 0.3.x 素材沿用。
- 2026-12-28（0.3.1 第 1 步，资产目录冻结）：新增 §4「0.3.1 居民、牲畜、动作、工具与资源素材」——§4.2 20 个居民变体（开局 4 / 时代 6 / 职业 8 / 年龄体型 2）、§4.3 28 clip（保留 4 + 生产 13 + 生活社交 11）与 11 个 tool tag→工具/挂点/使用动作映射、§4.4 牛/羊/猪/鸡 4 必备牲畜（5 clip）与马/驴/羊狗 3 预留可选（延后至 0.3.6 前）、§4.5 12 类 × 2 档 24 件工具（`-crude`/`-upgraded`）、§4.6 29 件物品食材（7/9/9/4 分组）、§4.7 8 个资源节点 + 3 个猎物点与状态时间线、§4.8 8 个库存堆（empty/half/full + add/remove）、§4.9 四分类预览默认值/回退/控件 ID/文案 key 与 0.3.0 `sample` 不回归约束；§1.3 冻结工具档位、`Nodes`/`Stockpiles` 槽位、`IconKey` 与预览控件/key 约定；§1.4 补 0.3.1 预算口径；原 §4/§5/§6/§7 顺延为 §5/§6/§7/§8。本步不改 Go 代码。
