# Valleyhaven 实施计划

Valleyhaven 基于 **NSGo 0.7.0**，从程序化谷地生成器发展为可建造住宅、农田与道路的山谷世界。画面以暖色低多边形斜俯视为基础，让森林衬托村庄、土地体现使用痕迹。下文保留各阶段实施记录，后续排期与验收以[版本计划](plans/README.md)为准。

## 目标画面

参考图的关键要素：

- 斜俯视（类似等轴测）的 3D 视角，画面铺满地形，不见地平线。
- 谷底：明亮的黄绿草地，带大块柔和的色块变化 / 田地纹理；米色土路蜿蜒（参考图特征；当前初始地图不预生成田地或道路，改由沙盒工具人工铺设）。
- 水系：青绿色水面，靠近岸边变浅，岸线有沙地 / 浅草过渡。
- 植被：切面低多边形树（多簇树冠 + 可见树干分叉的阔叶树 + 分层针叶团与尖顶的松树），黄绿 / 金黄 / 橙黄色混合成林；切面灌木、草丛、金黄草穗、三花小花束与浅色石灰岩巨石点缀。
- 山体：地图四周抬升成高耸山脊，形成封闭盆地；山体是浅灰 / 白色岩石或雪顶，陡坡上有层状岩石感。
- 光照：上午暖阳，主光从左上照向右下，环境光偏暖，柔和阴影，远处带一点空气透视。

## 技术路线

- 初始化：`game new` starter 模板，固定 `nsgo` / `nsgo-game` `v0.7.0`；保留模板的设置 / 无障碍 / 本地化基础。
- 生成层：`internal/mapgen` 纯 Go、可确定性复现（同一个 seed 得到同一张图），负责高度场、水分 / 温度、生态分区、水系、植被与岩石布点，以及 3072×3072 地表贴图（预览 1024）与 1024×1024 水体深度图；初始地图不预生成田地与道路，农田由沙盒工具人工铺设。
- 工程分层（2026-12-23 再分层）：根目录只留 `main.go`/`project.go` 与项目配置；代码全部进 `internal/`——`geom`（共享向量类型）、`build`（建设机制：格子/站点/结构、边界多边形、放置校验、院落布局、门朝路、笔刷栅格算法）、`mapgen`（纯自然生成核心 + 把站点写成地图叠加层/重绘地表）、`mesh`（网格底层打包与颜色/RNG）、`assets`（自然素材网格）、`buildmesh`（建筑/院落网格）、`environment`（日夜与季节光照、时钟）、`render`（GPU 渲染器/着色器/地形网格/相机）、`ui`（纸质主题 tokens/按钮/切换/滑杆）、`app`（循环/输入/界面装配/设置/文案嵌入）。规则见 `AGENTS.md`。
- 渲染层：NSGo `gpu.View` + 自定义 WGSL 管线。
  - 地形：高度场生成 192×192 网格，`render3d.Mesh` + 贴图，光照/雾在 `terrainWGSL` 内完成。
  - 水面：水平面 + 深度/岸线贴图，`waterWGSL` 绘制青绿→青蓝→深蓝渐变、浅水波光、细岸线泡沫与稀疏闪光。
  - 植被与岩石：`internal/assets` 生成的原创造型网格（3 种带树干分叉的切面阔叶树、2 种分层针叶团松树、2 种切面灌木、4 种浅色石灰岩巨石、草簇、三花小花束、金黄草穗），通过 `render3d.InstanceBuffer` 实例化渲染。
  - 阴影：地形贴图中烘焙树冠、灌木、岩石的柔和落影与接触暗部；实时主光 + 半球环境光。
- UI 层：暖色纸质面板（对齐参考图 UI 配色），包含种子输入 / 随机 / 生成、五个参数滑杆（山谷开阔度、山体高度、湖泊水位、地形起伏、森林密度）、季节切换、统计条、操作提示和设置菜单。
- 素材：全部运行时网格与贴图由仓库代码生成，无第三方美术资源；参考图只放在 `docs/refs/`，不进入构建。

## 分阶段步骤

### P0 项目初始化（完成）
- [x] 放入 `docs/refs/lk-1..5.webp` 参考图。
- [x] 用 NSGo `v0.7.0` starter 模板初始化项目，固定 `nsgo`/`nsgo-game` v0.7.0。
- [x] `git init`；`game.yaml` 更新为 Valleyhaven 标识与 1440×900 窗口、自定义输入动作。
- [x] 清理模板残留（README、CREDITS、brief、template/store、项目说明）。

### P1 地形生成核心（`internal/mapgen`）（完成）
- [x] 确定性 RNG（SplitMix64）+ 值噪声 / fbm / ridged fbm。
- [x] 谷地形状：中心低平、四周环形高山（方形/径向混合 mask + 域扭曲 + 脊线噪声）；默认 `ValleySize=1` 时中心开阔（谷底约 118 m 宽）、边缘高山；地图 240 m 见方、256×256 高度网格。
- [x] 派生场：高度、坡度、水分、森林潜力、rim、湖泊；湖泊 + 溪流。
- [x] ~~两条蜿蜒土路 + 最多 22 块矩形田块~~（已移除：初始地图不再自动生成田地/道路，全部改为后续人工建造）。
- [x] 布点：阔叶树 / 针叶树（约 3:1）/ 灌木 / 草簇 / 野花 / 高草穗 / 岩石，按坡度、海拔与水分过滤；默认森林密度 0.50× 时约 1600–2000 棵树、约 700–800 岩石（1.0× 约 3700 棵）。
- [x] `Params`（Seed、ValleySize、MountainHeight、WaterLevel、ValleyRelief、ForestDensity、Season）归一化与范围校验。
- 验收：单元测试覆盖确定性（哈希对拍）、边缘高于中心、水域 / 林草 / 岩石统计、布点水面约束；默认生成约 0.35–0.45s（3072 贴图 + 256 网格）。

### P2 3D 渲染基础（完成）
- [x] `game.go` 改为 `gpu.View` + 固定步长 loop；斜俯视相机、拖拽平移 / 右键或 Shift 旋转、滚轮缩放、WASD/QE 键盘控制。
- [x] 自定义相机 / 场景 uniform；地形网格上传与重建；种子 / 参数变化后重建 GPU 资源。
- [x] `render3d.GPUMesh`、`render3d.GPUTexture`、`render3d.InstanceBuffer`；设备重建时 `OnReady` 重新 setup。
- 验收：启动即显示完整谷地；random seed / 季节切换后重新绘制正常；无 GPU 错误；`TestValleyRenders` 像素读取通过。

### P3 水系、天空与光影（完成）
- [x] 水面：深度/岸线贴图驱动的青绿→青蓝→深蓝渐变、浅水波光、细岸线泡沫与稀疏闪光；地形深度遮挡自然形成岸线。
- [x] 地表色彩：草甸、沙岸、岩层、雪顶（及玩家农田麦浪覆盖层），3072 贴图 + 着色器细噪声。
- [x] 暖色主光 + 半球环境光 + 轻微距离雾；背景与启动画面统一为 `#cfe3df`。
- 验收：水体颜色自然，与参考图暖色调协调；像素采样确认非纯色。

### P4 程序化植被与岩石素材（完成）
- [x] `meshgen.go`：切面阔叶树 3 变体（树干分叉 + 多簇叶团）、分层针叶团松树 2 变体（尖顶）、切面灌木 2 变体、石灰岩巨石 4 变体、草簇、三花小花束、金黄草穗；顶点色/面法线烘焙明暗，实例色注入叶色。
- [x] 实例化绘制管线（顶点布局 40 字节 + `InstancedMeshLayout`），按树型 / 变体分组绘制。
- [x] 树冠 / 灌木 / 岩石柔和地面阴影 + 接触 AO 烘焙进地形贴图。
- [x] `CREDITS.md` 说明全部资产为代码生成的原创内容。
- 验收：树林成片、针阔混合、秋色丰富、谷底中心开阔；实例化绘制正常。

### P5 山体与边界（完成）
- [x] 四周高山环：岩层条带 / 裂隙噪声、逐渐抬升的雪线、稀疏高山岩石；默认 `MountainHeight=24`、峰高约 30m。
- [x] 相机默认距离 84、俯仰 0.92 rad、目标点偏向林田交界（-0.25, +0.20 倍世界半宽），默认只框住谷地一角；滚轮可缩放到 330。
- 验收：明确读作被高山封闭的「谷地」而非海岛；左侧/顶部/底部山体可见。

### P6 生成器 UI（完成）
- [x] 沙盒 HUD：顶部状态栏整合品牌、统计、季节和设置，按系统窗口按钮实际占位避让；底部工具栏唤起纸质地形面板，默认收起。
- [x] 种子输入（点击后输入数字，Enter 应用 / Esc 取消）、随机种子、生成按钮。
- [x] 五个参数滑杆（山谷开阔度、山体高度、湖泊水位、地形起伏、森林密度；释放时重建地图）；盛夏 / 初秋 / 深秋切换；重置视角、隐藏界面、设置菜单。
- [x] 中英文文案（`strings/*.yaml`）；保留设置菜单与首次启动无障碍提示。
- 验收：交互测试全部通过；UI 文本无 CJK 削顶；默认窗口下不遮挡主要画面。
- 补充（2026-12-21）：目录重构进 `internal/{mapgen,assets,render,ui,app}`，新增 assets 网格合法性测试与 render 相机测试；全部 15 项测试通过。

### P7 打磨、测试与交付（完成）
- [x] 截图对比参考图，多轮调色（水面色阶改为青绿→青蓝→深蓝并去掉大块白沫、切面叶团与分层松树、阔叶树干分叉、浅色石灰岩巨石、草穗与三花小花束、针叶混生比例）。
- [x] 测试：`go tool nsgo test ./...`（13 项通过）、`go tool nsgo check`、`go tool game check`、`go tool game project check`。
- [x] README、CREDITS、brief、计划进展记录更新；`docs/screenshots/` 加入默认与深秋截图（现仅保留精选 6 张）。
- [x] 本地 git 提交（不 push）。

## 已知限制与后续可做

- 山体贴图在大幅放大时仍偏柔和；可以继续加密岩层细节或加实时方向阴影。
- 窄窗口按可用宽度收起模式标签、统计文案与快捷键；系统窗口按钮占位与全屏切换有布局回归测试。
- 未实现地图导出（PNG / 种子 JSON）和保存预设；如需产出可直接复用 `internal/mapgen`。
- 参考图约 885 格有效陆地、每屏约 20 个树冠宽；当前默认视宽约 98 m ≈ 28 个树冠宽，整张地图 240 m ≈ 68 个树冠宽，后续可继续按参考微调地形/树木比例。
- 全部运行时素材为程序化生成，未接入外部 GLB 素材管线。

## 进度记录

- 2026-12-29：完成 [0.3.1 居民、牲畜、动作、工具与资源素材](plans/0.3.1.md)（已完成；版本 `0.3.1`）：
  - 20 个居民变体 × 28 clip、6 个牲畜模型 × 5 clip、24 件两档工具、29 件物品、8 个资源节点 + 3 个猎物栖息点、8 类库存堆全部落地，并接入标题页「预览素材」的 `residents`/`livestock`/`items`/`nodes` 四类；节点/库存堆支持状态步进、自动循环、暂停与猎物原地/位移，节点按静止包围盒自动取景。
  - 第 15 步真实 GPU 逐项评审（252 张 1280×720 实机图：items 81、livestock 30、nodes 93、residents 48）修复：节点复用的 Natural 树/灌木/草/岩石缺少叶色/材质标记（白树）→ `StateStageMesh.Surface` + `preview.StateSpec.PartTints` 走既有叶/草/石材质；`nodesCameraPreset` 改 2.6×extent、focusY=.5×height 并右移避开 HUD；关闭预览后预览 GPU 资源延迟释放 → `render.Draw` 下一帧释放；酒桶直立窄板桶盖 → 平放 5 边木盖（结构 180 tris、满态 408）；修复 `items/nodes.go` vet 未命名 Vec3 字面量。其余评审项通过（动作/挂点/脚底/状态过渡/库存堆分层）。
  - 验收截图（`TestValleyRenders -target macos` 整窗）：`docs/screenshots/valley-preview-residents.webp`、`valley-preview-livestock.webp`、`valley-preview-items.webp`、`valley-preview-nodes.webp`；原造型对照拼图保留为 `valley-livestock-style.webp`。
  - 预算/性能记录见 ASSETS §4.10：5 组 98 资产场景 tris 上限 3,354/2,170/2,176/3,405/1,752，动态件 27/18/14/14/4，上传槽 28/19/15/15/5；无超预算项；新增 `internal/preview/budget_test.go` 与真实 GPU 的 `internal/artreview/preview_lifecycle_test.go`。
  - 校验：`go tool nsgo test ./...`、`go tool nsgo check`、`go tool game check`、`go tool game project check` 通过；`game.yaml`/`nsgo.yaml` 升至 0.3.1；马/驴/牧羊犬延后至 0.3.6 前，2D 图标延后至 0.3.5。

- 2026-12-28：完成 [0.3.0 资产基准与角色动画原型](plans/0.3.0.md)（已完成；版本 `0.3.0`）：
  - 新建 `docs/ASSETS.md`：素材目录/命名/比例/LOD 预算与硬性动画契约；先落地 0.3.0 样板条目与 0.3.2/0.3.3 建筑全量目录骨架（含必备/预留/可选）。
  - 新建 `internal/animation`（确定性 clip/关键帧、阶段时间线、暂停/跳转/循环）；新建 `internal/character`（12 部件居民、982 tris、`idle`/`walk`/`carry-walk`/`chop` 四 clip 与 actor/mount 姿态合成）；新建 `internal/items`（简陋斧 108 tris、原木 116 tris）；`internal/mesh/shapes.go` 补盒体/收分棱柱/锥体/圆柱/屋面板等公共图元。
  - `internal/buildmesh/sample_assets.go`：大屋 Lv1（5,480 tris/10 阶段件，9.03×7.33×5.51 m）、伐木场（2,186 tris/4 阶段件+2 挂点）、堆放院落（1,740 tris/4 阶段件+2 挂点），含 blueprint/frame/partial/done 阶段时间线。
  - `internal/theme/kit` Bundle 扩展 `Buildings`/`Items`/`Characters` 提供者；valley 填入三座样板建筑、斧/原木、resident-base，proof 自动继承；`Validate` 校验网格/阶段时间线/挂点/至少 4 个 clip 时长。
  - `internal/preview` 新增 `CategorySample` 与 `AnimatedSceneWithTheme`（静态 ground/grass/cottage/tree/log + 1 Actor（右手持斧）+ 3 BuildingSpec，seed 仅抖动布局）；`internal/render` 新增 `preview_anim.go`（网格只上传一次、每帧更新单实例缓冲；auto/idle/walk/carry/chop、build/done、暂停与未知回退、纯函数采样测试）。
  - `internal/app` 标题页「预览素材」新增「角色样板」分类、sample 相机预设、动作/建筑动画两行切换按钮与当前名称显示、中英文文案；退出/切分类复位；补 `preview_test.go` 覆盖状态切换与回归。
  - 验收：定向测试与 `go tool nsgo test ./...`、`nsgo check`、`game check`、`game project check` 通过；macos `TestValleyRenders` 截图确认 sample 分类（完工+chop 截图 `docs/screenshots/valley-preview-sample.webp`，同时实际查看建造中脚手架阶段）；`game.yaml`/`nsgo.yaml` 升至 `0.3.0`。

- 2026-12-28：完成 [0.2.7 代码复杂度与重复测试整理](plans/0.2.7.md)（已完成；版本 `0.2.7`）：
  - A 批：合并 app 测试启动 helper（`fixture_test.go`）、`disableRender(t)` 统一 80 组手写开关、两个 placement 纯用例下沉到 `internal/app/placement`；`camera_019` 去掉多余整机启动，`TestCLIModes...` 拆子测试，mapgen 慢用例公共化并复用只读底图。
  - B 批：时间 env 样本合并表驱动、风场全枚举归 `environment`；`SceneUniform` 布局断言集中到 `scene_uniform_test.go`；`TestPlaceBuildingAndFarm` 289→103 行并删除与 mapgen 下层重复的遍历；`TestFormalGamePracticeFlow` 保留。
  - C 批：`transparent_batch.go` 合并三处透明实例管线初始化；`buildFallingInstances` 285→98 行分阶段且 `TestFallingInstancesDigest` 与重构前逐字节一致；`stepLoop` 178→37 行拆出按键/主题/加载/标题/游戏/镜头 helper，输入优先级与字幕/自动保存路径不变。
  - 测试底图缓存：`Map.Clone` + app 测试只读底图 LRU（可 `VALLEYHAVEN_TEST_MAP_CACHE=0` 关闭），`internal/app` 测试 107.70→55.15s（约 −49%）；`-v` 保留 `[timing]` 日志定位慢流程。
  - 文档：`README.md` 改为面向玩家的游戏介绍，开发/调试内容迁移到 `DEVELOP.md`；`AGENTS.md` 增加 README/DEVELOP 分工规则。
  - 验证：`internal/app` 55.15s、`internal/render` 15.62s、`internal/environment` 0.53s 通过；`go tool nsgo test ./...` 全量 375 passed / 0 failed / 47 skipped（缓存前），缓存后 app/placement/mapgen/render/environment 均通过且 shuffle 验证；`nsgo check`、`game check`、`game project check` 通过；`game.yaml`/`nsgo.yaml` 升至 `0.2.7`。

- 2026-12-28：完成 [0.2.6 主题层](plans/0.2.6.md)（已完成；版本 `0.2.6`）：
  - `internal/theme` 纯数据层：`Palette` 覆盖六季地面、草花、灌木、阔叶、针叶、道路、院地、芦苇、农田、预览色；`theme.UISkin` 与 `ui.ApplySkin` 管理界面语义 token（设置/新游戏命名色板已接入，少量装饰字面量留作后续）；`theme/kit` Bundle 绑定色板、自然物/建筑/农田提供者、四类 WGSL 基源与精确命中一次的材料 patch；`catalog` 只在 `VALLEYHAVEN_THEME_DEV=1` 时把 `proof` 列给设置页。
  - `mapgen.PaintOptions{ThemeID,Palette}` 贯穿所有生成入口；主题 ID/PaletteHash 不进 `Params`/`GeometryKey`，跨主题不复用旧瓦片；`FoliageClass`/`SourceColor` 稳定分类与来源键（花树、秋叶、落物、环境生命、缓存匹配、水摆），proof 把阔叶/针叶重新着色为蓝青仍保持行为。
  - render 从 `activeTheme()` 的 Bundle 取自然物/院栏/桩位/麦子/树冠度量；默认四类 WGSL 原文移入 `theme/kit/material_wgsl.go`，proof 用 `PropsPatches` 改玻璃高光；`preview.SceneWithTheme` 与 previewKey 接入主题。
  - 主题设置键 `valleyhaven.theme.v1`，`VALLEYHAVEN_THEME` 只覆盖本进程；设置页主题入口、后台 `GenerateCancelable` 候选、递增 token 取消/替换、候选 Renderer Setup → persist → 一次换入；失败/取消保留旧图、旧资源、旧设置；切换中显示「正在切换主题」遮罩并可按 Esc 取消。
  - 证据：`.shots/0.2.6/r01/`（切换日志、valley/proof/valley-back 截图、`compare/theme-roundtrip.png`、r01 README 全记录）；默认 `art-village` 对 0.2.5 基线 0 像素差；`r14` 真实 0.2.5 归档同命令 `time_flow/cloudy` mean 8.334→8.335 ms、逐秒 drawcall/triangle 序列一致、max RSS 1.194 GB→1.049 GB；最终 `go tool nsgo test ./...` 366 passed / 0 failed / 47 skipped，`nsgo check`/`game check`/`game project check` 通过。
  - 已知延期：UI 插画提供者（计划内后续项）、设置/新游戏页少量装饰性字面色尚未 token 化、proof 目前只在 props 上有一处材质 patch；GPU 编译失败没有独立故障注入测试。

- 2026-12-24 至 26 日完成[场景美术改造](plans/SCENE-ART.md)（0.1.4–0.1.9，含 0.1.9-2），统一植被、水岸、村庄与六季光照，调整正式游戏的默认取景。

- 2026-12-27：完成 [0.2.5 环境生命与夜色](plans/0.2.5.md)（已完成；版本 `0.2.5`）：
  - `environment/ambient_life.go` 新增 `AmbientLifeAt(seed, worldUS, season, weather)`：复用 `DaylightWindow`/`SolarAt`/`DayFraction`，连续输出黄昏/清晨一小时窗进度、雨夜暖色权重、星月可见度与鸟/蝶/萤活跃度（六季、跨午夜、天气平滑门控）；`VALLEYHAVEN_FAUNA=auto|off|birds|butterflies|fireflies`、`VALLEYHAVEN_NIGHT=auto|off` 开发覆盖。
  - 窗光：`buildmesh` 新增 `matVestibule=0.33`，玻璃/门廊按 8 档稳定院落相位把灯时写入材质 alpha 窄带；`propsWGSL` 每户 15 分钟渐变、一小时窗内错峰（seed 427 三户 7/6/2）、清晨反向熄灭，门廊约 20% 亮度、雨夜偏琥珀，只在湿润覆雪后/距离雾前加线性暖光，无动态光源/泛光。`SceneUniform` 208→224（末尾 `night` vec4）。
  - 环境生物：`render/ambient_life.go` 以 5 m 合并草/花来源（树荫 2.6 m 内排除、清场补选）、4 条固定走廊（首条主湖）、seed+日+3 游戏小时时隙（45 s 机会、30–60 分错开、路线长度/16 m/s → 7.5–8.5 s）、32 点树冠净空路线；三类共用一个透明实例批次（48 B，3×3 网格；鸟翼尖 `abs(corner.y)` 独立抬落、机身固定），上限 12/5、5/2、6/3，标题/加载隐藏全部、建造预览只隐藏蝶+萤（鸟照飞、窗光保留）；阶段统计 `Life*Peak/LifeDrawFrames`。
  - 验收：`compare/night.png`、`compare/fauna-day.png`、8 FPS 运动 `compare/life-motion-8fps.mp4` 与 r02 鸟群 6.0 s `compare/life-motion-r02-8fps.mp4`、星月可见性 `r01/sky/`；定向 `AmbientLife|WindowLight|Fauna|NightSky` 22 passed、render 84 passed / 1 skipped；性能单轮 `time_flow` 春 cloudy p50 8.331→8.187 ms（−1.7%）/ p95 11.201→10.535（−5.9%），夏夜 p50 8.337→8.341（+0.05%）/ p95 11.579→11.103（−4.1%），`life_firefly_peak=5`。
  - 美术评审 r01 8.6/10：窗光、萤火虫、蝴蝶、星空月亮延期通过；r02 修 P2-1 鸟群振翅几何（6 顶点四边形 `corner.y²` 恒 1 → 3×3 顶点网格，翼尖相对固定机身抬落）与 P2-2 建造隐藏规则（`HideLife` 仅蝶/萤；删除整批 early-out），复审通过；版本号 `0.2.4`→`0.2.5`，合并为单一提交。可见星月/流云过月按计划延期（合法俯角内无真实天空）；全量测试、设备重建与 0.2.x 出口检查按用户指示未继续补跑。

- 2026-12-27：完成 [0.2.4 风场与飘落物](plans/0.2.4.md)（已完成；版本 `0.2.4`）：
  - `environment/wind.go` 统一风场：主轴取云影漂移反方向、局地慢偏转 ±10°（3–5 游戏小时）、强度随晴雨 0.34–0.78；16 s 周期 / 6.5 m/s 波前阵风 `WindGustAt/WindEnvelopeAt`。`Wind{auth}` 经 `scene.wind`（`SceneUniform` 208 字节）供 shader 共用；app 开发覆盖 `VALLEYHAVEN_WIND=auto|calm|east|gust`、`VALLEYHAVEN_FALLING=auto|off`。
  - 麦穗、草花、树冠、湖面短波与雨雪漂移同风：草尖先动，树冠慢 0.42 s 回正；树冠按真实树高（`weight` 1.2→8.6 m）与振幅 `0.15*height_scale*(0.85+0.30id)*gust*weight` 摆动（seed 427 晴阵风峰实测冠顶中位 6.9 cm / p90 8.8 cm），针叶减半；雨雪按出生时刻阵风包络漂移，阵风衰减不回退。
  - `render/falling.go` + `assets/crown.go`：春/初秋/深秋季节性落物（粉白花瓣、橙黄落叶），用实测阔叶变体树冠（顶高/外缘半径）与顺风权重在树冠外壳出生；真实景深下自然遮挡，硬上限 32 / 低画质 12 / 雨雪减量；新 instanced 批次在 opaque 后、降水前，清树与建筑/道路增量同步来源/占用。
  - 验收：四格图 `.shots/0.2.4/compare/wind-r03.png`、8 FPS 运动记录 `.shots/0.2.4/r03/motion/wind-motion-8fps.mp4`、落物近景 `.shots/0.2.4/r03/raw/wind-late-leaves.png`、定向测试 `environment` / `app` / render `Wind|Falling|Atmosphere|Precip` **21 passed**、性能 `time_flow` cloudy 基线 `d5f8b82` p50 13.126→13.734 ms（+4.6%）/ p95 21.396→21.118 ms（−1.3%）/ drawcalls 52→53，候选 `falling_peak=4`。详见[计划回填](plans/0.2.4.md)。
  - 美术评审 r02（8.0/10，建议返工）：P2-1 树冠响应、P2-2 落物深度偏置、P2-3 雨雪回退；r03 撤销 0.8 视图空间深度偏置、改用实测树冠外壳出生（真实景深），雨雪改出生时刻包络，树冠振幅抬升；r04 按第二轮评审（8.5/10）把 `height_scale` 改回模型矩阵 Y 轴基向量长度（≈1.0）并把系数 0.055→0.15（哨兵单测用真实 `treeInstanceScale` + `WindEnvelopeAt`），复审 5 s / 8 FPS 运动记录；评审通过后版本号 `0.2.3`→`0.2.4`，按交付规则全量检查通过并合并为单一提交。

- 2026-12-27：完成 [0.2.3 云影、雾气与大气](plans/0.2.3.md)（已完成；版本 `0.2.3`）：
  - `environment/atmosphere.go` 新增纯函数 `AtmosphereAt` 与 `CloudOffsetAt`：复用已采样天气与晴空 `DayShadow`，云量 0.10→0.55 增强、0.65→0.90 退到全阴零，峰值削弱 30% 局部直射光并乘白昼与降水衰减；云影以种子固定方向/相位和 0.6–1.0 m/s 随累计世界时间 float64 推进，跨午夜连续、暂停冻结、跳时/读档复现、切季共享位置。
  - `render` 用 `sceneState` 共享每季光照/降水/大气：`SceneUniform.atmosphere`（`sceneUniformSize=192`）带云影偏移、强度与低地雾强度，`day_shadow.y` 只做额外空气透视门；`commonWGSL` 的 `cloud_shadow_direct`、`low_fog_density` 与 `sky_fog_mix` 统一处理云影、低地雾和远景增量（焦点上限 0.10、湖面约 0.15，保留原 fogStart 距离雾、14 m 边缘带与深冬冰面规则），terrain/props/water 的直射项各乘一次；不写阴影缓存键、不改地图/albedo、不增绘制批次。`Renderer.SetAtmosphereFixture` 仅评审夹具用（零值复现 0.2.2 基线；证据只推进 +15 s 云偏移）。
  - 验收：四格图 `.shots/0.2.3/compare/atmosphere.png`（10:05 多云两云位 / 06:15 晨雾关开）、现场检查 `.shots/0.2.3/logs/atmosphere-check.log`、定向测试 `go test ./internal/environment` 与 render `Atmosphere|Precip|Daylight` **9 passed**、性能 `time_flow` cloudy 单轮基线 `231ff19` p50 8.157 ms / p95 11.536 ms / 52 drawcalls，候选 8.034 / 11.617 / 52（p50 −1.5%、p95 +0.7%）；详见 [计划回填](plans/0.2.3.md#执行者回填)；版本号待评审通过后更新；评审通过后已按交付规则更新版本号到 `0.2.3`，并将 0.2.3 相关提交合并为一个提交。
  - 美术评审 r02（建议返工、暂缓通过，8/10）：P2-1 远景空气透视不再与距离雾取 max，而是 `distance_air = fog + aerial*(1-fog)`（上限 0.52）叠加，spring 0.00082、d=80 m 由 30.29%→34.36%（+4.08 点），d=200 m +3.64 点；P2-2 云影尺度 65→45 m、峰值 22%→30%（场原点随尺度校准），速度与 78/22 细节比不变。新增纯数值/守卫测试 `TestAtmosphereAerialAddsToDistanceFog`、`TestAtmosphereAerialShaderCompositeGuard`，复审定向 **11 passed / 0 failed / 0 skipped**。复审四格图 `.shots/0.2.3/compare/atmosphere-r02.png`（上排 10:05 多云两云位 / 下排 12:00 全景山脊空气透视关开），晨雾证据沿用 `r01`；按评审未重出晨雾、未重跑性能/全量。详见 [r02 返工](plans/0.2.3.md#美术评审返工r02)。

- 2026-12-27：完成 [0.2.2 降水与积雪](plans/0.2.2.md)（已完成；版本 `0.2.2`）：
  - `environment/surface.go` 新增自动地表响应：按最近 6 游戏小时 10 分钟切片的中点实际雨雪强度累计，雨 2 小时湿/雪 6 小时新雪线性衰减、完整窗口归一，非冬季新雪恒 0；仅缓存相邻两个整分钟并按秒插值。`SurfaceSteady`/`ManualSurfaceAt` 与 app 手选快照支持开发覆盖稳态、暂停冻结、前进按时间渐变、回拨重设起点，自动/换局/读档清除手选历史。
  - `render` 的 `SceneUniform.surface` 传入雨强/雪强/湿度/新雪量（`sceneUniformSize=176`，不进阴影缓存键）：地面湿暗约 10% + 克制反光、按朝上法线和低频噪声渐白且深冬降上限；茅草屋顶先白并保留屋脊纹理，水面开放区域生成短命扩散涟漪（初冬衰减、深冬/停雨跳过）；新增单批透明实例化近景雨丝/雪片（固定世界网格、强度与窗口预算、硬限 1000、零降水跳过、暂停转镜头稳定、切季各场景合成一次、加载/预览不画）。
  - 美术评审返工（P2）：湖面涟漪改用连续世界坐标导数、宽度封顶、每轮重选单元内中心/半径（0.20–0.45 m）并只轻扰反光，消除网格接缝与规则大圆圈；雨后草地保持亮度偏深绿、泥土道路加明显深褐湿斑、茅草屋顶加局部干湿变化、岩石加少量冷色反光。复审两图 `.shots/0.2.2/compare/precip-rework.png`（新春季大雨/雨后，原冬季图保留）；定向测试返工后 **7 passed / 0 failed / 0 skipped**，未重跑全量/性能。
  - 验收：四格图 `.shots/0.2.2/compare/precip.png`、复审两图 `.shots/0.2.2/compare/precip-rework.png`、现场检查 `.shots/0.2.2/logs/precip-check.log`、性能 `.shots/0.2.2/perf/`（time_flow 同机大雨单轮：基线 `094065d` p50 8.403 ms / p95 14.086 ms / 52 drawcalls，候选 p50 8.377 ms / p95 13.882 ms / 53 drawcalls，p50 -0.3% / p95 -1.5%）。初版全量 `go tool nsgo test ./...` **289 passed / 0 failed / 31 skipped**；`nsgo check`、`game check`、`game project check` 通过。评审通过后已按交付规则同步版本号至 `0.2.2`，并将 0.2.2 相关提交合并为一个提交。详见 [计划回填](plans/0.2.2.md#执行者回填)。

- 2026-12-27：完成 [0.2.1 天气系统基底](plans/0.2.1.md)（已完成；版本 `0.2.1`）：
  - `environment/weather.go` 新增纯 Go 确定性天气时间线：`WeatherAt(seed, worldUS, season)` 每天 04:00/12:00/20:00 三个锚点 ±1 游戏小时，1 游戏小时 smoothstep 过渡；晴转雨先增云后半段升雨量、雨停先减雨后散云，相邻同类合并，凌晨沿用前日末段，第 0 天午夜为确定稳态；初冬/深冬只出雪且不降雨，其他季节不出雪；`WeatherLocked` 固定覆盖、`WeatherSegments` 供近期历史查询。
  - `ApplyWeather` 叠加在 0.2.0 `LightingAt` 之后且晴天严格返回原值：云量削弱直射光、冷调、增漫射、减淡 `DayShadow`（保留 `ShadowOpacity`/接触阴影与既有阴影缓存键），同步 `Sky`/`FogRate`/`ShadowTint`/`ClearColor`，夜间限制压暗。`render.Draw` 改收 `FrameTime{WorldUS,Seed,WeatherOverride,HasWeatherOverride}`，切季前后季各自求天气光照；素材预览保持固定晴光。
  - app 天气优先级 `VALLEYHAVEN_WEATHER` 开发覆盖 > 沙盒手选 > 自动时间线；非法或当季不可用覆盖记提示回退自动，雪态只在冬季生效并随切出冬季清除手选雪锁，正式局只读，手选不写入存档。HUD 顶栏时钟旁新增天气图标与沙盒面板，中英文 `weather.*` 文案，按降水→明显雾→云量显示。
  - 验收：对照图 `compare/weather.png`、过渡取证、测试日志与性能记录在 `.shots/0.2.1/`。`go tool nsgo test ./...` **280 passed / 0 failed / 29 skipped**；`nsgo check`、`game check`、`game project check` 通过。time_flow 单轮 p95 +19.5% 触发配对三轮：基线中位 p50 8.276 ms / p95 13.864 ms / shadow 182，候选 p50 8.270 ms / p95 13.547 ms / shadow 183（p50 -0.1%、p95 -2.3%）。评审通过后已按交付规则同步版本号至 `0.2.1`，并将 0.2.1 相关提交合并为一个提交。详见 [计划回填](plans/0.2.1.md#执行者回填)。

- 2026-12-27：完成 [0.2.0 环境时间轴与昼夜光照](plans/0.2.0.md)（待美术复评 r02）：
  - `environment.Clock` 以游戏微秒累计世界时间，默认 360 秒/天；app 仅在活动会话播放时推进，HUD 统一整数分钟与每分钟通知；会话存档写入 `worldTimeUS` 并兼容旧 `timeOfDay`，自然跨日/拖动松手一次性标脏。
  - 新增 `DaylightWindow`/`SolarAt` 六季日照轨迹与 `DayShadow` 独立白昼投影权重；渲染每帧按地图季节求一次光照并为切季前后季分别求光，阴影缓存 key 纳入新权重；夜间保留月光照明与接触阴影。
  - 顶栏新增 24 小时时间条（日照区间/日出日落标记/游标），沙盒可拖动跳时且正式局只读；窄窗口隐藏时间条保留时钟与暂停入口。
  - 2026-12-27 评审 r02 修复：上午暖金/正午中性/下午渐暖的时刻权重、统一 `dayFraction` 解决深秋日出日落 HUD/渲染不一致、树冠边缘光随直射光归零并补近景日出日落序列；同时处理 P3 常量单一来源、`SetMinute` 溢出饱和、夜间环境光 +7%，并修复素材预览非键控字面量使 `nsgo check` 通过。
  - 验收：r02 修复后 `go tool nsgo test ./...` **264 passed / 0 failed / 27 skipped**；`nsgo check`、`game check`、`game project check` 均通过。性能同机配对三轮：p50 最大 +0.6%，p95 最大 +12.1%，均达标；固定镜头 12 张六时刻截图、`compare/time-of-day.png`、`compare/shadow-clock.png`、11 帧日落运动与 10 帧近景日出日落边缘光证据见 `.shots/0.2.0/`。版本号待复评通过后按交付规则更新。

- 2026-12-26：完成 [0.1.11 方形山谷扩容、正向视角与更多河湖](plans/0.1.11.md)：
  - 默认镜头偏航转正为 0，正式游戏仍以经营镜头从主湖旁干地开局；沙盒/标题开场保持原来的 84 m 近景取景（不自动看全图），扩展布局允许拉远到最大 360 m，平移边界按当前视口投影计算，画面中心 60% 始终落在地图内（边缘最多 20% 留白）；镜头范围、远裁面、地面拾取射线与阴影覆盖跟随地图半宽扩展，资源预览保持独立。
  - `Params.LayoutVersion` 与 `internal/mapgen/layout.go` 引入 240 m 旧布局 / 480 m 新布局（512 高度网格、4096 地表、2048 水体），`DefaultParams` 保留旧基线，`NewWorldParams` 用于新局与沙盒；`GeometryKey`、噪声缓存、网格/贴图/建造/增量重绘均按布局规格取值，旧布局输出与旧存档保持兼容。
  - 新增 `lakes.go` / `river.go` 可重入水系：主湖 + 小湖共用湖面，主溪 + 小次溪先在临时高度场追踪并检查冲突，再统一初始水面逐条雕刻；候选小湖/溪流通过道路可放置干地连通校验，有限重试失败时回退主湖单溪并记录原因。水面网格顶点携带各溪流流向，旧布局仍保持单湖单溪。
  - GPU 场景 uniform 扩展为 144 字节携带布局（半宽、格数、雾带），边雾与高度纹理采样由图规格动态推导；新增黑色远处细小地被/树的屏幕尺寸剔除，降低全景实例开销。版本升至 `0.1.11`。

- 2026-12-23：标题首页视觉重做（参考 `docs/refs/jm-4-open.png`）：
  - `internal/app/title.go` 改为参考图的启动首页构图：压暗实时山谷背景上居中放置应用图标 logo、较细的奶油金 `Valleyhaven` 标题、金色叶饰/菱形虚线 +「山谷栖居」副标题与两行标语；左下为深青绿半透明金边菜单面板（继续游戏/新游戏/沙盒模式/设置四行，圆角图标块 + 双行文字，主操作暖金圆角条高亮，保留全部 ID、禁用态与继续摘要逻辑），右下角单独「退出游戏」；版式以 1280×720 为基准等比缩放（上限 1.5× 对应 1920×1080）。
  - 查历史确认 `assets/Icon.png` 在 `8bab021` 直接以二进制加入，仓库里没有留下生成它的 Go 源码；因此现将图标几何导出为矢量源文件 `assets/Icon.svg`（圆角纸底、太阳、雪山、双层青绿山体、绿色谷坡与奶油小径，含渐变与投影），并由同一组矢量形状生成首页透明贴纸徽标 `internal/app/title-logo.svg`（去纸底，山峦/太阳/谷地/小径 + 奶油内圈 + 浅鼠尾草外圈 + 柔和投影；通过 `go:embed` 以 138×124 逻辑框展示）。`internal/ui/artwork.go` 仅新增 `TitleFlourish`（叶饰 + 虚线 + 菱形），未使用的 `TitleEmblem` 已移除。
  - `internal/app/wordmark-title.svg` 按参考图重绘为实心字形路径（`viewBox 0 0 900 180`，奶油金渐变字面 + 金边 + 深棕描边 + 柔和投影），替代原先的骨架粗描边字；左字标外侧 `x≈16..77` 与右侧镜像位置加入两组金色叶穗（大叶对 + 两片小叶 + 小碎片，带投影），补上参考图左右花穗；`wordmark.go` 常数同步为 900×180，首页字标节点改为 600×120 逻辑尺寸并对齐参考位置。
  - 调整首页字标/副标题/标语间距、遮罩、菜单面板模糊/金边与禁用行浅鼠尾草色；新增 `TestTitleScreenLayoutFollowsStartupReference` 检查 1280×720 下标题居中、应用图标存在、菜单面板左下位置、字标与面板不重叠和退出游戏右下角；同步更新 `README.md`、`AGENTS.md`；全集 **95 项**测试与检查通过。

- 2026-12-23：新游戏设置页视觉重做（参考 `docs/refs/jm-3-startup.png`）：
  - `internal/app/newgame.go` 改为居中深绿金边面板并整体压暗实时山谷背景：顶部金色六边形山谷徽章 + 金色「新游戏」标题/浅色副标题；灰米色内嵌表单含世界名称/世界种子（带网格图标「随机」按钮）、地形预设标签与五枚带风景插画的预设按钮、浅奶油色地形选项内卡（标签胶囊 + 五档按钮）以及底部居中「返回 / 生成并开始」按钮与右下金色山脊纹饰；原有全部测试 ID、五档语义、覆盖提示与内联报错保持不变。
  - 版式以 1280×720 为基准按窗口等比缩放（上限 1.5×，正好对应 1920×1080 参考尺寸），小窗口只收缩不换行；`internal/ui/artwork.go` 新增 `ValleyCrest`、`PresetArt`（默认山谷/开阔谷地/高山/密林/湖泽）与 `RidgeMotif` 程序化插画，`internal/ui/glyphs.go` 新增方向/返回线性图标。
  - 新增 `TestNewGamePanelLayoutFollowsStartupReference` 检查 1280×720 下卡片居中、尺寸与纵向排布；同步更新 `README.md`、`AGENTS.md`；全集 **94 项**测试与检查通过。

- 2026-12-23：0.1.3 底部工具栏优化（参考 `docs/refs/jm-2-toolbar.png`，按 `docs/plans/0.1.3.md` 实现；当时的存档计划由 0.1.3 顺延为 0.1.4，现见 [0.4.0](plans/0.4.0.md)（原 0.3.0，2026-12-28 顺延；原 0.2.0，2026-12-24 顺延）；开局体验顺延为 0.4.1）：
  - 重做底部工具栏为深绿金边悬浮长条：金色「塑造山谷」主按钮、组合式「建造」按钮、随机山谷（R）、分隔线、重置视角（F）、隐藏界面（H）；金色高亮当前打开的建造入口或激活中的建造工具，窄窗口自动收起标签/键帽。
  - 新增建造选择弹层，锚定在「建造」按钮正上方（弹层中心与按钮中心对齐，底部尖角指向按钮）：标题栏房屋图标/「建造」/副标题/关闭按钮，三张卡片「建筑 / 农田 / 道路」复用 `place-building` / `place-farm` / `place-road` ID；宽度收紧到工具栏约 60–65%，激活卡片金色高亮 + 光晕，点击选择后激活对应工具并关闭弹层；Esc 先关弹层再取消工具，点击地图/打开面板/设置/随机种子收起弹层。
  - 新增 `internal/ui/artwork.go` 程序化 128 格矢量插画：工具栏折叠地图、绿色山谷、房屋、罗盘、眼睛；建造卡片采用对称周正构图重绘茅草屋、等距麦田、等距土路石板；弹层宽度收紧到工具栏的约 60–65%；放置提示条改为深绿金边样式并在弹层打开时隐藏。
  - `game.yaml` / `nsgo.yaml` 升至 `0.1.3`；新增 `TestToolbarDesignAndBuildMenu`、`TestBuildMenuFitsSmallWindow`，旧建造/农田/道路测试适配建造弹层，全集 **93 项**测试与检查通过。

- 2026-12-23：0.1.2.2 设置面板 UI 重做（参考 `docs/refs/jm-1-settings.png` 左侧面板，按 `docs/plans/0.1.2.2.md` 实现）：
  - 去掉右侧预览，重做单个深绿半透明设置面板：顶部居中应用徽标 + 金色「设置」标题与副标题，左侧竖排标签页（音频/画面/操作/语言/辅助功能/其他，金色胶囊选中态），右侧鼠尾草色内容卡片与底部「应用/保存/返回」按钮；新增单色线性图标集 `internal/ui/glyphs.go`。
  - 六个页面按同一风格实现：音频（静音/主音量/音乐/音效/界面/左右平衡/单声道/对话字幕）、画面（窗口模式/分辨率/缩放/画质/整数缩放/帧率上限）、操作（动作重绑/灵敏度/反转/死区/震动/恢复默认按键）、语言（跟随系统/简体中文/English 即时切换）、辅助功能（字幕开关/字幕样式/文字缩放/高对比/减少动态/闪光/色盲）、其他（版本/当前世界/平台与恢复默认设置）。
  - 复用 `gameui.SettingsMenu` 作为持久化、应用目标、按键捕获与首次启动设置后端；滑块拖动不重建面板，松手提交；支持 `[`/`]` 切页、Esc 关闭、返回首页与关闭按钮。
  - `game.yaml` / `nsgo.yaml` 升至 `0.1.2.2`；新增 `TestSettingsScreenLayoutAndTabs`、`TestSettingsPanelControlsPersistAndReset`、`TestSettingsScreenSmallWindowAndScrolling`，全集 **91 项**测试与检查通过。

- 2026-12-23：0.1.2.1 世界命名与随机山谷名（按 `docs/plans/0.1.2.1.md` 实现）：
  - 新增 `internal/app/worldname.go` 与 40 组中英文山谷名（`worldNames.*`），新游戏设置页增加「世界名称」原生输入框：默认随机预设名，可点「随机」换名（不影响种子）或手动输入中英文/数字/空格/标点；预设名随界面语言显示中文或英文，自定义名保留原文。
  - 名称去首尾空白后需 1–20 个 Unicode 字符且不能含换行/控制字符；空名/过长/非法字符显示内联错误并阻止开始；页面上覆盖提示动态显示将生成的世界名；加载层摘要显示世界名，取消/失败保留名称输入。
  - `saveGame` / `saveHeader` 保存 `NameKey`/`NameCustom`；旧正式存档缺少名称时按种子确定性补预设名并回写；首页继续摘要显示世界名。
  - 游戏内顶栏左侧去掉 Valleyhaven 字标与「新游戏」模式标签，改为应用徽标图标 + 当前世界地图名（超长截断，随语言本地化）；沙盒模式显示徽标 +「沙盒模式」；标题首页品牌区不变。
  - 修复新游戏种子输入框聚焦时空闲帧每帧重建卡片导致其他按钮点不动的问题：`handleNewGameSeedKeys` 仅在文本变化或 Enter/Esc 时 bump；新增输入聚焦不重挂载/仍可点击与输入回归测试。
  - `game.yaml` / `nsgo.yaml` 升至 `0.1.2.1`；新增 9 项命名/校验/加载/HUD/旧存档迁移/输入聚焦测试，全集 **88 项**测试与检查通过。

- 2026-12-23：0.1.2 入场加载层（按 `docs/plans/0.1.2.md` 实现）：
  - 点击新游戏「生成并开始」后展示全屏加载层（`internal/app/loading.go`）：中央仅展示应用图标 `assets/Icon.png`（`main.go` 通过 `go:embed` 传入 `Config.IconPNG`），配呼吸缩放、柔和金色光晕、旋转进度环点与金色进度条，不显示品牌字。
  - `mapgen.GenerateFullWithProgress` 提供串行化、单调递增的阶段/进度回调（地形 → 水系 → 植被 → 地表 → 入场），64 块流式地表瓦片驱动细分进度；输出与 `Generate` 逐字节一致。
  - 默认最短展示 1 秒（快生成时在 94%→100% 平滑等待），慢生成不额外等待，完成后约 200ms 淡出进入世界；加载中屏蔽游戏输入、支持取消/Esc 返回设置页且保留种子/预设/分档，失败有内联提示；取消/失败不覆盖已有存档，成功开始淡出时才安装会话并写入 autosave。
  - 加载层改为静态节点树 + `StyleFunc`/`ContentFunc` 响应式更新，Logo 图片只挂载一次、动画仅作用于外层容器，修复图标每帧重建解码导致的闪烁；新增 `VALLEYHAVEN_LOADING_PREVIEW=5s` 开发预览开关（拉长并均匀展示五个阶段）。
  - `game.yaml` / `nsgo.yaml` 升至 `0.1.2`；新增 `TestGenerateProgressReportsMonotonicStages`、`TestLoadingOverlayMinimumDurationAndEntry`、`TestLoadingSlowGenerationDoesNotAddDelay`、`TestLoadingCancelPreservesSetupAndSave`、`TestLoadingFailureReturnsToSetup`，更新异步流程测试、README、AGENTS 与 `docs/plans/`。

- 2026-12-23：0.1.1 新游戏世界设置（按 `docs/plans/0.1.1.md` 实现）：
  - 首页「新游戏」不再直接进图，而是打开一页式设置卡片（`internal/app/newgame.go`）：世界种子默认随机，支持随机按钮与数字输入/退格/Enter/Esc；地形预设五选一（默认山谷、开阔谷地、高山、密林、湖泽）；五项地形（山谷开阔度、山地高度、湖泊水位、地形起伏、森林密度）只给「较少/偏少/适中/较多/偏多」五档选择，不显示滑杆或数值，手动改档会取消预设高亮；默认适中与 `mapgen.DefaultParams()` 地形值一致；已有存档时显示覆盖提示，非法/0 种子内联报错阻止开始。
  - 新游戏固定创建正式游戏世界（`modeGame`、`autosave`、春天 `SeasonSpring`、默认上午时刻、时间自动流逝），沙盒模式仍是首页独立入口且不经过设置页。正式游戏模式隐藏并禁止季节切换/时间暂停/季节面板，继续存档时恢复保存时刻并继续流逝；沙盒保留季节与时间控件。
  - `game.yaml` 与 `nsgo.yaml` 升到 `0.1.1`；新增 `TestNewGameSetupDefaultsAndBack`、`TestNewGameSeedEditingAndValidation`、`TestNewGamePresetsTerrainLevelsAndFlow`、`TestNewGameOverwriteWarningAndResumePlaying`，更新标题/命令行流程测试、`README.md`、`AGENTS.md` 与 `docs/plans/`（0.1.1 标记完成）。

- 2026-12-23：体积整理——删除实际未被界面选中的 `resources/fonts/MiSans-Medium.woff2`（保留 Regular/Semibold/Bold，对应 Normal/Medium/Bold 请求），并将 MiSans 字体接入、设置返回首页与悬停修复合并为单个提交后强推，避免旧字体大对象留在远端历史中。

- 2026-12-23：修复从标题首页/设置返回后地图鼠标拖动和触控板缩放失效：原因是 `title-card` 的 HoverCard 在进入游戏卸载时未清除 `uiHover` 标记，`isUIHovered()` 持续为真从而拦截 `onMouseDown/onWheel/onPinch`。现在 `titleView` 动态卸载时 `cx.Cleanup` 删除 `title-card`，并在 `setTitle`、打开/关闭设置时调用 `clearUIHover()` 清理覆盖层切换遗留状态。新增 `TestHoverStateClearsWhenLeavingTitle` 覆盖标题悬停→进入沙盒→左键拖动平移→滚轮缩放→触控板捏合缩放→设置开关后的悬停状态清理。

- 2026-12-23：设置菜单新增「返回首页」按钮（`settings-home`）：位于设置卡片右上角，点击后关闭设置、补写当前会话存档并调用 `returnToTitle` 回到标题首页，可在首页继续/新游戏/沙盒重开；标题页打开的设置点击则仅关闭设置。新增 `TestSettingsReturnHome`。

- 2026-12-23：调整 MiSans 字重层级，解决界面整体偏粗：
  - 默认正文/标签/工具栏按钮/统计名称/提示条改为 `FontWeightNormal`（MiSans Regular）；数字统计、时钟/FPS、季节按钮、面板标题、首页按钮与滑块数值使用 `FontWeightMedium`（500，CoreText/Web 对应 MiSans Semibold 520）；设置菜单主题字体改为 Regular；不再大面积使用 `Bold`/`Semibold`。
  - 同步刷新 `.shots/valley-title.webp` 与 `.shots/valley.webp` 预览。

- 2026-12-23：界面字体切换为 MiSans + 手绘品牌字：
  - 新增 `resources/fonts/` 原始官方 MiSans Regular/Semibold/Bold WOFF2 与 `MiSans-LICENSE.txt`（未使用的 Medium 文件已移除）（未裁剪/未改字形，遵守许可并在 `CREDITS.md` 注明）；`main.go` 通过 `nsgo.Fonts` 启动注册，根视图与 `valleySettingsTheme` 统一 `FontFamily: "MiSans, sans-serif"`，`TestMain` 在目标渲染测试前注册同一批字体以便截图一致。
  - 首页品牌标题由字体描边改为手绘 SVG 美术字：`internal/app/wordmark.svg`（暖纸卡松绿+金色错位套印）与 `wordmark-light.svg`（顶栏浅色版），`wordmark.go` 嵌入并用 `core.SVGView` 响应式缩放；不再使用衬线系统字体或 Canvas 文字效果。
  - 更新 `README.md`、`CREDITS.md`、`AGENTS.md`；全集 **68 项**测试与检查通过。

- 2026-12-23：应用图标——新增 `assets/Icon.png`（1024×1024 圆角方形，暖纸色渐变底 + 与首页 `ui.Valley` 一致的太阳/雪山/草坡/蜿蜒浅色小径徽标，透明圆角与柔和投影）；NSGo 自动发现 `assets/Icon.png` 并用于 macOS/Windows/Linux/Web/移动端构建，`nsgo build -target macos_arm64` 已生成对应 `AppIcon.icns`。

- 2026-12-23：标题首页、模式会话与存档壳：
  - `internal/app/launch.go` 解析 `--sandbox[=SEED]`、`--game[=SEED]`、`--seed=SEED`、`--save=SLOT`（等号与空格形式，未知参数忽略）；无参数启动进入首页，`--sandbox` 保持旧行为且默认不存档；`--game`/带 `--save` 的沙盒自动保存。
  - `internal/app/title.go` 新增纸质菜单首页（实时山谷背景 + 渐变遮罩、品牌名、副标题与标语、继续游戏/新游戏/沙盒模式/设置/退出游戏）；继续游戏显示存档摘要，无存档时置灰；设置模态可直接从首页打开。首页不向玩家展示任何启动参数/开发提示（CLI 说明只留在源码注释与 README）。
  - `internal/app/savegame.go` 用 `save.NewStorageStore` 持久化命名槽位：保存模式、`mapgen.Params`、玩家 `build.Sites`、时刻/播放状态与相机，地形按种子重建；新游戏默认槽 `autosave`，界面返回首页后再继续可完整恢复落子、时间、相机与模式。所有落子/全量重生成/季节切换/暂停时间触发 0.6s 防抖自动存档，退出时 `OnQuit` 补写；缺失或损坏存档回首页显示提示。
  - 标题显示期间隐藏顶栏与 HUD、屏蔽地图鼠标/键盘操作；顶栏模式标签区分「沙盒模式 / 新游戏」。`main.go` 传入 `os.Args[1:]`，`Config.Args` 便于测试直接指定启动参数。
  - 新增 `TestParseLaunchArgs`、`TestTitleScreenAndSessionFlow`、`TestCLIModesAndNamedSaveRoundTrip`、`TestSandboxTitleStartsDefaultSeedAndKeepsNoSave`；`TestValleyRenders` 支持 `VALLEYHAVEN_TITLE=1` 渲染首页预览；全集 **68 项**测试与检查通过。

- 2026-12-23：放大粗糙问题四项修复（继续保留自然素材 LOD 试验）：
  1. **4× MSAA**：`app/view.go` 请求 `SampleCount: 4`；`Renderer.Setup` 按 `dev.Features().MSAA4x` 选 4/1，全部主视图 pipeline（terrain/water/props/shadow/composite）与季节过渡 offscreen target 使用同一采样数，过渡目标启用 ResolveTarget 并在合成 bind group 采样 resolve 纹理；无 MSAA 自动回退单采样。
  2. **重绘树冠 LOD0**：新增 `sprayCloud` 用中心主伞盖 + 3 团偏移圆润叶簇替代“扇区/齿数×2”的细锯齿方案；阔叶 4.5k–5.4k、针叶 4.2k、灌木 2.7k（均约 4×），树冠保持原高宽包络，边缘改为更低频的叶簇波形。
  3. **草花 LOD0**：`GrassTuftDetailedMesh` 22 片弯曲三段收尖叶片 154 面（3.95×），`FlowerDetailedMesh` 弯曲花茎/小叶/穹顶花心/8 外瓣 + 6 内瓣共 384 面（4.0×）；`lod.go` 增加草/花屏幕阈值（15/10、13/9 px）并扩展 LOD 实例槽管理，草穗保持 LOD1。
  4. **地形近景细节**：terrainWGSL 高频 micro 噪声随 `fwidth` 淡出并降幅；初版两组交叉世界空间草叶笔触在空旷草地产生格纹，已改为随低频噪声缓慢转向的单方向各向异性草叶笔触 + 局部稀疏第二方向，按 `fwidth(bladeUV)` 淡出防闪；叶片 shader 降频色斑并压低 dabs 对比；树冠卫星叶簇加大明暗差与偏移形成内部层次。
  5. **小屋院落/围栏 LOD0**：`AppendYardDetailed` 让单院（1–3 小屋）达到 LOD1 的约 3.8× 面数（10.9k→34.6k、30.1k→95.1k）：石基 4 行×2× 石块、墙板 2× 板数+6 段色阶、山墙 24 板条双段、茅草 352 束/侧 + 4 缕檐须 + 288 草簇、屋脊 28 段+9 组绳结+464 步草带、百叶窗/花箱/更多门板、侧棚 180 列+75 折草簇、长凳/花槽加密；`FenceMeshDetailed` 木桩间距 1.24→0.66m、三横栏、石墩、顶帽、交错斜撑与 14 板木门（约 3.4×）。`lod.go` 新增 `selectBuildingLOD`（95/72px，按最大 hut 投影宽度）与 `updateBuildingLOD`，只在近景院子集合变化时重建近/远世界批次，阴影/自然物不动；新增 `TestDetailedYardAndFenceVariants`、`TestBuildingLODChoosesNearYardsWithHysteresis`；全集 **64 项**测试与检查通过。

- 2026-12-23：自然素材近景 LOD 试验（约 4× 面数）：保留 `BroadleafVariants` / `ConiferVariants` / `BushVariants` / `RockVariants` 为 LOD1，新增 `DetailedVariants` 作为 LOD0（`sprayDetail` 扇区与齿数各 ×2：阔叶 4.4k–5.2k、针叶 4.0k、灌木 2.6k；岩石 subdiv2 = 320 面）。`internal/render/lod.go` 按屏幕投影高度 + 滞回选择近景 LOD0（树 260/195 px、灌木 36/25 px、岩石 32/22 px），在原 propLayouts 后追加 LOD0 槽位；`Draw → updateNaturalLOD` 仅在选中集合变化时重建自然物实例槽，草花与阴影 buffer 不变，日志输出 `natural lod updated`。默认全景约 33 棵前景树进入 LOD0，近景截图约 150–190 棵；新增 `TestDetailedNaturalVariantsQuadrupleDetail`、`TestNaturalLODUsesScreenHeightAndHysteresis`、`TestNaturalLODThresholdsForBushAndRock`；全集 62 项测试通过。当前先接入树/灌木/岩石，建筑与草花麦田尚未接入。

- 2026-12-23：麦田风摆调整：原先 `internal/render/resources.go` 中麦丛实例材质 `{X:1,Y:0.20}` 走与草簇相同、整片同相位的风动；现改为 `{X:1,Y:0.25}` 进入 `propsWGSL` 的小强度分支，麦丛以自身位置哈希独立相位/方向，在低频 `0.19/0.31/0.43` 节奏下做稀有度门控的稀疏慢摆——多数麦丛几乎不动，少数各自轻晃，不形成整片波浪。自然草簇/花丛/草穗保留原有轻微风动，麦叶透光/逆光着色不变；同步更新 `shaders.go` 注释、`README.md` 与 `docs/GRAPHICS.md`。

- 2026-12-23：农田麦田素材与四阶段设计（参考 `docs/refs/jm-2-wheat.png` 的初秋收获效果）：
  - 新增 `build.CropStage`（`CropGrowing` 生长中 / `CropFull` 大成 / `CropHarvest` 收获 / `CropWithered` 枯萎）；`WheatStageForSeason` 按季节推进：春季绿苗、盛夏青金高秆、初秋金麦收获（默认参考图视角）、深秋稀疏枯秆、初冬/深冬干秆挂霜覆雪。
  - `internal/buildmesh/wheat.go` 生成每阶段 3 种程序化麦丛网格：曲茎双面窄带、窄叶、多排 2 平面羽状麦穗、麦芒；收获期麦丛更高更密（约 1.0–1.35 m）、茎细穗阔且微垂，生长中低矮多叶、枯萎稀疏弯折；全部顶点走叶面光照 + 风摆。
  - `internal/mapgen/overlay_farm.go` 重写麦田地表绘制：阶段调色 + 低频色块/窄垄/斑驳/草缘/围栏边带；`FarmWheat` 改为高密度实例（约 0.34 m 网格，每株带 3 变体与深金/金/淡麦/绿边调色），收获期最密、枯萎期留干斑；`Renderer` 按阶段变体分组上传实例并启用叶面透光/风摆材质。
  - 新增 `TestWheatStagesFollowSeasons`、`TestWheatStagesHaveDistinctHeights`，更新农场测试与文档；渲染验证四阶段与默认初秋农场/组合截图，刷新 `docs/screenshots/valley-farm.webp`/`valley-sites.webp`；视觉复核后将麦丛实例密度调低约三分之一，并把高秆麦田的风摆强度降到 `0.20`（材质 `custom.y` 现作为摆动强度，自然草穗仍为 `1.0`）；全集 59 项测试与检查通过。

- 2026-12-23：按职责拆分过度集中的包，保持行为与确定性输出不变：
  - 新增 `internal/build`：从 `mapgen` 迁出建设领域模型与规则（`GridCell`、`StructureKind/Site/Sites/Structure`、`Cottage`、`BoundaryOptions`、边界多边形平滑/RDP、`World` 放置校验、`ResolveStructure`、院落布局与门朝路规则、站点/边界哈希）；从 `app` 迁出笔刷/栅格/闭合填充算法（`BrushCells`/`StampCells`/`PlacementCell`/`RasterLine`/`RasterRoadLine`/`FillEnclosed`）。`mapgen` 仅保留地图生成与叠加层写入（清理自然物、麦田/土路绘制、`Map.PlaceStructure`/`StructureKey`）。
  - 新增 `internal/geom` 共享 `Vec2/Vec3`；`internal/mapgen` 保留类型别名兼容现有调用；`Params.Sites` / `Map.Structures` 改用 `build` 类型。
  - 新增 `internal/environment`：`render/lighting.go` 迁出为独立时间/季节光照与时钟模块；`renderer.go` 按设备管线、地图资源上传、绘制/转场拆成 `renderer.go`/`resources.go`/`draw.go`。
  - `assets` 再分层：`internal/mesh` 提供网格打包/线性色/RNG/`AppendLimb` 等公共能力；`internal/assets` 只保留自然素材，建筑、茅草、围栏、院落细节移入 `internal/buildmesh`。
  - `app/app.go` 按生成 worker、时间季节、参数种子、主循环、视图、输入拆成 `generation.go`/`time.go`/`params.go`/`loop.go`/`view.go`/`input.go`；测试随包迁移/更新（新增 `build` 院落布局与长边弯曲测试），同步更新 `README.md`、`AGENTS.md`。`nsgo check`/`game check`/`game project check` 与全集测试通过。

- 2026-12-23：开局视觉 P1（地表/岩石/土路调校）：
  - 查实实机画面里的灰色蜿蜒带并非土路，而是 `ground.go` 对谷底小山头/阶地陡边（`cliffAmt`）刷上的灰岩色；现提高坡度阈值并用 `rim` 门控（仅真正山麓/高坡断崖露岩，谷底阶地保持草地，由地形法线和既有层理着色表现起伏），同时压掉灰岩细带。
  - 草地色板整体降饱和、拉开干湿/深浅层次（春季 `cLight/cMid/cLush/cDeep` 与默认/初秋/盛夏同步微调），`terrainWGSL` 细颗粒与草叶笔触略加强；岸边石与岩石实例调成中明度暖灰（去掉泛白/泛粉大石）。
  - 玩家土路 `overlay_road.go` 重绘：蜂蜜棕/赭石暖色三阶、中央踩实亮带 + 边缘湿暗带、砂砾高光与深色石粒，提高中段连续性并收敛外沿灰晕；`roadCoverage`/`roadDirtColor` 仍为纯函数且保持增量重绘与全量生成一致。
  - 验证：`go tool nsgo test ./...` 95 项通过，`nsgo check`/`game check`/`game project check` 通过；对比 seed 427 春/初秋截图与 1024 albedo，灰色蜿蜒带消失、草地更耐看。P2/P3（草花聚类、树冠/岩石造型、接触投影与分布留白）待做。

- 2026-12-23：开局视觉 P2（草花成丛聚类、树冠轮廓随机化、粉/奶油树收敛）：
  - `ecology.go:placeGroundCover` 改为更强的斑块门控（`(0.016+0.78*drift²)*coverFactor`）与更大的簇团（草丛 2–10 株、花簇 8–20 株），花簇按低频 `hue` 噪声选择调色板分组（春：奶油/粉/黄橙/紫蓝四组），相邻花簇同色系成片而非多色碎点；冬季地被稀疏排序与春季 >1000 花簇断言保持通过。
  - 春季花冠：`foliageColor` 混入更大 `grove` 权重（0.48）并按林分带控制，粉色/奶油花冠由近白高饱和调为灰粉/暖奶油色，占比收敛到约 6–7%（seed 427 约 132/2003 棵，成丛出现）；其余季节不受影响。
  - 树冠轮廓：`assets/foliage.go` 扩到 6 种阔叶、4 种针叶变体（高矮/宽窄/层数不同），`sprayCloud` 子叶团的偏移、半径、高度差与明暗差加大；`render/resources.go` 新增按位置哈希的 `treeInstanceScale`（±10% 高、±20% 宽、单轴水平拉伸，LOD0/LOD1 两路实例一致），同一网格不再出现完全相同的轮廓。
  - 验证：`go tool nsgo test ./...` 全通过（含新增 `TestTreeInstanceScaleVariesTreeShape`）、`nsgo check`/`game check`/`game project check` 通过；seed 427 春季截图见 `.shots/p2/spring.webp`。P3（岩石硬朗造型、接触投影与后期）待做。

- 2026-12-23：开局视觉 P3（岩石硬朗造型与材质、接触投影、分布留白、后期调色）：
  - **岩石**：`assets/meshgen.go:rockVariants` 由随机鼓包改为「椭球 + 5 个切面半空间两轮投影」的凿面石块（底面压平微沉），逐面法线保留硬朗折线；顶点色改冷灰（顶部受光、底部潮湿压暗），实例色收敛到 `0.52–0.68` 冷灰；岸边石换冷灰 `0x8e948c` 等。`propsWGSL` 新增 `stone` 材质分支：局部坐标矿物斑块/细颗粒/层理缝/低处苔藓，深冬仍叠雪帽。新增 `TestRockVariantsHaveChiselledFacets` 验证每个变体至少 3 组共面三角、最宽共面组 ≥4 面。
  - **接触投影**：`resources.go` 树影跟随 `treeInstanceScale` 实际高宽；灌木/岩石投影半径覆盖根部（岩石 0.96×scale、强度 0.24、灌木 0.17）；`shadowWGSL` 加宽并加强根部接触椭圆（`contactR=1.02*rad`、基础接触 ×1.32、拉伸投影 ×1.42），让物体坐进草地。
  - **分布留白**：新增 `clearingField` 共享低频林窗场（阈值 0.58–0.84），谷底空地减少阔叶 80%/针叶 50%/灌木 55%，空地保留点状草花；`placeGroundCover` 按 `clearingField` 与 `Forest` 调整草花密度，花簇改用低频 `hue` 分组的同色系漂移；`overlay_test.go` 的院落清理计数改为按放置前实际位于 `Poly` 内的自然物数量断言（不再假设测试院址内恰好无自然物）。seed 427 春季：树 1808（花冠约 116）、草丛 5.0 万 / 花 9.4 千。
  - **后期调色**：`render` 新增 `postWGSL` 全屏通道与 `postRT` 离屏场景目标（同表面格式/采样数、带深度并配 `ResolveTarget`）；常规帧与季节过渡合成都先画入 `postRT` 再经后处理输出表面：轻降饱和、冷阴影/暖高光分离、0.46 枢轴对比曲线与 8.5% 柔和暗角；尺寸变化重建目标，`postPipe` 不可用时回退直接绘制。`Renderer.Setup` 新增 `postPipe`，资源随 `closeAll` 释放。
  - **验证**：`go tool nsgo test ./...` 97 项通过，`nsgo check`/`game check`/`game project check` 通过；输出 `.shots/p3/{spring,valley,valley-deep-winter,closeup}.webp` 核对春/初秋/深冬与近景。同步更新 `README.md`、`docs/GRAPHICS.md`。

- 2026-12-22：新增「地形起伏」参数（`Params.ValleyRelief`，滑杆 `0.2–1.6×`，默认 `1.0×`），控制谷底小山头、小山坡与阶地状短崖的**数量**而非整体抬升：
  - `ridges.go:valleyLandform` 以 `fbm(u*8.5, v*8.5)` 候选场 + 随起伏倍率下移的阈值决定覆盖范围；两次阈值 `smoothstep` 形成低/高两级平顶台地，1–2 格宽的边缘由坡度着色画成浅灰断崖，台顶仍是草地/树林。
  - 单座起伏高度 0.9–2.85m（远低于 `MountainHeight` 山麓），并避开湖岸 1.0–1.22 岸距、河床（`carveRiver` 仍切过）、山麓 `Rim` 与地图边缘山口。
  - 滑杆接入 `internal/app/panels.go`（第三行森林密度改为整行，新增地形起伏与湖泊水位并排）、`Params.Normalize`/`GeometryKey`、`geometryKeyChanged` 清空手绘站点；新增 `TestValleyReliefControlsInteriorHills`、`TestValleyReliefSliderUpdatesParamAndClearsSites`，并扩展 `TestIncrementalAlbedoReuseMatchesFresh` 覆盖起伏变化（实测复用 22/64 瓦片）；`VALLEYHAVEN_RELIEF` 可用于复现起伏倍率截图。全集 46 项测试与检查通过。

- 2026-12-22：参考 lk 图片做整体比例调整（三步）：
  1. 植被放大且同步尺度：阔叶树网格 7.4–9.2m（原约 4.1–5.2m）、树冠半径 2.05–2.55m、树干加粗；针叶树 9.8–11.2m（原 5.45–6.15m）；灌木几何 ×1.5；阴影高度/半径按新体量同步，布点网格改为固定步长（阔叶 1.72m / 针叶 2.05m / 灌木 1.95m）。
  2. 草屋改为“围栏院子 + 多个小屋”：涂选区域成为院子，`FenceMesh` 沿 `Poly` 围栏，院内按面积/确定性 RNG 散布 1–9 座低矮方形/长方形小屋（约 1.54–1.67m 墙高，茅草/灰石板屋顶，门/侧窗/石基/角柱，最大间带烟囱）；`CottageCellsHeight` 改按最高小屋屋脊计算。
  3. 默认 `ForestDensity` 1.0→0.5，并修复缩放（原网格步长与概率同时按密度缩放导致树量约随密度立方变化；改为固定网格、概率线性乘密度，seed 427 由 3725→1847 棵）；地被改为低频漂移场成片（空处稀疏、漂移带内密草丛；花斑内成片 5–15 株同色花）；灌木改为沿 `Forest` 梯度林缘成带（0.85 林缘 + 0.30 林内厚丛 + 4% 基础）；草丛/花叶几何略放大；相机默认距离 96→84；动态阴影强度调柔（树 0.27→0.22、灌木 0.18→0.14、岩石 0.22→0.18、院子 0.30→0.26）。新增/更新测试 `TestWheelZoomIgnoresReleaseBounce` 不再硬编码 96；全集 44 项测试与检查通过。

- 2026-12-22：地图清理——移除初始地图自动生成的田地与道路：`internal/mapgen` 删除 `Field`/`Path` 类型、`Map.Fields`/`Map.Paths`、`generateFields`/`buildPaths`/`FieldAt`/`PathDistance`、道路 mask 栅格化与对应 albedo 绘制阶段（`renderAlbedo` 只保留草甸/水下/沙岸/岩层/雪顶、玩家农田 `Poly` 覆盖层与草簇接触阴影；`color.go` 删除道路/田块冬季色板；`ridges.go` 不再生成山口小径与碎石带；布点过滤不再检查道路/田地）。初始地图 `Stats.Fields == 0`，农田计数只统计玩家铺设的 `StructureFarm`；参考图风格描述保留，田地与道路后续由人工建造。同步更新 `README.md`、`docs/GRAPHICS.md`、中英文提示文案与测试（移除旧道路/田地测试钩子，改为 `TestGroundCoverHasAllKinds` 与初始无田地断言）；截图改为按需生成到 `.gitignore` 忽略的 `.shots/`（`scripts/shots.sh`），`docs/screenshots/` 仅保留 6 张精选主图（默认、全景、深秋、草屋、围栏麦田、手绘组合），只在意向性视觉/UI 更新时手动替换；全部测试与 `nsgo check`/`game check`/`game project check` 通过。

- 2026-12-22：沙盒底部工具栏新增「建筑」「农田」铺设工具，并把两者在代码上统一为同一套结构模型：`Sites{Structures []StructureSite}` / `StructureSite{Kind, Cells, Seed, Boundary}` / `Structure{Kind, Pos, Cells, Width, Depth, Seed, Boundary, Poly}`，`StructureKind` 只区分 `StructureCottage` 与 `StructureFarm` 的校验规则和素材；应用层共用一个涂选状态（`placeActive/placeKind`）、`finishPaint` 和 `placeStructureSite` 提交路径，渲染层按 `StructureKey(kind)` 分别刷新草屋批次与农田批次。两种工具均参考 `lk-build-1/2.mp4` 使用 1.5 m 模块方块动态涂选 + 连续圆角半透明覆盖层（`cellUnionLoops`/`roundedScreenPath`，软光晕、淡内部网格线、圆角 ghost 与红色阻挡格）。草屋校验 2–80 格、4 连通、地图边界、每格干燥（高于水位 0.10 m）与已有草屋格子不重叠，可覆盖树木/灌木/岩石/农田；`Map.PlaceStructure` 追加 `Structures`，`Renderer` 以 `buildingKey` 只重建草屋与建筑阴影（`textures=false instances=false buildings=true`）。统一用 `BoundaryOptions{Smooth,Organic,CornerCuts,Simplify}` + `StructureKind.DefaultBoundary()` 控制弯曲边界开关（草屋与农田默认开启，可按站点传 `Smooth:false` 保留直角格子边），`StructurePolygonForCells` 经两轮 Chaikin 切角/低幅确定性法线波动/RDP 生成平滑多边形并存入所有 `Structure.Poly`；UI 预览直接投影同一多边形，草屋新增 `CottageMeshCellsBoundary` 沿平滑边界放墙体/台基/木梁带/均匀木柱与任意朝向门窗（屋顶仍按格子分翼），`Smooth:false` 保留原格子版 `CottageMeshCells`；农田校验 2–120 格、4 连通、干燥、避开树/灌木/岩石/建筑/已有农田，`FenceMesh` 改为沿整圈按弧长均匀重采样木桩；`PlaceStructure` 直接把麦浪绘入现有 3072² albedo 的受影响像素并返回脏瓦片，`Renderer.UpdateAlbedoTiles` 只上传脏瓦片并重建 mip 链，`uploadFarmResources` 以独立 `farmKey` 重建围栏与麦穗实例批次（`textures=false instances=false farms=true`）。农田麦穗由 `Map.FarmWheat` 渲染侧按需生成，`m.Tufts` 不再加入农田麦穗；因此放置任何结构都不重排/清除自然素材，季节切换重新生成也保持一致。新增/更新测试：`TestStructureGridAndFarmPolygon`、`TestGenerateWithStructures`、`TestPlaceCottageIncremental`、`TestPlaceFarmIncremental`、`TestPlaceBuildingAndFarm`（真实鼠标涂选 6 格 L 草屋与 11 格缺角农田，验证统一 Structure 结果、无地图替换/无排队 gen/无延迟重生成、自然物统计与坐标不变、水域与重叠拒绝、Esc 与地形滑杆清空）；`keyStep` 保持 32 ms 修复 60 Hz 偶发漏键；`-target macos` 验证统一 `Structures` 下的增量上传日志与草屋/农田/两种圆角涂选预览/组合截图；全集 44 项测试通过。

- 2026-12-22：顶栏统计与季节按钮之间新增 FPS 读数（`fps-stat` / `fps-value`）：在 `gameloop.Loop.FrameTime` 中累计真实帧时长，每满 1 秒计算一次 `frames / elapsed` 并通过 `fpsTick` 信号刷新显示（首秒显示 `--`）；样式复用薄荷绿 12pt 标签 `FPS` + 亮色 14pt 粗体等宽数字，每秒仅刷新一次。窄窗口下 `width<600` 隐藏 FPS，并将品牌文字显示阈值由 675 调到 700 以避免 767px 宽度溢出；新增 `TestFPSObservation` 与 HUD 位置断言，全集 44 项测试通过。

- 2026-12-22：优化塑造山谷滑杆调参卡顿与二次降耗时。分析发现单次完整重生成约 0.5–0.7s（3072² 地表贴图占 0.39–0.47s，地形/布点/水体图约 0.08s），随后整张 GPU 资源重建上传约 0.13–0.17s，每次松手或点滑杆都会同步阻塞主线程。现在改为后台协作式生成 + 分级画质 + 分层复用：
  - 预览/全量两级地表精度：预览 1024² 地表 / 512² 水体（与全量同地形同布点），生成约 0.09–0.12s；松手后在后台生成全量 3072/1024（全量贴图分辨率不降低，主线程不再同步等待），新请求抢占旧任务并通过 `GenerateCancelable` 协作中止；预览 60ms 防抖 + 拖拽中约 220ms 节流，连续拖动也能持续刷新预览；松手全量完成时 `Renderer.updateMap` 按 geometry/surface/prop key 只重传贴图并复用地形/水面网格、实例与阴影 buffer。
  - 全量生成算法优化（保持 3072² 质量）：① 将 4 个平滑低频 fbm 场（nMacro / nMeso / shade / 岩层 band）按 seed 并行预计算为 1024² 缓存场（最多缓存 2 个 seed），3072 像素双线性上采样采样，去掉每像素 8+ 个高频 octave 计算；② `valueNoise` 改用 int32 直接地板取整；③ 高度场网格、坡度网格与 1024² 水体图改为按行并行生成。实测地形类参数完整生成从 0.50–0.60s 降到约 0.33–0.35s（预热 seed；冷 seed ~0.35s），预览约 0.09–0.12s；新旧 3072 截图 PSNR ≈ 74dB，肉眼与细节无可辨差异。
  - 森林密度改动走 `mapgen.GenerateFromBase` 快速路径：保存布点前 RNG 快照，仅重跑 `placeProps`（约 20–50ms），复用高度场/岸距/albedo/水体图，结果与全量 `Generate` 逐字节一致；渲染层 `geometryKey`/`surfaceKey` 相同、`propKey` 变化时只重建实例与阴影 buffer（约 17ms，实测 `map preview ... generate=79ms (preview)` + `map updated: textures=false instances=true upload=17ms`），松手后的全量请求命中同参数缓存（`generate=0s`，`upload=0s`）。
  - 瓦片化渲染与流式上传（保留 3072² 质量）：`renderAlbedo` 改为 8×8 世界瓦片（30m）独立绘制，主线程收到瓦片后通过 `WriteTextureRegion` 直接写入待提交 GPU 纹理，生成与上传重叠；结果提交时 `promoteStream` 只生成并上传 mip 1..N，再原子替换 albedo 纹理。`Renderer.updateMap` 按 geometry/surface/prop key 复用其余层；全量 3072² 贴图升级日志从 `map rendered upload≈140–190ms` 降到 `map updated ... upload≈17ms`，初始上传约 96–110ms。
  - 精确脏瓦片复用：每张地图按瓦片计算输入签名（地形网格、条件雪线参数、玩家农田多边形/草簇阴影覆盖），同 seed+season+分辨率的相同输入瓦片直接拷贝旧贴图；测试 `TestIncrementalAlbedoReuseMatchesFresh` 验证复用结果与全新生成逐字节一致。实测连续调地形参数（水/山/谷）时几乎所有瓦片输入都会全局变化（reused 0/64），因此当前主要收益来自流式上传与瓦片并行；未来加入瓦片局部编辑（如局部笔刷/区域水位）时脏瓦片跳过会直接生效。
  - `app` 新增异步滑杆/预览升级测试，`mapgen` 新增预览一致性、取消、`GenerateFromBase` 等价性、瓦片复用/流式回调重建及非整除分辨率回退测试，`render` 新增软件 GPU 流式瓦片回读测试（`TestStreamedAlbedoPromotesToSamePixels`，验证 mip0/mip1 尺寸与 CPU 像素逐字节一致）；review 修复：albedo 纹理改 `Retained:false` 避免 shadow 整图拷贝、修正注释归属、明确流式回调并发契约、支持任意分辨率回退单瓦片；全集 44 项测试通过。

- 2026-12-22：新增日夜循环与顶栏时间开关（`VALLEYHAVEN_TIME` 环境变量可设初始 `HH:MM` 或 `0..1`，`VALLEYHAVEN_TIME_PLAY=0` 可暂停启动）。`render/lighting.go` 计算太阳东升西落/月亮反向弧线、逐时刻主光、环境光、天空雾色、清屏色与阴影色调；日夜与季节（含初冬/深冬）交叉调制，日出日落为暖橙/粉紫低角度光、夜晚为深蓝月光。高树/灌木/岩石的烘焙方向阴影改为 GPU 动态软阴影（`shadowWGSL` + 实例化椭圆贴地 quad，随主光方向伸缩、随光强淡出），仅保留草簇接触阴影烘焙；水面/冰面按环境光着色，叶片光照改用统一主光/环境光模型。顶栏新增 `toggle-time-play` 时钟按钮（太阳/月亮图标、当前时刻、播放/暂停状态，暂停高亮）；调整顶栏响应式阈值避免与统计栏重叠。新增 `lighting` 光照测试与 `app` 时间流动/开关/环境变量测试；全集 32 项测试通过，新增正午/日落/夜晚 WebP 截图。

- 2026-12-22：新增初冬（`VALLEYHAVEN_SEASON=5` / UI「初冬」）与深冬（`6` / 「深冬」）两档季节，原有四季数值与画面保持不变。初冬：灰白霜地、霜冻草甸与冷灰调树木、降雪山腰、冷灰蓝水面与浅岸薄冰、冷色主光/环境光；深冬：蓝白雪地（风积雪纹/雪窝/闪光点）、蓝灰雪影、雪盖阔叶与铜色残叶、针叶与巨石挂雪、冻结湖面、冷色天光与更浓的冷雾。深冬冰面二次细化：由噪声等值线裂纹改为抖动 Voronoi 角状冰裂（主/次两层，按低频区域与岸距局部显隐，带薄霜晕），冰色随水深渐变并保留冰内柔光；风吹雪改为沿主风向拉伸的条带 + 岸线堆积 + 羽化雪缘，避免云朵状白斑。`render` 场景 uniform 的 `fade.y` 携带季节供着色器分支；新增 ui 冬季叶片图标、中英文文案、`render` 冬季光照参数与 `mapgen`/`app` 测试（含冬季确定性、无野花、地被变稀、树冠积雪、地面亮度与菜单/环境变量选择）；全集 28 项测试通过，新增初冬/深冬/冰湖近景 WebP 截图。

- 2026-12-22：季节切换改为 750ms 交叉淡入（旧/新地图分别渲染到离屏目标，再由全屏合成着色器按 smoothstep 进度混合），不再瞬间跳变；切换完成时输出 `season switch <from> -> <to>: generate=... transition=... total=...` 日志，分别记录生成、过渡和整次切换耗时。

- 2026-12-22：新增春季季节（`VALLEYHAVEN_SEASON=4` / UI 季节面板「春季」）。草甸切为清亮黄绿，阔叶林混入成片粉白花冠与嫩黄绿树梢，针叶略提亮；地被草色更新，花丛成片概率提高到约 3 倍，减少干草穗，岸边高草同步换新绿。原有盛夏 / 初秋 / 深秋数值与画面不变。

- 山溪与山口：以局部水位替代贯穿山坡的水平切槽，默认低地河宽约 2.4 m，源头高出湖面约 10.9 m。外围改为厚薄变化的山脊，按种子预留 1–2 处低鞍部，铺设带碎石的弯曲山径。`Map.Passes` 仅记录出口，尚未实现相邻地图生成、拼接或通行玩法。新增跨种子水流连续性、山口坡度及局部水面网格测试。

- 2026-12-21：对照 `lk-*`、`foundation-*` 调整自然素材。保留纯代码网格，改用分层树冠、错落混林、季节草甸、成片花草与风动；按水线距离生成沙岸与浅滩，增加岸边碎石、高草和水面短波。修复远景山体下露出水面的问题。更新初秋、深秋截图并加入林缘、湖岸近景。新增岸距、地被避让和水面网格回归测试，共 18 项通过。

- 2026-12-21：完成 P0–P7。NSGo v0.7.0 项目初始化；实现 `internal/mapgen`、自定义 WGSL 地形/水/植被管线、程序化低多边形植被与岩石、纸质风格生成器 UI；`nsgo check` / `game check` 无告警。
- 2026-12-21：素材精细化（除地表/田块外）——`internal/assets/meshgen.go` 重写为切面低多边形造型：阔叶树改多簇切面叶团 + 可见树干/分叉，针叶树改分层切面叶团 + 尖顶，灌木改切面叶团，岩石改 4 种浅色石灰岩石块；新增金黄草穗网格并扩展为草/花/穗三类地被；水面色阶与浅水波光、岸线细泡沫重调；阔叶/针叶/秋色色板对齐参考图，针叶混生比例约 3:1，地表与田块未动。
- 2026-12-21：按参考图估算放大有效面积——地图 120 m → 240 m（面积 4×），谷底约 48 m → 118 m 宽（约 6×），高度网格 192→256，地表贴图 2048→3072、水体图 512→1024，树 800→约 4200，田块 11→22；相机拉近到 96 并偏向林田交界，默认呈“地图一角”构图；`internal/mapgen/color.go` 改为地基 → 田块 → 土路 → 阴影多通道绘制以保持 0.4s 生成。15 项测试通过。
