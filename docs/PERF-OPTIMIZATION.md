# 渲染性能优化记录（Phase 0–1）

基线提交：`1497992`（优化前）。所有阶段在保持现有画质的前提下推进：分辨率、4x MSAA、阴影贴图 768²/2048²、LOD 阈值、素材精度、植被密度、地图生成结果、光照/季节/天气效果与玩法规则不变。

## Phase 0 — 性能基准与统计（`00397be`）

新增 `TestPerfSuite`（`internal/app/perf_suite_test.go`）和渲染统计（`internal/render/perf_stats.go`）：

- 场景：`forest_far`、`forest_near`、`village_dense`、`orbit`（连续缩放/旋转/平移）、`build`（连续增量建造/铺路）、`time_flow`、`season_switch`、`paused_static`。
- 每个场景预热 2s、采样 3s；记录帧间隔 P50/P95/P99/max/mean、Draw Call、提交三角形、实例数、CPU 每帧分配字节/次数/GC、渲染资源重建次数（map upload/update、实例缓冲创建、自然物/建筑 LOD、接触影、阴影 mask）及各重建 CPU 耗时。
- 运行单个场景（独立进程）：
  `VALLEYHAVEN_PERF_SUITE=orbit VALLEYHAVEN_PERF_ROUND=1 go tool nsgo test -target macos -run TestPerfSuite ./internal/app`
- `VALLEYHAVEN_PERF_SUITE=all` 顺序运行全部 8 个场景。
- 原有 `TestPerfRoute`（forest/village 固定推拉路线）与 `perf_frame.go` 接口保持兼容。

初始基线日志：`.shots/perf-opt/phase0-baseline.log`（git 忽略）。

## Phase 1 — 低风险基础优化

1. **阴影 patch 单四边形**：`shadowPatchX/Z` 14×6 → 1×1。mask 顶点着色器对 corner 为仿射映射，1×1 四边形与细分网格插值结果等价，mask 提交三角形减少约 84 倍（整体提交三角形减少约 54 万/帧）。
2. **LOD 临时切片复用**：`selectNaturalLODInto` / `selectBuildingLODInto` 复用渲染器内的 scratch 切片；原列表临时 map 与每帧切片分配移除。
3. **相机/地图未变跳过 LOD 判断**：以相机位置 + 视口高度 + 地图 revision 为 key，静止帧不再遍历全部自然物/建筑做投影判断。
4. **阴影视野范围缓存**：`shadowMaskBoundsFor` 改为固定数组求交并去掉堆分配；`Renderer.shadowMaskMappingFor` 以相机 frustum/投影/视口为 key 缓存结果。
5. **热路径日志与临时对象**：移除 `updateNaturalLOD` / `updateBuildingLOD` 的每次重建日志；`renderShadowMask` 去掉闭包与变长参数切片分配；`app.stepLoop` 复用按键 map/slice。

### Phase 0 → Phase 1 同机单轮对比（`round=p0-baseline` vs `p1-phase1`）

帧时间受 120Hz 呈现节奏与后台负载影响，单轮 P50/P95 只作参考；确定性指标（提交三角形、CPU 分配、GC、重建计数）是 Phase 1 的主要收益。

| 场景 | P50 (ms) | P95 (ms) | 提交三角形/帧 | 分配 B/帧 | GC | natural lod 重建 ms |
| --- | --- | --- | --- | --- | --- | --- |
| forest_far | 8.34→8.29 | 9.27→10.76 | 8.90M→8.36M | 160k→122k | 0→0 | 0→0 |
| forest_near | 8.30→8.47 | 10.18→10.44 | 11.13M→10.59M | 159k→122k | 0→0 | 0→0 |
| village_dense | 8.34→8.23 | 9.17→10.43 | 10.08M→9.51M | 161k→123k | 0→0 | 0→0 |
| orbit | 9.29→8.95 | 10.53→10.86 | 12.75M→12.18M | 12.36M→5.05M | 13→5 | 1394→1302 |
| build | 8.87→8.65 | 47.06→47.08 | 11.69M→11.11M | 11.60M→10.46M | 6→6 | 140→128 |
| time_flow | 8.39→8.31 | 9.88→11.36 | 11.68M→11.11M | 170k→135k | 0→0 | 0→0 |
| season_switch | 9.10→8.95 | 16.89→16.79 | 13.36M→12.79M | 2.21M→2.12M | 2→2 | 0→0 |
| paused_static | 8.40→7.98 | 9.33→11.57 | 11.68M→11.11M | 160k→123k | 0→0 | 0→0 |

Phase 1 定向证据：

- `go tool nsgo test ./internal/render`：30 passed；新增 `TestNaturalLODSliceReuseMatchesFresh` 验证复用切片与全新分配结果逐位一致。
- `TestSdanCompareRenders`（`sdan-village`，固定 elapsed 消除风摆时序差）同机位 before/after：平均绝对差 0.000394/255，仅 14 个像素差 >2（阴影 mask 插值舍入），确认阴影 patch 简化无可见回归。
- 后续阶段目标（Phase 2 建筑 LOD、Phase 3 实例缓冲持久化、Phase 4 阴影缓存与地形合并、Phase 5–6 分块/增量、Phase 7 Shader）仍按原计划推进；Phase 0 数据中 `orbit` 的 `inst_buffers=6480 / natural_lod=180`、`build` 的 P95≈47ms 与 `map_updates=18`、静止场景每帧 `shadow_masks=362` 已给出明确优化靶点。
