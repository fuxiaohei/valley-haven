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
  - 物品/工具：`item-<slug>[-<tier>]`，例如 `item-axe-crude`、`item-log`。
  - 资源节点：`resource-<slug>[-<state>]`，例如 `resource-tree-broadleaf`。
  - 库存堆：`stock-<slug>`，例如 `stock-log-pile`。
  - 居民/角色：`resident-<variant>`；牲畜：`animal-<species>[-<variant>]`。
  - 图标：`icon-<kind>-<slug>`；气泡：`bubble-<slug>`；特效：`fx-<slug>`。
- 预览分类键（`Category*` / `previewCategory*`）固定如下，后续版本不得另起键名：
  - `mixed`（既有自然混合）、`cottage`（既有院落）
  - `sample`（0.3.0 角色/样板）
  - `residents`（0.3.1 居民）、`livestock`（0.3.1 牲畜）、`items`（0.3.1 工具与物品）、`nodes`（0.3.1 资源节点/库存堆）
  - `buildings-1`（0.3.2 茅屋与瓦屋）、`buildings-2`（0.3.3 红砖/石造/工坊/市镇）
  - `construction`（0.3.4 施工与资源状态）、`ui-fx`（0.3.5 图标/卡片/气泡/特效）
- 字符串 key：`preview.cat.<category>`、`preview.subtitle.<category>`；动作/状态切换 `preview.action.<clip>`、`preview.building.<mode>`、`preview.state.<state>`。
- 测试/交互 ID：预览状态按钮统一 `preview-state-<state>`（如 `preview-state-auto`、`preview-state-idle`、`preview-state-walk`、`preview-state-carry`、`preview-state-chop`、`preview-state-build`、`preview-state-done`）；后续分类沿用同前缀，不重复造按钮 ID。
- 动画 ID：
  - 建筑通用阶段：`blueprint`、`frame`、`partial`、`done`；升级/状态过渡用 `upgrade-*`、`work`、`idle`、`stopped`、`full`。
  - 角色/牲畜动作：小写 kebab（`idle`、`walk`、`carry-walk`、`chop`、`mine`、`farm`…）。
  - 资源节点/库存状态：`appear`、`grow`、`depleted`、`regrow`、`empty`、`half`、`full`、`add`、`remove`。
- 主题槽位：`Buildings["<asset-id>"]`、`Items["<asset-id>"]`、`Characters["<asset-id>"]`；自然节点用 `Natural.*` 既有槽位，院落/围栏/麦子用 `Structures` 既有槽位。槽位路径写在本表「主题槽位」列。

### 1.4 LOD 与面数预算口径

- 建筑：LOD0（近景，沿用现有 95 px 阈值内的细节档）、LOD1（远景简化档）；阶段件与可动部件必须随 LOD 保留语义（至少保留阶段轮廓，不丢阶段/工作状态）。预算在 0.3.2/0.3.3 各条目补测，初始目标：
  - 小型建筑/棚/井/摊位：LOD0 ≤ 1,800 tris，LOD1 ≤ 700 tris。
  - 中型建筑（住宅、畜棚、工坊、仓库）：LOD0 ≤ 3,500 tris，LOD1 ≤ 1,400 tris。
  - 大型公共/地标（大屋 Lv3+、教堂、市政厅、大桥等）：LOD0 ≤ 6,000 tris，LOD1 ≤ 2,500 tris，具体条目可单独记录批准值。
- 居民/牲畜：0.3.0 仅预览；居民 LOD0 目标 600–1,000 tris、10–13 部件；牲畜预算在 0.3.1 条目补。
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
| `resource-tree-broadleaf` | 阔叶树资源节点 | 资源节点 | `Natural.Broadleaf[0]` | 既有变体预算 | 既有复用 | `sample` | 树干/树冠复用现有自然树网格；采空/再生与树桩在 0.3.1 补 |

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
- 库存堆空/半满/满与增减过渡在 0.3.1/0.3.4 接入；0.3.0 先以阶段件验证「范围性建筑 + 院内堆料」。

### 3.4 物品/资源节点动画与挂点

| 资产 ID | 动画/状态 | 挂点/挂接 | 说明 |
| --- | --- | --- | --- |
| `item-axe-crude` | 由 `chop` clip 驱动挥动；静态网格无独立动画 | `resident-base.hand_r_tool` | 原点在握柄中心，+Y 沿柄、斧刃朝 +X；握心对齐挂点，局部旋转 `Rz(-π/2) × Rx(π/2)`，柄轴映到手部 +Z，刃向映到手部 −Y，沿下劈切线 |
| `item-log` | 0.3.0 由 `carry-walk` 占位挂点驱动；0.3.1 补堆叠/数量过渡 | `resident-base.back_carry`（占位） | 原点在地面中心，沿 X 轴约 0.9 m；与居民身高比例协调 |
| `resource-tree-broadleaf` | `idle_anim`：复用既有风场树冠摆动（着色器风场）；`depleted/grow/regrow` 0.3.1 补 | — | 0.3.0 只做既有树节点展示 |

### 3.5 预览分类与切换

- `sample`（中文「角色样板」）展示：草地 + 大屋 Lv1（建造动画/完工切换）+ 茅草屋院落 + 伐木场 + 堆放院落 + 阔叶树 + 简陋斧/原木 + 1 名居民；`previewCameras["sample"]` 保证居民与大屋同框。
- 「居民近景」与「全景」切换取景，沿用当前动作、季节与建造进度。
- 状态行仅在 `sample` 显示：动作切换 `preview-state-auto`/`-idle`/`-walk`/`-carry`/`-chop`，建筑动画 `preview-state-build`/`-done`；显示当前动作/建筑动画名（`auto` 时按钮高亮保留但显示实际采样动作）；默认播放（auto + build）。
- 切分类/切季/关闭预览时复位状态；不触碰游戏会话与存档；保留 `mixed`/`cottage` 行为。

## 4. 0.3.2 建筑全量目录（建筑 I：茅屋与瓦屋）

- 预览分类：`buildings-1`（中文「建筑 I：茅屋与瓦屋」）；LOD0/LOD1 + 建造/升级/工作动画全部必需；下表预算列在 0.3.2 开工时按 1.4 目标逐项补充实测值。
- 时代：`茅屋`（Lv1）、`瓦屋`（Lv2）或跨两时代（已标注）。
- 所有条目默认包含：阶段件（`blueprint/frame/partial/done`，按建筑类型差异化）、升级阶段（如适用/标注）、工作/待机或状态过渡；详细阶段清单与时长在 0.3.2 实现时补到本表。

### 4.1 大屋与居住

| 资产 ID | 名称 | 时代 | 状态 |
| --- | --- | --- | --- |
| `bld-main-hall-lv1` | 大屋 Lv1 茅草大屋 | 茅屋 | 必备 |
| `bld-main-hall-lv2` | 大屋 Lv2 瓦屋大屋 | 瓦屋 | 必备 |
| `bld-home-thatch-lv1` | 茅草屋院落 Lv1（变体 `-v1..-v3`，含围栏/院门） | 茅屋 | 必备 |
| `bld-home-tile-lv2` | 瓦屋院落 Lv2（变体 `-v1..-v3`，含围栏/院门） | 瓦屋 | 必备 |
| `bld-home-annex` | 附属屋/柴棚/院墙变体 | 茅屋/瓦屋 | 可选 |

### 4.2 仓储与物流

| 资产 ID | 名称 | 时代 | 状态 |
| --- | --- | --- | --- |
| `bld-stockpile-yard` | 堆放院落 | 茅屋 | 必备 |
| `bld-wood-shed` | 木料棚/货棚 | 茅屋 | 必备 |
| `bld-warehouse-lv1` | 仓库 Lv1 木仓 | 茅屋 | 必备 |
| `bld-warehouse-lv2` | 仓库 Lv2 瓦顶仓 | 瓦屋 | 必备 |
| `bld-granary` | 谷仓/粮仓 | 瓦屋 | 必备 |
| `bld-food-cellar` | 食物地窖/储藏窖 | 茅屋 | 必备 |
| `bld-dock-fishery` | 码头/渔埠 | 瓦屋 | 预留 |

### 4.3 农牧与食物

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

### 4.4 采集、原料与工坊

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

### 4.5 村落公共与故事线预留

| 资产 ID | 名称 | 时代 | 状态 |
| --- | --- | --- | --- |
| `bld-roadside-shrine` | 路边神龛/小礼拜堂 | 茅屋 | 预留 |
| `bld-tavern-early` | 早期酒馆/路边旅店 | 瓦屋 | 预留 |
| `bld-notice-board` | 告示牌/村口木牌 | 茅屋 | 预留 |
| `bld-palisade-gate` | 木栅/村门/瞭望塔 | 茅屋/瓦屋 | 预留 |

## 5. 0.3.3 建筑全量目录（建筑 II：红砖、石造、工坊与市镇）

- 预览分类：`buildings-2`（中文「建筑 II：红砖、石造、工坊与市镇」）；LOD0/LOD1 + 建造/升级/工作动画全部必需；预算列在 0.3.3 开工时逐项补充。
- 时代：`红砖`（Lv3）、`石造`（Lv4）、`工坊`（Lv5）、`市镇`（Lv6）或跨时代。

### 5.1 大屋与居住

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

### 5.2 仓储与物流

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

### 5.3 农牧与食物升级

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

### 5.4 采集、原料与工业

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

### 5.5 商业、公共服务与学术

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

### 5.6 宗教、文化与地标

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

## 6. 后续版本目录占位（0.3.1 / 0.3.4 / 0.3.5 / 0.3.6）

以下清单在对应版本开工时按第 1 节命名规则展开为完整表格（含 ID、主题槽位、动画条目、预算与实测值），此处先固定分类与键名，避免后续临时另起：

- **0.3.1 居民/牲畜/工具与物品/资源节点/库存堆**：
  - `residents`：居民变体（头部/发型/服装/配色/职业套）、全部动作 clip（从 `idle/walk/carry-walk/chop` 扩展 `mine/farm/pasture/milk/blacksmith/bake/pray/study/heal/trade` 等）。
  - `livestock`：`animal-cow`、`animal-sheep`、`animal-pig`、`animal-chicken`（必备）；`animal-horse`、`animal-donkey`、`animal-sheepdog`（预留/可选）；每物种 `idle/walk/graze/startle/rest` 等完整 clip。
  - `items`：工具两档（简陋/升级）、资源物品、加工物品、手持/背负挂点；ID 以 `item-` 开头。
  - `nodes`：树苗/小树/成树/树桩、浆果丛、蘑菇/草药、钓鱼浮漂、猎物栖息点、地表树枝/碎石、蜂巢；ID 以 `resource-` 开头，含采空/再生状态动画。
  - 库存堆：`stock-log-pile`、`stock-plank-pile`、`stock-stone-pile`、`stock-grain-sacks`、`stock-fodder-pile`、`stock-wool-cloth`、`stock-tool-rack`、`stock-barrel` 等，含空/半满/满与增减过渡。
- **0.3.4 construction**：通用施工阶段/脚手架/翻新/工作动画运行时、资源交付与库存状态过渡；不新增资产分类，只汇总并验证 0.3.2/0.3.3 条目动画。
- **0.3.5 ui-fx**：`icon-*`（资源/物品/职业/时代/科技/状态）、建筑卡片（约 70–100 张，含空态/不可用/锁定态及状态过渡）、`bubble-*`（约 18–24 个，含出现/消失/循环/脉冲）、`fx-*`（约 12–16 种粒子）。
- **0.3.6**：总览清单、主题/材质/动画覆盖校验与预算验收；回填所有条目实测三角面、动画开销与缺口。

## 7. 变更记录

- 2026-12-28：创建本文件（0.3.0 第 1 步）；冻结命名/预览分类/动画契约，加入 0.3.0 样板条目、0.3.2/0.3.3 建筑全量目录骨架与 0.3.1/0.3.4/0.3.5 占位分类。
- 2026-12-28（评审修复）：斧头改为通过 `ActorAttachment` 绑定 `hand_r_tool` 随右手挥动（不再静态放地面）；阶段件透明度接入预览专用 alpha 混合管线并保留实例色 alpha 编码；切季复位动作/建筑选项；自动动作名称显示实际采样 clip；围栏基准更正为 1.56/0.86 m 柱距、柱高约 0.70–0.74 m；同步分层依赖说明。
- 2026-12-28：0.3.0 第 2 步完成 `internal/animation`（clip/stage timeline 采样）；第 3 步完成 `internal/mesh/shapes.go` 图元 helper 与 `internal/items`（简陋斧 108 tris、原木 116 tris）；第 4 步完成 `internal/character`（12 部件 / 982 tris，4 个动作 clip 与 actor/mount 姿态合成）；第 5 步完成 `internal/buildmesh/sample_assets.go`（大屋 Lv1 5,480 tris/10 阶段件、伐木场 2,186 tris/4 阶段件、堆放院落 1,740 tris/4 阶段件，含阶段时间线与可动挂点）；第 6 步在 `theme/kit.Bundle` 接入 `Buildings`/`Items`/`Characters` 槽位、valley 提供者与 proof 继承校验；第 7 步完成 `preview.CategorySample` 与 `AnimatedSceneWithTheme`（静态 ground/grass/cottage/tree/log + 1 Actor（右手持斧）+ 3 BuildingSpec，seed 仅抖动布局）；第 8 步完成 `internal/render/preview_anim.go` 动态预览运行时（每部件只上传一次网格、每帧更新单实例缓冲；`PreviewAnimState` 支持 auto/idle/walk/carry/chop、build/done、暂停与未知回退）；第 9 步完成标题页「预览素材」sample 分类 UI（`preview-cat-sample` 标签、sample 相机预设、动作/建筑动画两行状态按钮与当前名称显示、中英文文案、状态复位与预览测试）；第 10 步完成全量测试/检查、实际截图验收（`docs/screenshots/valley-preview-sample.webp`）、实测数据与文档同步，版本升至 `0.3.0`。
- 2026-12-28（美术原型规则）：新增 §1.6，记录 0.3.0 可接受美术效果的技术路径与验收基线（程序化几何/材质区间、比例基准、角色分段与循环 clip、建筑阶段与预览动态绘制、截图人眼验收），后续 0.3.x 素材沿用。
