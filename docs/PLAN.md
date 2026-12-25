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

- 2026-12-25：0.1.9 经营镜头与全季节验收（按 `docs/plans/0.1.9.md` 完成；r01 返工 R1–R3 后 r02 独立美术评审通过并收尾；版本同步至 `0.1.9`）：
  - 经营镜头：`internal/render/camera.go` 新增 `GameCameraDistance=60`、`GameCameraTarget`、`ResetGame`；目标只读自然地形/水系/自然树快照 `NaturalTrees`，两阶段评分加入 60m 经营镜头画面可见水面占比（seed427 已建村庄保持 `(-5.40,29.60)`、主屋 8.03%、3 屋+农田+30 路格同框；seed512 lake `(-30.40,-25.40)` 水面占比 0.124、seed513 lake `(-5.40,14.60)` 0.164）。正式新局/正式重置用经营镜头，沙盒/标题/无相机老存档保持旧默认 84m，有相机存档优先还原；落子、时间、窗口变化不移动镜头；`GroundPoint` 与缩放范围 28–330 不变。`internal/mapgen/generate.go` 仅新增 `Map.NaturalTrees` 只读快照，不改自然物输出。
  - 调色与季节光照：保留既有单层 `postWGSL` 系数（测试专用 `SetPostGradeEnabled` 开关，正式默认开启；季节过渡仍旧/新原图合成后一次调色）；`internal/environment/lighting.go` 新增夏/初秋/深秋光照基调，春/初冬/深冬保持原值，未改季节素材/地表色/玩法规则参数。`renderer` 增加资源计数与 resize 时立即关闭过期 transition targets 的日志/诊断（`resource_stats.go`）。
  - 评审返工与证据：r02 新建 `.shots/art/0.1.9/r02/` 与 `r02.tar.gz`（git 忽略；before 60 / after 60 + 调色 18 + 镜头探针/农场/五时刻补图；day/seasons/resize/practice 四组 41 帧 + 4 联系表）；补齐 `compare/final.png` 实际经营镜头三列与 `final-legacy.png`、`camera-presets-513.png`、`farm-seasons.png`、`times.png`、`grade.png`（build-menu/settings/transition-mid）、性能三版本 42 轮帧路线 + 6 轮消融 + CPU reruns、LOD/三角形/批次、digest 五组摘要一致、60 帧两遍对齐 0 警告、旧存档重建日志；`TestFormalGamePracticeFlow` 修复为固定 seed427 + 真实平移/缩放下 10/10 通过；全量 `go tool nsgo test ./...` **155 passed, 0 failed, 23 skipped**，`nsgo check`/`game check`/`game project check`/`artcompare`/`artevidence`/`git diff --check` 全绿；`game.yaml`/`nsgo.yaml` 升至 `0.1.9`。
  - 性能结论（不写成“全部在预算内”）：相对 0.1.8 四场景 P50/P95 与 CPU 全部在单版预算内（forest P95 -10.85%、CPU Generate 重跑 -9.6%）；**0.1.9 通过，forest 累计 P95 相对 0.1.4 超预算（10.545→13.038ms，+23.64% > +15%），已由评审书面豁免，后续需做不改已通过视觉的降级或重新确认预算**（根因是 0.1.8 同路线已 +38.7%；0.1.9 无新增批次/通道/LOD 实例变化）。作为待还性能债，须在 0.2.0 开工前或 `0.1.9-2` 中做性能专项并补回归数据。其他限制：真实 GPU 设备丢失无法在 nsgotest 触发（用 resize 关闭/重建目标计数与日志验证）；建造菜单现有半透明弹窗 max 8/255 世界透出差已记录；`.shots/`、`docs/refs/` 未跟踪参考图与并行 `0.1.9-2` 草稿未提交。

- 2026-12-25：0.1.8 木屋与栅栏造型（按 `docs/plans/0.1.8.md` 完成；r01 独立美术评审通过并收尾；版本同步至 `0.1.8`）：
  - 评审确认默认：C 局部米白灰泥+露木框（`FacadePlaster`，新材质标签 `matPlaster=0.28`，保留深木柱梁门窗框与冷灰石基；`matWood=0.20`、`matPane=0.36`）、减段分层茅草（`RoofLayered`：草束 88/352→56/168、草簇 48/288→24/96、屋脊 7/28→7/16、绳结 4/9→4/4、屋脊草带 116/464→72/216、侧棚 60/180→40/112 列与 15/75→12/48 折、檐须 4→3；保留弯脊/厚檐/三层搭接/alpha 编码）、浅木单根略粗横梁（`FenceLight`：柱距 1.24/0.66→1.56/0.86m，LOD0 石墩/顶帽/斜撑/门闩小件；旧双/三横栏与 1.24/0.66 保留为 `FenceOriginal` 对照）。A 深木、B 浅暖木板、旧屋顶与旧栅栏经 `Renderer.SetYardStyle` 测试入口保留为评审对照样式；正式游戏路径不切换到这些实验样式。
  - 立面/材质与着色：`internal/buildmesh/{style.go,structures.go,cottage_details.go,thatch.go,fence.go,structure_primitives.go}`、`internal/render/{yardstyle.go,renderer.go,resources.go,contact.go,shaders.go,lod.go}`；`propsWGSL` 仅 `in.yard>0.5` 内新增灰泥分支并弱化草丝/木纹/石基细噪声（自然物/农田不动）；`FencePostPositionsStyled` 与院落地块、农田围栏、接触影、柱影共用同一栅栏样式；95/72px LOD 阈值、批次数量、阴影参数/通道未动；生活道具盘点后确认既有前/侧面已满，试做后墙柴堆不可见已撤回，不新增道具/批次/包络占用。
  - 几何与回归：同村 5 院 LOD1 42,603→32,988（−22.6%）、LOD0 160,088→83,676（−47.7%）；单院 LOD0 38,619→20,164；主院围栏柱 32/60→26/46；无新增批次（`valley.yards` 1 + 农田围栏 1 + 麦簇 3 = 5 custom batches）；`internal/build`、`internal/mapgen`、`internal/environment` 零 diff；新增材质/样式/包络/门柱/LOD 回归测试与 `art_018_test.go`/`art_018m_test.go` 夹具；`scripts/artevidence` 增补 0.1.8 配方与通用 extra_scene/metrics/no_hud/tar 支持，不改 0.1.6/0.1.7 旧证据。
  - 证据与性能：`.shots/art/0.1.8/r01/` 与 `r01.tar.gz`（git 忽略；before 45 / after 57、30 额外场景（18 共享 + 12 candidate-only）、4 组 31 帧 motion，真实拒收 19 次；两遍对齐 45 帧 0 告警、五组确定性摘要一致）；帧路线 forest p50 +1.46%/p95 −10.36%、village p50 −0.55%/p95 −4.95%；额外 Generate 中位 +4.04%、落子均在预算内；全量 `go tool nsgo test ./...` **148 passed, 0 failed, 17 skipped**，`nsgo check`/`game check`/`game project check`/`artcompare`/`artevidence`/`git diff --check` 全绿；`game.yaml`/`nsgo.yaml` 升至 `0.1.8`。已知限制：运动帧为 GPU surface no-hud 直读（已获评审接受），背光单屋画面偏小；`compare/overview-25.png` 是候选五时刻矩阵、`compare/gate-lod.png` 为门三态 before/after（两档门柱证据在 `compare/lod.png`、motion zoom 与 METRICS018 日志）；首轮性能/运动失败记录保留在证据 `logs/`。当前 HEAD 曾含独立文档提交 `b3221bf`（0.1.9 计划），不属 0.1.8 画面改动。

- 2026-12-25：0.1.7 院落、农田与土路（按 `docs/plans/0.1.7.md` 完成；第 1 次确认选择方案 C，r02 R1–R3 返工后 r03 独立美术评审通过并收尾；版本同步至 `0.1.7`）：
  - 计划外提交说明：候选 HEAD `24f320a`（`feat: 标题启动增加静态背景兜底并在首帧渲染后淡入实时山谷`）不属于 0.1.7 计划范围，是此前已落入主线的独立改动；本版未修改其内容，按历史保留并在索引与本记录明确列出，不静默并入 0.1.7。0.1.8 以 0.1.7 收尾提交为基线。
  - 院门与院落 C：新增共享 `internal/build/yardgate.go`（`YardGate`/`YardGateInfo` 与 `YardGateWidth=1.10`，统一 LOD0/LOD1 栅栏门端点、门柱与接触/柱影、路径终点方向 `gate.Inward` 与门口接缝）；`internal/mapgen/overlay_yard.go` 在院内绘制低对比磨损地色、墙基土圈、门前踩踏与房门到院门内侧的淡磨损短径，`YardGatePath` 与 `build.YardGate` 同源；`overlay_props.go` 按 C 分区疏草（非花杂草总量 ≤ 旧约一半，门/短径/远离栅栏无高草穗，靠栅栏留零星草），院外自然物顺序/坐标/颜色不变；全量与增量共用 `base → yard/farm → tuft shadows → roads/gate seams` 绘制顺序并逐字节一致。新增 `TestMainVillage38CellMultiHutYardPathOK` 等回归。
  - 道路接缝与农田：`overlay_road.go` 仅在已有道路格紧贴院门时于这些已有格内叠加对齐门槛磨损（`ActiveGateSeams` 与绘制同源，不新增道路格/闭环/并行小径）；`overlay_farm.go` 春季暖湿棕土、垄沟与成行嫩苗，`farmRowBasis(st.Seed)` 统一地面垄沟与麦簇行向，六季田色与密度校准；地块/院落/门位/短径/接缝纳入 `computeAlbedoTileSigs`。
  - 评审返工 R1–R3（r02→r03）：R1 主院短径改用共享门法线并统一夹具/提案；R2 新增 `road-seam` 未贴门/仅贴栅栏/贴门已有道路格三场景与门位/两档门柱/接缝日志；R3 运动组改为真实 750ms 季节过渡、HUD 外世界区域变化断言与真实两读稳定拒收（`motion-shadow.log` 记录 17 次拒收/23 帧，不再硬编码 0），`gate` 组拆为两个同会话连续序列；运动帧采用 GPU surface 无 HUD 直读以规避宿主并发窗口遮挡，已作为限制记录。另将 `TestArt017OrderConsistency` 的 Albedo 比较改为真实断言。r03 性能 road 落子 P95 +0.13%（r02 的 65.05ms 未复现）。
  - 证据与收尾：证据包 `.shots/art/0.1.7/r03/` 与 `r03.tar.gz`（git 忽略；before 46 / after 48、21 个额外固定场景、4 组 23 帧运动、两遍对齐 46 帧 0 警告、五组确定性摘要一致）；Generate 中位 +1.74%、Cottage +12.18%、Farm −1.28%、Road +0.37%，帧路线 p50/p95 均在预算内；全量 `go tool nsgo test ./...` **143 passed, 0 failed, 13 skipped**，`nsgo check`/`game check`/`game project check`/`artcompare`/`artevidence`/`git diff --check` 全绿；`game.yaml`/`nsgo.yaml` 升至 `0.1.7`，文档与索引已同步。

- 2026-12-25：0.1.6 林下明暗与方向投影（按 `docs/plans/0.1.6.md` 完成，r01 返工 R1–R3、r02 返工 R4 后 r03 独立美术评审通过并收尾；版本同步至 `0.1.6`）：
  - 三层阴影体系：L1 接触层（`contact.go`，`terrainSurfaceHeight` 三角面贴地补丁，树根/灌石/屋基/院栅 LOD0·田栅 LOD1 柱脚，水线淡出、道路无柱脚）；L2 树荫层（`shade.go`，256² 活树冠遮蔽图、重叠封顶 1.0×26%、地形与草簇线性光同规则、随实例重建）；L3-A 方向投影（世界空间正交覆盖图 + 地形网格等深度接收，主 768² R8 mask + 栏桩 2048² R8 mask，MAX 合成后单次着色；`shadowWGSL` 轮廓扫掠 SDF、`hut.Right` 朝向、柱影独立尺度/强度 0.050m/0.26；晨昏仰角衰减；B 仅完成 API 能力调研，不立项）。
  - 评审返工：R1 弃用高细分地形网格补丁（性能超预算，记录撤回）改世界空间 mask + 地形接收；R2 收窄栏桩影、补丁留白、院栅 LOD 同步重建柱影与接触脚；R3 `perf_frame.go` 默认关闭、测试显式启停采样并加分禁用回归，`VALLEYHAVEN_SHADOW_LAYERS` 移入测试夹具、正式游戏默认全层；修复空栏桩场景（标题背景/森林）post mask 未清导致整片地面染深绿；R4 `shadowMaskBoundsFor` 改完整视锥∩世界盒∩高度区间凸多面体求交、空交集回退全图，越界 UV 归零，新增 77 相机逐地形顶点覆盖与空视锥回归。
  - 取证工具：新增 `scripts/artevidence/`（配方化采集、内容缓存、校验/重试、对齐/确定性/测试/拼图/manifest/tar；`-motion-workers` 分组并发 motion，静态节合并池，align 跟随 workers，tests/digest/compose 并发，compose 内部并行；preset 校验/align 状态/NSGo 统计解析/`Runner` 耗时修复）；`go test ./scripts/artevidence -count=1` 全绿；r03 静态池 124.5s、motion 257.0s、align 86.8s、compose 27.1s。
  - 测试与性能：全量 `go tool nsgo test ./...` **132 passed, 0 failed, 8 skipped**，`nsgo check`/`game check`/`game project check`/`artcompare`/`artevidence`/`git diff --check` 全绿；确定性五组摘要一致、`mapgen/build/environment` 零 diff；两遍对齐 27 帧仅亚像素噪声（max mean_abs 0.0277/255）；性能引用 r02 同机 24 轮：forest P50 8.303 vs 8.289ms（+0.17%）、P95 13.375 vs 13.968ms（−4.25%），village P50 8.205 vs 8.306ms（−1.22%）、P95 11.102 vs 12.974ms（−14.43%），预算通过。证据包保留 `.shots/art/0.1.6/{r03,review-r03,r03.tar.gz}`（git 忽略）；收尾后 0.1.7 以 `r03/after/` 为上一通过版基线。

- 2026-12-24：0.1.5 林窗、树冠与自然材质（按 `docs/plans/0.1.5.md` 完成，r01 返工 R1/R2 后 r02 独立美术评审通过并收尾；版本同步至 `0.1.5`）：
  - 地纹 A：证实并消除 `terrainWGSL` GPU 方向草叶笔触（随位置变化的 `ang` 旋转绝对 `wp`）造成的漩涡/指纹纹路，直接移除该层与第二方向 tuft 笔触，保留 `clump` 低频色漂移、albedo 固定短草纹、`fine/micro`、沙岸与冬季分支；不改草丛数量。
  - 疏密 B：`placeGroundCover` 春季普通草簇用独立稳定哈希 `coverPriority` + 连续权重 `springGrassSiftWeight`（`coverSiftStrength=0.62`）整簇筛除（先按原顺序消费成员随机数再丢弃，避免随机序列漂移），花/穗不进入、`dressBanks` 芦苇保留；全图普通草中心 6774→3766（-44.4%），最终 Tufts 32477（草 27990/花 4095/穗 392）；草坪留白、林缘与岸线受保护。
  - 花群与树冠 C：花束改独立 `layoutHash` 偏心叶瓣/方向/缺口/尺度（花束实例 9442→4095）；`spray` 齿边 6→4 宽窄裂片、`sprayCloud` 核心 + 不等距偏角下垂侧叶团，松树每层高/宽/亮/偏移由 tierHash 错开；叶片 dabs/rim 轻调可单独撤回。两档三角数 3.7–4.0×（`TestDetailedNaturalVariantsQuadrupleDetail` 保持）。
  - LOD 切换修复（评审 R1）：`foliage.go` 用 `canopyRng` 值拷贝隔离骨架随机流与冠层绘制流，`sprayCloud` 侧叶团包络收紧（offset+subR≤~0.90R）；新增 `TestLODCanopyVariantsShareSkeletonAndEnvelope`（六阔叶+松+灌两档木构件逐点一致 + 冠包络/顶高/中心漂移约束）；评审探针实测 #794 进入/退出两侧切换均仅叶缘变化（before 为整块叶团搬移）。
  - 运动取证夹具（评审 R2）：`TestArtMotionRenders` 增加 `motionReadback` 稳定读回协议（两次 1.5s 读回一致且与前两帧不同才收帧）、`TREE_PROBE` 实测像素/实例坐标/状态翻转日志、按物理帧高分档的探针路线（1800px=历史路线，900px=等效路线，其他报错）；53 帧连续运动 md5 全唯一 + 镜像帧分析验证内容与标注一致。
  - 性能与回归：帧间隔采样本轮未复测（r01 M1 Pro 数据沿用：密林 15.482→9.332ms、村庄 16.063→10.718ms，三轮中位，收益主要来自草花实例减少）；确定性 digest（地形/树/灌木/岩石/穗）不变；`go tool nsgo test ./...` **106 passed, 0 failed, 3 skipped**，三项检查通过。证据包 `.shots/art/0.1.5/{r01,r02,review-r02}/`（git 忽略）；0.1.6 以 `r02/after/` 作为上一通过版基线。

- 2026-12-24：0.1.4 春季基线与配色（按 `docs/plans/0.1.4.md` 完成，r02 独立美术评审通过并收尾；版本同步至 `0.1.4`）：
  - 固定美术评审取景：新增 `internal/app/art_test.go`，提供 `art-village / art-wide / art-yard / art-forest / art-bank` 五个 1440×900（2x PNG 2880×1800）固定入口，锁定 seed 427、春季、10:05 暂停、固定相机五元组、固定站点顺序（大棚院小屋/农田/东侧小屋/南侧小屋/30 格土路）与固定动画相位；`scripts/shots.sh` 新增 `art-*` 与 `art` 合集入口，保留原默认 1280×720 WebP 截图路径不变。新增纯 Go 拼图工具 `scripts/artcompare/`（等比最近邻缩放 + 画面外 5×7 点阵标签，支持 `-cols` / 多 `-row`，坏输入非零退出并附单测），用于生成总览与分步对照。
  - 调色 A（草地）：`internal/mapgen/ground.go` 春季草底色板 `cDry/cLight/cMid/cLush/cDeep` 调向 `#A9BC60/#A3B957` 系暖草底；`internal/mapgen/ecology.go` 春季普通草丛实例色收拢为 `#9fb856…`；`internal/assets/meadow.go` 基础与近景两档草簇顶点色 `green (0.88,0.94,0.71)→(0.84,0.90,0.70)`、`hi (1.36,1.20,0.95)→(1.18,1.12,0.88)`（根部 `lo` 保留，根部→尖端渐变保留）。不改随机调用、实例位置与数量。
  - 调色 B（叶/木/水）：春季阔叶转 `#879D3D` 系橄榄绿、松树转 `#497B48` 系冷绿、春季黄绿尖叶收敛，粉白花树保留；`generate.go` 春季林下灌木转 `#536F32` 系（r02 返工按评审 R1 改为暖中绿 `#699636,#608732,#7f9a3e,#678e38,#5c8739` 并复用 `interior` 做 `shade=1-0.16*interior` 的确定性林内压暗，道路右侧采样亮度 A 118 / r01 83 / r02 94）；树干、木栏/院门、茅草与 `internal/render/shaders.go` 未封冻水体同步收敛（湖心深水中位 RGB `[6,115,154]→[47,109,143]`，浅滩降亮收窄，深冬冰面分支未改）。
  - 评审返工与夹具加固（R2）：`art_test.go` 用 `t.Setenv` 作用域覆盖替代裸 `os.Unsetenv`，清空全部宿主覆盖（含漏掉的 `VALLEYHAVEN_RELIEF`、`VALLEYHAVEN_LOADING_PREVIEW`、`VALLEYHAVEN_CAM`、`VALLEYHAVEN_DEMO_*`），锁定并记录五项实际地形参数 `ValleySize=1.000/MountainHeight=28.000/WaterLevel=0.500/ValleyRelief=1.000/ForestDensity=0.500` 与实例数；为 `art-forest`/`art-bank` 增加不依赖颜色的地形/水深/投影/特征数锚点；新增 `TestArtEnvLockClearsHostOverrides`、`TestArtTerrainLockRejectsOverrides`、`TestArtPresetRenders`（真实密林预设 seed 512 参数 `water=0.350 forest=1.300 trees=4096`；换图时通知 `mapTick` 并断言 `stat-trees`）。带 `RELIEF=0.2` 等 hostile 覆盖复验与正常出图地形/实例/机位一致（森林正常 vs 覆盖仅 4 像素 >8 差异，湖 0 像素，属 GPU 微差）。
  - 性能口径（R3）：以 `fe98552` 为美术系列累计起点；同会话同路线实测 `fe98552` vs r02（插桩补丁仅用于临时目录，未进仓库）：密林平均帧间隔 15.151→15.113ms（-0.25%，P95 16.667ms，地图 172.40→173.72ms），村庄 16.085→16.085ms（0%，P95 25.000ms，地图 185.68→188.99ms）；r02 无性能净变化。`9587866→r01` 旧数据保留为不同时段历史对照。
  - 测试与同步：`go tool nsgo test ./...` **102 passed, 0 failed, 2 skipped**（两个按需取景测试未设环境变量时跳过）；`nsgo check`、`game check`、`game project check` 通过；`game.yaml` / `nsgo.yaml` 升至 `0.1.4`。证据包保留在 `.shots/art/0.1.4/{r01,r02}/`（git 忽略；r02 包含 `base-art-fixture.patch`、对照图、R2 回归日志、R3 perf 补丁/脚本与真实预设图/日志）；0.1.5 使用 `r02/after/` 作为上一通过版基线。

- 2026-12-23：标题首页视觉重做（参考 `docs/refs/jm-4-open.png`）：
  - `internal/app/title.go` 改为参考图的启动首页构图：压暗实时山谷背景上居中放置应用图标 logo、较细的奶油金 `Valleyhaven` 标题、金色叶饰/菱形虚线 +「山谷栖居」副标题与两行标语；左下为深青绿半透明金边菜单面板（继续游戏/新游戏/沙盒模式/设置四行，圆角图标块 + 双行文字，主操作暖金圆角条高亮，保留全部 ID、禁用态与继续摘要逻辑），右下角单独「退出游戏」；版式以 1280×720 为基准等比缩放（上限 1.5× 对应 1920×1080）。
  - 查历史确认 `assets/Icon.png` 在 `8bab021` 直接以二进制加入，仓库里没有留下生成它的 Go 源码；因此现将图标几何导出为矢量源文件 `assets/Icon.svg`（圆角纸底、太阳、雪山、双层青绿山体、绿色谷坡与奶油小径，含渐变与投影），并由同一组矢量形状生成首页透明贴纸徽标 `internal/app/title-logo.svg`（去纸底，山峦/太阳/谷地/小径 + 奶油内圈 + 浅鼠尾草外圈 + 柔和投影；通过 `go:embed` 以 138×124 逻辑框展示）。`internal/ui/artwork.go` 仅新增 `TitleFlourish`（叶饰 + 虚线 + 菱形），未使用的 `TitleEmblem` 已移除。
  - `internal/app/wordmark-title.svg` 按参考图重绘为实心字形路径（`viewBox 0 0 900 180`，奶油金渐变字面 + 金边 + 深棕描边 + 柔和投影），替代原先的骨架粗描边字；左字标外侧 `x≈16..77` 与右侧镜像位置加入两组金色叶穗（大叶对 + 两片小叶 + 小碎片，带投影），补上参考图左右花穗；`wordmark.go` 常数同步为 900×180，首页字标节点改为 600×120 逻辑尺寸并对齐参考位置。
  - 调整首页字标/副标题/标语间距、遮罩、菜单面板模糊/金边与禁用行浅鼠尾草色；新增 `TestTitleScreenLayoutFollowsStartupReference` 检查 1280×720 下标题居中、应用图标存在、菜单面板左下位置、字标与面板不重叠和退出游戏右下角；同步更新 `README.md`、`AGENTS.md`；全集 **95 项**测试与检查通过。

- 2026-12-23：新游戏设置页视觉重做（参考 `docs/refs/jm-3-startup.png`）：
  - `internal/app/newgame.go` 改为居中深绿金边面板并整体压暗实时山谷背景：顶部金色六边形山谷徽章 + 金色「新游戏」标题/浅色副标题；灰米色内嵌表单含世界名称/世界种子（带网格图标「随机」按钮）、地形预设标签与五枚带风景插画的预设按钮、浅奶油色地形选项内卡（标签胶囊 + 五档按钮）以及底部居中「返回 / 生成并开始」按钮与右下金色山脊纹饰；原有全部测试 ID、五档语义、覆盖提示与内联报错保持不变。
  - 版式以 1280×720 为基准按窗口等比缩放（上限 1.5×，正好对应 1920×1080 参考尺寸），小窗口只收缩不换行；`internal/ui/artwork.go` 新增 `ValleyCrest`、`PresetArt`（默认山谷/开阔谷地/高山/密林/湖泽）与 `RidgeMotif` 程序化插画，`internal/ui/glyphs.go` 新增方向/返回线性图标。
  - 新增 `TestNewGamePanelLayoutFollowsStartupReference` 检查 1280×720 下卡片居中、尺寸与纵向排布；同步更新 `README.md`、`AGENTS.md`；全集 **94 项**测试与检查通过。

- 2026-12-23：0.1.3 底部工具栏优化（参考 `docs/refs/jm-2-toolbar.png`，按 `docs/plans/0.1.3.md` 实现；当时的存档计划由 0.1.3 顺延为 0.1.4，现见 [0.3.0](plans/0.3.0.md)（原 0.2.0，2026-12-24 顺延）；开局体验顺延为 0.3.1）：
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
