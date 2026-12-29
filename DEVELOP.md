# Valleyhaven 开发与调试指南

> 面向玩家的游戏介绍在 [README.md](README.md)。本文件保留运行、测试、实现细节、目录结构、截图与环境变量等开发向内容；更新开发命令或结构时同步这里，不要写回 README。

## 项目与当前实现

Valleyhaven 是一个基于 **NSGo 0.7.0** 的谷地地形生成器：默认启动进入标题首页（继续游戏 / 新游戏 / 沙盒模式 / 设置 / 退出游戏）；「新游戏」先打开一页式世界设置（世界名称、世界种子、地形预设与五档地形选项；世界名称可随机从 40 个中英文山谷名中抽取，也可自己填写），确认后显示带应用图标 Logo、世界名与生成步骤的加载动画（默认最短 1 秒），随后以春季上午开局并自动保存到 `autosave`，继续游戏直接回到上次的山谷；也支持 `--sandbox`、`--game=种子`、`--save=存档` 启动参数跳过首页直接进入。每个种子和几组参数生成一张被高山环抱的低多边形谷地地图，带有湖泊与溪流、草丛野花、阔叶树与针叶林、岩石及雪线山峰；初始地图只保留自然地形与植被，不预生成田地或道路，这些留给后续人工建造（目前可用建造工具手绘范围铺设程序化茅草屋、围栏麦田，并用 1×1 笔刷拖动修出土路）。`docs/refs/` 下的 `lk-*` 和 `foundation-*` 分别用作色彩、轮廓和植被分布参考。季节包含春季、盛夏、初秋、深秋、初冬与深冬。


**主题（0.2.6）**：表现层支持主题包。主题只改变色板、素材、材质档位与 UI，不进入种子、`Params`、`GeometryKey` 或存档；同一个世界切换主题会保留建筑、农田、道路、时钟与镜头。默认主题 `valley` 的画面与性能保持不变；开发时用 `VALLEYHAVEN_THEME_DEV=1` 后可在设置 → 其他 里选择主题，或用 `VALLEYHAVEN_THEME=<id>` 只覆盖本次进程。`proof` 仅供开发/评审验证，不是正式第二画风。

**玩法素材基准（0.3.0）**：`docs/ASSETS.md` 是资产清单与动画契约来源。`internal/animation` 提供确定性 clip/阶段时间线采样；`internal/character` 提供 12 部件居民模型与 `idle`/`walk`/`carry-walk`/`chop` 四个动作（`Pose(clip, seconds)` 输出局部/actor/挂点变换）；`internal/items` 提供简陋斧/原木；`internal/buildmesh/sample_assets.go` 提供大屋 Lv1、伐木场、堆放院落样板及 blueprint/frame/partial/done 阶段件；`theme/kit.Bundle` 新增 `Buildings`/`Items`/`Characters` 槽位（`valley` 提供、`proof` 继承）。标题页「预览素材」新增「角色样板 / sample」分类：居民动作切换、建筑建造演示/完工展示、树/斧/原木/院落/伐木场/堆放院落同屏预览。简陋斧通过 `ActorAttachment` 绑定右手 `hand_r_tool` 挂点随动作挥动；建筑阶段透明度由预览专用 alpha 混合管线输出（不覆盖正式材质 alpha 编码）；切季/切分类/关闭预览会复位动作与建筑选项，自动模式显示实际采样动作名。动态部件每帧只更新单实例缓冲，不改正式地图/存档/生成。

**居民预览检查点（0.3.1 第 6/7 步之间）**：跑 `go tool nsgo dev`，标题页点「预览素材」→「居民」即可逐项查看 20 个居民变体和 28 个动作：用「上一个/下一个」切换变体或动作，「自动」循环播放当前变体的全部动作，「暂停/继续」冻结或恢复；当前变体与动作名显示在左侧卡片。第 7 步接入 24 件两档工具后，工具附件按当前动作的 tool tag 自动显示：每个 (tool tag, 挂点) 只挂当前主题 Items 顺序里的第一件（当前为简陋档，例如 `chop` 显示简陋斧、`mine` 显示简陋镐），`blacksmith` 同时显示右手铁匠锤与左手钳；例如 `farm-hoe`/`fish`/`hunt-bow`/`milk` 都能直接看到对应工具。第 8 步后 Items 提供者已有 24 件工具 + 29 件物品（53 项）：**工具与物品预览检查点**在标题页「预览素材」→「工具与物品」：固定 `resident-start-a` 持握/背负当前素材，顺序为 24 件工具再 29 件物品（默认 `item-axe-crude`）。用「上一个/下一个」切换素材；「类型」行有「工具 / 物品」快捷跳转，可直接选到第一件普通物品 `item-stick`（或第一件工具 `item-axe-crude`），53 项列表顺序和默认值仍按冻结契约保持 24 工具再 29 物品。工具自动播放对应使用动作（斧=`chop`、弓=`hunt-bow` 等），手持物品播放使用动作（`eat`/`heal`/`bake`），没有专用动作或切到背负时播 `idle`。具有手持+背负两种挂点的物品（除单手持 `item-meal` 外全部物品）显示「手持/背负」切换，默认沿用素材的默认挂载；工具只有单一预设挂点，不显示切换。「自动」始终为当前使用/展示 clip 的循环播放（使用一次型 clip 也会循环），按「自动」可从头重播；「暂停/继续」冻结或恢复。动作名显示当前使用动作；没有专用动作时显示「手持」或「背负」。第 8 步物品的 `ToolTag` 为空，不会自动挂到居民工具动作上，items 预览按选中素材与挂载显式附着；资源节点/库存堆预览已在 0.3.1 第 13/14 步接入（见下）。

**牲畜预览检查点（0.3.1 第 9 步）**：跑 `go tool nsgo dev`，标题页点「预览素材」→「牲畜」即可逐项查看 6 个模型（奶牛/肉牛/羊/猪/母鸡/公鸡，默认奶牛）和各自 5 个动作：牛/羊/猪 `idle`/`walk`/`graze`/`startle`/`rest`，鸡 `idle`/`walk`/`peck`/`startle`/`rest`。用「上一个/下一个」切换物种或动作；切换物种时相机会按体型重新取景（牛 5.4、羊 3.4、猪 3.0、母鸡 1.75、公鸡 1.97，最小距离 1.2），若当前动作在新物种不存在则回到「自动」（例如鸡的 `peck` 不会带到牛上）。「自动」按当前物种的 `ClipOrder` 顺序循环全部 5 个动作；`startle` 为单次，手动选择时会停在末帧稳定姿态，自动序列播完它的时长后继续到 `rest`；「暂停/继续」冻结或恢复 app 时钟与渲染采样。物种与动作名显示在左侧卡片；`walk` 已登记根速度（0.75/0.65/0.60/0.35 m/s），当所选动作含移动循环（或 Auto 动作列表含移动循环）时显示「原地/位移」切换，位移模式下角色沿闭合圆环按 clip 根速度移动并朝切线转向。马/驴/牧羊犬尚未接入（按冻结契约延后到 0.3.6 前）。

**资源节点、猎物与库存堆预览检查点（0.3.1 第 13/14 步）**：跑 `go tool nsgo dev`，标题页点「预览素材」→「资源节点」即可查看 8 个资源节点、3 个猎物栖息点与 8 类库存堆。左侧「分组」可在「资源节点」与「库存堆」间切换；「素材」用「上一个/下一个」逐项切换（每个资产名显示在卡片中），切换资产或分组会重新取景并恢复原地模式。普通资源和库存堆默认循环状态，猎物默认在 full 状态自动轮播动作。固定满态截图可指定 `VALLEYHAVEN_PREVIEW_STATE=full`。资源节点组的资产顺序为阔叶树节点、浆果丛、蘑菇点、草药点、钓鱼点、地表枯枝、碎石堆、蜂巢、兔/鹿/野猪栖息点；「状态」用「上一个/下一个」在 `grow`/`full`/`depleted`/`regrow`（猎物为 `full`/`depleted`/`regrow`）间切换，按「自动」循环节点生命周期（grow→full→depleted→regrow，猎物无 grow），「暂停/继续」冻结或恢复状态与动画。猎物栖息点在状态为 `full` 时额外显示「动作」行，可逐项选择 `idle`/`startle`/`run` 或「自动」循环；选择 `run` 或包含移动循环的「自动」时显示「原地/位移」，位移模式下猎物沿闭合圆环奔跑并朝切线转向。库存堆组按原木堆、木板堆、石块堆、粮袋堆、草料堆、羊毛布匹堆、工具架、酒桶排序；「状态」为 `empty`/`half`/`full` 并可单步查看 `add`/`remove` 过渡，按「自动」按 `add`/`remove` 时长循环空→半满→满→空，暂停冻结。所有节点/库存堆相机按当前资产静止包围盒自动取景（2.6×extent、焦点高度 0.5×height，并向画面右侧留出 HUD 卡片的宽度）并受既有缩放/平移边界约束；节点 idle 循环（蘑菇呼吸、草药摇曳、浮漂起伏、蜂群绕飞）与库存堆分层过渡均由共享状态采样驱动。`nodes` 预览同样支持随机 seed（只更新 seed 演示键，不换当前资产与状态）与季节切换。节点/库存堆的 `VALLEYHAVEN_PREVIEW_CAT=nodes` 可用于截图 harness：第 15 步新增的 `VALLEYHAVEN_PREVIEW_GROUP`/`VALLEYHAVEN_PREVIEW_ASSET`/`VALLEYHAVEN_PREVIEW_STATE`/`VALLEYHAVEN_PREVIEW_MOTION`/`VALLEYHAVEN_PREVIEW_PAUSE` 可直接指定分组、资产、状态与位移/暂停；`VALLEYHAVEN_PREVIEW_ASSET_STEPS`/`VALLEYHAVEN_PREVIEW_ACTION_STEPS` 仍会点击通用的「上一个/下一个」控件。

**0.3.1 预览验收与真实 GPU 检查（第 15 步）**：四张验收图 `docs/screenshots/valley-preview-residents.webp`、`valley-preview-livestock.webp`、`valley-preview-items.webp`、`valley-preview-nodes.webp` 都由上面的 `TestValleyRenders` 从标题页「预览素材」直接抓取 1280×720 整窗画面（不是素材拼图，命令见下）。`internal/preview/budget_test.go` 枚举 5 组共 98 个预览资产并守住 §4.10 记录的 tris/动态件/上传槽上限；`internal/artreview/preview_lifecycle_test.go` 的 `TestPreviewAssetLifecycleKeepsMapCacheAndFreesGPU` 在真实 GPU 上检查动作/状态/暂停不重建、资产/分类/分组切换只重建一次、关闭后下一地图帧释放预览 GPU prop（`PreviewSlots=0`）且不改地图缓存。运行方式：`go tool nsgo test -target macos -run TestPreviewAssetLifecycleKeepsMapCacheAndFreesGPU ./internal/artreview`。当前没有 Go 层的 GPU 资源句柄泄漏计数器；释放结论来自 `closePreview` 对每个预览 prop 调用 `close()` 的路径 + `RenderPerfStats.PreviewSlots=0` + 重复开关槽数不增长，未做 GPU 驱动级分配统计。四张验收图的最终选择：`residents` = `resident-start-a` / `hunt-bow`（480 ms）；`livestock` = `animal-rooster` / `peck`（420 ms）；`items` = `item-axe-upgraded` / 手持（420 ms）；`nodes` = `resource-tree-broadleaf` / `full`（360 ms）；均为 seed 427、春季、`VALLEYHAVEN_PREVIEW_PAUSE=1`。居民一张的抓取示例：

```bash
# 居民：默认居民拉弓狩猎
go tool nsgo test -target macos -run TestValleyRenders \
  -env VALLEYHAVEN_SEED=427 -env VALLEYHAVEN_SEASON=4 -env VALLEYHAVEN_TITLE=1 \
  -env VALLEYHAVEN_PREVIEW=1 -env VALLEYHAVEN_PREVIEW_CAT=residents \
  -env VALLEYHAVEN_PREVIEW_ASSET=resident-start-a -env VALLEYHAVEN_PREVIEW_ACTION=hunt-bow \
  -env VALLEYHAVEN_PREVIEW_ADVANCE_MS=480 -env VALLEYHAVEN_PREVIEW_PAUSE=1 \
  -env VALLEYHAVEN_SHOT=/tmp/preview-residents.png ./internal/artreview
```
其余三张使用同一入口（注意 `-env` 等 nsgo 标志放在包路径之前），分别改 `VALLEYHAVEN_PREVIEW_CAT` 与资产/动作或 `VALLEYHAVEN_PREVIEW_GROUP`/`VALLEYHAVEN_PREVIEW_STATE`；最终选用的资产/动作见 `docs/plans/0.3.1.md` 第 15 步完成记录。

![Valleyhaven 初秋](docs/screenshots/valley.webp)

[沙盒全景](docs/screenshots/valley-overview.webp) · [深秋](docs/screenshots/valley-autumn.webp) · [草屋](docs/screenshots/valley-cottage.webp) · [围栏麦田](docs/screenshots/valley-farm.webp) · [手绘草屋与麦田](docs/screenshots/valley-sites.webp) · [角色样板预览](docs/screenshots/valley-preview-sample.webp)

## 是什么 / 不是什么

- **是**：确定性的程序化自然地形生成（同一 seed 生成完全一致的地图）、实时 3D 渲染（自定义 WGSL 地形/水面/植被着色器）、标题首页与会话存档（新游戏世界设置与 40 个中英文山谷名、继续游戏、沙盒模式、命名存档）、纸质风格游戏 HUD（顶栏显示当前山谷名）、深绿半透明设置面板（左侧竖排标签页 + 鼠尾草色内容卡片）、种子与地形调整、沙盒季节切换与时间控制、手绘范围生成茅草屋与围栏麦田，以及以 1×1 笔刷拖动的毛刺断续土路。
- **不是**：完整的城建经营玩法；没有居民、经济、任务或道路自动规划。新游戏只创建正式游戏世界：固定春季上午开局、时间自动流逝（晨昏变化），不提供手动季节切换，但保留顶栏时钟与暂停按钮；正式游戏 HUD 不显示沙盒地形统计，也不提供「塑造山谷」和「随机山谷」；后续季节随进程变化与玩法规则留待扩展。沙盒模式继续保留手动季节、时间控制与地形编辑工具。建筑目前只有一种模块化草屋类型，农田为不规则围栏麦田，均为纯代码程序化生成。

## 运行

需要 Go 1.27.5 和 NSGo v0.7.0（项目已通过 `go.mod` 固定）。

```sh
go tool nsgo dev                 # 桌面窗口
go tool nsgo dev -target web     # 浏览器

# 启动参数（仅开发/启动器使用，不会显示在游戏界面里）：
go run . --sandbox               # 直接进入沙盒模式（与旧行为一致，默认不存档）
go run . --sandbox=427 --save=my-slot  # 新建/进入命名沙盒存档并自动保存
go run . --game=427              # 直接以默认地形开始新游戏（春季开局，自动保存到 autosave）
go run . --game                  # 直接开始新游戏，随机种子
go run . --save=my-slot          # 读取已有命名存档直接进入；缺失则回首页提示
```
启动参数也接受空格形式（如 `--game 427`、`--save my-slot`、`--seed 99 --sandbox`）。不带参数启动始终显示标题首页。

常用检查：

```sh
go tool nsgo check
go tool game check
go tool nsgo test ./...
```

headless 的 `TestValleyRenders` 位于 `internal/artreview`，会用软件光栅器画一帧（可能需要几十秒）；美术评审场景与性能场景分别在 `internal/artreview`、`internal/perfcheck`，其余逻辑测试不渲染 GPU。

## 操作

| 操作 | 说明 |
| --- | --- |
| 左键 | 平移地图；「建筑」/「农田」下单击放置 2×2 格并拖动圈选，松开生成；「修路」下按住拖动铺设 1×1 土路 |
| 右键拖动 / Shift+左键 | 旋转视角 |
| 滚轮 / 触控板 | 缩放 / 平移 |
| WASD / 方向键 | 平移 |
| Q / E | 旋转 |
| R / Space | 随机种子并重新生成 |
| F | 重置视角 |
| H | 显示/隐藏界面（隐藏后按 H 恢复） |
| O | 设置菜单 |
| Esc | 退出建筑/农田/修路铺设模式或关闭面板 |
| 顶栏季节 / 时钟按钮 | 季节切换仅沙盒模式显示；时钟按钮在所有模式显示，可暂停 / 恢复时间流动（太阳东升西落与光影变化）；正式游戏固定春季，按正常时间流逝并可暂停 |

底部工具栏为深绿金边圆角悬浮工具条，提供「塑造山谷」「建造」「随机山谷 (R)」「重置视角 (F)」「隐藏界面 (H)」：金色「塑造山谷」打开地形设置面板；点「建造」或激活任一建造工具时其按钮金色高亮，并在工具栏上方弹出建造选择卡片（建筑 / 农田 / 道路，带程序化茅草屋、麦田与土路插画；点击卡片激活对应工具并关闭，Esc 先关弹层再取消工具，弹层打开时隐藏放置提示条）。

「建筑」和「农田」共用 **2×2 格笔刷**（3 m × 3 m）。单击可直接放置；按住左键拖动可涂出斜向、L 形、带凹口的多边形，画圈闭合会填满内部。亮边标出笔刷，半透明色块预览最终曲边范围，红色标记障碍。建筑最多 80 格，农田最多 120 格，超限不会截断建造。

「修路」使用 **1×1 格笔刷**（1.5 m × 1.5 m），光标落在当前格内即高亮该格；按住左键一路拖动铺设连续土路，斜向拖动自动补成四邻接阶梯，不填充闭合圈内部。单次最多 600 格，超限整笔拒绝。土路会清除路径格内的树、灌木、岩石、花卉与杂草，但不能穿过水域、已有建筑或已有农田；已有道路可以重描/相交。

建房时若附近（屋中心 15 m 内）已有土路，门会尽量朝向道路一侧：系统会在不越出原院落、不调整房屋位置的合法朝向下旋转整座屋和栅栏门；附近没有路或没有合法朝向时保持原设计。已建成的房屋不会因为后来修路而改变门口或栅栏门位置；以后若需要“必须有路才能建房”，由游戏规则/放置校验控制。

松开左键后，木围栏沿选区和地势延伸。院内布置 1–3 间木板墙茅草屋，留出门前空地，朝主屋开一扇木栅门；农田则种上麦穗。建筑只要求不压到水域或已有建筑；栅栏建成后院内自然散落的树、灌木、碎石和花卉会被清理，非花卉的杂草（草丛与草穗）约保留一半，院外自然物保持原位；地表仍是原有的自然草地颜色与纹理（只去掉被清草簇的烘焙阴影）。农田同样参考建筑：范围内的树、灌木、岩石、花卉和全部杂草会被清除，原有地面铺成麦田并填入麦穗与麦浪；自然素材不再阻碍农田铺设，只要求干燥陆地、不压到已有建筑或已有农田。两者都作为增量叠加层：院落更新草屋网格/实例/阴影并局部重绘受影响的地表瓦片；农田同样清理自然素材、把麦浪绘进受影响地表瓦片并更新围栏与麦穗批次，均不重新生成地图。三种工具放置后保持开启可连续放置，再次点击按钮或按 Esc 退出；无效选区会在提示条说明原因。改变种子或地形类滑杆会清空手绘的建筑、农田与土路，切换季节或森林密度会保留。点「修路」进入铺设模式后直接在地表绘制土路：暖砂色路基带不规则草缘咬口、向外飞散的毛刺土点与磨损断口，连续但不规整，不增加额外模型批次。点「塑造山谷」打开种子与地形面板（山谷开阔度、山体高度、湖泊水位、地形起伏、森林密度五个滑杆）：输入数字后按 Enter 或点「生成」，拖动滑杆时界面保持流畅，停稳约 60ms 后开始后台预览并在拖拽中约每 220ms 更新一次，松手后后台流式生成全量 3072² 精细地图；Esc 取消输入或收起面板。其中「地形起伏」控制谷底小山头、小山坡与阶地状小断崖的数量（0.20×–1.60×，默认 1.00×），越高这类低矮地形越多、越低越开阔平坦，单座起伏始终只有几米高，不会长成第二圈山麓。沙盒模式点顶栏的叶片切换春季、盛夏、初秋、深秋、初冬、深冬；旁边的时钟按钮显示当前时刻与太阳/月亮图标，点击可暂停或恢复时间流动（暂停时按钮带金色高亮与播放三角）。正式游戏模式隐藏季节切换、顶栏地形统计（树木/水域/山峰/田地）以及底栏的「塑造山谷」「随机山谷」，固定春季上午开局并让时间自然流逝，但保留顶栏时钟与暂停/恢复按钮，暂停状态随存档恢复。顶栏时钟旁显示当前天气图标（沙盒点开可选择「自动」或当季天气：晴、少云、多云、阴、小雨/大雨或冬季的小雪/大雪、雾；正式游戏只读）。天气由种子与累计世界时间确定性推导，按 04:00/12:00/20:00 附近的天气段平滑过渡：云量先增再落雨、雨停先减雨再散云，阴雨降低直射光并偏冷、减淡方向投影而保留院落接触暗部，同时改变天空底色、远山雾色与水面反光；雪只在初冬和深冬出现。雨雪还会落到世界上：近景雨丝与湖面扩散涟漪随雨强加密，草地、土路与茅草屋顶吸水变深并在雨停后约 2 游戏小时逐渐转干；雪花缓慢飘落，茅草屋顶先白、缓坡与草地随后，岩石和围栏只在朝上表面少量挂雪，雪停后残雪保留并约 6 游戏小时渐融，院门、土路与农田边界仍可辨。开发覆盖 `VALLEYHAVEN_WEATHER` 使用固定稳态地表（如 `heavy-rain`、`heavy-snow` 可直接复现湿透/积雪画面），沙盒手选从切换时的地表逐渐过渡，暂停时冻结。晴到多云时，一片柔和的云影随累计世界时间缓慢扫过树冠、屋顶、田地和湖面（全阴、雨雪与夜间退场）；日出前到日出后两小时，谷底与湖岸起一层晨雾并随后散开，远处山脊带少量空气透视；这些只改变明暗与雾色，不改道路、院门和田界的可辨性。一阵风由种子与累计世界时间确定风向（与云影漂移同向），阵风约 16 秒一阵、以约 6.5 m/s 扫过地面；麦浪、草尖、树冠、湖面短波、雨雪漂移与飘落的花瓣落叶共用这一风向，草尖先动、树冠滞后约 0.4 秒回正。春季花树飘粉白花瓣，初秋与深秋暖色阔叶树飘橙黄落叶，数量少而有节奏，在真实景深下会被树冠自然遮挡，触地或入水前淡出；`VALLEYHAVEN_WIND`（auto/calm/east/gust）与 `VALLEYHAVEN_FALLING`（auto/off）可在开发与截图中锁定。入夜前后各户小屋的窗玻璃与门内会依次亮起暖黄灯火（日落前后各一小时错开，雨夜略偏琥珀、清晨熄灭）；夏夜草地有零星萤火，春夏日间花丛有蝴蝶，白天鸟群不时沿湖面/林缘/谷地固定走廊掠过山谷。`VALLEYHAVEN_FAUNA`（auto/off/birds/butterflies/fireflies）与 `VALLEYHAVEN_NIGHT`（auto/off）可在开发与截图中锁定；建造工具激活时只淡出近地蝴蝶与萤火，鸟群与窗光照常。可见星空与月亮延期（合法俯角内没有真实天空），夜间仍使用月光照明。`VALLEYHAVEN_WEATHER` 可锁定单一天气（如 `clear`、`cloudy`、`overcast`）供截图复现，非法值记录提示并回退自动；手选仅在当前沙盒会话生效且不写入存档。问号查看操作指南，齿轮打开设置。

首页在压暗的实时山谷背景上居中展示由应用图标画面优化出的透明矢量徽标（`internal/app/title-logo.svg`：由 `assets/Icon.svg` 的山峦/太阳/谷地/小径图案去底，加奶油与浅鼠尾草贴纸描边和投影）、按参考图重绘的奶油金「Valleyhaven」标题（两侧带金色叶穗）、金色叶饰「山谷栖居」副标题与两行标语（参考 `docs/refs/jm-4-open.png`）；左下为深青绿半透明金边菜单面板，包含继续游戏、新游戏、沙盒模式、设置四行（带图标方块与副标题，当前主操作以暖金圆角条高亮），右下角单独放置「退出游戏」。点「新游戏」进入一页式世界设置（居中深绿金边面板 + 金色六边形山谷徽章标题 + 灰米色内嵌表单，版式以 1280×720 为基准并随窗口等比缩放）：世界名称默认从 40 个中英文山谷名随机抽一个，点「随机」可换名，也可自己填写中英文/数字/空格/标点（去首尾空白后 1–20 个字符，不能含换行或控制字符；预设名随界面语言显示中文或英文，自定义名保持原文）；世界种子支持随机或手动输入；地形有默认山谷、开阔谷地、高山、密林、湖泽五个预设；下方五项地形（山谷开阔度、山地高度、湖泊水位、地形起伏、森林密度）不提供滑杆或具体数值，只提供「较少 / 偏少 / 适中 / 较多 / 偏多」五档选择，默认全部适中。已有存档时明确提示将以当前世界名覆盖已有存档；点「生成并开始」后先显示全屏加载动画（应用图标 Logo + 进度动画，按「塑造地形 → 汇聚水系 → 种植植被 → 渲染地表 → 准备入场」展示真实生成进度，默认至少展示 1 秒，完成后约 200ms 淡出入场），生成中可按「取消」或 Esc 返回设置页且不覆盖存档；加载完成才以所选参数创建正式游戏世界（春天、上午开局、时间自动流逝），点「返回」不修改存档。沙盒模式是首页独立入口，直接进入，不经过该设置页，也不写入正式存档。游戏中打开设置后，右上角有「返回首页」按钮，会先保存当前会话再回到首页，可从首页开始新游戏或重新选择模式。新游戏和带 `--save` 的沙盒会自动保存；每次落子、切换季节、应用参数/种子和暂停时间都会触发约 0.6 秒防抖自动存档，退出时再补写一次。存档只保存模式、世界名称、地图参数、玩家站点、时刻和相机，地形按种子确定性重建；缺少名称的旧正式存档读取时按种子补一个确定性预设名并回写。

设置面板采用参考 `docs/refs/jm-1-settings.png` 左侧的深绿半透明圆角面板，不带右侧游戏预览：顶部居中显示应用徽标、「设置」标题与副标题；左侧是图标 + 文字的竖排标签页（音频 / 画面 / 操作 / 语言 / 辅助功能 / 其他），当前页为金色胶囊；右侧鼠尾草色内容卡片内含当前页标题、可滚动控件区、右上角「返回首页」与关闭按钮，以及底部「应用 / 保存 / 返回」按钮。音频页可调整全部静音、主音量、音乐/音效/界面音量、左右平衡、单声道与对话字幕；画面页可调整窗口模式、分辨率、缩放模式、画质、整数缩放与帧率上限；操作页可为四个动作重新绑定按键（点击动作后按键，Esc 取消）、调整灵敏度/反转/死区/震动并恢复默认按键；语言页可切换跟随系统/简体中文/English（立即生效）；辅助功能页包含字幕开关与样式、文字缩放、高对比度、减少动态效果、屏幕震动、减少闪光与色盲模式；其他页显示版本/当前世界/平台信息并提供恢复默认设置。设置修改会即时应用并保存；滑块拖动时只更新读数、松手后写入。`[` / `]` 可切换标签页，Esc 关闭面板。

桌面窗口模式下，顶栏为系统窗口按钮留位，拖动空白处可移动窗口。隐藏 HUD 后仍保留原生按钮的衬底和「显示界面」，全屏模式下按 H 可完全隐藏 HUD。

## 生成内容

- **地形**：新版世界由 `internal/mapgen` 生成 512×512 高度网格（480 m 见方），默认镜头正向取景（偏航 0）；山脊宽窄随位置变化，厚实的山体与低鞍部交替，每个种子有 1–2 个低鞍部山口，`Map.Passes` 记录边界出口位置；初始地图不生成田地、道路或土路贴图，它们留给后续人工建造。旧版 240 m / 256 高度网格通过 `Params.LayoutVersion` 保留，旧存档按原布局与岸线重建；两种布局可在同一进程并存并各自确定性生成。
- **地表绘制**：新版全量 4096×4096（预览 1024×1024）的 sRGB 地形贴图（Alpha 通道标记需要叠加细草纹理的区域），旧布局仍为 3072×3072；逐像素混合草甸、岸线沙地、岩层与雪盖；玩家铺设的农田再把麦浪条纹、修出的土路把断续毛刺土路增量绘制到受影响像素；低频 fbm（宏观/中观/明暗/岩层条带）按 seed 与布局缓存在 1024² 平滑场中并双线性上采样，高频细节仍全分辨率计算；贴图仅烘焙草簇接触暗部，树木、灌木和岩石的投影改由 GPU 动态软阴影实时绘制。
- **水体**：新版 2048×2048（旧版 1024×1024）水体贴图分别存储水深、近岸程度和湖区权重。谷底有一大一小两座共用基础湖面的湖泊，各有独立山溪（主溪较长、次溪短而分开入湖）；生成时先在临时高度场校验溪流不交叉、不切过对方湖盆，再逐溪雕刻进统一水面，并用道路可放置规则验证主湖到小湖存在干地路线，候选失败有限重试后回退主湖单溪。水位滑杆改变湖岸范围，湖盆外的低洼草甸保持干燥。水面网格和地形使用相同的三角剖分，坡度控制急流白沫，每个水面顶点携带所属溪流方向，局部水位决定水深和植被避让。沙岸和岸边高草、碎石按距实际水线的距离生成。
- **植被与岩石**：`internal/assets` 在代码中生成低多边形网格——六种阔叶树（约 7.4–9.8m 高）、四种松树（约 8.6–11.2m 高）、两种灌木、四种用切面凿制的冷灰石灰岩，以及草簇、花丛和金色草穗。阔叶树冠宽约 4.5–5.6m，与草屋院子形成参考图里的树/屋比例；每棵树还按位置哈希获得稳定的高宽随机缩放与单轴水平拉伸，避免重复轮廓。默认森林密度为 **0.50×**（约 1600–2000 棵树），林窗空地会压低树/灌木密度、留下带点状草花的草甸；草丛/花丛按低频漂移与色系分组聚成片，随风轻摆。截至 2026-12-23 的「开局视觉 P1–P3」见 `docs/PLAN.md`。季节切换会改变树叶和草甸的配色。近景 LOD 试验：阔叶树、针叶树、灌木、岩石、草簇、花丛、小屋院子与院围栏提供约 **4× 三角面**的高精度 LOD0 变体（阔叶 4.5k–5.4k、针叶约 4.2k、灌木约 2.7k、岩石 320 面、草簇 154 面、花丛 384 面、单院 1–3 小屋约 3.5 万–9.5 万面）。树冠 LOD0 由四团重叠圆润叶簇构成而非加密锯齿，草叶改为弯曲多段尖叶、花丛增加花瓣/花心/叶片层次；小屋 LOD0 加密石基错缝、木板、山墙、茅草束、屋脊绳结、百叶窗/花箱和更密的围栏木桩/石墩/横栏。按屏幕投影高度在近景自动切换并带滞回；远景（投影高度低于约 68px，带滞回）再切到每棵约 150–200 面的 LOD2 简化树冠（`BroadleafFar`/`ConiferFar`，同高同宽轮廓），避免大图俯视/全景时数千棵千面 LOD1 树把三角形数推高到数百万。主题包必须为 `NaturalSet` 提供与基础变体等数的 `BroadleafFar`/`ConiferFar`。渲染启用 4× MSAA（不支持时自动回退），近景地表补充带 `fwidth` 抗锯齿淡出的单方向世界空间草叶笔触。当前麦田与农田围栏仍用原网格。
- **季节**：春季清亮黄绿并带成片粉白花冠与野花；盛夏浓绿；初秋/深秋逐步转为金黄、橙红与锈色；**初冬**为灰白霜地、冷灰蓝水面与浅岸薄冰，树冠转为冷灰绿、枯草与暗锈色，雪线降至山腰；**深冬**为蓝白积雪谷地、蓝灰雪影、雪盖阔叶与铜色残叶、挂雪针叶、雪帽巨石，湖面冻结成带裂纹与风吹雪斑的冰面，并切换为冷色天光/环境光与雾。
- **后期调色**：场景先渲染到离屏 MSAA 目标，再由全屏 `postWGSL` 叠加轻微的冷阴影/暖高光分离、略降饱和与 S 曲线对比，以及柔和四角暗角；季节过渡合成后同样经过该通道。
- **日夜循环**：世界时间以游戏微秒累计（默认 360 秒一昼夜，现实 1 秒推进 4 分钟，约 10:05 开局），每日从午夜连续推进；太阳东升西落、夜间由月亮沿反向弧线照明。`internal/environment` 的 `Clock`/`SolarAt` 按时刻与季节给出六季日出日落（春/初秋 12h、夏 14h、深秋 11h、初冬 10h、深冬 9h 白昼）与黎明冷粉、上午暖金、正午季节白光、黄昏橙红、夜间蓝灰月光的平滑过渡；渲染每帧只求一次光照，影子随太阳方向/高度变化，夜间淡出方向投影但保留月光与接触阴影。存档保存累计世界时间并兼容旧时分记录；顶栏时钟按钮可暂停/恢复，旁侧 24 小时时间条显示日照区间与游标（沙盒可点击/拖动跳时，正式局只读）。
- **建筑、农田与土路**：三者在模型上统一为 `StructureSite→Structure`，用 `StructureKind`（草屋/农田/土路）区分校验、笔刷和素材；建筑/农田为 2×2 笔刷，土路为 1×1 笔刷，均以 1.5 m 为步长，预览、围栏和麦田共用同一 `Structure.Poly` 机制。默认按世界坐标弯曲长边、平滑阶梯，`Smooth:false` 可保留原格边。建设规则、边界多边形、校验、院落布局、作物阶段与门朝路逻辑集中在 `internal/build`（`yard.go` 按完整屋檐检查边界、坡度和门前空间，屋顶总占地不超过院落面积的 46%，屋檐之间至少留 1.4 m）；`internal/mapgen` 只负责把站点作为叠加层写入地图（清理自然物、绘制麦田与土路）。农田作物按季节分为**生长中 / 大成 / 收获 / 枯萎**四个阶段：春季为低矮鲜绿麦苗，盛夏为高秆青金色麦丛，初秋（参考 `docs/refs/jm-2-wheat.png`）为浓密高大的金麦穗与淡金/麦黄斑块，深秋转入稀疏干枯的褐色麦茬，初冬/深冬保留干秆并挂霜覆雪；每个阶段有三种程序化麦丛网格（曲茎、窄叶、多排羽状麦穗与麦芒）和对应地表底色/配色，`internal/buildmesh/wheat.go` 生成网格，`internal/mapgen/overlay_farm.go` 负责阶段映射、地面绘制与按变体的实例分布，`Renderer` 以叶面透光/逆光材质按变体实例化绘制，麦丛只保留稀疏、缓慢、各自独立的轻微摆动，不形成整片波浪式摇摆。`internal/buildmesh/` 用代码生成错缝石基、带木纹和檐下渐变的竖木板墙、敞开的正门、2×2 木格窗与三层叠草侧棚。双坡顶铺三层暖金茅草，以顶点渐变表现根部阴影和受光草尖，屋脊覆草、绳结压木，门前配石阶、长凳和花槽；`propsWGSL` 对茅草、木、石、绳等材料分别叠加程序化细节，不引入外部贴图。院落按世界坐标合批，逐屋投影。统一入口 `Map.PlaceStructure` 只追加叠加层（草屋清掉院内的树/灌木/岩石/花卉、把非花卉杂草减半；农田清除范围内全部自然素材并填入麦浪；土路清除路径内全部自然素材并在地表绘制毛刺断续土路。三者都把受影响的地表瓦片按原地面配方重绘并返回脏瓦片）。`Renderer` 按 `StructureKey(kind)` 分别以 `buildingKey` 重建草屋与建筑阴影、以 `farmKey` 经 `UpdateAlbedoTiles` 上传脏瓦片并重建 mip 链后重建围栏网格与麦穗实例批次；`PropKey` 含草屋/农田/土路站点，放置时会同步重建清理后的自然物实例与阴影，范围外素材顺序和位置不变。土路只画入地形 albedo，不新增 GPU 网格批次。
- **光照与雾**：自定义 WGSL 着色器实现主光 + 半球环境光 + 轻微距离雾，并按季节与时刻调整光色、环境光与雾浓度（冬季为冷色天光/蓝灰雪影，日落转暖，夜晚转深蓝月光）；水面与冰面按环境光着色并反射当前天空色；叶片光照改用同一套主光/环境光模型，使树林在地表、水面与植物之间昼夜一致。
- **界面与字体**：界面文字统一使用 **MiSans**（Regular / Semibold / Bold，`resources/fonts/` 下原始 WOFF2，由 `main.go` 的 `nsgo.Fonts` 注册；根视图与设置主题统一指定 `MiSans, sans-serif`）。首页大标题是按参考图重绘的 SVG 手绘字标（`internal/app/wordmark-title.svg`，奶油金字面/金边/棕色描边/柔和投影，左右两侧带对称金色叶穗），小字标保留 `wordmark.svg` / `wordmark-light.svg`，不依赖字体；首页透明徽标使用内嵌 `internal/app/title-logo.svg`（源自 `assets/Icon.svg`）。松绿色状态栏（左侧为应用徽标图标 + 当前世界的地图名字，预设名随语言切换、自定义名显示原文、过长为省略截断，沙盒模式显示「沙盒模式」，不再显示 Valleyhaven 品牌字标与「新游戏」标签；右侧为树木/水域/山峰/田地、FPS 帧率读数、季节选择与时钟开关；FPS 位于季节选择之前，使用与统计项一致的薄荷绿标签 + 亮色等宽数字，每秒刷新一次）、底部深绿金边悬浮工具栏（程序化 128 格矢量插画：折叠地图、绿色山谷、房屋、罗盘、眼睛，以及建造弹层的茅草屋/麦田/土路卡片）与可收起的纸质面板，深绿设置面板的线性图标由 `core.Canvas` 绘制（设置图标集与方向/返回线性图标在 `internal/ui/glyphs.go`，工具栏、建造插画、首页叶饰金线以及新游戏的徽章/五枚预设风景/山脊纹饰在 `internal/ui/artwork.go`），中英文文案在 `internal/app/strings/` 中。

## 目录

```text
main.go / project.go                 NSGo 入口与 game.yaml 读取（根目录只留项目必需文件）
internal/geom/                       共享 Vec2/Vec3 几何值类型
internal/build/                      建设机制：格子/站点/结构、边界多边形、放置校验、院落布局与笔刷算法
internal/mapgen/                     纯 Go 自然地图生成（确定性、可测试）与结构叠加层写入/地表重绘
internal/mesh/                       程序化网格底层：顶点打包、线性色转换、网格 RNG 与盒/棱柱/锥/屋面板图元
internal/assets/                     程序化低多边形自然素材（植被/岩石/草穗/花丛）
internal/buildmesh/                  程序化建筑素材（茅草屋、木板细节、围栏、院落、0.3.0 样板建筑与阶段件）
internal/animation/                  纯 Go 动画基础：clip/关键帧、阶段时间线、循环/暂停/跳转采样
internal/character/                  居民分段模型、四个动作 clip、actor/挂点姿态合成
internal/items/                      工具/物品网格（简陋斧、原木）
internal/theme/                      主题色板/UI token 与 kit.Bundle（自然/结构/建筑/物品/角色槽位）
internal/preview/                    标题页预览场景：mixed/cottage 静态批次 + sample AnimatedScene
internal/environment/                日夜与季节光照模型、时钟与时间解析
internal/render/                     GPU 渲染器、WGSL 着色器、地形/水面网格、预览动态部件与相机
  camera/                            纯 CPU 镜头控制、取景与水面可见度
internal/ui/                         纸质主题 tokens、按钮/切换/滑杆等可复用控件
internal/app/                        应用装配：循环、输入、种子/滑杆流程、铺设工具、HUD、设置、文案
  launch/                            纯标准库启动参数解析
  worldname/                         山谷名值与校验、预设池与按种子选择
  newgame/                           新游戏设置状态、地形预设与表单视图
  settings/                          设置控制器、面板控件与样式
  placement/                         建造工具状态机、提示与选区叠层
  session/                           存档数据结构、游戏模式与旧档世界名回退规则
  generation/                        后台地图生成 worker、预览调度、取消与季节过渡状态
  hud/                               顶栏、底栏/建造菜单、沙盒面板与状态提示
internal/artreview/                  可选美术评审场景、动作/截图测试（含 TestValleyRenders）与公共夹具
internal/perfcheck/                  可选性能路线/场景与增量性能测试
  strings/                           中英文 UI 文案（嵌入 app）
  title-logo.svg                     首页透明矢量徽标（由 assets/Icon.svg 图案去底并加奶油/浅鼠尾草贴纸描边优化）
  wordmark*.svg                      手绘 Valleyhaven 品牌美术字（首页重绘大字标含两侧叶穗 + 浅色/深色小字标）
assets/Icon.svg                      应用图标矢量源文件（1024 网格：圆角纸底 + 山峦/太阳/谷地/小径）
assets/Icon.png                      应用图标（1024² 圆角纸底；由 Icon.svg 图案导出，供 NSGo 应用图标与加载层使用）
resources/fonts/                     MiSans Regular/Semibold/Bold WOFF2 与许可文本（随应用发布）
docs/PLAN.md                         分阶段实施计划与进度
docs/plans/                          按版本号拆分的版本设计文档（0.1.0 / 0.1.1 / ...）
docs/refs/                           视觉参考图（不参与构建）
docs/screenshots/                    精选效果截图（只保留核心 7 张，避免二进制历史膨胀）
game.yaml / nsgo.yaml                项目配置（NSGo v0.7.0）
```
分层规则见 `AGENTS.md`：`build` 不依赖 mapgen/render/NSGo，`mapgen` 只负责生成与叠加层写入；`assets` 只依赖 `mesh`，建筑网格在 `buildmesh`；`environment` 负责时间/季节光照；`render` 只读生成结果与素材；`ui` 只提供无状态控件；`app` 负责所有 NSGo 生命周期与设备输入。

## 可复现截图 / 环境变量

```sh
go tool nsgo test -target macos -run TestValleyRenders \
  -env VALLEYHAVEN_SEED=427 -env VALLEYHAVEN_SEASON=3 \
  -env VALLEYHAVEN_SHOT=/tmp/out.png ./internal/artreview
```

- `VALLEYHAVEN_TITLE=1`：测试截图时显示标题首页（否则测试默认用 `--sandbox` 直接进山谷）；配合 `VALLEYHAVEN_NEW_GAME=1` 打开新游戏世界设置页，再配合 `VALLEYHAVEN_LOADING=1` 展示入场加载层。
- `VALLEYHAVEN_SEED`：覆盖初始种子。
- `VALLEYHAVEN_SEASON`：`1` 盛夏、`2` 初秋、`3` 深秋、`4` 春季、`5` 初冬、`6` 深冬。
- `VALLEYHAVEN_RELIEF`：初始地形起伏倍率（`0.2..1.6`，默认 `1.0`），用于复现谷内小丘/断崖密度截图。
- `VALLEYHAVEN_TIME`：初始时刻，`0..1`（0 午夜、0.25 日出、0.5 正午、0.75 日落）或 `HH:MM`（如 `17:30`）。
- `VALLEYHAVEN_TIME_PLAY`：`0` 以暂停状态启动（复现截图用），默认播放时间。
- `VALLEYHAVEN_LOADING_PREVIEW=5s`：开发预览用，把新游戏加载层拉长到指定时长并均匀走完五个步骤，便于观察动画效果；不设置时保持真实进度与 1 秒最短展示。
- `VALLEYHAVEN_SETTINGS=1`：测试截图时打开设置面板；配合 `VALLEYHAVEN_SETTINGS_TAB=0..5` 切换到对应标签页（0 音频、1 画面、2 操作、3 语言、4 辅助功能、5 其他）。
- `VALLEYHAVEN_BUILD_MENU=1`：测试截图时打开建造弹层；可配合 `VALLEYHAVEN_BUILD_TOOL=farm|building|road` 先选中对应工具再重新打开弹层以预览激活卡片。
- `VALLEYHAVEN_PREVIEW=1`：配合 `VALLEYHAVEN_TITLE=1` 打开标题页「预览素材」；`VALLEYHAVEN_PREVIEW_CAT=sample` 选择「角色样板」分类，`VALLEYHAVEN_PREVIEW_CLIP=auto|idle|walk|carry|chop` 与 `VALLEYHAVEN_PREVIEW_BUILDING=build|done` 切换动作/建筑动画，`VALLEYHAVEN_PREVIEW_ADVANCE_MS=<毫秒>` 按短帧推进预览（例如 3210 ms 检查屋架和脚手架），`VALLEYHAVEN_PREVIEW_CLOSEUP=1` 选择居民近景；`VALLEYHAVEN_PREVIEW_ASSET_STEPS=<n>` 与 `VALLEYHAVEN_PREVIEW_ACTION_STEPS=<n>` 在 residents/items/livestock 分类中按次数点「下一个」选择素材/动作（例如 livestock 的母鸡可设 `VALLEYHAVEN_PREVIEW_CAT=livestock VALLEYHAVEN_PREVIEW_ASSET_STEPS=4`，公鸡用 `5`，肉牛用 `1`，牛吃草再设 `VALLEYHAVEN_PREVIEW_ACTION_STEPS=3`）。0.3.1 第 15 步起还能直接指定：`VALLEYHAVEN_PREVIEW_GROUP=resources|stockpiles`（nodes 分组）、`VALLEYHAVEN_PREVIEW_ASSET=<资产 ID>`（如 `resource-tree-broadleaf`、`item-axe-crude`、`resident-job-farmer`）、`VALLEYHAVEN_PREVIEW_ACTION=auto|idle|walk|...|run`、`VALLEYHAVEN_PREVIEW_STATE=auto|grow|full|depleted|regrow|empty|half|add|remove`、`VALLEYHAVEN_PREVIEW_MOUNT=hand|back`、`VALLEYHAVEN_PREVIEW_MOTION=inplace|move`、`VALLEYHAVEN_PREVIEW_STATE_STEPS=<n>`（节点状态步进）；`VALLEYHAVEN_PREVIEW_PAUSE=1` 在 `VALLEYHAVEN_PREVIEW_ADVANCE_MS` 推进到指定时间后暂停。直接选择走与按钮相同的状态接口，未知/不可用值会让测试失败而不是静默回退。每次命令只抓一张实机图（真实 GPU 的窗口截图），例如：

```bash
go tool nsgo test -target macos -run TestValleyRenders ./internal/artreview \
  -env VALLEYHAVEN_SEED=427 -env VALLEYHAVEN_SEASON=4 \
  -env VALLEYHAVEN_TITLE=1 -env VALLEYHAVEN_PREVIEW=1 -env VALLEYHAVEN_PREVIEW_CAT=nodes \
  -env VALLEYHAVEN_PREVIEW_GROUP=resources -env VALLEYHAVEN_PREVIEW_ASSET=resource-tree-broadleaf \
  -env VALLEYHAVEN_PREVIEW_STATE=full -env VALLEYHAVEN_PREVIEW_ADVANCE_MS=500 \
  -env VALLEYHAVEN_PREVIEW_PAUSE=1 -env VALLEYHAVEN_SHOT=/tmp/tree.png
```

（`-env` 每次只设一个变量；`VALLEYHAVEN_SHOT` 指向输出 PNG。上面的命令需要先有可用的 macOS 目标测试环境。）
- `VALLEYHAVEN_SHOT`：把测试截图写到指定路径（同时启用 1280×720 测试尺寸）。
- `VALLEYHAVEN_CAM`：测试截图相机机位，格式 `targetX,targetZ,dist,yaw,pitch`（仅测试辅助，用于复现近景与全景截图）。
- `VALLEYHAVEN_PANEL=terrain`：测试截图时打开「塑造山谷」面板；`VALLEYHAVEN_DEMO_SITES=1`、`VALLEYHAVEN_DEMO_HOVER=1|farm` 与 `VALLEYHAVEN_DEMO_CAM=building|farm` 用于复现建筑/农田铺设与覆盖层预览截图。

截图默认输出到被 `.gitignore` 忽略的 `.shots/`，不提交进仓库：

```sh
scripts/shots.sh              # 渲染全部示例截图到 .shots/
scripts/shots.sh lake autumn  # 只渲染指定几张
```

`docs/screenshots/` 仅保留 7 张精选主图（`valley.webp`、`valley-overview.webp`、`valley-autumn.webp`、`valley-cottage.webp`、`valley-farm.webp`、`valley-sites.webp`、`valley-preview-sample.webp`），只在意向性的视觉/UI 更新时从 `.shots/` 手动替换，避免每轮调试都向 git 历史提交大文件。

## 素材与许可

所有运行时模型与贴图均为本仓库代码生成，没有第三方美术资源。详见 `CREDITS.md`。


## 测试计时与底图缓存（0.2.7）

- `go test -count=1 -v ./internal/app` 会在输出中打印 `[timing] app-start ...`、`[timing] waitForMapRev ...`、`[timing] waitForNewGameStarted ...`、`[timing] waitTheme ...` 与 loading/theme 等待耗时，便于定位慢流程。
- `internal/app` 测试通过 `cachedTestMap` 按归一化 `Params` + 主题/调色板哈希缓存最多 3 份只读底图，每次返回 `mapgen.Map.Clone()` 深拷贝；设置 `VALLEYHAVEN_TEST_MAP_CACHE=0` 可关闭缓存做对照。
- 新增/修改地图生成逻辑后请同时跑 `internal/mapgen` 的 `TestMapCloneIsIndependent` 与 `TestFallingInstancesDigest`（`internal/render`）等字节级回归。
