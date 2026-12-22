# Valleyhaven

Valleyhaven 是一个基于 **NSGo 0.7.0** 的谷地地形生成器：用一个种子和几组参数，生成一张被高山环抱的低多边形谷地地图，带有湖泊与溪流、麦田与耕地、土路、草丛野花、阔叶树与针叶林、岩石及雪线山峰。`docs/refs/` 下的 `lk-*` 和 `foundation-*` 分别用作色彩、轮廓和植被分布参考。季节包含春季、盛夏、初秋、深秋、初冬与深冬。

![Valleyhaven 初秋](docs/screenshots/valley.webp)

[沙盒全景](docs/screenshots/valley-overview.webp) · [塑造山谷](docs/screenshots/valley-terrain.webp) · [深秋](docs/screenshots/valley-autumn.webp) · [正午](docs/screenshots/valley-noon.webp) · [日落](docs/screenshots/valley-sunset.webp) · [夜晚](docs/screenshots/valley-night.webp) · [初冬](docs/screenshots/valley-early-winter.webp) · [深冬](docs/screenshots/valley-deep-winter.webp) · [冰湖近景](docs/screenshots/valley-frozen-lake.webp) · [林缘近景](docs/screenshots/valley-forest.webp) · [湖岸近景](docs/screenshots/valley-lake.webp) · [山泉跌水](docs/screenshots/valley-spring.webp) · [山口小径](docs/screenshots/valley-pass.webp) · [山脊远景](docs/screenshots/valley-ridges.webp)

## 是什么 / 不是什么

- **是**：确定性的程序化地形生成（同一 seed 生成完全一致的地图）、实时 3D 渲染（自定义 WGSL 地形/水面/植被着色器）、沙盒风格游戏 HUD、种子与参数调整、季节切换。
- **不是**：城建经营玩法；不包含建筑、居民、经济或存档模拟。参考图里的建筑没有实现，只保留了地形与自然要素。

## 运行

需要 Go 1.27.5 和 NSGo v0.7.0（项目已通过 `go.mod` 固定）。

```sh
go tool nsgo dev                 # 桌面窗口
go tool nsgo dev -target web     # 浏览器
```

常用检查：

```sh
go tool nsgo check
go tool game check
go tool nsgo test ./...
```

headless 的 `TestValleyRenders` 会用软件光栅器画一帧（可能需要几十秒），其余逻辑测试不渲染 GPU。

## 操作

| 操作 | 说明 |
| --- | --- |
| 左键拖动 | 平移地图 |
| 右键拖动 / Shift+左键 | 旋转视角 |
| 滚轮 / 触控板 | 缩放 / 平移 |
| WASD / 方向键 | 平移 |
| Q / E | 旋转 |
| R / Space | 随机种子并重新生成 |
| F | 重置视角 |
| H | 显示/隐藏界面（隐藏后按 H 恢复） |
| O | 设置菜单 |
| 顶栏时钟按钮 | 暂停 / 恢复时间流动（太阳东升西落与光影变化） |

底部工具栏提供「塑造山谷」「随机山谷」「重置视角」「隐藏界面」。点「塑造山谷」打开种子与地形面板：输入数字后按 Enter 或点「生成」，拖动滑杆时界面保持流畅，停稳约 60ms 后开始后台预览并在拖拽中约每 220ms 更新一次，松手后后台流式生成全量 3072² 精细地图；Esc 取消输入或收起面板。点顶栏的叶片切换春季、盛夏、初秋、深秋、初冬、深冬；旁边的时钟按钮显示当前时刻与太阳/月亮图标，点击可暂停或恢复时间流动（暂停时按钮带金色高亮与播放三角）；问号查看操作指南，齿轮打开设置。

桌面窗口模式下，顶栏为系统窗口按钮留位，拖动空白处可移动窗口。隐藏 HUD 后仍保留原生按钮的衬底和「显示界面」，全屏模式下按 H 可完全隐藏 HUD。

## 生成内容

- **地形**：`internal/mapgen` 生成 256×256 高度网格（240 m 见方）。山脊宽窄随位置变化，厚实的山体与低鞍部交替。每张地图有 1–2 个带碎石小径的山口，`Map.Passes` 记录边界出口位置，供将来扩图使用。
- **地表绘制**：3072×3072 的 sRGB 地形贴图（Alpha 通道标记需要叠加细草纹理的区域），逐像素混合草甸、裸露土路、麦田/菜地/休耕地条纹、岸线沙地、岩层与雪盖；低频 fbm（宏观/中观/明暗/岩层条带）按 seed 缓存在 1024² 平滑场中并双线性上采样，高频细节仍全分辨率计算；贴图仅烘焙草簇接触暗部，树木、灌木和岩石的投影改由 GPU 动态软阴影实时绘制。
- **水体**：1024×1024 水体贴图分别存储水深、近岸程度和湖区权重。一条溪流从山坡泉眼出发，经三段跌水和渐宽的入湖口汇入谷底唯一的大湖。水位滑杆改变湖岸范围，湖盆外的低洼草甸保持干燥。水面网格和地形使用相同的三角剖分，坡度控制急流白沫，局部水位决定水深和植被避让。沙岸和岸边高草、碎石按距实际水线的距离生成。
- **植被与岩石**：`internal/assets` 在代码中生成低多边形网格——四种阔叶树、两种松树、两种灌木、四种岩石，以及草簇、花丛和金色草穗。树冠由边缘起伏的多层枝叶组成，林间留有空地；草叶和同色野花成簇分布，随风轻摆。季节切换会改变树叶和草甸的配色。
- **季节**：春季清亮黄绿并带成片粉白花冠与野花；盛夏浓绿；初秋/深秋逐步转为金黄、橙红与锈色；**初冬**为灰白霜地、冷灰蓝水面与浅岸薄冰，树冠转为冷灰绿、枯草与暗锈色，雪线降至山腰；**深冬**为蓝白积雪谷地、蓝灰雪影、雪盖阔叶与铜色残叶、挂雪针叶、雪帽巨石，湖面冻结成带裂纹与风吹雪斑的冰面，并切换为冷色天光/环境光与雾。
- **日夜循环**：时间从午夜到午夜连续推进（默认 120 秒一昼夜，约 10:05 开局），太阳东升西落：早晨从东侧（+X）升起、正午高照、傍晚向西（-X）落下，夜间改由月亮沿反向弧线照明。`render.lighting` 按时间与季节计算太阳/月亮方向、主光颜色与强度、环境光、天空/雾色、背景清屏色与阴影色调；日出/日落为暖橙/粉紫金色低角度光，夜晚为冷蓝月光与深蓝天空。树木、灌木和岩石的投影改为 GPU 动态软阴影（实例化椭圆贴地阴影，随太阳/月亮方向伸缩并随光强淡出，不再烘焙进地表贴图）；顶栏时钟按钮可暂停/恢复时间流动。
- **光照与雾**：自定义 WGSL 着色器实现主光 + 半球环境光 + 轻微距离雾，并按季节与时刻调整光色、环境光与雾浓度（冬季为冷色天光/蓝灰雪影，日落转暖，夜晚转深蓝月光）；水面与冰面按环境光着色并反射当前天空色；叶片光照改用同一套主光/环境光模型，使树林在地表、水面与植物之间昼夜一致。
- **界面**：松绿色状态栏（树木/水域/山峰/田地、FPS 帧率读数、季节选择与时钟开关；FPS 位于季节选择前，使用与统计项一致的薄荷绿标签 + 亮色等宽数字，每秒刷新一次）、底部工具栏与可收起的纸质面板，图标由 `core.Canvas` 绘制，中英文文案在 `internal/app/strings/` 中。

## 目录

```text
main.go / project.go                 NSGo 入口与 game.yaml 读取（根目录只留项目必需文件）
internal/mapgen/                     纯 Go 地图生成（确定性、可测试）
internal/assets/                     程序化低多边形网格素材与打包
internal/render/                     GPU 渲染器、WGSL 着色器、地形/水面网格、相机
internal/ui/                         纸质主题 tokens、按钮/切换/滑杆等可复用控件
internal/app/                        应用装配：循环、输入、种子/滑杆流程、HUD、设置、文案
  strings/                           中英文 UI 文案（嵌入 app）
docs/PLAN.md                         分阶段实施计划与进度
docs/refs/                           视觉参考图（不参与构建）
docs/screenshots/                    当前效果截图
game.yaml / nsgo.yaml                项目配置（NSGo v0.7.0）
```

分层规则见 `AGENTS.md`：`mapgen` 不依赖 NSGo；`render` 只读 `mapgen` 与 `assets`；`ui` 只提供无状态控件；`app` 负责所有 NSGo 生命周期与设备输入。

## 可复现截图 / 环境变量

```sh
go tool nsgo test -target macos -run TestValleyRenders \
  -env VALLEYHAVEN_SEED=427 -env VALLEYHAVEN_SEASON=3 \
  -env VALLEYHAVEN_SHOT=/tmp/out.png ./internal/app
```

- `VALLEYHAVEN_SEED`：覆盖初始种子。
- `VALLEYHAVEN_SEASON`：`1` 盛夏、`2` 初秋、`3` 深秋、`4` 春季、`5` 初冬、`6` 深冬。
- `VALLEYHAVEN_TIME`：初始时刻，`0..1`（0 午夜、0.25 日出、0.5 正午、0.75 日落）或 `HH:MM`（如 `17:30`）。
- `VALLEYHAVEN_TIME_PLAY`：`0` 以暂停状态启动（复现截图用），默认播放时间。
- `VALLEYHAVEN_SHOT`：把测试截图写到指定路径（同时启用 1280×720 测试尺寸）。

## 素材与许可

所有运行时模型与贴图均为本仓库代码生成，没有第三方美术资源。详见 `CREDITS.md`。
