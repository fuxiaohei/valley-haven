# 美术评审证据自动化（artevidence）实现任务书

## 目标

把每轮美术评审证据采集从人工临时命令（当前 0.1.6 r01 全量约 15–20 分钟）加速并固定下来：

- 一条命令完成：基线 worktree 准备、候选/基线静态截图、图层消融、季节抽查、运动帧、性能对照、两遍对齐、测试/检查、拼图、指标、manifest 草稿与 tar 包。
- 支持**按 section 续跑/只跑受影响项**和**内容缓存**；评审返工（r02/r03）通常只需 1–2 分钟重出受影响图。
- 目标耗时：全量冷启动从 ~15–20 分钟降到 **5–8 分钟**（性能测试独占串行仍是最大头，约 5–6 分钟）；热缓存/增量返工 ≤2 分钟。
- 不改变渲染内容与评审口径；保留每轮日志、拒收计数、失败尝试与可重建补丁。

> 当前背景：0.1.6 r01 评审刚返回（R1 坡面阴影破洞、R2 栏桩影、R3 测试插桩泄漏），r02 视觉/渲染修复由另一条线处理。**本任务只做证据收集自动化，不改 0.1.6 的渲染修复本身。** 工作区当前有评审写回的 `docs/plans/0.1.6.md` 评审记录（未提交），不要覆盖它。验证自动化时输出必须写到新的 `.shots/art/0.1.6-2/`（或 `r02`），**不得覆盖 `.shots/art/0.1.6/r01`、`.shots/art/0.1.6/review-r01` 与 `r01.tar.gz`**。

## 已有事实与实测数据（先读，避免走弯路）

- 本机环境：macOS 27.2.1 (26B131) / Apple M1 Pro / Metal 4 / 逻辑窗口 1440×900，2x 物理 PNG **2880×1800** / 内建 Liquid Retina XDR 主显示，测试窗口 120Hz vsync（帧间隔 p50≈8.3ms）/ Go 1.27.5 / NSGo 0.7.0。
- 现有夹具入口（都在 `internal/app/art_test.go`、`internal/app/perf_test.go`）：
  - `TestArtRenders`：`VALLEYHAVEN_ART=village|wide|yard|forest|bank`、`VALLEYHAVEN_SHOT=.../art-<scene>.png` 或 `art-<scene>-HHMM.png`，`VALLEYHAVEN_SHADOW_LAYERS=contact|contact,shade|contact,shade,dir`，`VALLEYHAVEN_ART_SEASON=1..6`。
  - `TestArtPresetRenders`：`VALLEYHAVEN_ART_PRESET=forest|open`，输出必须叫 `preset-<name>.png`（seed 512）。
  - `TestShadowMotionRenders`：`VALLEYHAVEN_MOTION_DIR=<dir>`，37 帧（clear 3 + orbit 13 + clock 21），写日志 `SHADOW group=... time=... sun=(az=...,el=...) layers=... degrade=... cam=(...)` 与 `shadow motion: N rejected reads across 37 frames`。
  - `TestPerfRoute`：`VALLEYHAVEN_PERF_SCENE=forest|village`、`VALLEYHAVEN_PERF_ROUND=<tag>`、`VALLEYHAVEN_SHADOW_LAYERS`；每进程 3s 预热 + 6s 固定推拉路线，日志 `PERF scene=... round=... layers=... samples=... mean=... p50=... p95=... max=... gen_median=...`。**R3 之后** `perf_frame.go` 会改为测试显式启停采样器，基线与候选的 perf 夹具补丁要同步更新。
- 当前人工重制 0.1.6 r01 的耗时构成（本机实测）：
  - 静态图（before/after 各 27 张 + layers 12 + season 4）：~5–6 分钟；单张 `go tool nsgo test` ~6–7 秒，主要是每次启动/构建/窗口初始化开销。
  - 运动 37 帧：~4 分钟；稳定读回 `artStableReadback` 每帧至少 2×1.5s 等待 + 65–74 次拒收重试；每帧总耗时约 7 秒。
  - 性能 24 轮（基线 + 3 层消融 × 2 场景 × 3 轮）：~6 分钟，每轮 ~15 秒。
  - 两遍对齐 27 张：~3 分钟。
  - 拼图/日志/指标/manifest/tar：~1 分钟。
- **并发静态截图实测可行**：同时跑 3 个 `go tool nsgo test ... TestArtRenders`（village/forest/yard，独立输出）总耗时 10s（串行约 21s），三张图与单进程参考图差异仅两遍对齐噪声地板（mean_abs 0.015–0.020/255，max≤106，changed≤1.6%），且黑边/空图校验通过。建议默认静态 worker=3，先保留串行/并发等价校验。
- **简单降低稳定读回间隔没有解决运动耗时**：尝试过让 `artStableReadback` 环境变量 `VALLEYHAVEN_READBACK_POLL_MS=200` 把固定 1.5s 等待改成 200ms 轮询，37 帧仍耗时 **262s**、拒收 74 次，每帧仍约 7s（日志显示每次 try 约 2s 间隔，另有重建/推进/截图开销）。**不要假设只改 sleep 就能加速运动**；先用临时 profile 分解 `app.Advance(20×10ms)`、`GPUReadPixels`、合成器等待、拒收循环各占多少。该实验改动已撤回，不在工作区。
- `go tool nsgo test` 支持 `-offscreen`（`keep native test windows off the desktop`），但尚未验证截图内容/时序是否与默认一致；可做实验，不一致就不要用于正式证据。
- 两遍对齐在本机实测：27 张中仅 3 张逐像素一致，其余为边缘/截图链亚像素噪声（mean_abs ≤0.031/255，非零像素 ≤2.99%）；噪声地板比另一台 1x 设备高，判据应写“状态/日志一致且 mean_abs/差异像素在阈值内”，不能强求逐字节一致。
- 确定性摘要：`mapgen/build/environment` 零 diff + 五组 FNV-1a（terrain/trees/bushes/rocks/stalks）同口径。基线 `5cfd250` 与候选的摘要实现必须用同一临时摘要代码，不能只跑候选。可参考 `.shots/art/0.1.6/r01/logs/determinism-digest.log`。
- 现有 `scripts/artcompare` 只做等比缩放拼图；局部 crop、motion contact sheet、mp4 还用临时 Python PIL/ffmpeg。实现新工具时优先用 Go 标准库做 PNG 读取/裁剪/差异指标/contact sheet；mp4 可调用 `ffmpeg`（缺失时写警告，不阻断证据生成）。
- `baseline-fixture.patch` 目前在 `.shots/art/0.1.6/r01/baseline-fixture.patch`（`.shots` 被 git 忽略）。它给 `5cfd250` 补了 `VALLEYHAVEN_ART_TIME`/`art-<scene>-HHMM.png`、20 步×10ms 动画相位锁、`perf_test.go`/`perf_frame.go` 与 `view.go` 的 `noteFrame()` 一行。自动化工具应把它作为版本化资产放进 `scripts/artevidence/patches/`（或 `//go:embed`），不要依赖 `.shots` 里的旧轮次目录。

## 推荐架构

新增 Go 程序 `scripts/artevidence`（`go run ./scripts/artevidence ...` 或先 `go build` 出临时二进制）：

```text
scripts/artevidence/
  main.go           CLI、section 调度、计时/汇总
  recipe.go         版本配方加载（内置/embedded JSON 或 Go 定义）
  jobs.go           生成所有任务（before/after/layers/season/motion/perf/align/tests/digest）
  runner.go         进程执行、worker pool、重试、日志落盘、校验
  cache.go          内容寻址缓存
  compose.go        artcompare 调用、crop、motion contact sheet、mp4、像素指标
  manifest.go       manifest.md 草稿 + archive/tar.gz 打包
  recipes/0.1.6.json
  patches/0.1.6-baseline-fixture.patch
  README.md
```

### 配方（建议 JSON，按版本只改一小份）

至少包含：`version`、`output`（0.1.6 验证用 `0.1.6-2`，正式轮次可用 `0.1.6/r02`）、`base_ref`（`5cfd250`）、`base_patch`、`scenes`（5 机位及固定相机五元组/站点说明文本）、`presets`（forest/open）、`times`（0620/1005/1200/1730/2200）、`layer_variants`（`contact`/`contact,shade`/`contact,shade,dir` 与目录名）、`layer_scenes`（yard/forest/village/bank）、`season_variants`（2/6 × yard/forest）、`perf_scenes`（forest/village）、`perf_rounds`（3）、`motion`（TestShadowMotionRenders + 37 帧清单）、`observation_crops`（见下）、可选 `notes`（版本专属说明）。未来版本尽量只加配方与补丁，不改 runner。

### CLI 建议

```bash
go run ./scripts/artevidence \
  -recipe 0.1.6 \
  -out .shots/art/0.1.6-2/r01 \
  -workers 3 \
  -sections scenes,layers,season,motion,perf,align,tests,digest,compose,manifest,tar
```

- `-sections all` 默认执行全部；支持逗号列表和多次运行续跑（产物/日志已存在时默认跳过或按 hash 复用，`-force` 重跑某节）。
- `-out` 默认 `.shots/art/<recipe.output>/r01`；**硬保护**：如果 out 解析后落在 `.shots/art/0.1.6/r01` / `review-r01` 或覆盖已存在且 `-force-overwrite` 未给的正式轮次，直接报错。验证 0.1.6 时必须落在 `.shots/art/0.1.6-2/...`。
- `-workers` 静态并发度默认 3（可 1–4）；`-perf` / motion 始终独占（获得独占锁，禁止与其他 GPU 任务并行）。
- `-cache-dir` 默认 `<out 的父目录>/.cache`；`-no-cache` 用于强制重拍。
- 每次运行打印每节耗时、缓存命中数、失败任务摘要；最终总耗时写入 `logs/run-summary.json`。

### 任务与校验

每个静态任务至少包含：`id`、`workdir`（候选仓库或基线 worktree）、`env`、`args`、`expected outputs`（相对 out 的 PNG 路径和日志路径）、`cacheable`。

| 节 | 内容 | 校验点 |
| --- | --- | --- |
| `scenes` | before（基线 worktree + baseline patch）与 after 各 27 张：5 场景 × 5 时刻 + 2 预设 | 退出 0；日志有 `art shot:`/`art preset shot:`；`layers=contact,shade,dir`；`degrade=none`；`elapsed=11.9900s`；输出 2880×1800；非空图；**黑边拒收**（复用 `artCheckFrameEdges` 规则：边缘 8px 纯黑占比 ≤1%）；PNG 可正常解码 |
| `layers` | 候选 `art-yard/forest/village/bank` × `contact`、`contact,shade`、`contact,shade,dir` → `stages/layers/<dir>/art-<scene>.png` | 日志 `layers=<期望>`、`degrade=none`；尺寸/黑边同上 |
| `season` | 候选 s2/s6 × yard/forest → `stages/l3/season/s2|s6/art-<scene>.png` | 日志 `season=2|6`、`layers=contact,shade,dir` |
| `motion` | `TestShadowMotionRenders` 写 `motion-shadow/`，日志 `logs/motion-shadow.log` | 37 张 PNG（clear 3/orbit 13/clock 21）；日志 `shadow motion: ... across 37 frames`；所有 `SHADOW` 行 `degrade=none`；保留拒收行；独占 GPU；可缓存但记录 hash（默认不缓存，或仅在显式 `-cache-motion` 时） |
| `perf` | 基线（5cfd250 + 最新 perf 夹具补丁）+ 候选三层消融 × 2 场景 × 3 轮 = 24 轮 | 独占串行；每轮独立进程与唯一日志；解析 `PERF scene=`；只有完全无 `PERF` 才重试（尝试日志保留 `-a1/-a2...`）；输出 `logs/perf-summary.json` 含逐轮表、三轮中位数、vs 基线 p50/p95/mean 百分比、预算结论；**禁止缓存/并行** |
| `align` | 27 张候选矩阵（五场景×五时刻+2 预设）独立第二遍，写到临时目录，对照 `after/` | **禁止缓存**（必须真的重跑第二遍）；可用 workers 2–3；日志逐文件 mean_abs/max/非零像素% + summary；状态/相机/相位日志一致；阈值告警（如 mean_abs>0.5 或非零>10%） |
| `digest` | 生成/应用统一临时摘要测试到基线 worktree 与候选侧（或工具内直接计算候选 + 校验 `git diff base..candidate -- internal/mapgen internal/build internal/environment` 零 diff），输出五组 FNV-1a + 计数 | 五组一致、diff 为空；保存 `logs/determinism-digest.log` |
| `tests` | `go tool nsgo test ./...` → `logs/full-tests.log`；`nsgo check`/`game check`/`game project check`/`go test ./scripts/artcompare`/`git diff --check` → `logs/checks.log` | 记录 exit code 与统计；全量测试在 CPU/GPU 混合时不要与 perf 并行；可在静态出图后、perf 前执行或单独运行 |
| `compose` | 用构建好的 `artcompare` 二进制生成 `overview.png`、`overview-25.png`、`shadow-time.png`、`shadow-layers.png`、`shadow-layers-crops.png`、`bank-1730.png`、`season-spot.png`、`shade-clearing.png`、`shadow-orbit.png`；Go 生成观察框 crop（`compare/crops/`）、motion contact sheets、mp4（ffmpeg 可选）；`logs/pixel-metrics.log`（同相位层消融/时刻矩阵差异） | 所有引用的输入存在；拼图不裁不锐化；crop 仅作局部证据；指标注明 0..255 与 mean/阈值 |
| `manifest` | 生成 `manifest.md` 草稿：环境、代码标识/指纹、基线 worktree 与补丁 hash、配方、文件清单、逐节结果/耗时/缓存命中、perf 表、align 摘要、确定性、测试结果、复现命令、未测项；版本专属文字从配方 `notes` 注入 | 不伪造结果：缺失的节标“未运行/未生成”；截图/耗时从实际日志解析 |
| `tar` | 打包 `<out 父目录>/<out basename>.tar.gz`；默认排除 `motion-shadow/{orbit,clock,clear}/*.png` 大体积全帧（保留 mp4、contact sheets、日志与 `motion-shadow` 外全部证据） | 如 `manifest.md` 已生成则包含；写清排除说明；不触碰其他轮次目录 |

### 内容寻址缓存

- 缓存 key = SHA-256（平台指纹 + side 指纹 + 任务 spec + 输出相对路径）：
  - 平台指纹：`GOOS/GOARCH` + `go version` + `sw_vers -productVersion` + 主显示/缩放信息（可用 `system_profiler SPDisplaysDataType` 摘要或固定读取窗口分辨率测试；不同 PixelRatio 不能复用）。
  - 候选指纹：`git rev-parse HEAD` + `git diff HEAD -- internal go.mod go.sum` 的 SHA-256 + `internal/` 下未跟踪文件内容 hash；**不要**把 `scripts/artevidence` 自身或 `.shots` 算进去（否则改工具会清空所有缓存）；如修改了 test harness（`internal/app/art_test.go` 等）自然会失效。
  - 基线指纹：`base_ref` tree + `base_patch` 内容 hash。
  - 任务 spec：测试名 + 完整规范化 env（只保留影响结果的 `VALLEYHAVEN_*`）+ 输出名；静态图任务 cacheable，`align`、`perf`、`tests` 不缓存；motion 建议默认不缓存（或显式开启）。
- 缓存目录结构 `<parent>/.cache/jobs/<key>/`，命中时把缓存 PNG/日志复制到目标路径并校验尺寸；不要用软链接直接暴露缓存目录（避免评审包移动后断链）。写入用临时文件 + rename，失败不落半成品。
- 缓存命中打印 `[cache] <id>`；运行结束统计 hit/miss。

### 并行与安全细则

1. 准备基线：`git worktree add --detach <temp>` + 应用 `patches/0.1.6-baseline-fixture.patch`；结束（或失败 defer）`git worktree remove --force` + `git worktree prune`；并发运行不会互相写 worktree。
2. 静态任务 worker pool（默认 3）：每个任务子进程独立 env（**先过滤宿主机所有 `VALLEYHAVEN_*`** 再注入任务 env，防止串层/串季节/串 scene）；独立输出路径和日志文件名；若重试，第一次失败日志保留为 `<name>.attempt1.log`，最终成功日志仍用规范名。
3. 黑边/空图检查在 Go 里完成：解码 PNG，检查尺寸/非空/边缘纯黑比例；失败直接判任务失败并重试（最多 2–3 次，仍保留尝试日志）。
4. **perf 独占锁**（如文件锁/进程内互斥 + 调试检查其他 nsgo/perf 进程）；perf 运行前后不跑其他 GPU 任务；perf 路径、预热/采样时长、轮数禁止改动。
5. `align` 第二遍必须真跑（不能命中缓存/复用 `after` 文件），但可以使用 workers 2–3；日志标明 “pass B independent rerun”。
6. 运动/绕屋/时序敏感任务默认单独运行，不与静态图并发（若未来验证并发不影响，再加开关）。
7. 所有子进程带超时（静态 3–10m，motion 20m，perf 3m），记录耗时；被 `timeout`/取消也要落部分日志。
8. 失败策略：默认该节失败则退出非零、不生成 tar；已成功节保留产物，支持续跑；`manifest` 中失败节明确标失败和日志路径，不能静默跳过。

### 观测框（crop 配置，来自 0.1.6 计划，相对整图百分比）

`yard-A (28,38,52,72)`、`yard-B (52,18,78,45)`、`forest-C (31,35,54,54)`、`forest-D (42,6,61,30)`、`forest-E (62,24,84,44)`、`village-F (60,65,78,83)`、`village-G (12,55,24,82)`、`bank-H (15,45,35,75)`（`art-bank-1730`）、`preset-I (48,29,80,65)`（`preset-forest`）；另生成 `layer-yard-A-*`、`layer-forest-C-*` 四列局部，用于 `shadow-layers-crops.png`。

## 实施顺序（建议）

1. **先做 `scripts/artevidence` 编排器 + 缓存 + 校验 + 拼图/manifest/tar**（不改任何渲染/测试行为）。用 `-recipe 0.1.6 -out .shots/art/0.1.6-2/r01` 验证：
   - 先跑 `-sections scenes` 记录冷启动耗时与 3 并发结果，与 `.shots/art/0.1.6/r01/after` 参考比对（噪声地板内）；
   - 再跑一次确认几乎全 cache 命中；
   - 逐节补齐 `layers,season,motion,perf,align,tests,digest,compose,manifest,tar`。
   - 不触碰 `.shots/art/0.1.6/r01`、`review-r01`、旧 tar。
2. **运动加速研究**：profile 每帧 `app.Advance` / `GPUReadPixels` / `artStableReadback` 各耗时与拒收原因；再决定是否安全引入轮询/提前可判定新鲜帧/减少固定等待。必须用旧 37 帧做对照，确认帧内容与 `degrade/rejects` 日志可信。未验证前保持原 1.5s 口径或工具加 `-motion-fast` 可选。
3. **性能测试夹具开销**：R3 完成后，perf 夹具已改为测试显式启停；评估“预构建测试包/复用 app 启动”能否去掉每轮 `go tool nsgo test` 构建开销（目标 15s→~11s/轮），但必须保持独立进程、同一路线/时长、独占。
4. **可选：同场景批量拍**（五时刻矩阵在一条进程内生成一次地图再改时刻）：先与独立进程逐张对比；像素/日志等价才默认启用，否则仅作为可选优化。不得为了快改变 `elapsed=11.9900s` 相位锁与独立基线对比语义。
5. 补单测（不依赖 GPU）：任务生成/缓存 key 稳定性、env 过滤、manifest 解析器、PNG 黑边校验、crop 坐标、tar 排除规则；在 `README.md` 写用法、环境变量、耗时与限制。

## 验收标准

- 用 0.1.6 配方输出到 `.shots/art/0.1.6-2/r01` 时，`.shots/art/0.1.6/r01` 与 `review-r01` 的 mtime/内容完全不变；未提交评审文档不受影响。
- 冷启动全量证据包齐全（before/after 27×2、layers 12、season 4、motion 37 帧+日志、perf 24 轮+summary、align 27 对照、tests/digest、compare 图与 crops、manifest、tar）。
- 第二次运行（不传 `-force`）除 perf/align 外几乎全部 `[cache]` 命中，总墙钟 ≤30 秒（不含显式要求重跑的节）。
- 3 并发静态截图与单进程参考差异在既定噪声地板内（mean_abs <0.1/255、黑边/空图校验通过）；如发现并行窗口串帧，立即把默认 workers 降回 1 并在文档注明原因。
- 任意任务失败/超时/黑边时：退出非零、保留日志与诊断、不生成误导性 manifest/tar；重试尝试日志不被覆盖。
- perf 始终独立进程、独占串行、保留所有轮次（不筛慢轮），输出预算结论与同设备对比表；不把截图耗时当帧耗时。
- 工具代码不进入正式游戏运行时（放在 `scripts/`；任何测试夹具改动必须显式测试作用域，不破坏 R3 的“正式游戏不采样/默认全层开启”约束）。
