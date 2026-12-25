# artevidence — 美术评审证据自动化

`scripts/artevidence` 把 Valleyhaven 美术评审的证据采集固定成一条可续跑、带内容缓存、可审计的命令。它只编排现有测试夹具与拼图工具，不修改游戏运行时、渲染内容或既有轮次目录。

当前内置配方：`0.1.6`（阴影三层矩阵，基线 `5cfd250`）、`0.1.7`（院落地色/疏草 C/统一院门/农田六季，基线 `22d7d18`）与 `0.1.8`（木屋与栅栏造型，基线 `a01561b`；额外场景通过 `extra_scene_test`/`extra_scene_env`/`extra_scene_log_prefix` 配置，metrics 日志可用 `metrics_log` 命名，运动支持 `no_hud_env`，tar 仅对 0.1.5/0.1.6 旧运动组排除全帧 PNG）。0.1.7 运动组默认 `-motion-workers 1` 串行执行，并用 `VALLEYHAVEN_ART017_NO_HUD=1` 的 GPU surface 直读加两读稳定校验，避免并行窗口或 WindowServer 遮挡导致世界画面滞后。分辨率按物理像素兼容：配方尺寸按 2x 机器（2880x1800）声明，1x 显示器（1440x900，同一 1440x900 逻辑窗口）产生的一半尺寸 PNG 同样被接受；平台指纹仍包含显示信息，不同 PixelRatio 不共享缓存。

## 快速开始

```bash
# 全量（默认 recipe 0.1.6，默认输出 .shots/art/0.1.6-2/r01）
go run ./scripts/artevidence -recipe 0.1.6 -workers 3 -sections all

# 0.1.7 评审素材（基线 22d7d18 + 0.1.7 夹具补丁；输出 .shots/art/0.1.7/r02）
go run ./scripts/artevidence -recipe 0.1.7 -out .shots/art/0.1.7/r02 -workers 3 -sections all

# 明确指定输出与节
go run ./scripts/artevidence \
  -recipe 0.1.6 \
  -out .shots/art/0.1.6-2/r01 \
  -workers 3 \
  -sections scenes,layers,season,motion,perf,align,tests,digest,compose,manifest,tar

# 评审返工只重出受影响节（静态节默认命中缓存）
go run ./scripts/artevidence -recipe 0.1.6 -out .shots/art/0.1.6-2/r02 \
  -sections scenes,compose,manifest,tar

# 强制重跑某节（绕过并可刷新该节缓存）
go run ./scripts/artevidence -recipe 0.1.6 -out .shots/art/0.1.6-2/r01 \
  -sections scenes -force scenes

# 强制重跑所有（motion/perf/align/tests 等非缓存节需要 -force）
go run ./scripts/artevidence -recipe 0.1.6 -out .shots/art/0.1.6-2/r01 -force
```

### 参数

| 参数 | 说明 |
| --- | --- |
| `-recipe` | `scripts/artevidence/recipes/<name>.json`，默认 `0.1.6` |
| `-out` | 证据目录；默认 `.shots/art/<recipe.output>/r01` |
| `-sections` | `all` 或逗号列表：`scenes,layers,season,motion,perf,align,tests,digest,compose,manifest,tar` |
| `-workers` | 静态截图并发度 1–4，默认 3（scenes/layers/season 共用同一静态任务池；align 同样使用该并发度，上限 4）；perf 始终独占串行 |
| `-motion-workers` | motion 分组并行进程数 1–3，默认 2；clear/orbit/clock 三组为独立进程并发，仍持有独占 GPU 锁，不与其他 GPU 节重叠 |
| `-cache-dir` | 内容缓存目录，默认 `<out 父目录>/.cache` |
| `-no-cache` | 关闭内容缓存 |
| `-force` | 逗号节名或 `all`；强制重跑指定节（也支持单独 `-force` 表示全部） |
| `-force-overwrite` | 复用已存在但没有 `logs/run-summary.json` 的非空输出目录 |
| `-cache-motion` | 显式允许缓存运动 37 帧（默认不缓存） |

## 节与产物

| 节 | 产物 | 说明 |
| --- | --- | --- |
| `scenes` | `before/` 27 + `after/` 27 | 5 场景×5 时刻 + 2 预设；before 在 `5cfd250` worktree + 夹具补丁上重拍 |
| `layers` | `stages/layers/{contact,contact-shade,all}/` | 候选 4 场景三层消融，共 12 张 |
| `season` | `stages/l3/season/{s2,s6}/` | 初秋/深冬 × yard/forest |
| `motion` | `motion-shadow/` 37 帧 + `logs/motion-shadow.log`（原始分组日志 `logs/motion-group-*.log`） | `TestShadowMotionRenders` 通过 `VALLEYHAVEN_MOTION_GROUP=clear|orbit|clock` 拆组并行（`-motion-workers`，默认 2），组间仍独占 GPU 锁；汇总日志按组拼接并写明总拒收/总帧数；保留拒收行 |
| `perf` | `logs/perf-*.log` 24 轮 + `logs/perf-summary.json` | 基线+三层×2 场景×3 轮独立进程；禁止缓存/并行；无 `PERF` 才重试，尝试日志 `-a1/-a2...` 全保留 |
| `align` | `logs/two-pass-align.log`、`logs/align/*` | 候选 27 张独立第二遍重跑；禁止缓存；并发度跟随 `-workers`（上限 4）；状态/相机/相位对比 + 噪声阈值告警 |
| `tests` | `logs/full-tests.log`、`logs/checks.log`、`logs/tests-summary.json` | 全量测试与 `nsgo/game/project check`、`git diff --check` |
| `digest` | `logs/determinism-digest.log` | 同一临时程序分别跑基线与候选，输出五组 FNV-1a + 计数 + 确定性包零 diff |
| `compose` | `compare/` 9 张拼图、`compare/crops/`、contact sheets、mp4（可选 ffmpeg）、`logs/pixel-metrics.log` | 拼图调用 `scripts/artcompare`，只等比缩放不裁不锐化；crop 只作局部证据；crops（4 并发）、拼图（3 并发）、像素指标（4 并发）内部并行 |
| `manifest` | `manifest.md` | 从实际文件/日志解析；缺失或失败节标「未运行/未生成」或「failed」，不伪造结果 |
| `tar` | `<out 父目录>/<out basename>.tar.gz` | 排除 `motion-shadow/{clear,orbit,clock}/*.png` 大体积全帧；保留 mp4/contact sheets/日志/其余证据 |

## 并行调度（实测提速）

- `scenes` / `layers` / `season` 在请求多个时合并进一个静态 worker 池，不再在节之间等 GPU worker 排空；每个 job 仍独立进程、独立 env、缓存键不变。
- `tests` / `digest` / `compose` 在 `scenes,layers,season,motion` 完成后并发执行（CPU/headless 为主），彼此无共享可变状态；compose 不与 perf 同时跑。
- `motion` 拆 `clear`/`orbit`/`clock` 三组独立进程，在独占 GPU 锁内按 `-motion-workers` 并发；最终仍生成单一 `logs/motion-shadow.log` 与 37 帧完整证据。
- `perf` 仍保持独立进程逐轮串行（计时必须独占），未并行化。
- `compose` 内部 crops/artcompare/像素指标并行；输出内容与顺序不变。

## 缓存与指纹

- key = SHA-256(平台指纹 + side 指纹 + 任务 spec + 输出/日志相对路径)。
- 平台指纹：`GOOS/GOARCH`、`go version`、`sw_vers`、显示分辨率/Retina 摘要（不同 PixelRatio 不复用）。
- 候选指纹：`git rev-parse HEAD` + `git diff HEAD -- internal go.mod go.sum` + `internal/` 下未跟踪文件内容；**不包含** `scripts/artevidence` 或 `.shots`，改工具不会清空图片缓存，改测试夹具自然失效。
- 基线指纹：`base_ref` tree + `baseline-fixture.patch` 内容 hash。
- 缓存目录 `<parent>/.cache/jobs/<key>/`；命中复制实际文件（不用软链接），还原时重写日志里的旧输出路径并重新校验 PNG 尺寸/黑边/日志；写入用临时目录 + rename。
- 静态任务 `scenes/layers/season` 可缓存；`align/perf/tests` 永不缓存；`motion` 默认不缓存，需 `-cache-motion`。
- 续跑：非缓存节在产物/日志已存在且校验有效时默认跳过；`-force <节>` 才重跑。

## 安全与失败策略

- 硬保护：`.shots/art/0.1.6/r01`、`.shots/art/0.1.6/review-r01` 及其归档拒绝写入。
- 基线 worktree：`git worktree add --detach <temp> <base_ref>` + 应用内嵌补丁；结束/失败 defer 清理并 `worktree prune`。旧 0.1.6 轮次与 `docs/plans/0.1.6.md` 评审记录不被触碰。
- 子进程环境先过滤宿主机全部 `VALLEYHAVEN_*`，再注入任务 env，避免串层/串季节/串场景。
- 每个任务最多重试 2–3 次；失败尝试日志保留为 `<name>.attempt1.log`，最终成功用规范名。
- 静态任务超时 12m（fixture `-timeout 10m`），motion 22m（fixture 20m），perf 每轮 4m（fixture 3m），tests 45m；超时杀进程组并落部分日志。
- GPU 文件锁 `<parent>/.artevidence-gpu.lock`：静态节共享锁（workers），motion/perf 独占锁。
- 任意节失败：退出非零、保留已完成产物与日志、继续写 manifest 记录失败、**不生成 tar**；修复后可续跑。

## 配方

`recipes/0.1.7.json` 固定 `base_ref=22d7d18`、`base_patch=patches/0.1.7-baseline-fixture.patch`：复用公共 5 场景×5 时刻+2 预设，追加 16 个固定场景（六季田、院门三态、窄/凹/多屋/跨瓦片院、增量/全量/读档顺序）+ 2 张隐藏界面辅助图；不含 0.1.6 阴影逐层消融/季节抽查，改为 4 组运动（gate/zoom/seasons/clearance，23 帧，自定义 `group_files`/env/summary；seasons 记录真实 750ms 过渡/世界区域变化，gate 含同一会话连续操作帧）与 `extra_perf`（`TestArt017Perf`：全量 Generate + cottage/farm/road/road-single 落子中位数/P95/脏瓦片）；`digest_allow_diff=true` 允许 0.1.7 对 `build`/`mapgen` 的预期改动，只要求放置前五组地形/植物摘要一致。

`recipes/0.1.6.json` 固定 `base_ref=5cfd250`、场景/预设机位、五时刻、图层与季节变体、perf 配置、运动帧分组、观测 crop 百分比、版本 notes/untested。新版本通常只需新增一份配方与补丁：

```text
scripts/artevidence/
  main.go runner.go jobs.go cache.go compose.go manifest.go
  recipe.go state.go validate.go perf.go align.go tests.go digest.go tar.go
  recipes/<version>.json
  patches/<version>-baseline-fixture.patch
```

`patches/0.1.6-baseline-fixture.patch` 给 `5cfd250` 补充 `VALLEYHAVEN_ART_TIME`/五时刻命名、20 步×10ms 相位锁，以及 R3 显式启停的 `perf_frame.go`/`perf_test.go` 与 `view.go` 的 `noteFrame()` 一行（仅测试夹具）。

## 限制与未自动化项

- 运动加速仅做过记录：未改变 `artStableReadback` 1.5s 稳定等待口径；`-motion-fast` 未实现。需要先做逐帧 profile 验证新鲜帧判定。
- 未实现同场景多时刻单进程批量拍；当前每张独立进程，保证与既有相位锁/基线对比语义一致。
- 性能跳过每轮 `go tool nsgo test` 构建复用的优化未做；保持独立进程、同路线/时长/独占。
- ffmpeg 缺失时只写 `logs/compose-warnings.log` 警告，不阻断证据生成。
- 自动 manifest 只写客观文件/日志解析结果；视觉自评、待决定项、逐像素时域闪烁仪表等仍需人工补充。
